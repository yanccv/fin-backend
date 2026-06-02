package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PaisRepository struct {
	db *sqlx.DB
}

func NewPaisRepository(db *sqlx.DB) *PaisRepository {
	return &PaisRepository{db: db}
}

func (r *PaisRepository) ListActive() ([]model.Pais, error) {
	var paises []model.Pais
	err := r.db.Select(&paises, "SELECT id, pais, codigo, siglas, cphone, continente, region, nombrelocal, estatus FROM paises WHERE estatus = 1 ORDER BY pais")
	return paises, err
}

func (r *PaisRepository) FindByID(id int) (*model.Pais, error) {
	var p model.Pais
	err := r.db.Get(&p, "SELECT id, pais, codigo, siglas, cphone, continente, region, nombrelocal, estatus FROM paises WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
