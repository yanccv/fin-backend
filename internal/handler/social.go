package handler

import (
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListSocialNetworks(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	if userIDStr == "" {
		userIDStr = chi.URLParam(r, "userId")
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	redes, err := h.repos.Ursociales.ListByUser(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar redes sociales")
		return
	}

	respondSuccess(w, redes)
}

func (h *Handlers) SaveUserSocialLinks(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req []struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre,omitempty"`
		Icon   string `json:"icon,omitempty"`
		URL    []struct {
			IDRsocial int    `json:"idrsocial"`
			IDUsuario int    `json:"idusuario"`
			URL       string `json:"url"`
			Estatus   int    `json:"estatus"`
		} `json:"Url"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	for _, item := range req {
		if len(item.URL) == 0 {
			continue
		}
		u := item.URL[0]
		if u.URL == "" {
			h.repos.Ursociales.Delete(claims.ID, u.IDRsocial)
			continue
		}
		h.repos.Ursociales.Upsert(claims.ID, u.IDRsocial, u.URL)
	}

	respondSuccessMsg(w, "Redes sociales actualizadas")
}

func (h *Handlers) SaveSocialNetwork(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	nombre, _ := raw["nombre"].(string)
	if nombre == "" {
		respondError(w, http.StatusBadRequest, "nombre requerido")
		return
	}
	icon, _ := raw["icon"].(string)
	estatus, _ := extractID(raw["estatus"])
	id, _ := extractID(raw["id"])

	if id > 0 {
		existing, err := h.repos.Rsociales.FindByID(id)
		if err != nil {
			respondError(w, http.StatusNotFound, "red social no encontrada")
			return
		}
		existing.Nombre = nombre
		existing.Estatus = estatus
		if icon != "" {
			existing.Icon = icon
		}
		if err := h.repos.Rsociales.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar red social")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Red social actualizada",
			Data:    existing,
		})
	} else {
		rs := &model.Rsociale{
			Nombre:  nombre,
			Estatus: estatus,
			Icon:    icon,
		}
		newID, err := h.repos.Rsociales.Create(rs)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar red social")
			return
		}
		rs.ID = int(newID)
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Red social guardada",
			Data:    rs,
		})
	}
}

func (h *Handlers) DeleteSocialNetwork(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repos.Rsociales.Delete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar red social")
		return
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
}
