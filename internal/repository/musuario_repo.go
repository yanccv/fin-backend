package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// MusuarioOverride representa un override por-usuario de los permisos de un
// menú (musuarios).
type MusuarioOverride struct {
	IDUperfiles int    `json:"iduperfiles"`
	IDMenu      int    `json:"idmenu"`
	Permisos    string `json:"permisos"`
}

// UperfilePermission es la definición activa de permisos de un menú para un perfil.
type UperfilePermission struct {
	ID       int    `db:"id"`
	IDPerfil int    `db:"idperfil"`
	IDMenu   int    `db:"idmenu"`
	Permisos string `db:"permisos"`
}

// MusuarioPermissionEntry son los permisos efectivos a escribir para un uperfile.
type MusuarioPermissionEntry struct {
	IDUperfiles int
	Permisos    string
}

type MusuarioRepository struct {
	db *sqlx.DB
}

func NewMusuarioRepository(db *sqlx.DB) *MusuarioRepository {
	return &MusuarioRepository{db: db}
}

// ListByUser devuelve los overrides de permisos de un usuario.
func (r *MusuarioRepository) ListByUser(ctx context.Context, userID int) ([]MusuarioOverride, error) {
	var items []MusuarioOverride
	err := r.db.SelectContext(ctx, &items, `
		SELECT mp.iduperfiles, up.idmenu, COALESCE(mp.permisos, '[]') AS permisos
		FROM musuarios mp
		INNER JOIN uperfiles up ON up.id = mp.iduperfiles AND up.estatus = 1
		WHERE mp.idusuario = $1 AND mp.estatus = 1
		ORDER BY up.idmenu`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar overrides por usuario: %w", err)
	}
	return items, nil
}

// UpsertByMenu aplica el override de permisos de un usuario sobre un menú.
// Resuelve todos los uperfiles del usuario (vía dtusuarios) que apuntan a ese
// menú y los actualiza con los permisos indicados.
func (r *MusuarioRepository) UpsertByMenu(ctx context.Context, userID, menuID int, permisos string) error {
	uperfileIDs := []int{}
	err := r.db.SelectContext(ctx, &uperfileIDs, `
		SELECT up.id
		FROM uperfiles up
		INNER JOIN dtusuarios d ON d.idperfil = up.idperfil AND d.estatus = 1
		WHERE d.idusuario = $1 AND up.idmenu = $2 AND up.estatus = 1`, userID, menuID)
	if err != nil {
		return fmt.Errorf("resolver uperfiles de usuario: %w", err)
	}

	for _, uperfileID := range uperfileIDs {
		_, err = r.db.ExecContext(ctx, `
			INSERT INTO musuarios (idusuario, iduperfiles, permisos, estatus)
			VALUES ($1, $2, $3, 1)
			ON CONFLICT (idusuario, iduperfiles) DO UPDATE SET permisos = EXCLUDED.permisos, estatus = 1`,
			userID, uperfileID, permisos)
		if err != nil {
			return fmt.Errorf("aplicar override: %w", err)
		}
	}
	return nil
}

// DeleteByMenu elimina el override de permisos de un usuario sobre un menú.
func (r *MusuarioRepository) DeleteByMenu(ctx context.Context, userID, menuID int) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE mp FROM musuarios mp
		INNER JOIN uperfiles up ON up.id = mp.iduperfiles
		WHERE mp.idusuario = $1 AND up.idmenu = $2`, userID, menuID)
	if err != nil {
		return fmt.Errorf("eliminar override: %w", err)
	}
	return nil
}

// FindUperfilesByProfiles devuelve las definiciones activas de menús/permisos
// (uperfiles) de los perfiles indicados.
func (r *MusuarioRepository) FindUperfilesByProfiles(ctx context.Context, profileIDs []int) ([]UperfilePermission, error) {
	if len(profileIDs) == 0 {
		return []UperfilePermission{}, nil
	}

	query, args, err := sqlx.In(`
		SELECT id, idperfil, idmenu, COALESCE(permisos, '[]') AS permisos
		FROM uperfiles
		WHERE estatus = 1 AND idperfil IN (?)`, profileIDs)
	if err != nil {
		return nil, fmt.Errorf("preparar consulta de uperfiles: %w", err)
	}

	var items []UperfilePermission
	if err := r.db.SelectContext(ctx, &items, r.db.Rebind(query), args...); err != nil {
		return nil, fmt.Errorf("listar uperfiles por perfiles: %w", err)
	}
	return items, nil
}

// ReplaceUserPermissions escribe los permisos efectivos calculados y elimina,
// en la misma transacción, los uperfiles indicados (perfiles que se quitaron).
// Las filas no incluidas en ninguno de los dos conjuntos se conservan: son
// permisos asignados manualmente.
func (r *MusuarioRepository) ReplaceUserPermissions(ctx context.Context, userID int, entries []MusuarioPermissionEntry, deleteUperfileIDs []int) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	for _, entry := range entries {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO musuarios (idusuario, iduperfiles, permisos, estatus)
			VALUES ($1, $2, $3, 1)
			ON CONFLICT (idusuario, iduperfiles)
			DO UPDATE SET permisos = EXCLUDED.permisos, estatus = 1`,
			userID, entry.IDUperfiles, entry.Permisos)
		if err != nil {
			return fmt.Errorf("sincronizar permisos de usuario: %w", err)
		}
	}

	if len(deleteUperfileIDs) > 0 {
		query, args, err := sqlx.In(`DELETE FROM musuarios WHERE idusuario = ? AND iduperfiles IN (?)`, userID, deleteUperfileIDs)
		if err != nil {
			return fmt.Errorf("preparar eliminacion de permisos: %w", err)
		}
		if _, err := tx.ExecContext(ctx, tx.Rebind(query), args...); err != nil {
			return fmt.Errorf("eliminar permisos de usuario: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transaccion: %w", err)
	}
	return nil
}
