package handler

import (
	"log/slog"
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

	ctx := r.Context()

	redes, err := h.repos.Ursociales.FindByUser(ctx, userID)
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

	ctx := r.Context()

	for _, item := range req {
		if len(item.URL) == 0 {
			continue
		}
		u := item.URL[0]
		if u.URL == "" {
			if err := h.repos.Ursociales.Delete(ctx, claims.ID, u.IDRsocial); err != nil {
				slog.Warn("eliminar red social", "error", err)
			}
			continue
		}
		if err := h.repos.Ursociales.Upsert(ctx, claims.ID, u.IDRsocial, u.URL); err != nil {
			slog.Warn("actualizar red social", "error", err)
		}
	}

	respondSuccessMsg(w, "Redes sociales actualizadas")
}

func (h *Handlers) SaveSocialNetwork(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      int    `json:"id"`
		Nombre  string `json:"nombre" validate:"required,max=100"`
		Icon    string `json:"icon,omitempty" validate:"omitempty,max=100"`
		Estatus int    `json:"estatus"`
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

	if req.ID > 0 {
		existing, err := h.repos.Rsociales.FindByID(ctx, req.ID)
		if err != nil {
			respondError(w, http.StatusNotFound, "red social no encontrada")
			return
		}
		existing.Nombre = req.Nombre
		existing.Estatus = req.Estatus
		if req.Icon != "" {
			existing.Icon = req.Icon
		}
		if err := h.repos.Rsociales.Update(ctx, existing); err != nil {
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
			Nombre:  req.Nombre,
			Estatus: req.Estatus,
			Icon:    req.Icon,
		}
		newID, err := h.repos.Rsociales.Create(ctx, rs)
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

	ctx := r.Context()

	if err := h.repos.Rsociales.Delete(ctx, id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar red social")
		return
	}

	respondSuccessMsg(w, "Proceso finalizado con exito")
}
