package handler

import (
	"net/http"

	"github.com/fin-ai/api/internal/model"
)

func (h *Handlers) SubmitContact(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nombres  string `json:"nombres" validate:"required"`
		Correo   string `json:"correo" validate:"required,email"`
		Telefono string `json:"telefono" validate:"required"`
		Mensaje  string `json:"mensaje" validate:"required"`
		Captcha  string `json:"captcha"`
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

	contacto := &model.Contacto{
		Nombres:  req.Nombres,
		Correo:   req.Correo,
		Telefono: req.Telefono,
		Mensaje:  req.Mensaje,
	}

	if _, err := h.repos.Contacto.Create(contacto); err != nil {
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
		respondError(w, http.StatusBadRequest, "correo inválido")
		return
	}

	if err := h.svc.Captcha.Verify(req.Captcha); err != nil {
		respondError(w, http.StatusBadRequest, "captcha inválido")
		return
	}

	existing, err := h.repos.Suscripcion.FindByEmail(req.Correo)
	if err == nil && existing != nil {
		respondError(w, http.StatusConflict, "el correo ya está suscrito")
		return
	}

	suscrito := &model.Suscrito{Correo: req.Correo}
	if _, err := h.repos.Suscripcion.Create(suscrito); err != nil {
		respondError(w, http.StatusInternalServerError, "error al suscribir")
		return
	}

	respondSuccessMsg(w, "suscripción exitosa")
}
