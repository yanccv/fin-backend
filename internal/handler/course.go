package handler

import (
	"net/http"
)

func (h *Handlers) ListCourses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	courses, err := h.repos.Course.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar cursos")
		return
	}
	respondSuccess(w, courses)
}

func (h *Handlers) ListPublishedCourses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	courses, err := h.repos.Course.ListPublished(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar cursos publicados")
		return
	}
	respondSuccess(w, courses)
}
