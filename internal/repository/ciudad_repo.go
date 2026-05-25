package repository

import (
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
