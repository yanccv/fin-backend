package repository

import (
	"time"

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

func (r *AgendaRepository) FindByUserAndDate(userID int, fecha time.Time) (*model.Agenda, error) {
	var a model.Agenda
	err := r.db.Get(&a, "SELECT * FROM agendas WHERE idusuario = ? AND fecha = ?", userID, fecha)
	if err != nil {
		return nil, err
	}
	return &a, nil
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

func (r *AgendaRepository) Upsert(agenda *model.Agenda) error {
	_, err := r.db.Exec(
		`INSERT INTO agendas (idusuario, fecha, horas, estatus)
		 VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE horas = VALUES(horas), estatus = VALUES(estatus)`,
		agenda.IDUsuario, agenda.Fecha, agenda.Horas, agenda.Estatus)
	return err
}

func (r *AgendaRepository) DeleteByUserAndDate(userID int, fecha time.Time) error {
	_, err := r.db.Exec("DELETE FROM agendas WHERE idusuario = ? AND fecha = ?", userID, fecha)
	return err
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
