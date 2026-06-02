package handler

import (
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.repos.Categoria.ListActive()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar categorías")
		return
	}
	respondSuccess(w, cats)
}

func (h *Handlers) ListAllCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.repos.Categoria.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar categorías")
		return
	}
	respondSuccess(w, cats)
}

func (h *Handlers) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	categoria, _ := raw["categoria"].(string)
	if categoria == "" {
		respondError(w, http.StatusBadRequest, "categoria requerido")
		return
	}
	estatus, _ := extractID(raw["estatus"])
	if estatus == 0 {
		estatus = 1
	}

	existing, err := h.repos.Categoria.FindByNombre(categoria)
	if err == nil && existing != nil {
		respondError(w, http.StatusConflict, "la categoría ya existe")
		return
	}

	cat := &model.Categoria{Nombre: categoria, Estatus: estatus}
	newID, err := h.repos.Categoria.Create(cat)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar categoría")
		return
	}
	cat.ID = int(newID)

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Categoría Guardada",
		Data:    cat,
	})
}

func (h *Handlers) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	id, _ := extractID(raw["id"])
	if id <= 0 {
		respondError(w, http.StatusBadRequest, "id requerido")
		return
	}

	cat, err := h.repos.Categoria.FindByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "categoría no encontrada")
		return
	}

	if c, ok := raw["categoria"].(string); ok && c != "" {
		cat.Nombre = c
	}
	if estatus, ok := extractID(raw["estatus"]); ok {
		cat.Estatus = estatus
	}

	if err := h.repos.Categoria.Update(cat); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar categoría")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Categoría Actualizada",
		Data:    cat,
	})
}

func (h *Handlers) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repos.Categoria.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar categoría")
		return
	}

	respondSuccessMsg(w, "Categoría eliminada con éxito")
}

func (h *Handlers) ListSubcategories(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDCategoria interface{} `json:"idcategoria"`
	}
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	catID := 0
	switch v := req.IDCategoria.(type) {
	case float64:
		catID = int(v)
	case string:
		catID, _ = strconv.Atoi(v)
	}

	var subs []model.Subcategoria
	var err error
	if catID > 0 {
		subs, err = h.repos.Subcategoria.FindByCategoria(catID)
	} else {
		subs, err = h.repos.Subcategoria.ListActive()
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar subcategorías")
		return
	}
	if subs == nil {
		subs = []model.Subcategoria{}
	}
	respondSuccess(w, subs)
}

func (h *Handlers) ListAllSubcategories(w http.ResponseWriter, r *http.Request) {
	subs, err := h.repos.Subcategoria.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar subcategorías")
		return
	}
	respondSuccess(w, subs)
}

func (h *Handlers) CreateSubcategory(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	subcategoria, _ := raw["subcategoria"].(string)
	if subcategoria == "" {
		respondError(w, http.StatusBadRequest, "subcategoria requerido")
		return
	}
	idcategoria, _ := extractID(raw["idcategoria"])
	if idcategoria <= 0 {
		respondError(w, http.StatusBadRequest, "idcategoria requerido")
		return
	}
	estatus, _ := extractID(raw["estatus"])
	if estatus == 0 {
		estatus = 1
	}

	sub := &model.Subcategoria{
		Subcategoria: subcategoria,
		IDCategoria:  idcategoria,
		Estatus:      estatus,
	}

	newID, err := h.repos.Subcategoria.Create(sub)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar subcategoría")
		return
	}
	sub.ID = int(newID)

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Subcategoria Guardada",
		Data:    sub,
	})
}

func (h *Handlers) UpdateSubcategory(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := decodeJSON(r, &raw); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	id, _ := extractID(raw["id"])
	if id <= 0 {
		respondError(w, http.StatusBadRequest, "id requerido")
		return
	}

	sub, err := h.repos.Subcategoria.FindByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "subcategoría no encontrada")
		return
	}

	if c, ok := raw["subcategoria"].(string); ok && c != "" {
		sub.Subcategoria = c
	}
	if idc, ok := extractID(raw["idcategoria"]); ok && idc > 0 {
		sub.IDCategoria = idc
	}
	if estatus, ok := extractID(raw["estatus"]); ok {
		sub.Estatus = estatus
	}

	if err := h.repos.Subcategoria.Update(sub); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar subcategoría")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Subcategoria Actualizada",
		Data:    sub,
	})
}

func (h *Handlers) DeleteSubcategory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repos.Subcategoria.SoftDelete(id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar subcategoría")
		return
	}

	respondSuccessMsg(w, "Subcategoria eliminada")
}
