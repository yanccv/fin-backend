package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/fin-ai/api/internal/repository"
	"github.com/fin-ai/api/internal/service"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	users, err := h.repos.Usuarios.Search(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar usuarios")
		return
	}
	respondSuccess(w, users)
}

func (h *Handlers) DeleteUser(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if claims.ID == id {
		respondError(w, http.StatusBadRequest, "no puede eliminar su propio usuario")
		return
	}

	ctx := r.Context()
	if err := h.repos.Usuarios.SoftDelete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "usuario no encontrado")
			return
		}
		slog.Warn("error al eliminar usuario", "userID", id, "error", err)
		respondError(w, http.StatusInternalServerError, "error al eliminar usuario")
		return
	}

	respondSuccessMsg(w, "usuario eliminado")
}

func (h *Handlers) UpdateUser(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		ID              int    `json:"id"`
		DNI             string `json:"dni,omitempty" validate:"omitempty,max=20"`
		Nombres         string `json:"nombres,omitempty" validate:"omitempty,max=30,name"`
		Apellidos       string `json:"apellidos,omitempty" validate:"omitempty,max=30,name"`
		Correo          string `json:"correo,omitempty" validate:"omitempty,max=80,email"`
		TMovil          string `json:"tmovil,omitempty" validate:"omitempty,max=22"`
		TFijo           string `json:"tfijo,omitempty" validate:"omitempty,max=22"`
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

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	user, err := h.repos.Usuarios.FindByID(ctx, req.ID)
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

	if err := h.repos.Usuarios.Update(ctx, user); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar usuario")
		return
	}

	if req.Clave != "" && req.Clave == req.RClave {
		hash, err := h.svc.Auth.HashPassword(ctx, req.Clave)
		if err == nil {
			h.repos.Usuarios.UpdatePassword(ctx, req.ID, hash)
		}
	}

	// Cuando llega perfilesActivos se recalcula la asignación completa: se
	// agregan los perfiles nuevos y se retiran los que ya no están, en la misma
	// operación. Los permisos derivados de cada perfil se sincronizan después.
	if req.PerfilesActivos != nil {
		current, err := h.repos.Perfil.FindByUser(ctx, req.ID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al resolver perfiles actuales")
			return
		}

		profileIDs := make([]int, 0, len(req.PerfilesActivos))
		seen := make(map[int]bool, len(req.PerfilesActivos))
		for _, profile := range req.PerfilesActivos {
			if profile.ID <= 0 || seen[profile.ID] {
				continue
			}
			seen[profile.ID] = true
			profileIDs = append(profileIDs, profile.ID)
		}

		removed := make([]int, 0)
		for _, profile := range current {
			if !seen[profile.ID] {
				removed = append(removed, profile.ID)
			}
		}

		if err := h.repos.Usuarios.AssignProfiles(ctx, req.ID, profileIDs); err != nil {
			respondError(w, http.StatusInternalServerError, "error al asignar perfiles")
			return
		}
		h.syncUserPermissions(ctx, req.ID, profileIDs, removed)
	}

	if req.Areas != nil {
		areaIDs := make([]int, len(req.Areas))
		for i, a := range req.Areas {
			areaIDs[i] = a.ID
		}
		if err := h.repos.Usuarios.AssignAreas(ctx, req.ID, areaIDs); err != nil {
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
		token, err := h.svc.Auth.GenerateToken(ctx, payload)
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
	ctx := r.Context()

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

	user, err := h.repos.Usuarios.FindByID(ctx, userID)
	if err != nil {
		respondError(w, http.StatusNotFound, "usuario no encontrado")
		return
	}

	formacion, _ := h.repos.Formacion.FindByUser(ctx, userID)
	experiencia, _ := h.repos.Experiencia.FindByUser(ctx, userID)
	redes, _ := h.repos.Ursociales.FindByUser(ctx, userID)
	agenda, _ := h.repos.Agenda.FindActiveByUser(ctx, userID)
	areas, _ := h.repos.Aasesoria.FindByUser(ctx, userID)

	if formacion == nil {
		formacion = []model.Formacion{}
	}
	if experiencia == nil {
		experiencia = []model.Experiencia{}
	}

	redesConURL := make([]repository.RsocialeWithURL, 0, len(redes))
	for _, red := range redes {
		if strings.TrimSpace(red.URL) != "" {
			redesConURL = append(redesConURL, red)
		}
	}

	var ciudadObj interface{}
	if user.IDCiudad != nil {
		c, err := h.repos.Ciudad.FindByID(ctx, *user.IDCiudad)
		if err == nil {
			pais, _ := h.repos.Pais.FindByID(ctx, c.IDPais)
			ciudadObj = map[string]interface{}{
				"pais":     pais,
				"ciudades": []model.Ciudad{*c},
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
		p, err := h.repos.Profesion.FindByID(ctx, *user.IDProfesion)
		if err == nil {
			profesionObj = p
		}
	}

	perfiles, _ := h.repos.Perfil.FindByUser(ctx, userID)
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
		"rss":             redesConURL,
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

	ctx := r.Context()
	userID := claims.ID

	var newFoto string
	file, header, err := r.FormFile("foto")
	if err != nil {
		slog.Info("savePerfilProfesional: no file in form", "userID", userID, "error", err)
	}
	if err == nil {
		defer file.Close()
		slog.Info("savePerfilProfesional: file received", "userID", userID, "filename", header.Filename, "size", header.Size)
		path, err := h.svc.File.SaveUpload(ctx, "usuarios/fotos", header.Filename, file)
		if err != nil {
			slog.Warn("savePerfilProfesional: save upload error", "userID", userID, "error", err)
		}
		if err == nil {
			user, err := h.repos.Usuarios.FindByID(ctx, userID)
			if err != nil {
				slog.Warn("savePerfilProfesional: find user error", "userID", userID, "error", err)
			}
			if err == nil {
				user.Foto = path
				if err := h.repos.Usuarios.Update(ctx, user); err != nil {
					slog.Warn("actualizar foto usuario", "userID", userID, "error", err)
				} else {
					newFoto = path
					slog.Info("savePerfilProfesional: foto updated", "userID", userID, "path", path)
				}
			}
		}
	}

	estudiosJSON := r.FormValue("estudios")
	if estudiosJSON != "" {
		var estudios []model.Formacion
		if err := json.Unmarshal([]byte(estudiosJSON), &estudios); err == nil {
			if err := h.repos.Formacion.DeleteByUser(ctx, userID); err != nil {
				slog.Warn("error al eliminar formación existente", "user_id", userID, "error", err)
			}
			for _, e := range estudios {
				e.IDUsuario = userID
				e.Estatus = 1
				if _, err := h.repos.Formacion.Create(ctx, &e); err != nil {
					slog.Warn("error al crear formación", "user_id", userID, "error", err)
				}
			}
		}
	}

	experienciaJSON := r.FormValue("experiencia")
	if experienciaJSON != "" {
		var exp []model.Experiencia
		if err := json.Unmarshal([]byte(experienciaJSON), &exp); err == nil {
			if err := h.repos.Experiencia.DeleteByUser(ctx, userID); err != nil {
				slog.Warn("error al eliminar experiencia existente", "user_id", userID, "error", err)
			}
			for _, e := range exp {
				e.IDUsuario = userID
				e.Estatus = 1
				if _, err := h.repos.Experiencia.Create(ctx, &e); err != nil {
					slog.Warn("error al crear experiencia", "user_id", userID, "error", err)
				}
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
			if err := h.repos.Usuarios.AssignAreas(ctx, userID, ids); err != nil {
				slog.Warn("error al asignar áreas", "user_id", userID, "error", err)
			}
		}
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    map[string]string{"foto": newFoto},
		Message: "perfil actualizado",
	})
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
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	formacion := &model.Formacion{
		IDUsuario:   req.IDUsuario,
		Titulo:      req.Titulo,
		Institucion: req.Institucion,
		Tipo:        req.Tipo,
		IniPeriodo:  req.IniPeriodo,
		FinPeriodo:  req.FinPeriodo,
		Estatus:     1,
	}

	id, err := h.repos.Formacion.Create(ctx, formacion)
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

	ctx := r.Context()
	if err := h.repos.Formacion.Delete(ctx, id); err != nil {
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
			IDUsuario   int    `json:"idusuario" validate:"min=1"`
			Empresa     string `json:"empresa" validate:"required,max=255"`
			Experiencia string `json:"experiencia" validate:"required"`
			Ubicacion   string `json:"ubicacion"`
			IniPeriodo  string `json:"iniperiodo"`
			FinPeriodo  string `json:"finperiodo"`
		}
		if err := decodeJSON(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "formato inválido")
			return
		}
		if err := validate.Struct(req); err != nil {
			handleValidationError(w, err)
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

	ctx := r.Context()

	exp := &model.Experiencia{
		IDUsuario:   idUsuario,
		Empresa:     empresa,
		Experiencia: experiencia,
		Ubicacion:   ubicacion,
		IniPeriodo:  iniPeriodo,
		FinPeriodo:  finPeriodo,
		Estatus:     1,
	}

	id, err := h.repos.Experiencia.Create(ctx, exp)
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

	ctx := r.Context()
	if err := h.repos.Experiencia.Delete(ctx, id); err != nil {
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

	ctx := r.Context()
	areas, err := h.repos.Aasesoria.FindAvailableByUser(ctx, userID)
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

	ctx := r.Context()
	areas, err := h.repos.Aasesoria.FindByUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener áreas del usuario")
		return
	}

	respondSuccess(w, areas)
}
