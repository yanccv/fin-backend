package handler

import (
	"net/http"
	"strconv"
	"strings"
)

func (h *Handlers) ListPublishedSessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	result, err := h.repos.Session.FindPublishedWithCategory(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar sesiones publicadas")
		return
	}
	respondSuccess(w, result)
}

func (h *Handlers) GetSessionsByIDs(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs string `json:"ids"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if req.IDs == "" {
		respondError(w, http.StatusBadRequest, "ids requerido")
		return
	}

	ctx := r.Context()

	parts := strings.Split(req.IDs, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	sessions, err := h.repos.Session.FindByIDs(ctx, ids)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener sesiones")
		return
	}

	respondSuccess(w, sessions)
}

func (h *Handlers) UpdateCoursePrice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cursos []struct {
			ID    int     `json:"id" validate:"required"`
			Costo float64 `json:"costo"`
		} `json:"Cursos" validate:"required"`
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

	for _, curso := range req.Cursos {
		if err := h.repos.Course.UpdateCoursePrice(ctx, curso.ID, curso.Costo); err != nil {
			respondError(w, http.StatusInternalServerError, "error al actualizar precio")
			return
		}
	}

	respondSuccessMsg(w, "Precio Actualizado")
}
