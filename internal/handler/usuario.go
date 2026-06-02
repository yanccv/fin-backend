package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/fin-ai/api/internal/service"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.repos.Usuarios.Search()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar usuarios")
		return
	}
	respondSuccess(w, users)
}

func (h *Handlers) UpdateUser(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		ID              int    `json:"id"`
		DNI             string `json:"dni,omitempty"`
		Nombres         string `json:"nombres,omitempty"`
		Apellidos       string `json:"apellidos,omitempty"`
		Correo          string `json:"correo,omitempty"`
		TMovil          string `json:"tmovil,omitempty"`
		TFijo           string `json:"tfijo,omitempty"`
		Soy             string `json:"soy,omitempty"`
		Ciudad          string `json:"ciudad,omitempty"`
		Direccion       string `json:"direccion,omitempty"`
		IDCiudad        *int   `json:"idciudad,omitempty"`
		IDProfesion     *int   `json:"idprofesion,omitempty"`
		Clave           string `json:"clave,omitempty"`
		RClave          string `json:"rclave,omitempty"`
		PerfilesActivos []struct {
			ID int `json:"id"`
		} `json:"perfilesActivos,omitempty"`
		Areas []struct {
			ID int `json:"id"`
		} `json:"areas,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	user, err := h.repos.Usuarios.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "usuario no encontrado")
		return
	}

	if req.Nombres != "" {
		user.Nombres = req.Nombres
	}
	if req.Apellidos != "" {
		user.Apellidos = req.Apellidos
	}
	if req.Correo != "" {
		user.Correo = req.Correo
	}
	if req.DNI != "" {
		user.DNI = req.DNI
	}
	if req.TMovil != "" {
		user.TMovil = req.TMovil
	}
	if req.TFijo != "" {
		user.TFijo = req.TFijo
	}
	if req.Ciudad != "" {
		user.Ciudad = req.Ciudad
	}
	if req.Direccion != "" {
		user.Direccion = req.Direccion
	}
	if req.Soy != "" {
		user.Soy = req.Soy
	}
	if req.IDCiudad != nil {
		user.IDCiudad = req.IDCiudad
	}
	if req.IDProfesion != nil {
		user.IDProfesion = req.IDProfesion
	}

	if err := h.repos.Usuarios.Update(user); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar usuario")
		return
	}

	if req.Clave != "" && req.Clave == req.RClave {
		hash, err := h.svc.Auth.HashPassword(req.Clave)
		if err == nil {
			h.repos.Usuarios.UpdatePassword(req.ID, hash)
		}
	}

	if len(req.PerfilesActivos) > 0 {
		profileIDs := make([]int, len(req.PerfilesActivos))
		for i, p := range req.PerfilesActivos {
			profileIDs[i] = p.ID
		}
		if err := h.repos.Usuarios.AssignProfiles(req.ID, profileIDs); err != nil {
			respondError(w, http.StatusInternalServerError, "error al asignar perfiles")
			return
		}
	}

	if req.Areas != nil {
		areaIDs := make([]int, len(req.Areas))
		for i, a := range req.Areas {
			areaIDs[i] = a.ID
		}
		if err := h.repos.Usuarios.AssignAreas(req.ID, areaIDs); err != nil {
			respondError(w, http.StatusInternalServerError, "error al asignar áreas de asesoría")
			return
		}
	}

	if claims.ID == req.ID {
		payload := &service.TokenPayload{
			ID:        user.ID,
			DNI:       user.DNI,
			Correo:    user.Correo,
			Nombres:   user.Nombres,
			Apellidos: user.Apellidos,
			Foto:      user.Foto,
		}
		token, err := h.svc.Auth.GenerateToken(payload)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al generar token")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Token:   token,
			Data:    user,
			Message: "Datos Actualizados",
		})
	} else {
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Data:    user,
			Message: "Datos Actualizados",
		})
	}
}

func (h *Handlers) GetProfessionalProfile(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	if userIDStr == "" {
		userIDStr = r.URL.Query().Get("id")
	}
	userID := 0

	if userIDStr != "" {
		var err error
		userID, err = strconv.Atoi(userIDStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "id inválido")
			return
		}
	} else {
		claims := middleware.GetUserClaims(r)
		if claims == nil {
			respondError(w, http.StatusUnauthorized, "no autorizado")
			return
		}
		userID = claims.ID
	}

	user, err := h.repos.Usuarios.FindByID(userID)
	if err != nil {
		respondError(w, http.StatusNotFound, "usuario no encontrado")
		return
	}

	formacion, _ := h.repos.Formacion.ListByUser(userID)
	experiencia, _ := h.repos.Experiencia.ListByUser(userID)
	redes, _ := h.repos.Ursociales.ListByUser(userID)
	agenda, _ := h.repos.Agenda.FindActiveByUser(userID)
	areas, _ := h.repos.Aasesoria.FindByUser(userID)

	if formacion == nil {
		formacion = []model.Formacion{}
	}
	if experiencia == nil {
		experiencia = []model.Experiencia{}
	}

	var ciudadObj interface{}
	if user.IDCiudad != nil {
		c, err := h.repos.Ciudad.FindByID(*user.IDCiudad)
		if err == nil {
			pais, _ := h.repos.Pais.FindByID(c.IDPais)
			ciudadObj = map[string]interface{}{
				"pais":      pais,
				"ciudades":  []model.Ciudad{*c},
			}
		}
	}
	if ciudadObj == nil {
		ciudadObj = map[string]interface{}{
			"pais":     nil,
			"ciudades": []model.Ciudad{},
		}
	}

	var profesionObj interface{}
	if user.IDProfesion != nil {
		p, err := h.repos.Profesion.FindByID(*user.IDProfesion)
		if err == nil {
			profesionObj = p
		}
	}

	perfiles, _ := h.repos.Perfil.ListByUser(userID)
	if perfiles == nil {
		perfiles = []model.Perfil{}
	}

	profile := map[string]interface{}{
		"id":              user.ID,
		"dni":             user.DNI,
		"nombres":         user.Nombres,
		"apellidos":       user.Apellidos,
		"tmovil":          user.TMovil,
		"tfijo":           user.TFijo,
		"correo":          user.Correo,
		"direccion":       user.Direccion,
		"ciudad":          ciudadObj,
		"soy":             user.Soy,
		"idprofesion":     user.IDProfesion,
		"profesion":       profesionObj,
		"rss":             redes,
		"foto":            user.Foto,
		"formacion":       formacion,
		"experiencia":     experiencia,
		"openAgenda":      agenda,
		"areas":           areas,
		"perfilesActivos": perfiles,
	}

	respondSuccess(w, profile)
}

func (h *Handlers) SaveProfessionalProfile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondError(w, http.StatusBadRequest, "error al procesar formulario")
		return
	}

	userID := claims.ID

	file, header, err := r.FormFile("foto")
	if err == nil {
		defer file.Close()
		path, err := h.svc.File.SaveUpload("usuarios/fotos", header.Filename, file)
		if err == nil {
			h.repos.Usuarios.FindByID(userID)
			// actualizar foto
		}
		_ = path
	}

	estudiosJSON := r.FormValue("estudios")
	if estudiosJSON != "" {
		var estudios []model.Formacion
		if err := json.Unmarshal([]byte(estudiosJSON), &estudios); err == nil {
			h.repos.Formacion.DeleteByUser(userID)
			for _, e := range estudios {
				e.IDUsuario = userID
				e.Estatus = 1
				h.repos.Formacion.Create(&e)
			}
		}
	}

	experienciaJSON := r.FormValue("experiencia")
	if experienciaJSON != "" {
		var exp []model.Experiencia
		if err := json.Unmarshal([]byte(experienciaJSON), &exp); err == nil {
			h.repos.Experiencia.DeleteByUser(userID)
			for _, e := range exp {
				e.IDUsuario = userID
				e.Estatus = 1
				h.repos.Experiencia.Create(&e)
			}
		}
	}

	areaJSON := r.FormValue("area")
	if areaJSON != "" {
		var areas []model.Aasesoria
		if err := json.Unmarshal([]byte(areaJSON), &areas); err == nil {
			ids := make([]int, len(areas))
			for i, a := range areas {
				ids[i] = a.ID
			}
			h.repos.Usuarios.AssignAreas(userID, ids)
		}
	}

	respondSuccessMsg(w, "perfil actualizado")
}

func (h *Handlers) AddEducation(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		IDUsuario   int    `json:"idusuario" validate:"required"`
		Titulo      string `json:"titulo" validate:"required"`
		Institucion string `json:"institucion" validate:"required"`
		Tipo        string `json:"tipo"`
		IniPeriodo  string `json:"iniperiodo"`
		FinPeriodo  string `json:"finperiodo"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	formacion := &model.Formacion{
		IDUsuario:   req.IDUsuario,
		Titulo:      req.Titulo,
		Institucion: req.Institucion,
		Tipo:        req.Tipo,
		IniPeriodo:  req.IniPeriodo,
		FinPeriodo:  req.FinPeriodo,
		Estatus:     1,
	}

	id, err := h.repos.Formacion.Create(formacion)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar formación")
		return
	}
	formacion.ID = int(id)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "formación guardada",
		"data":    formacion,
	})
}

