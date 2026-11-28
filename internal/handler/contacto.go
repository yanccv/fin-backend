package handler

import (
	"net/http"

	"github.com/fin-ai/api/internal/model"
)

func (h *Handlers) SubmitContact(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombres  string `json:"nombres" validate:"required,max=100,name"`
		Correo   string `json:"correo" validate:"required,max=150,email"`
		Telefono string `json:"telefono" validate:"required,max=17"`
		Mensaje  string `json:"mensaje" validate:"required,max=200"`
		Captcha  string `json:"captcha"`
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

	if err := h.svc.Captcha.VerifyAction(ctx, req.Captcha, "contact"); err != nil {
		respondError(w, http.StatusBadRequest, "captcha inválido")
		return
	}

	contacto := &model.Contacto{
		Nombre:  req.Nombres,
		Correo:  req.Correo,
		Phone:   req.Telefono,
		Mensaje: req.Mensaje,
	}

	if _, err := h.repos.Contacto.Create(ctx, contacto); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar mensaje")
		return
	}

	respondSuccessMsg(w, "mensaje enviado correctamente")
}

func (h *Handlers) Subscribe(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Correo  string `json:"correo" validate:"required,email"`
		Captcha string `json:"captcha"`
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

	if err := h.svc.Captcha.VerifyAction(ctx, req.Captcha, "subscribe"); err != nil {
		respondError(w, http.StatusBadRequest, "captcha inválido")
		return
	}

	existing, err := h.repos.Suscripcion.FindByEmail(ctx, req.Correo)
	if err == nil && existing != nil {
		respondError(w, http.StatusConflict, "el correo ya está suscrito")
		return
	}

	suscrito := &model.Suscrito{Correo: req.Correo}
	if err := h.repos.Suscripcion.Create(ctx, suscrito); err != nil {
		respondError(w, http.StatusInternalServerError, "error al suscribir")
		return
	}

	respondSuccessMsg(w, "suscripción exitosa")
}
