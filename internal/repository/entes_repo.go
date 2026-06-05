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
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO entes (nombre, siglas, logo, tipo, rif, decreto, direccion, idusuario, idpais) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		e.Nombre, e.Siglas, e.Logo, e.Tipo, e.RIF, e.Decreto, e.Direccion, e.IDUsuario, e.IDPais)
	if err != nil {
		return 0, fmt.Errorf("crear ente: %w", err)
	}
	return result.LastInsertId()
}

func (r *EntesRepository) AssignTax(ctx context.Context, enteID string, impuestoID int) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE entes SET impuestoid = ? WHERE id = ?", impuestoID, enteID)
	if err != nil {
		return fmt.Errorf("asignar impuesto a ente: %w", err)
	}
	return nil
}
