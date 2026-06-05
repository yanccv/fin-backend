package handler

import (
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListCategories(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cats, err := h.repos.Categoria.FindActive(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar categorías")
		return
	}
	respondSuccess(w, cats)
}

func (h *Handlers) ListAllCategories(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cats, err := h.repos.Categoria.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar categorías")
		return
	}
	respondSuccess(w, cats)
}

func (h *Handlers) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Categoria string `json:"categoria" validate:"required,max=255"`
		Estatus   int    `json:"estatus"`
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

	if req.Estatus == 0 {
		req.Estatus = 1
	}

	existing, err := h.repos.Categoria.FindByNombre(ctx, req.Categoria)
	if err == nil && existing != nil {
		respondError(w, http.StatusConflict, "la categoría ya existe")
		return
	}

	cat := &model.Categoria{Nombre: req.Categoria, Estatus: req.Estatus}
	newID, err := h.repos.Categoria.Create(ctx, cat)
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
	var req struct {
		ID        int    `json:"id" validate:"required,min=1"`
		Categoria string `json:"categoria,omitempty"`
		Estatus   *int   `json:"estatus,omitempty"`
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

	cat, err := h.repos.Categoria.FindByID(ctx, req.ID)
	if err != nil {
		respondError(w, http.StatusNotFound, "categoría no encontrada")
		return
	}

	if req.Categoria != "" {
		cat.Nombre = req.Categoria
	}
	if req.Estatus != nil {
		cat.Estatus = *req.Estatus
	}

	if err := h.repos.Categoria.Update(ctx, cat); err != nil {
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

	ctx := r.Context()

	if err := h.repos.Categoria.Delete(ctx, id); err != nil {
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

	ctx := r.Context()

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
		subs, err = h.repos.Subcategoria.FindByCategoria(ctx, catID)
	} else {
		subs, err = h.repos.Subcategoria.FindActive(ctx)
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
	ctx := r.Context()
	subs, err := h.repos.Subcategoria.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar subcategorías")
		return
	}
	respondSuccess(w, subs)
}

func (h *Handlers) CreateSubcategory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Subcategoria string `json:"subcategoria" validate:"required,max=255"`
		IDCategoria  int    `json:"idcategoria" validate:"min=1"`
		Estatus      int    `json:"estatus"`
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

	if req.Estatus == 0 {
		req.Estatus = 1
	}

	sub := &model.Subcategoria{
		Subcategoria: req.Subcategoria,
		IDCategoria:  req.IDCategoria,
		Estatus:      req.Estatus,
	}

	newID, err := h.repos.Subcategoria.Create(ctx, sub)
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
	var req struct {
		ID          int    `json:"id" validate:"required"`
		Subcategoria string `json:"subcategoria,omitempty"`
		IDCategoria  int    `json:"idcategoria"`
		Estatus      int    `json:"estatus"`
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

	sub, err := h.repos.Subcategoria.FindByID(ctx, req.ID)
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
	if req.Estatus > 0 {
		sub.Estatus = req.Estatus
	}

	if err := h.repos.Subcategoria.Update(ctx, sub); err != nil {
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

	ctx := r.Context()

	if err := h.repos.Subcategoria.Delete(ctx, id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar subcategoría")
		return
	}

	respondSuccessMsg(w, "Subcategoria eliminada")
}
