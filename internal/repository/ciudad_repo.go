package repository

import (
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

func (r *CiudadRepository) ListByCountry(countryID int) ([]model.Ciudad, error) {
	var ciudades []model.Ciudad
	err := r.db.Select(&ciudades,
		"SELECT id, ciudad, idpais FROM ciudades WHERE idpais = ? AND estatus = 1 ORDER BY ciudad",
		countryID)
	return ciudades, err
}

func (r *CiudadRepository) FindByID(id int) (*model.Ciudad, error) {
	var c model.Ciudad
	err := r.db.Get(&c,
		"SELECT id, ciudad, idpais FROM ciudades WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("ciudad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("querying ciudad by id: %w", err)
	}
	return &c, nil
}
