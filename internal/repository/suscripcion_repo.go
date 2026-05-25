package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type SuscripcionRepository struct {
	db *sqlx.DB
}

func NewSuscripcionRepository(db *sqlx.DB) *SuscripcionRepository {
	return &SuscripcionRepository{db: db}
}

func (r *SuscripcionRepository) FindByEmail(email string) (*model.Suscrito, error) {
	var s model.Suscrito
	err := r.db.Get(&s, "SELECT * FROM suscritos WHERE correo = ?", email)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SuscripcionRepository) Create(s *model.Suscrito) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO suscritos (correo, idprofesion, fregistro, estatus) VALUES (?, ?, NOW(), 1)",
		s.Correo, s.IDProfesion)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
