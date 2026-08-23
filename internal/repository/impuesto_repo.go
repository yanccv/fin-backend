package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ImpuestoRepository struct {
	db *sqlx.DB
}

func NewImpuestoRepository(db *sqlx.DB) *ImpuestoRepository {
	return &ImpuestoRepository{db: db}
}

func (r *ImpuestoRepository) Create(ctx context.Context, i *model.Impuesto) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO impuestos (descripcion, tasa, estatus) VALUES (?, ?, ?)",
		i.Descripcion, i.Tasa, i.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear impuesto: %w", err)
	}
	return result.LastInsertId()
}

func (r *ImpuestoRepository) FindAll(ctx context.Context) ([]model.Impuesto, error) {
	var items []model.Impuesto
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM impuestos WHERE estatus = 1 ORDER BY descripcion")
	if err != nil {
		return nil, fmt.Errorf("listar impuestos: %w", err)
	}
	return items, nil
}
