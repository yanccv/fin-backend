package handler

import (
	"errors"
	"net/http"

	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/model"
	"github.com/fin-ai/api/internal/repository"
	"github.com/fin-ai/api/internal/service"
)

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	token, payload, err := h.svc.Auth.Login(req.Email, req.Password)
	if err != nil {
		respondJSON(w, http.StatusOK, APIResponse{
			Success: false,
			Message: "credenciales inválidas",
		})
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Token:   token,
		Data:    []*service.TokenPayload{payload},
	})
}

func (h *Handlers) RenewToken(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	payload := &service.TokenPayload{
		ID:        claims.ID,
		DNI:       claims.DNI,
		Correo:    claims.Correo,
		Nombres:   claims.Nombres,
		Apellidos: claims.Apellidos,
	}

	token, err := h.svc.Auth.GenerateToken(payload)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al renovar token")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Token:   token,
	})
}

func (h *Handlers) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombres   string `json:"nombres" validate:"required"`
		Apellidos string `json:"apellidos" validate:"required"`
		Correo    string `json:"correo" validate:"required,email"`
		Password  string `json:"password" validate:"required,min=8"`
		DNI       string `json:"dni,omitempty"`
		TMovil    string `json:"tmovil,omitempty"`
		Captcha   string `json:"captcha"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	if err := h.svc.Captcha.Verify(req.Captcha); err != nil {
		respondError(w, http.StatusBadRequest, "captcha inválido")
		return
	}

	existing, err := h.repos.Usuarios.FindByEmail(req.Correo)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		respondError(w, http.StatusInternalServerError, "error al verificar usuario")
		return
	}
	if existing != nil {
		respondError(w, http.StatusConflict, "el correo ya está registrado")
		return
	}

	hash, err := h.svc.Auth.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al procesar registro")
		return
	}

	user := &model.Usuario{
		DNI:       req.DNI,
		Nombres:   req.Nombres,
		Apellidos: req.Apellidos,
		Correo:    req.Correo,
		TMovil:    req.TMovil,
		Clave:     hash,
		Estatus:   1,
	}

	id, err := h.repos.Usuarios.Create(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear usuario")
		return
	}

	payload := &service.TokenPayload{
		ID:        int(id),
		DNI:       req.DNI,
		Correo:    req.Correo,
		Nombres:   req.Nombres,
		Apellidos: req.Apellidos,
	}

	token, err := h.svc.Auth.GenerateToken(payload)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al generar token")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Token:   token,
		Data:    []*service.TokenPayload{payload},
	})
}
