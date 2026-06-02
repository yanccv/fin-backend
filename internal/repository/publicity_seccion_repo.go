package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicitySeccionRepository struct {
	db *sqlx.DB
}

func NewPublicitySeccionRepository(db *sqlx.DB) *PublicitySeccionRepository {
	return &PublicitySeccionRepository{db: db}
}

func (r *PublicitySeccionRepository) ListActive() ([]model.Psecciones, error) {
	var items []model.Psecciones
	err := r.db.Select(&items, "SELECT * FROM psecciones WHERE estatus = 1 ORDER BY seccion")
	return items, err
}

func (r *PublicitySeccionRepository) Create(s *model.Psecciones) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO psecciones (seccion, estatus, idpagina) VALUES (?, ?, ?)",
		s.Seccion, s.Estatus, s.IDPagina)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *PublicitySeccionRepository) Update(s *model.Psecciones) error {
	_, err := r.db.Exec("UPDATE psecciones SET seccion=?, estatus=?, idpagina=? WHERE id=?",
		s.Seccion, s.Estatus, s.IDPagina, s.ID)
	return err
}

func (r *PublicitySeccionRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE psecciones SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *PublicitySeccionRepository) FindByID(id int) (*model.Psecciones, error) {
	var s model.Psecciones
	err := r.db.Get(&s, "SELECT * FROM psecciones WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
