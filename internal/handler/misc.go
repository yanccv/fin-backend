package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Actual  string `json:"actual"`
		Clave   string `json:"clave"`
		RClave  string `json:"rclave"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	if req.Clave == "" || req.RClave == "" {
		respondError(w, http.StatusBadRequest, "clave requerida")
		return
	}

	if req.Clave != req.RClave {
		respondError(w, http.StatusBadRequest, "las contraseñas no coinciden")
		return
	}

	user, err := h.repos.Usuarios.FindByID(claims.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener usuario")
		return
	}
	if user == nil {
		respondError(w, http.StatusNotFound, "usuario no encontrado")
		return
	}

	if req.Actual != "" {
		if err := h.svc.Auth.VerifyPassword(req.Actual, user.Clave); err != nil {
			respondError(w, http.StatusBadRequest, "clave actual incorrecta")
			return
		}
	}

	hash, err := h.svc.Auth.HashPassword(req.Clave)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al procesar contraseña")
		return
	}

	if err := h.repos.Usuarios.UpdatePassword(claims.ID, hash); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar contraseña")
		return
	}

	respondSuccessMsg(w, "Contraseña actualizada")
}

func (h *Handlers) SearchUsers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	numRows, _ := strconv.Atoi(r.URL.Query().Get("numRows"))
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}

	searchPhrase := r.URL.Query().Get("searchPhrase")

	var fields []string
	for _, f := range []string{"dni", "nombres", "apellidos", "correo"} {
		if r.URL.Query().Get(f) == "true" {
			fields = append(fields, f)
		}
	}

	users, total, err := h.repos.Usuarios.SearchFiltered(searchPhrase, fields, page, numRows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar usuarios")
		return
	}

	result := make([]map[string]interface{}, 0, len(users))
	for _, u := range users {
		item := map[string]interface{}{
			"id":        u.ID,
			"dni":       u.DNI,
			"nombres":   u.Nombres,
			"apellidos": u.Apellidos,
			"correo":    u.Correo,
			"tmovil":    u.TMovil,
			"tfijo":     u.TFijo,
			"ciudad":    u.Ciudad,
			"direccion": u.Direccion,
			"fregistro": u.FRegistro,
			"lconexion": u.LConexion,
			"estatus":   u.Estatus,
			"foto":      u.Foto,
			"soy":       u.Soy,
		}
		if u.IDCiudad != nil {
			c, err := h.repos.Ciudad.FindByID(*u.IDCiudad)
			if err == nil {
				p, _ := h.repos.Pais.FindByID(c.IDPais)
				item["ciudad"] = map[string]interface{}{
					"pais":     p,
					"ciudades": []model.Ciudad{*c},
				}
			}
		}
		if u.IDProfesion != nil {
			p, err := h.repos.Profesion.FindByID(*u.IDProfesion)
			if err == nil {
				item["profesion"] = p
			}
		}
		result = append(result, item)
	}

	respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: result, Total: total})
}

func (h *Handlers) GetAsesores(w http.ResponseWriter, r *http.Request) {
	users, err := h.repos.Usuarios.Search()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener asesores")
		return
	}
	respondSuccess(w, users)
}

func (h *Handlers) GetUsersByArea(w http.ResponseWriter, r *http.Request) {
	areaIDStr := chi.URLParam(r, "id")
	areaID, err := strconv.Atoi(areaIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id de área inválido")
		return
	}

	users, err := h.repos.Usuarios.FindByArea(areaID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener usuarios")
		return
	}

	result := make([]model.AsesorConAgenda, 0, len(users))
	for _, u := range users {
		agendas, err := h.repos.Agenda.FindActiveByUser(u.ID)
		if err != nil {
			continue
		}
		dias := make([]model.AgendaDia, 0, len(agendas))
		for _, a := range agendas {
			var slots []model.HoraSlot
			if a.Horas != "" {
				if err := json.Unmarshal([]byte(a.Horas), &slots); err != nil {
					slots = nil
				}
			}
			dias = append(dias, model.AgendaDia{
				Fecha: a.Fecha.Format("2006-01-02"),
				Horas: slots,
			})
		}
		result = append(result, model.AsesorConAgenda{
			ID:        u.ID,
			Nombres:   u.Nombres,
			Apellidos: u.Apellidos,
			Agenda:    dias,
		})
	}

	respondSuccess(w, result)
}

func (h *Handlers) ListPagesAll(w http.ResponseWriter, r *http.Request) {
	paginas, err := h.repos.Pagina.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar páginas")
		return
	}
	respondSuccess(w, paginas)
}

func (h *Handlers) SavePage(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	pagina, _ := raw["pagina"].(string)
	if pagina == "" {
		respondError(w, http.StatusBadRequest, "pagina requerido")
		return
	}

	id, _ := extractID(raw["id"])
	estatus, _ := extractID(raw["estatus"])

	if id > 0 {
		existing, err := h.repos.Pagina.FindByID(id)
		if err != nil {
			respondError(w, http.StatusNotFound, "página no encontrada")
			return
		}
		existing.Pagina = pagina
		existing.Estatus = estatus
		if err := h.repos.Pagina.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar página")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Página actualizada",
			Data:    existing,
		})
	} else {
		newID, err := h.repos.Pagina.Create(&model.Pagina{Pagina: pagina, Estatus: estatus})
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar página")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Página guardada",
			Data:    &model.Pagina{ID: int(newID), Pagina: pagina, Estatus: estatus},
		})
	}
}

func (h *Handlers) DeletePage(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repos.Pagina.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar página")
		return
	}
	respondSuccessMsg(w, "Página eliminada")
}

func (h *Handlers) SearchPages(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("searchPhrase")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	numRows, _ := strconv.Atoi(r.URL.Query().Get("numRows"))
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}
	items, total, err := h.repos.Pagina.Search(search, page, numRows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar páginas")
		return
	}
	respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: items, Total: total})
}

func (h *Handlers) SaveProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      int    `json:"id,omitempty"`
		Perfil  string `json:"perfil" validate:"required"`
		Estatus int    `json:"estatus"`
		Admin   int    `json:"admin"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.ID > 0 {
		existing, err := h.repos.Perfil.FindByID(req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "perfil no encontrado")
			return
		}
		existing.Perfil = req.Perfil
		existing.Estatus = req.Estatus
		existing.Admin = req.Admin
		if err := h.repos.Perfil.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar perfil")
			return
		}
	} else {
		if _, err := h.repos.Perfil.Create(&model.Perfil{Perfil: req.Perfil, Estatus: req.Estatus, Admin: req.Admin}); err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar perfil")
			return
		}
	}
	respondSuccessMsg(w, "Perfil guardado")
}

