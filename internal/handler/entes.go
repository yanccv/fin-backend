package handler

import (
	"net/http"
	"strconv"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) CreateEntity(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var req struct {
		Nombre    string `json:"nombre" validate:"required"`
		Siglas    string `json:"siglas,omitempty"`
		Logo      string `json:"logo,omitempty"`
		Tipo      string `json:"tipo,omitempty"`
		RIF       string `json:"rif,omitempty"`
		Decreto   string `json:"decreto,omitempty"`
		Direccion string `json:"direccion,omitempty"`
		IDPais    int    `json:"idpais" validate:"required"`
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

	_, err := h.repos.Entes.Create(ctx, &model.Ente{
		Nombre:    req.Nombre,
		Siglas:    req.Siglas,
		Logo:      req.Logo,
		Tipo:      req.Tipo,
		RIF:       req.RIF,
		Decreto:   req.Decreto,
		Direccion: req.Direccion,
		Estatus:   1,
		IDUsuario: claims.ID,
		IDPais:    req.IDPais,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear ente")
		return
	}

	respondSuccessMsg(w, "Ente creado")
}

func (h *Handlers) CreateTax(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Descripcion string  `json:"descripcion" validate:"required"`
		Tasa        float64 `json:"tasa" validate:"required"`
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

	_, err := h.repos.Impuesto.Create(ctx, &model.Impuesto{
		Descripcion: req.Descripcion,
		Tasa:        req.Tasa,
		Estatus:     1,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear impuesto")
		return
	}

	respondSuccessMsg(w, "Impuesto creado")
}

func (h *Handlers) DeleteProfession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}

	ctx := r.Context()

	if err := h.repos.Profesion.Delete(ctx, id); err != nil {
		respondError(w, http.StatusInternalServerError, "error al eliminar profesión")
		return
	}

	respondSuccessMsg(w, "Profesión eliminada")
}

func (h *Handlers) ListServices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	servicios, err := h.repos.Servicio.FindAll(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al listar servicios")
		return
	}
	respondSuccess(w, servicios)
}
