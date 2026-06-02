package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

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
			for _, e := range exp {
				e.IDUsuario = userID
				e.Estatus = 1
				h.repos.Experiencia.Create(&e)
			}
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
		IniPeriodo  string `json:"iniperiodo,omitempty"`
		FinPeriodo  string `json:"finperiodo,omitempty"`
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
		Estatus:     1,
	}

	if _, err := h.repos.Formacion.Create(formacion); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar formación")
		return
	}

	respondSuccessMsg(w, "formación guardada")
}

func (h *Handlers) DeleteEducation(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		ID int `json:"id" validate:"required"`
	}
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := h.repos.Formacion.SoftDelete(req.ID); err != nil {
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

	var req struct {
		IDUsuario    int    `json:"idusuario" validate:"required"`
		Empresa      string `json:"empresa" validate:"required"`
		Experiencia  string `json:"experiencia" validate:"required"`
		Ubicacion    string `json:"ubicacion,omitempty"`
		IniPeriodo   string `json:"iniperiodo,omitempty"`
		FinPeriodo   string `json:"finperiodo,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	exp := &model.Experiencia{
		IDUsuario:   req.IDUsuario,
		Empresa:     req.Empresa,
		Experiencia: req.Experiencia,
		Ubicacion:   req.Ubicacion,
		Estatus:     1,
	}

	if _, err := h.repos.Experiencia.Create(exp); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar experiencia")
		return
	}

	respondSuccessMsg(w, "experiencia guardada")
}

func (h *Handlers) DeleteExperience(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		ID int `json:"id" validate:"required"`
	}
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := h.repos.Experiencia.SoftDelete(req.ID); err != nil {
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
