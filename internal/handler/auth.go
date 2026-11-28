package handler

import (
	"errors"
	"log/slog"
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

	if err := validate.Struct(req); err != nil {
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	if err := h.svc.Captcha.VerifyAction(ctx, req.Captcha, "login"); err != nil {
		respondError(w, http.StatusBadRequest, "captcha inválido")
		return
	}

	token, payload, err := h.svc.Auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		slog.Warn("login failed",
			"email", req.Email,
			"ip", r.RemoteAddr,
		)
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

	ctx := r.Context()

	payload, err := h.svc.Auth.ResolvePayload(ctx, claims.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al renovar token")
		return
	}

	token, err := h.svc.Auth.GenerateToken(ctx, payload)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al renovar token")
		return
	}

	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Token:   token,
		Data:    []*service.TokenPayload{payload},
	})
}

func (h *Handlers) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombres   string `json:"nombres" validate:"required,max=30,name"`
		Apellidos string `json:"apellidos" validate:"required,max=30,name"`
		Correo    string `json:"correo" validate:"required,max=80,email"`
		Password  string `json:"password" validate:"required,min=8"`
		DNI       string `json:"dni,omitempty" validate:"omitempty,max=20"`
		TMovil    string `json:"tmovil,omitempty" validate:"omitempty,max=22"`
		Captcha   string `json:"captcha"`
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

	if err := h.svc.Captcha.VerifyAction(ctx, req.Captcha, "register"); err != nil {
		respondError(w, http.StatusBadRequest, "captcha inválido")
		return
	}

	existing, err := h.repos.Usuarios.FindByEmail(ctx, req.Correo)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		respondError(w, http.StatusInternalServerError, "error al verificar usuario")
		return
	}
	if existing != nil {
		respondError(w, http.StatusConflict, "el correo ya está registrado")
		return
	}

	hash, err := h.svc.Auth.HashPassword(ctx, req.Password)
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

	id, err := h.repos.Usuarios.Create(ctx, user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear usuario")
		return
	}

	// Asignar perfil por defecto ("Usuario") al nuevo registro.
	if defaultProfile, err := h.repos.Perfil.FindByName(ctx, "Usuario"); err == nil {
		if err := h.repos.Usuarios.AssignProfiles(ctx, int(id), []int{defaultProfile.ID}); err != nil {
			slog.Warn("asignar perfil por defecto", "userID", id, "error", err)
		}
	}

	payload, err := h.svc.Auth.ResolvePayload(ctx, int(id))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al resolver perfil")
		return
	}

	token, err := h.svc.Auth.GenerateToken(ctx, payload)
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
