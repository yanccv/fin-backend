package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PaisRepository struct {
	db *sqlx.DB
}

func NewPaisRepository(db *sqlx.DB) *PaisRepository {
	return &PaisRepository{db: db}
}



func (r *PaisRepository) FindActive(ctx context.Context) ([]model.Pais, error) {
	var paises []model.Pais
	err := r.db.SelectContext(ctx, &paises, "SELECT id, pais, codigo, siglas, cphone, continente, region, nombrelocal, estatus FROM paises WHERE estatus = 1 ORDER BY pais")
	if err != nil {
		return nil, fmt.Errorf("listar paises activos: %w", err)
	}
	return paises, nil
}

func (r *PaisRepository) FindByID(ctx context.Context, id int) (*model.Pais, error) {
	var p model.Pais
	err := r.db.GetContext(ctx, &p, "SELECT id, pais, codigo, siglas, cphone, continente, region, nombrelocal, estatus FROM paises WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("pais %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar pais por id: %w", err)
	}
	return &p, nil
}
