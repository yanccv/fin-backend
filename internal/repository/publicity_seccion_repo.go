package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicitySeccionRepository struct {
	db *sqlx.DB
}

func NewPublicitySeccionRepository(db *sqlx.DB) *PublicitySeccionRepository {
	return &PublicitySeccionRepository{db: db}
}

func (r *PublicitySeccionRepository) FindActive(ctx context.Context) ([]model.Psecciones, error) {
	var items []model.Psecciones
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM psecciones WHERE estatus = 1 ORDER BY seccion")
	if err != nil {
		return nil, fmt.Errorf("listar secciones de publicidad activas: %w", err)
	}
	return items, nil
}



func (r *PublicitySeccionRepository) Create(ctx context.Context, s *model.Psecciones) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id,
		"INSERT INTO psecciones (seccion, estatus, idpagina) VALUES ($1, $2, $3) RETURNING id",
		s.Seccion, s.Estatus, s.IDPagina)
	if err != nil {
		return 0, fmt.Errorf("crear seccion de publicidad: %w", err)
	}
	return id, nil
}

func (r *PublicitySeccionRepository) Update(ctx context.Context, s *model.Psecciones) error {
	_, err := r.db.ExecContext(ctx, "UPDATE psecciones SET seccion=$1, estatus=$2, idpagina=$3 WHERE id=$4",
		s.Seccion, s.Estatus, s.IDPagina, s.ID)
	if err != nil {
		return fmt.Errorf("actualizar seccion de publicidad: %w", err)
	}
	return nil
}

func (r *PublicitySeccionRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE psecciones SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar seccion de publicidad: %w", err)
	}
	return nil
}



func (r *PublicitySeccionRepository) FindByID(ctx context.Context, id int) (*model.Psecciones, error) {
	var s model.Psecciones
	err := r.db.GetContext(ctx, &s, "SELECT * FROM psecciones WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("seccion de publicidad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar seccion de publicidad por id: %w", err)
	}
	return &s, nil
}
