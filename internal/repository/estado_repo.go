package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type EstadoRepository struct {
	db *sqlx.DB
}

func NewEstadoRepository(db *sqlx.DB) *EstadoRepository {
	return &EstadoRepository{db: db}
}

func (r *EstadoRepository) ListByCountry(ctx context.Context, countryID int) ([]model.Estado, error) {
	var items []model.Estado
	err := r.db.SelectContext(ctx, &items, "SELECT id, estado, idpais FROM estados WHERE idpais = $1 AND estatus = 1 ORDER BY estado", countryID)
	if err != nil {
		return nil, fmt.Errorf("listar estados por pais: %w", err)
	}
	return items, nil
}

type PermisoRepository struct {
	db *sqlx.DB
}

func NewPermisoRepository(db *sqlx.DB) *PermisoRepository {
	return &PermisoRepository{db: db}
}

func (r *PermisoRepository) ListByProfile(ctx context.Context, profileID int) ([]model.Permiso, error) {
	var items []model.Permiso
	err := r.db.SelectContext(ctx, &items, "SELECT id, permiso, idperfil FROM permisos WHERE idperfil = $1 ORDER BY permiso", profileID)
	if err != nil {
		return nil, fmt.Errorf("listar permisos por perfil: %w", err)
	}
	return items, nil
}

// ListCatalog devuelve el catálogo de acciones de permiso disponibles (permisosa).
func (r *PermisoRepository) ListCatalog(ctx context.Context) ([]model.Permiso, error) {
	var items []model.Permiso
	err := r.db.SelectContext(ctx, &items, "SELECT id, permiso, estatus AS idperfil FROM permisosa WHERE estatus = 1 ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar catálogo de permisos: %w", err)
	}
	return items, nil
}

func (r *PermisoRepository) Upsert(ctx context.Context, profileID int, permisos []string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "DELETE FROM permisos WHERE idperfil = $1", profileID)
	if err != nil {
		return fmt.Errorf("eliminar permisos existentes: %w", err)
	}
	for _, p := range permisos {
		_, err = tx.ExecContext(ctx, "INSERT INTO permisos (permiso, idperfil) VALUES ($1, $2)", p, profileID)
		if err != nil {
			return fmt.Errorf("insertar permiso: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transaccion: %w", err)
	}
	return nil
}
