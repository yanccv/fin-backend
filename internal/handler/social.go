package handler

import (
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListSocialNetworks(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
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

func (h *Handlers) SaveSocialNetwork(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        int    `json:"id,omitempty"`
		Nombre    string `json:"nombre" validate:"required"`
		Estatus   int    `json:"estatus"`
		Icon      string `json:"icon,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.ID > 0 {
		existing, err := h.repos.Rsociales.FindByID(req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "red social no encontrada")
			return
		}
		existing.Nombre = req.Nombre
		existing.Estatus = req.Estatus
		if req.Icon != "" {
			existing.Icon = req.Icon
		}
		if err := h.repos.Rsociales.Update(existing); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar red social")
			return
		}
	} else {
		rs := &model.Rsociale{
			Nombre:  req.Nombre,
			Estatus: req.Estatus,
			Icon:    req.Icon,
		}
		if _, err := h.repos.Rsociales.Create(rs); err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar red social")
			return
		}
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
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
