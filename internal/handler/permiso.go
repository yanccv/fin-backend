package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/fin-ai/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

// syncUserPermissions se llama internamente desde el alta y la edición de
// usuarios. Un fallo no revierte la operación principal: se registra y sigue.
func (h *Handlers) syncUserPermissions(ctx context.Context, userID int, profileIDs, removedProfileIDs []int) {
	if err := h.svc.Permisos.SynchronizeUser(ctx, userID, profileIDs, removedProfileIDs); err != nil {
		slog.Warn("sincronizar permisos de usuario", "userID", userID, "error", err)
	}
}

// SyncUserPermissions recalcula musuarios a partir de los perfiles que el
// usuario tiene asignados actualmente.
func (h *Handlers) SyncUserPermissions(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDUsuario int `json:"idusuario" validate:"required"`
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
	profiles, err := h.repos.Perfil.FindByUser(ctx, req.IDUsuario)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al resolver perfiles")
		return
	}

	profileIDs := make([]int, 0, len(profiles))
	for _, profile := range profiles {
		profileIDs = append(profileIDs, profile.ID)
	}

	if err := h.svc.Permisos.SynchronizeUser(ctx, req.IDUsuario, profileIDs, nil); err != nil {
		slog.Warn("sincronizar permisos de usuario", "userID", req.IDUsuario, "error", err)
		respondError(w, http.StatusInternalServerError, "error al sincronizar permisos")
		return
	}

	respondSuccessMsg(w, "Permisos sincronizados")
}

type myPermissionsResponse struct {
	Perfiles []model.Perfil          `json:"perfiles"`
	Admin    bool                    `json:"admin"`
	Permisos map[int]map[string]bool `json:"permisos"`
}

// GetMyPermissions devuelve el contexto RBAC del usuario autenticado:
// perfiles, flag admin y permisos por menú.
func (h *Handlers) GetMyPermissions(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	ctx := r.Context()

	profiles, err := h.repos.Perfil.FindByUser(ctx, claims.ID)
	if err != nil {
		profiles = []model.Perfil{}
	}

	admin := false
	for _, p := range profiles {
		if p.Admin == 1 {
			admin = true
			break
		}
	}

	permisos, err := h.repos.Menu.FindPermissionsByUser(ctx, claims.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al resolver permisos")
		return
	}

	respondSuccess(w, myPermissionsResponse{
		Perfiles: profiles,
		Admin:    admin,
		Permisos: permisos,
	})
}

// ListUserOverrides lista los overrides de permisos por-usuario (musuarios).
func (h *Handlers) ListUserOverrides(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	ctx := r.Context()

	items, err := h.repos.Musuario.ListByUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar overrides")
		return
	}
	if items == nil {
		items = []repository.MusuarioOverride{}
	}

	respondSuccess(w, items)
}

// SaveUserOverrides aplica overrides de permisos por-usuario (musuarios).
func (h *Handlers) SaveUserOverrides(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDUsuario int `json:"idusuario"`
		Overrides []struct {
			IDMenu   int             `json:"idmenu"`
			Permisos json.RawMessage `json:"permisos"`
		} `json:"overrides"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.IDUsuario <= 0 || len(req.Overrides) == 0 {
		respondError(w, http.StatusBadRequest, "idusuario y overrides son requeridos")
		return
	}

	ctx := r.Context()

	for _, ov := range req.Overrides {
		if ov.IDMenu <= 0 {
			respondError(w, http.StatusBadRequest, "idmenu inválido en overrides")
			return
		}
		permisos := "[]"
		if len(ov.Permisos) > 0 {
			permisos = string(ov.Permisos)
		}
		if err := h.repos.Musuario.UpsertByMenu(ctx, req.IDUsuario, ov.IDMenu, permisos); err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar overrides")
			return
		}
	}

	respondSuccessMsg(w, "Permisos actualizados")
}

// DeleteUserOverride elimina el override de permisos de un usuario sobre un menú.
func (h *Handlers) DeleteUserOverride(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	menuIDStr := chi.URLParam(r, "idMenu")
	menuID, err := strconv.Atoi(menuIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idMenu inválido")
		return
	}

	ctx := r.Context()

	if err := h.repos.Musuario.DeleteByMenu(ctx, userID, menuID); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar override")
		return
	}

	respondSuccessMsg(w, "Override eliminado")
}
