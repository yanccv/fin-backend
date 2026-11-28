package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListMenus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	menus, err := h.repos.Menu.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar menús")
		return
	}
	respondSuccess(w, menus)
}

func (h *Handlers) CreateMenu(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombre   string          `json:"caption" validate:"required"`
		Icono    string          `json:"icono,omitempty"`
		Link     string          `json:"link,omitempty"`
		Target   string          `json:"target,omitempty"`
		Permisos json.RawMessage `json:"permisos,omitempty"`
		OrdenM   int             `json:"ordenm,omitempty"`
		OrdenSM  int             `json:"ordensm,omitempty"`
		Padre    *int            `json:"padre,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		slog.Warn("CreateMenu decode error", "error", err)
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	menu := &model.Menu{
		Caption:  req.Nombre,
		Icono:    req.Icono,
		Link:     req.Link,
		IDPadre:  req.Padre,
		Orden:    req.OrdenM,
		OrdenSM:  &req.OrdenSM,
		Estatus:  1,
		Permisos: rawPermisosToString(req.Permisos),
	}

	ctx := r.Context()

	if _, err := h.repos.Menu.Create(ctx, menu); err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear menú")
		return
	}

	menus, err := h.repos.Menu.FindAll(ctx)
	if err != nil {
		respondSuccessMsg(w, "Menú Creado")
		return
	}
	respondJSON(w, http.StatusOK, APIResponse{Success: true, Message: "Menú Creado", Data: menus})
}

func (h *Handlers) UpdateMenu(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       int             `json:"id" validate:"required"`
		Nombre   string          `json:"caption,omitempty"`
		Icono    string          `json:"icono,omitempty"`
		Link     string          `json:"link,omitempty"`
		Target   string          `json:"target,omitempty"`
		Permisos json.RawMessage `json:"permisos,omitempty"`
		Orden    int             `json:"orden,omitempty"`
		OrdenM   int             `json:"ordenm,omitempty"`
		OrdenSM  *int            `json:"ordensm,omitempty"`
		Padre    *int            `json:"padre,omitempty"`
		Estatus  int             `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		slog.Warn("UpdateMenu decode error", "error", err)
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	menu, err := h.repos.Menu.FindByID(ctx, req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "menú no encontrado")
		return
	}

	if req.Nombre != "" {
		menu.Caption = req.Nombre
	}
	menu.Icono = req.Icono
	menu.Link = req.Link
	menu.IDPadre = req.Padre
	if req.OrdenM > 0 {
		menu.Orden = req.OrdenM
	} else if req.Orden > 0 {
		menu.Orden = req.Orden
	}
	if req.OrdenSM != nil {
		menu.OrdenSM = req.OrdenSM
	}
	menu.Estatus = req.Estatus
	if len(req.Permisos) > 0 {
		menu.Permisos = rawPermisosToString(req.Permisos)
	}

	if err := h.repos.Menu.Update(ctx, menu); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar menú")
		return
	}

	menus, err := h.repos.Menu.FindAll(ctx)
	if err != nil {
		respondSuccessMsg(w, "Menú Actualizado")
		return
	}
	respondJSON(w, http.StatusOK, APIResponse{Success: true, Message: "Menú Actualizado", Data: menus})
}

func rawPermisosToString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return string(raw)
}

func (h *Handlers) ReorderMenu(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   int    `json:"id" validate:"required"`
		Type string `json:"type" validate:"required"`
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

	menu, err := h.repos.Menu.FindByID(ctx, req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "menú no encontrado")
		return
	}

	isSubMenu := menu.OrdenSM != nil && *menu.OrdenSM > 0
	allMenus, err := h.repos.Menu.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar menús")
		return
	}

	var group []model.Menu
	for _, m := range allMenus {
		m := m
		isSub := m.OrdenSM != nil && *m.OrdenSM > 0
		if isSubMenu && isSub && ptrEqual(m.IDPadre, menu.IDPadre) {
			group = append(group, m)
		} else if !isSubMenu && !isSub {
			group = append(group, m)
		}
	}

	reorderFn := h.repos.Menu.Reorder
	if isSubMenu {
		reorderFn = h.repos.Menu.ReorderSub
	}

	for i, m := range group {
		if m.ID == menu.ID {
			switch req.Type {
			case "top":
				for j := 0; j < i; j++ {
					oldVal := group[j].Orden
					if isSubMenu {
						group[j].OrdenSM = &oldVal
					}
					group[j].Orden++
					if err := reorderFn(ctx, group[j].ID, group[j].Orden); err != nil {
						slog.Warn("reordenar menu", "menuID", group[j].ID, "error", err)
					}
				}
				menu.Orden = 1
			case "up":
				if i > 0 {
					prevOrden := group[i-1].Orden
					group[i-1].Orden = menu.Orden
					if err := reorderFn(ctx, group[i-1].ID, group[i-1].Orden); err != nil {
						slog.Warn("reordenar menu up", "menuID", group[i-1].ID, "error", err)
					}
					menu.Orden = prevOrden
				}
			case "down":
				if i < len(group)-1 {
					nextOrden := group[i+1].Orden
					group[i+1].Orden = menu.Orden
					if err := reorderFn(ctx, group[i+1].ID, group[i+1].Orden); err != nil {
						slog.Warn("reordenar menu down", "menuID", group[i+1].ID, "error", err)
					}
					menu.Orden = nextOrden
				}
			case "bottom":
				for j := i + 1; j < len(group); j++ {
					oldVal := group[j].Orden
					if isSubMenu {
						group[j].OrdenSM = &oldVal
					}
					group[j].Orden--
					if err := reorderFn(ctx, group[j].ID, group[j].Orden); err != nil {
						slog.Warn("reordenar menu bottom", "menuID", group[j].ID, "error", err)
					}
				}
				menu.Orden = len(group)
			}
			break
		}
	}

	if err := h.repos.Menu.Update(ctx, menu); err != nil {
		respondError(w, http.StatusInternalServerError, "error al reordenar menú")
		return
	}

	menus, err := h.repos.Menu.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar menús")
		return
	}

	respondSuccess(w, menus)
}

func ptrEqual(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func (h *Handlers) ListMenusByUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	ctx := r.Context()

	tree, err := h.repos.Menu.FindByUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar menús del usuario")
		return
	}
	if tree == nil {
		tree = []*model.MenuTreeNode{}
	}

	respondSuccess(w, tree)
}
