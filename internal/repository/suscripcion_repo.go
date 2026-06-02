package repository

import (
	"database/sql"
	"errors"
	"fmt"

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
	err := r.db.Get(&s, "SELECT correo, inserted, estatus FROM suscritos WHERE correo = ?", email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("suscrito %s: %w", email, ErrNotFound)
		}
		return nil, fmt.Errorf("querying suscrito by email: %w", err)
	}
	return &s, nil
}

func (r *SuscripcionRepository) Create(s *model.Suscrito) error {
	_, err := r.db.Exec(
		"INSERT INTO suscritos (correo, estatus) VALUES (?, 1)",
		s.Correo)
	if err != nil {
		return fmt.Errorf("creating suscrito: %w", err)
	}
	return nil
}
