package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type UrsocialesRepository struct {
	db *sqlx.DB
}

func NewUrsocialesRepository(db *sqlx.DB) *UrsocialesRepository {
	return &UrsocialesRepository{db: db}
}

type RsocialeWithURL struct {
	model.Rsociale
	URL string `db:"url" json:"url"`
}

func (r *UrsocialesRepository) FindByUser(ctx context.Context, userID int) ([]RsocialeWithURL, error) {
	var items []RsocialeWithURL
	err := r.db.SelectContext(ctx, &items,
		`SELECT r.*, COALESCE(u.url, '') as url
		 FROM rsociales r
		 LEFT JOIN ursociales u ON u.idrsocial = r.id AND u.idusuario = $1 AND u.estatus = 1
		 WHERE r.estatus = 1
		 ORDER BY r.nombre`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar redes por usuario: %w", err)
	}
	return items, nil
}

func (r *UrsocialesRepository) Upsert(ctx context.Context, userID, socialID int, url string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO ursociales (idrsocial, idusuario, url, estatus)
		 VALUES ($1, $2, $3, 1)
		 ON CONFLICT (idrsocial, idusuario) DO UPDATE SET url = EXCLUDED.url, estatus = 1`,
		socialID, userID, url)
	if err != nil {
		return fmt.Errorf("actualizar enlace red social: %w", err)
	}
	return nil
}

func (r *UrsocialesRepository) Delete(ctx context.Context, userID, socialID int) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM ursociales WHERE idrsocial = $1 AND idusuario = $2",
		socialID, userID)
	if err != nil {
		return fmt.Errorf("eliminar enlace red social: %w", err)
	}
	return nil
}
