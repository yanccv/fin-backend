package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type AgendaRepository struct {
	db *sqlx.DB
}

func NewAgendaRepository(db *sqlx.DB) *AgendaRepository {
	return &AgendaRepository{db: db}
}

func (r *AgendaRepository) FindActiveByUser(userID int) ([]model.Agenda, error) {
	var agendas []model.Agenda
	err := r.db.Select(&agendas,
		"SELECT * FROM agendas WHERE idusuario = ? AND estatus = 1 AND fecha >= CURDATE() ORDER BY fecha",
		userID)
	return agendas, err
}

func (r *AgendaRepository) FindByID(id int) (*model.Agenda, error) {
	var a model.Agenda
	err := r.db.Get(&a, "SELECT * FROM agendas WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AgendaRepository) Create(agenda *model.Agenda) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO agendas (idusuario, fecha, horas, estatus) VALUES (?, ?, ?, ?)",
		agenda.IDUsuario, agenda.Fecha, agenda.Horas, agenda.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *AgendaRepository) CreateCita(cita *model.Cita) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO citas (idagenda, nombre, correo, telefono, hora, estatus) VALUES (?, ?, ?, ?, ?, ?)",
		cita.IDAgenda, cita.Nombre, cita.Correo, cita.Telefono, cita.Hora, cita.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
