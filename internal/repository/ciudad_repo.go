package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type CiudadRepository struct {
	db *sqlx.DB
}

func NewCiudadRepository(db *sqlx.DB) *CiudadRepository {
	return &CiudadRepository{db: db}
}

func (r *CiudadRepository) ListByCountry(ctx context.Context, countryID int) ([]model.Ciudad, error) {
	var ciudades []model.Ciudad
	err := r.db.SelectContext(ctx, &ciudades,
		"SELECT id, ciudad, idpais FROM ciudades WHERE idpais = $1 AND estatus = 1 ORDER BY ciudad",
		countryID)
	if err != nil {
		return nil, fmt.Errorf("listar ciudades por pais: %w", err)
	}
	return ciudades, nil
}

func (r *CiudadRepository) FindByID(ctx context.Context, id int) (*model.Ciudad, error) {
	var c model.Ciudad
	err := r.db.GetContext(ctx, &c,
		"SELECT id, ciudad, idpais FROM ciudades WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("ciudad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar ciudad por id: %w", err)
	}
	return &c, nil
}