func (h *Handlers) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repos.Perfil.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar perfil")
		return
	}
	respondSuccessMsg(w, "Perfil eliminado")
}

func (h *Handlers) GetProfileMenus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "idPerfil")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idPerfil inválido")
		return
	}
	menus, err := h.repos.Perfil.GetMenus(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener menús del perfil")
		return
	}
	respondSuccess(w, menus)
}

func (h *Handlers) ListAllSocialNetworks(w http.ResponseWriter, r *http.Request) {
	redes, err := h.repos.Rsociales.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar redes sociales")
		return
	}
	respondSuccess(w, redes)
}

func (h *Handlers) ListEntes(w http.ResponseWriter, r *http.Request) {
	respondSuccess(w, []model.Ente{})
}

func (h *Handlers) GetEnte(w http.ResponseWriter, r *http.Request) {
	respondSuccess(w, nil)
}

func (h *Handlers) ListAllServicios(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.Servicio.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar servicios")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) SaveServicio(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	servicio, _ := raw["servicio"].(string)
	if servicio == "" {
		respondError(w, http.StatusBadRequest, "servicio requerido")
		return
	}

	id, _ := extractID(raw["id"])
	estatus, _ := extractID(raw["estatus"])

	if id > 0 {
		existing, err := h.repos.Servicio.FindByID(id)
		if err != nil {
			respondError(w, http.StatusNotFound, "servicio no encontrado")
			return
		}
		existing.Servicio = servicio
		existing.Estatus = estatus
		if err := h.repos.Servicio.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar servicio")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Servicio actualizado",
			Data:    existing,
		})
	} else {
		newID, err := h.repos.Servicio.Create(&model.Servicio{Servicio: servicio, Estatus: estatus})
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar servicio")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Servicio guardado",
			Data:    &model.Servicio{ID: int(newID), Servicio: servicio, Estatus: estatus},
		})
	}
}

func (h *Handlers) DeleteServicio(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repos.Servicio.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar servicio")
		return
	}
	respondSuccessMsg(w, "Servicio eliminado")
}

