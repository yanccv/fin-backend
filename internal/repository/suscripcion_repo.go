package repository

import (
	"context"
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

func (r *SuscripcionRepository) FindByEmail(ctx context.Context, email string) (*model.Suscrito, error) {
	var s model.Suscrito
	err := r.db.GetContext(ctx, &s, "SELECT correo, inserted, estatus FROM suscritos WHERE correo = $1", email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("suscrito %s: %w", email, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar suscrito por email: %w", err)
	}
	return &s, nil
}

func (r *SuscripcionRepository) Create(ctx context.Context, s *model.Suscrito) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO suscritos (correo, estatus) VALUES ($1, 1)",
		s.Correo)
	if err != nil {
		return fmt.Errorf("crear suscripcion: %w", err)
	}
	return nil
}
