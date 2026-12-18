package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/fin-ai/api/internal/model"
	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListActiveAgenda(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	if userIDStr == "" {
		userIDStr = chi.URLParam(r, "id")
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	ctx := r.Context()

	agendas, err := h.repos.Agenda.FindActiveByUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error al obtener agenda")
		return
	}

	hoy := time.Now().Format("2006-01-02")
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    agendas,
		"hoy":     hoy,
		"total":   len(agendas),
	})
}

func (h *Handlers) AddAgendaDates(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "idUsuario")
	if userIDStr == "" {
		userIDStr = chi.URLParam(r, "idUser")
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "idUsuario inválido")
		return
	}

	var req struct {
		Fechas []struct {
			Fecha string          `json:"fecha" validate:"required"`
			Horas []model.HoraSlot `json:"horas" validate:"required,min=1"`
		} `json:"fechas" validate:"required,min=1"`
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

	for _, f := range req.Fechas {
		fechaStr := f.Fecha
		if len(fechaStr) > 10 {
			fechaStr = fechaStr[:10]
		}
		fecha, err := time.Parse("2006-01-02", fechaStr)
		if err != nil {
			continue
		}

		// Find existing record to preserve horas with ocupado=true
		var merged []model.HoraSlot
		existing, _ := h.repos.Agenda.FindByUserAndDate(ctx, userID, fecha)
		if existing != nil {
			var existingHoras []model.HoraSlot
			if err := json.Unmarshal([]byte(existing.Horas), &existingHoras); err == nil {
				ocupadoMap := make(map[string]bool)
				for _, hh := range existingHoras {
					if hh.Ocupado {
						ocupadoMap[hh.Hora] = true
						merged = append(merged, hh)
					}
				}
				for _, hh := range f.Horas {
					if !ocupadoMap[hh.Hora] {
						merged = append(merged, hh)
					}
				}
			}
		}
		if merged == nil {
			merged = f.Horas
		}

		if len(merged) == 0 {
			continue
		}

		horasBytes, _ := json.Marshal(merged)
		if err := h.repos.Agenda.Upsert(ctx, &model.Agenda{
			IDUsuario: userID,
			Fecha:     fecha,
			Horas:     string(horasBytes),
			Estatus:   1,
		}); err != nil {
			respondError(w, http.StatusInternalServerError, "error al guardar agenda")
			return
		}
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
		handleValidationError(w, err)
		return
	}

	ctx := r.Context()

	_, err := h.repos.Agenda.FindByID(ctx, req.IDAgenda)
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

	if _, err := h.repos.Agenda.CreateCita(ctx, cita); err != nil {
		respondError(w, http.StatusInternalServerError, "error al agendar cita")
		return
	}

	respondSuccessMsg(w, "cita agendada correctamente")
}