func (h *Handlers) SearchServicios(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("searchPhrase")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	numRows, _ := strconv.Atoi(r.URL.Query().Get("numRows"))
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}
	items, total, err := h.repos.Servicio.Search(search, page, numRows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar servicios")
		return
	}
	respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: items, Total: total})
}

func (h *Handlers) ListAllProfessions(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.Profesion.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar profesiones")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) SaveProfession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        int    `json:"id"`
		Profesion string `json:"profesion"`
		Sigla     string `json:"sigla"`
		Estatus   int    `json:"estatus"`
	}
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}
	if req.ID > 0 {
		existing, err := h.repos.Profesion.FindByID(req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "profesión no encontrada")
			return
		}
		existing.Profesion = req.Profesion
		existing.Sigla = req.Sigla
		existing.Estatus = req.Estatus
		if err := h.repos.Profesion.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar profesión")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: existing, Message: "Profesión actualizada"})
	} else {
		id, err := h.repos.Profesion.Create(&model.Profesion{Profesion: req.Profesion, Sigla: req.Sigla, Estatus: req.Estatus})
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar profesión")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: model.Profesion{ID: int(id), Profesion: req.Profesion, Sigla: req.Sigla, Estatus: req.Estatus}, Message: "Profesión guardada"})
	}
}

func (h *Handlers) SearchProfessions(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("searchPhrase")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	numRows, _ := strconv.Atoi(r.URL.Query().Get("numRows"))
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}
	items, total, err := h.repos.Profesion.Search(search, page, numRows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar profesiones")
		return
	}
	respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: items, Total: total})
}

func (h *Handlers) ListImpuestos(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.Impuesto.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar impuestos")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) ListAllAasesoria(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.Aasesoria.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar áreas de asesoría")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) SaveAasesoria(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      int    `json:"id"`
		Area    string `json:"area"`
		Estatus int    `json:"estatus"`
	}
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}
	if req.ID > 0 {
		existing, err := h.repos.Aasesoria.FindByID(req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "área no encontrada")
			return
		}
		existing.Area = req.Area
		existing.Estatus = req.Estatus
		if err := h.repos.Aasesoria.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar área")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: existing, Message: "Área actualizada"})
	} else {
		id, err := h.repos.Aasesoria.Create(&model.Aasesoria{Area: req.Area, Estatus: req.Estatus})
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar área")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: model.Aasesoria{ID: int(id), Area: req.Area, Estatus: req.Estatus}, Message: "Área guardada"})
	}
}

func (h *Handlers) DeleteAasesoria(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repos.Aasesoria.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar área")
		return
	}
	respondSuccessMsg(w, "Área eliminada")
}

func (h *Handlers) SearchAasesoria(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("searchPhrase")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	numRows, _ := strconv.Atoi(r.URL.Query().Get("numRows"))
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}
	items, total, err := h.repos.Aasesoria.Search(search, page, numRows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar áreas")
		return
	}
	respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: items, Total: total})
}

func (h *Handlers) GetSessionDetails(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	sessions, err := h.repos.Session.FindByIDs([]int{id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener sesión")
		return
	}
	if len(sessions) == 0 {
		respondError(w, http.StatusNotFound, "sesión no encontrada")
		return
	}

	courses, err := h.repos.Session.FindCoursesBySessionID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener cursos")
		return
	}

	result := map[string]interface{}{
		"session":  sessions[0],
		"courses":  courses,
		"category": nil,
		"user":     nil,
	}

	respondSuccess(w, result)
}

func (h *Handlers) SearchPublicityPrices(w http.ResponseWriter, r *http.Request) {
	prices, err := h.repos.PublicityPrice.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar precios")
		return
	}

	result := make([]map[string]interface{}, 0, len(prices))
	for _, p := range prices {
		item := map[string]interface{}{
			"id":      p.ID,
			"dias":    p.Dias,
			"monto":   p.Monto,
			"estatus": p.Estatus,
		}
		if p.IDTpublicidad > 0 {
			t, err := h.repos.PublicityType.FindByID(p.IDTpublicidad)
			if err == nil {
				item["tipo"] = t
			}
		}
		if p.IDPseccion > 0 {
			s, err := h.repos.PublicitySeccion.FindByID(p.IDPseccion)
			if err == nil {
				item["seccion"] = s
			}
		}
		result = append(result, item)
	}

	respondSuccess(w, result)
}

