package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListActiveAgenda(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	agendas, err := h.repos.Agenda.FindActiveByUser(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener agenda")
		return
	}

	respondSuccess(w, agendas)
}

func (h *Handlers) AddAgendaDates(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	var req struct {
		Fecha string `json:"fecha" validate:"required"`
		Horas string `json:"horas" validate:"required"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	fecha, err := time.Parse("2006-01-02", req.Fecha)
	if err != nil {
		respondError(w, http.StatusBadRequest, "formato de fecha inválido")
		return
	}

	agenda := &model.Agenda{
		IDUsuario: userID,
		Fecha:     fecha,
		Horas:     req.Horas,
		Estatus:   1,
	}

	if _, err := h.repos.Agenda.Create(agenda); err != nil {
		respondError(w, http.StatusInternalServerError, "error al guardar agenda")
		return
	}

	respondSuccessMsg(w, "fechas agregadas correctamente")
}

func (h *Handlers) BookAppointment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDAgenda int    `json:"idagenda" validate:"required"`
		Nombre   string `json:"nombre" validate:"required"`
		Correo   string `json:"correo" validate:"required,email"`
		Telefono string `json:"telefono" validate:"required"`
		Hora     string `json:"hora" validate:"required"`
	}

	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "formato inválido")
		return
	}

	if err := validate.Struct(req); err != nil {
		respondError(w, http.StatusBadRequest, "datos inválidos")
		return
	}

	_, err := h.repos.Agenda.FindByID(req.IDAgenda)
	if err != nil {
		respondError(w, http.StatusNotFound, "agenda no encontrada")
		return
	}

	cita := &model.Cita{
		IDAgenda: req.IDAgenda,
		Nombre:   req.Nombre,
		Correo:   req.Correo,
		Telefono: req.Telefono,
		Hora:     req.Hora,
		Estatus:  1,
	}

	if _, err := h.repos.Agenda.CreateCita(cita); err != nil {
		respondError(w, http.StatusInternalServerError, "error al agendar cita")
		return
	}

	respondSuccessMsg(w, "cita agendada correctamente")
}