func (h *Handlers) DeleteEducation(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	idStr := chi.URLParam(r, "id")
	var id int
	if idStr != "" {
		var err error
		id, err = strconv.Atoi(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "id inválido")
			return
		}
	} else {
		var req struct {
			ID int `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "formato inválido")
			return
		}
		id = req.ID
	}

	if id == 0 {
		respondError(w, http.StatusBadRequest, "id requerido")
		return
	}

	if err := h.repos.Formacion.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar formación")
		return
	}

	respondSuccessMsg(w, "formación eliminada")
}

func (h *Handlers) AddExperience(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	contentType := r.Header.Get("Content-Type")

	if err := r.ParseMultipartForm(32 << 20); err != nil && contentType != "application/json" {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	var idUsuario int
	var empresa, experiencia, ubicacion, iniPeriodo, finPeriodo string

	if strings.HasPrefix(contentType, "multipart/form-data") {
		idUsuario, _ = strconv.Atoi(r.FormValue("idusuario"))
		empresa = r.FormValue("empresa")
		experiencia = r.FormValue("experiencia")
		ubicacion = r.FormValue("ubicacion")
		iniPeriodo = r.FormValue("iniperiodo")
		finPeriodo = r.FormValue("finperiodo")
	} else {
		var req struct {
			IDUsuario    int    `json:"idusuario"`
			Empresa      string `json:"empresa"`
			Experiencia  string `json:"experiencia"`
			Ubicacion    string `json:"ubicacion"`
			IniPeriodo   string `json:"iniperiodo"`
			FinPeriodo   string `json:"finperiodo"`
		}
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "formato inválido")
			return
		}
		idUsuario = req.IDUsuario
		empresa = req.Empresa
		experiencia = req.Experiencia
		ubicacion = req.Ubicacion
		iniPeriodo = req.IniPeriodo
		finPeriodo = req.FinPeriodo
	}

	if idUsuario == 0 || empresa == "" || experiencia == "" {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	exp := &model.Experiencia{
		IDUsuario:   idUsuario,
		Empresa:     empresa,
		Experiencia: experiencia,
		Ubicacion:   ubicacion,
		IniPeriodo:  iniPeriodo,
		FinPeriodo:  finPeriodo,
		Estatus:     1,
	}

	id, err := h.repos.Experiencia.Create(exp)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar experiencia")
		return
	}
	exp.ID = int(id)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "experiencia guardada",
		"data":    exp,
	})
}

func (h *Handlers) DeleteExperience(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	idStr := chi.URLParam(r, "id")
	var id int
	if idStr != "" {
		var err error
		id, err = strconv.Atoi(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "id inválido")
			return
		}
	} else {
		var req struct {
			ID int `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "formato inválido")
			return
		}
		id = req.ID
	}

	if id == 0 {
		respondError(w, http.StatusBadRequest, "id requerido")
		return
	}

	if err := h.repos.Experiencia.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar experiencia")
		return
	}

	respondSuccessMsg(w, "experiencia eliminada")
}

func (h *Handlers) ListAvailableAreas(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	areas, err := h.repos.Aasesoria.FindAvailableByUser(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar áreas disponibles")
		return
	}

	respondSuccess(w, areas)
}

func (h *Handlers) GetUserAreas(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	areas, err := h.repos.Aasesoria.FindByUser(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener áreas del usuario")
		return
	}

	respondSuccess(w, areas)
}
