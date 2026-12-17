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
		Nombres         string `json:"nombres" validate:"required,max=30,name"`
		Apellidos       string `json:"apellidos" validate:"required,max=30,name"`
		Correo          string `json:"correo" validate:"required,max=80,email"`
		Password        string `json:"password" validate:"omitempty,min=8"`
		Clave           string `json:"clave" validate:"omitempty,min=8"`
		DNI             string `json:"dni,omitempty" validate:"omitempty,max=20"`
		TMovil          string `json:"tmovil,omitempty" validate:"omitempty,max=22"`
		TFijo           string `json:"tfijo,omitempty" validate:"omitempty,max=22"`
		Ciudad          string `json:"ciudad,omitempty" validate:"omitempty,max=45"`
		Direccion       string `json:"direccion,omitempty" validate:"omitempty,max=60"`
		Soy             string `json:"soy,omitempty" validate:"omitempty,max=470"`
		IDCiudad        *int   `json:"idciudad,omitempty"`
		IDProfesion     *int   `json:"idprofesion,omitempty"`
		Captcha         string `json:"captcha"`
		PerfilesActivos []struct {
			ID int `json:"id"`
		} `json:"perfilesActivos,omitempty"`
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

	// El formulario del panel envía el token JWT y usa "clave"; el registro
	// público no tiene sesión y continúa resolviendo el captcha.
	fromPanel := middleware.GetUserClaims(r) != nil
	password := req.Password
	if password == "" {
		password = req.Clave
	}
	if password == "" {
		respondError(w, http.StatusBadRequest, "La clave es requerida")
		return
	}
	if !fromPanel {
		if err := h.svc.Captcha.VerifyAction(ctx, req.Captcha, "register"); err != nil {
			respondError(w, http.StatusBadRequest, "captcha inválido")
			return
		}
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

	hash, err := h.svc.Auth.HashPassword(ctx, password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al procesar registro")
		return
	}

	user := &model.Usuario{
		DNI:         req.DNI,
		Nombres:     req.Nombres,
		Apellidos:   req.Apellidos,
		Correo:      req.Correo,
		TMovil:      req.TMovil,
		TFijo:       req.TFijo,
		Ciudad:      req.Ciudad,
		Direccion:   req.Direccion,
		Soy:         req.Soy,
		IDCiudad:    req.IDCiudad,
		IDProfesion: req.IDProfesion,
		Clave:       hash,
		Estatus:     1,
	}

	id, err := h.repos.Usuarios.Create(ctx, user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al crear usuario")
		return
	}

	// "Usuario" es un perfil por defecto: se incluye siempre al agregar, aunque
	// el frontend no lo envíe en la lista de perfiles activos.
	profileIDs := make([]int, 0, len(req.PerfilesActivos)+1)
	seen := make(map[int]bool, len(req.PerfilesActivos)+1)
	if defaultProfile, err := h.repos.Perfil.FindByName(ctx, "Usuario"); err == nil {
		profileIDs = append(profileIDs, defaultProfile.ID)
		seen[defaultProfile.ID] = true
	} else {
		slog.Warn("perfil por defecto no disponible", "error", err)
	}
	for _, profile := range req.PerfilesActivos {
		if profile.ID <= 0 || seen[profile.ID] {
			continue
		}
		seen[profile.ID] = true
		profileIDs = append(profileIDs, profile.ID)
	}

	if len(profileIDs) > 0 {
		if err := h.repos.Usuarios.AssignProfiles(ctx, int(id), profileIDs); err != nil {
			slog.Warn("asignar perfiles al usuario", "userID", id, "error", err)
		} else {
			h.syncUserPermissions(ctx, int(id), profileIDs, nil)
		}
	}

	// Desde el panel no se inicia sesión como el usuario recién creado: se
	// devuelve el registro para que el modal pueda refrescar la lista.
	if fromPanel {
		created, err := h.repos.Usuarios.FindByID(ctx, int(id))
		if err != nil {
			respondError(w, http.StatusInternalServerError, "error al leer el usuario creado")
			return
		}
		respondJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Data:    created,
			Message: "Usuario agregado",
		})
		return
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
