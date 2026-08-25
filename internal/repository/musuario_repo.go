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