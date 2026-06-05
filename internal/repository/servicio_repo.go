package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ServicioRepository struct {
	db *sqlx.DB
}

func NewServicioRepository(db *sqlx.DB) *ServicioRepository {
	return &ServicioRepository{db: db}
}

func (r *ServicioRepository) FindActive(ctx context.Context) ([]model.Servicio, error) {
	var items []model.Servicio
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM servicios WHERE estatus = 1 ORDER BY servicio")
	if err != nil {
		return nil, fmt.Errorf("listar servicios activos: %w", err)
	}
	return items, nil
}

func (r *ServicioRepository) FindAll(ctx context.Context) ([]model.Servicio, error) {
	var items []model.Servicio
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM servicios ORDER BY servicio")
	if err != nil {
		return nil, fmt.Errorf("listar servicios: %w", err)
	}
	return items, nil
}



func (r *ServicioRepository) FindByID(ctx context.Context, id int) (*model.Servicio, error) {
	var item model.Servicio
	err := r.db.GetContext(ctx, &item, "SELECT * FROM servicios WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("servicio %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar servicio por id: %w", err)
	}
	return &item, nil
}

func (r *ServicioRepository) Create(ctx context.Context, s *model.Servicio) (int64, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO servicios (servicio, estatus) VALUES (?, ?)", s.Servicio, s.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear servicio: %w", err)
	}
	return result.LastInsertId()
}

func (r *ServicioRepository) Update(ctx context.Context, s *model.Servicio) error {
	_, err := r.db.ExecContext(ctx, "UPDATE servicios SET servicio = ?, estatus = ? WHERE id = ?", s.Servicio, s.Estatus, s.ID)
	if err != nil {
		return fmt.Errorf("actualizar servicio: %w", err)
	}
	return nil
}



func (r *ServicioRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE servicios SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar servicio: %w", err)
	}
	return nil
}

func (r *ServicioRepository) Search(ctx context.Context, search string, page, numRows int) ([]model.Servicio, int, error) {
	var total int
	err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM servicios WHERE servicio LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, fmt.Errorf("contar servicios: %w", err)
	}
	offset := (page - 1) * numRows
	var items []model.Servicio
	err = r.db.SelectContext(ctx, &items,
		"SELECT * FROM servicios WHERE servicio LIKE ? ORDER BY servicio LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("buscar servicios: %w", err)
	}
	return items, total, nil
}
