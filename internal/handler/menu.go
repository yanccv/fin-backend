package handler

import (
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListMenus(w http.ResponseWriter, r *http.Request) {
	menus, err := h.repos.Menu.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar menús")
		return
	}
	respondSuccess(w, menus)
}

func (h *Handlers) CreateMenu(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombre  string `json:"caption" validate:"required"`
		Icono   string `json:"icono,omitempty"`
		Link    string `json:"link,omitempty"`
		Target  string `json:"target,omitempty"`
		Permisos string `json:"permisos,omitempty"`
		OrdenM  int    `json:"ordenm,omitempty"`
		OrdenSM int    `json:"ordensm,omitempty"`
		Padre   *int   `json:"padre,omitempty"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	menu := &model.Menu{
		Caption: req.Nombre,
		Icono:   req.Icono,
		Link:    req.Link,
		IDPadre: req.Padre,
		Orden:   req.OrdenM,
		Estatus: 1,
	}

	if _, err := h.repos.Menu.Create(menu); err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear menú")
		return
	}

	respondSuccessMsg(w, "Menú Creado")
}

func (h *Handlers) UpdateMenu(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      int    `json:"id" validate:"required"`
		Nombre  string `json:"caption,omitempty"`
		Icono   string `json:"icono,omitempty"`
		Link    string `json:"link,omitempty"`
		Target  string `json:"target,omitempty"`
		Permisos string `json:"permisos,omitempty"`
		Orden   int    `json:"orden,omitempty"`
		Padre   *int   `json:"padre,omitempty"`
		Estatus int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	menu, err := h.repos.Menu.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "menú no encontrado")
		return
	}

	if req.Nombre != "" {
		menu.Caption = req.Nombre
	}
	if req.Icono != "" {
		menu.Icono = req.Icono
	}
	if req.Link != "" {
		menu.Link = req.Link
	}
	if req.Padre != nil {
		menu.IDPadre = req.Padre
	}
	if req.Orden > 0 {
		menu.Orden = req.Orden
	}
	menu.Estatus = req.Estatus

	if err := h.repos.Menu.Update(menu); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar menú")
		return
	}

	respondSuccessMsg(w, "Menú Actualizado")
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

	menu, err := h.repos.Menu.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "menú no encontrado")
		return
	}

	isSubMenu := menu.OrdenSM != nil && *menu.OrdenSM > 0
	allMenus, err := h.repos.Menu.ListAll()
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
					_ = reorderFn(group[j].ID, group[j].Orden)
				}
				menu.Orden = 1
			case "up":
				if i > 0 {
					prevOrden := group[i-1].Orden
					group[i-1].Orden = menu.Orden
					_ = reorderFn(group[i-1].ID, group[i-1].Orden)
					menu.Orden = prevOrden
				}
			case "down":
				if i < len(group)-1 {
					nextOrden := group[i+1].Orden
					group[i+1].Orden = menu.Orden
					_ = reorderFn(group[i+1].ID, group[i+1].Orden)
					menu.Orden = nextOrden
				}
			case "bottom":
				for j := i + 1; j < len(group); j++ {
					oldVal := group[j].Orden
					if isSubMenu {
						group[j].OrdenSM = &oldVal
					}
					group[j].Orden--
					_ = reorderFn(group[j].ID, group[j].Orden)
				}
				menu.Orden = len(group)
			}
			break
		}
	}

	if err := h.repos.Menu.Update(menu); err != nil {
		respondError(w, http.StatusInternalServerError, "error al reordenar menú")
		return
	}

	menus, err := h.repos.Menu.ListAll()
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

	tree, err := h.repos.Menu.ListByUser(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar menús del usuario")
		return
	}
	if tree == nil {
		tree = []*model.MenuTreeNode{}
	}

	respondSuccess(w, tree)
}
