package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

func (r *AgendaRepository) FindActiveByUser(ctx context.Context, userID int) ([]model.Agenda, error) {
	var agendas []model.Agenda
	err := r.db.SelectContext(ctx, &agendas,
		"SELECT * FROM agendas WHERE idusuario = ? AND estatus = 1 AND fecha >= CURDATE() ORDER BY fecha",
		userID)
	if err != nil {
		return nil, fmt.Errorf("listar agendas activas por usuario: %w", err)
	}
	return agendas, nil
}

func (r *AgendaRepository) FindByUserAndDate(ctx context.Context, userID int, fecha time.Time) (*model.Agenda, error) {
	var a model.Agenda
	err := r.db.GetContext(ctx, &a, "SELECT * FROM agendas WHERE idusuario = ? AND fecha = ?", userID, fecha)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("agenda para usuario %d y fecha: %w", userID, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar agenda por usuario y fecha: %w", err)
	}
	return &a, nil
}

func (r *AgendaRepository) FindByID(ctx context.Context, id int) (*model.Agenda, error) {
	var a model.Agenda
	err := r.db.GetContext(ctx, &a, "SELECT * FROM agendas WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("agenda %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar agenda por id: %w", err)
	}
	return &a, nil
}

func (r *AgendaRepository) Create(ctx context.Context, agenda *model.Agenda) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO agendas (idusuario, fecha, horas, estatus) VALUES (?, ?, ?, ?)",
		agenda.IDUsuario, agenda.Fecha, agenda.Horas, agenda.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear agenda: %w", err)
	}
	return result.LastInsertId()
}

func (r *AgendaRepository) Upsert(ctx context.Context, agenda *model.Agenda) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO agendas (idusuario, fecha, horas, estatus)
		 VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE horas = VALUES(horas), estatus = VALUES(estatus)`,
		agenda.IDUsuario, agenda.Fecha, agenda.Horas, agenda.Estatus)
	if err != nil {
		return fmt.Errorf("actualizar o insertar agenda: %w", err)
	}
	return nil
}

func (r *AgendaRepository) DeleteByUserAndDate(ctx context.Context, userID int, fecha time.Time) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM agendas WHERE idusuario = ? AND fecha = ?", userID, fecha)
	if err != nil {
		return fmt.Errorf("eliminar agenda por usuario y fecha: %w", err)
	}
	return nil
}

func (r *AgendaRepository) CreateCita(ctx context.Context, cita *model.Cita) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO citas (idagenda, nombre, correo, telefono, hora, estatus) VALUES (?, ?, ?, ?, ?, ?)",
		cita.IDAgenda, cita.Nombre, cita.Correo, cita.Telefono, cita.Hora, cita.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear cita: %w", err)
	}
	return result.LastInsertId()
}