func (h *Handlers) ListAllPublicityTypes(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.PublicityType.ListAllWithServicio()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar tipos")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) SearchPublicityTypes(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.PublicityType.ListAllWithServicio()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar tipos")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) ListAllPublicitySecciones(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.PublicitySeccion.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar secciones")
		return
	}

	result := make([]map[string]interface{}, 0, len(items))
	for _, s := range items {
		item := map[string]interface{}{
			"id":      s.ID,
			"seccion": s.Seccion,
			"estatus": s.Estatus,
		}
		if s.IDPagina > 0 {
			p, err := h.repos.Pagina.FindByID(s.IDPagina)
			if err == nil {
				item["pagina"] = p
			}
		}
		result = append(result, item)
	}

	respondSuccess(w, result)
}

func (h *Handlers) SavePublicitySeccion(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	id, _ := extractID(raw["id"])
	seccion, _ := raw["seccion"].(string)
	estatus := 0
	if raw["estatus"] != nil {
		switch v := raw["estatus"].(type) {
		case float64:
			estatus = int(v)
		case bool:
			if v {
				estatus = 1
			}
		}
	}
	idpagina := 0
	if raw["idpagina"] != nil {
		idpagina = int(raw["idpagina"].(float64))
	} else if raw["pagina"] != nil {
		if p, ok := raw["pagina"].(map[string]interface{}); ok {
			if pid, ok := p["id"].(float64); ok {
				idpagina = int(pid)
			}
		}
	}

	if id > 0 {
		existing, err := h.repos.PublicitySeccion.FindByID(id)
		if err != nil {
			respondError(w, http.StatusNotFound, "sección no encontrada")
			return
		}
		existing.Seccion = seccion
		existing.IDPagina = idpagina
		existing.Estatus = estatus
		if err := h.repos.PublicitySeccion.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar sección")
			return
		}
		result := map[string]interface{}{
			"id":      existing.ID,
			"seccion": existing.Seccion,
			"estatus": existing.Estatus,
		}
		if existing.IDPagina > 0 {
			p, err := h.repos.Pagina.FindByID(existing.IDPagina)
			if err == nil {
				result["pagina"] = p
			}
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: result, Message: "Sección actualizada"})
	} else {
		s := &model.Psecciones{Seccion: seccion, IDPagina: idpagina, Estatus: estatus}
		newID, err := h.repos.PublicitySeccion.Create(s)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar sección")
			return
		}
		result := map[string]interface{}{
			"id":      int(newID),
			"seccion": seccion,
			"estatus": estatus,
		}
		if idpagina > 0 {
			p, err := h.repos.Pagina.FindByID(idpagina)
			if err == nil {
				result["pagina"] = p
			}
		}
		respondJSON(w, http.StatusOK, APIResponse{Success: true, Data: result, Message: "Sección guardada"})
	}
}

func (h *Handlers) DeletePublicitySeccion(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repos.PublicitySeccion.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar sección")
		return
	}
	respondSuccessMsg(w, "Sección eliminada")
}

func (h *Handlers) SearchPublicitySecciones(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.PublicitySeccion.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar secciones")
		return
	}

	result := make([]map[string]interface{}, 0, len(items))
	for _, s := range items {
		item := map[string]interface{}{
			"id":      s.ID,
			"seccion": s.Seccion,
			"estatus": s.Estatus,
		}
		if s.IDPagina > 0 {
			p, err := h.repos.Pagina.FindByID(s.IDPagina)
			if err == nil {
				item["pagina"] = p
			}
		}
		result = append(result, item)
	}

	respondSuccess(w, result)
}

func (h *Handlers) GetCategory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	cat, err := h.repos.Categoria.FindByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "categoría no encontrada")
		return
	}
	respondSuccess(w, cat)
}

func (h *Handlers) SearchCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.repos.Categoria.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al buscar categorías")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) GetSubcategoriesByCategory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	items, err := h.repos.Subcategoria.FindByCategoria(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener subcategorías")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) ListEstados(w http.ResponseWriter, r *http.Request) {
	paisIDStr := chi.URLParam(r, "id")
	paisID, err := strconv.Atoi(paisIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id de país inválido")
		return
	}
	items, err := h.repos.Estado.ListByCountry(paisID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar estados")
		return
	}
	respondSuccess(w, items)
}

func (h *Handlers) ListPermisos(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	items, err := h.repos.Permiso.ListByProfile(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar permisos")
		return
	}
	respondSuccess(w, items)
}
