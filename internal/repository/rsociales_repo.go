package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type RsocialesRepository struct {
	db *sqlx.DB
}

func NewRsocialesRepository(db *sqlx.DB) *RsocialesRepository {
	return &RsocialesRepository{db: db}
}

func (r *RsocialesRepository) FindAll(ctx context.Context) ([]model.Rsociale, error) {
	var items []model.Rsociale
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM rsociales ORDER BY nombre")
	if err != nil {
		return nil, fmt.Errorf("listar redes sociales: %w", err)
	}
	return items, nil
}



func (r *RsocialesRepository) FindByID(ctx context.Context, id int) (*model.Rsociale, error) {
	var item model.Rsociale
	err := r.db.GetContext(ctx, &item, "SELECT * FROM rsociales WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("red social %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar red social por id: %w", err)
	}
	return &item, nil
}

func (r *RsocialesRepository) Create(ctx context.Context, rs *model.Rsociale) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id, "INSERT INTO rsociales (nombre, estatus, icon) VALUES ($1, $2, $3) RETURNING id",
		rs.Nombre, rs.Estatus, rs.Icon)
	if err != nil {
		return 0, fmt.Errorf("crear red social: %w", err)
	}
	return id, nil
}

func (r *RsocialesRepository) Update(ctx context.Context, rs *model.Rsociale) error {
	_, err := r.db.ExecContext(ctx, "UPDATE rsociales SET nombre=$1, estatus=$2, icon=$3 WHERE id=$4",
		rs.Nombre, rs.Estatus, rs.Icon, rs.ID)
	if err != nil {
		return fmt.Errorf("actualizar red social: %w", err)
	}
	return nil
}

func (r *RsocialesRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM rsociales WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar red social: %w", err)
	}
	return nil
}
