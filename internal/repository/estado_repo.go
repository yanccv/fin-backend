package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type EstadoRepository struct {
	db *sqlx.DB
}

func NewEstadoRepository(db *sqlx.DB) *EstadoRepository {
	return &EstadoRepository{db: db}
}

func (r *EstadoRepository) ListByCountry(countryID int) ([]model.Estado, error) {
	var items []model.Estado
	err := r.db.Select(&items, "SELECT id, estado, idpais FROM estados WHERE idpais = ? AND estatus = 1 ORDER BY estado", countryID)
	return items, err
}

type PermisoRepository struct {
	db *sqlx.DB
}

func NewPermisoRepository(db *sqlx.DB) *PermisoRepository {
	return &PermisoRepository{db: db}
}

func (r *PermisoRepository) ListByProfile(profileID int) ([]model.Permiso, error) {
	var items []model.Permiso
	err := r.db.Select(&items, "SELECT id, permiso, idperfil FROM permisos WHERE idperfil = ? ORDER BY permiso", profileID)
	return items, err
}

func (r *PermisoRepository) Upsert(profileID int, permisos []string) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, _ = tx.Exec("DELETE FROM permisos WHERE idperfil = ?", profileID)
	for _, p := range permisos {
		_, err = tx.Exec("INSERT INTO permisos (permiso, idperfil) VALUES (?, ?)", p, profileID)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
