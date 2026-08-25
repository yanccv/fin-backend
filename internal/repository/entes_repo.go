package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type EntesRepository struct {
	db *sqlx.DB
}

func NewEntesRepository(db *sqlx.DB) *EntesRepository {
	return &EntesRepository{db: db}
}

func (r *EntesRepository) Create(ctx context.Context, e *model.Ente) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id,
		"INSERT INTO entes (nombre, siglas, logo, tipo, rif, decreto, direccion, idusuario, idpais) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id",
		e.Nombre, e.Siglas, e.Logo, e.Tipo, e.RIF, e.Decreto, e.Direccion, e.IDUsuario, e.IDPais)
	if err != nil {
		return 0, fmt.Errorf("crear ente: %w", err)
	}
	return id, nil
}

func (r *EntesRepository) AssignTax(ctx context.Context, enteID string, impuestoID int) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE entes SET impuestoid = $1 WHERE id = $2", impuestoID, enteID)
	if err != nil {
		return fmt.Errorf("asignar impuesto a ente: %w", err)
	}
	return nil
}
