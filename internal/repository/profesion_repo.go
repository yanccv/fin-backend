package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ProfesionRepository struct {
	db *sqlx.DB
}

func NewProfesionRepository(db *sqlx.DB) *ProfesionRepository {
	return &ProfesionRepository{db: db}
}



func (r *ProfesionRepository) FindActive(ctx context.Context) ([]model.Profesion, error) {
	var items []model.Profesion
	err := r.db.SelectContext(ctx, &items, "SELECT id, profesion, sigla, estatus FROM profesiones WHERE estatus = 1 ORDER BY profesion")
	if err != nil {
		return nil, fmt.Errorf("listar profesiones activas: %w", err)
	}
	return items, nil
}

func (r *ProfesionRepository) FindAll(ctx context.Context) ([]model.Profesion, error) {
	var items []model.Profesion
	err := r.db.SelectContext(ctx, &items, "SELECT id, profesion, sigla, estatus FROM profesiones ORDER BY profesion")
	if err != nil {
		return nil, fmt.Errorf("listar profesiones: %w", err)
	}
	return items, nil
}



func (r *ProfesionRepository) FindByID(ctx context.Context, id int) (*model.Profesion, error) {
	var p model.Profesion
	err := r.db.GetContext(ctx, &p, "SELECT id, profesion, sigla, estatus FROM profesiones WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("profesion %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar profesion por id: %w", err)
	}
	return &p, nil
}

func (r *ProfesionRepository) Create(ctx context.Context, p *model.Profesion) (int64, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO profesiones (profesion, sigla, estatus) VALUES (?, ?, ?)", p.Profesion, p.Sigla, p.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear profesion: %w", err)
	}
	return result.LastInsertId()
}

func (r *ProfesionRepository) Update(ctx context.Context, p *model.Profesion) error {
	_, err := r.db.ExecContext(ctx, "UPDATE profesiones SET profesion = ?, sigla = ?, estatus = ? WHERE id = ?", p.Profesion, p.Sigla, p.Estatus, p.ID)
	if err != nil {
		return fmt.Errorf("actualizar profesion: %w", err)
	}
	return nil
}

func (r *ProfesionRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE profesiones SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar profesion: %w", err)
	}
	return nil
}



func (r *ProfesionRepository) Search(ctx context.Context, search string, page, numRows int) ([]model.Profesion, int, error) {
	var total int
	err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM profesiones WHERE profesion LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, fmt.Errorf("contar profesiones: %w", err)
	}
	offset := (page - 1) * numRows
	var items []model.Profesion
	err = r.db.SelectContext(ctx, &items,
		"SELECT id, profesion, sigla, estatus FROM profesiones WHERE profesion LIKE ? ORDER BY profesion LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("buscar profesiones: %w", err)
	}
	return items, total, nil
}
