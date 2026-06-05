package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handlers) GetUserProfiles(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	ctx := r.Context()

	allProfiles, err := h.repos.Perfil.List(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar perfiles")
		return
	}

	userProfiles, err := h.repos.Perfil.FindByUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener perfiles del usuario")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"perfiles": allProfiles,
			"activos":  userProfiles,
		},
	})
}

func (h *Handlers) ListCountries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	paises, err := h.repos.Pais.FindActive(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar países")
		return
	}
	respondSuccess(w, paises)
}

func (h *Handlers) ListCities(w http.ResponseWriter, r *http.Request) {
	paisIDStr := chi.URLParam(r, "id")
	if paisIDStr == "" {
		paisIDStr = r.URL.Query().Get("idPais")
	}
	if paisIDStr == "" {
		respondError(w, http.StatusBadRequest, "idPais requerido")
		return
	}

	paisID, err := strconv.Atoi(paisIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idPais inválido")
		return
	}

	ctx := r.Context()

	ciudades, err := h.repos.Ciudad.ListByCountry(ctx, paisID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar ciudades")
		return
	}

	pais, err := h.repos.Pais.FindByID(ctx, paisID)
	if err != nil {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"data":    map[string]interface{}{"ciudades": ciudades},
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    map[string]interface{}{"pais": pais, "ciudades": ciudades},
	})
}

func (h *Handlers) ListAdvisoryAreas(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	areas, err := h.repos.Aasesoria.FindActive(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar áreas de asesoría")
		return
	}
	respondSuccess(w, areas)
}

func (h *Handlers) ListProfessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	profesiones, err := h.repos.Profesion.FindActive(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar profesiones")
		return
	}
	respondSuccess(w, profesiones)
}

func (h *Handlers) ListProfiles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	perfiles, err := h.repos.Perfil.List(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar perfiles")
		return
	}
	respondSuccess(w, perfiles)
}

func (h *Handlers) ListPages(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	paginas, err := h.repos.Pagina.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar páginas")
		return
	}
	respondSuccess(w, paginas)
}
