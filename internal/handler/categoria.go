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
	var req struct {
		Categoria string `json:"categoria" validate:"required"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	existing, err := h.repos.Categoria.FindByNombre(req.Categoria)
	if err == nil && existing != nil {
		respondError(w, http.StatusConflict, "la categoría ya existe")
		return
	}

	cat := &model.Categoria{Nombre: req.Categoria, Estatus: 1}
	if _, err := h.repos.Categoria.Create(cat); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar categoría")
		return
	}

	respondSuccessMsg(w, "Categoría Guardada")
}

func (h *Handlers) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        int    `json:"id" validate:"required"`
		Categoria string `json:"categoria"`
		Estatus   int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	cat, err := h.repos.Categoria.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "categoría no encontrada")
		return
	}

	if req.Categoria != "" {
		cat.Nombre = req.Categoria
	}
	cat.Estatus = req.Estatus

	if err := h.repos.Categoria.Update(cat); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar categoría")
		return
	}

	respondSuccessMsg(w, "Categoría Actualizada")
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
	var req struct {
		Subcategoria string `json:"subcategoria" validate:"required"`
		IDCategoria  int    `json:"idcategoria" validate:"required"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	sub := &model.Subcategoria{
		Subcategoria: req.Subcategoria,
		IDCategoria:  req.IDCategoria,
		Estatus:      1,
	}

	if _, err := h.repos.Subcategoria.Create(sub); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar subcategoría")
		return
	}

	respondSuccessMsg(w, "Subcategoria Guardado")
}

func (h *Handlers) UpdateSubcategory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID           int    `json:"id" validate:"required"`
		Subcategoria string `json:"subcategoria"`
		IDCategoria  int    `json:"idcategoria"`
		Estatus      int    `json:"estatus"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	sub, err := h.repos.Subcategoria.FindByID(req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "subcategoría no encontrada")
		return
	}

	if req.Subcategoria != "" {
		sub.Subcategoria = req.Subcategoria
	}
	if req.IDCategoria > 0 {
		sub.IDCategoria = req.IDCategoria
	}
	sub.Estatus = req.Estatus

	if err := h.repos.Subcategoria.Update(sub); err != nil {
		respondError(w, http.StatusInternalServerError, "error al actualizar subcategoría")
		return
	}

	respondSuccessMsg(w, "Subcategoria Actualizada")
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
