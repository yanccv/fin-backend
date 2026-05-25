package handler

import "net/http"

func (h *Handlers) ListCourses(w http.ResponseWriter, r *http.Request) {
	courses, err := h.repos.Course.ListAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar cursos")
		return
	}
	respondSuccess(w, courses)
}

func (h *Handlers) ListPublishedCourses(w http.ResponseWriter, r *http.Request) {
	courses, err := h.repos.Course.ListPublished()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar cursos publicados")
		return
	}
	respondSuccess(w, courses)
}
