package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PerfilRepository struct {
	db *sqlx.DB
}

func NewPerfilRepository(db *sqlx.DB) *PerfilRepository {
	return &PerfilRepository{db: db}
}

func (r *PerfilRepository) List(ctx context.Context) ([]model.Perfil, error) {
	var items []model.Perfil
	err := r.db.SelectContext(ctx, &items, "SELECT id, perfil, estatus, admin FROM perfiles ORDER BY perfil")
	if err != nil {
		return nil, fmt.Errorf("listar perfiles: %w", err)
	}
	return items, nil
}

// FindByName busca un perfil por su nombre (e.g. "Usuario" para el default).
func (r *PerfilRepository) FindByName(ctx context.Context, name string) (*model.Perfil, error) {
	var p model.Perfil
	err := r.db.GetContext(ctx, &p, "SELECT id, perfil, estatus, admin FROM perfiles WHERE perfil = ? AND estatus = 1 LIMIT 1", name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("perfil %q: %w", name, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar perfil por nombre: %w", err)
	}
	return &p, nil
}



func (r *PerfilRepository) FindByUser(ctx context.Context, userID int) ([]model.Perfil, error) {
	items := []model.Perfil{}
	err := r.db.SelectContext(ctx, &items, `SELECT p.id, p.perfil, p.estatus, p.admin
		FROM perfiles p
		INNER JOIN dtusuarios d ON d.idperfil = p.id
		WHERE d.idusuario = ? AND d.estatus = 1
		ORDER BY p.perfil`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar perfiles por usuario: %w", err)
	}
	return items, nil
}

func (r *PerfilRepository) FindByID(ctx context.Context, id int) (*model.Perfil, error) {
	var p model.Perfil
	err := r.db.GetContext(ctx, &p, "SELECT id, perfil, estatus, admin FROM perfiles WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("perfil %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar perfil por id: %w", err)
	}
	return &p, nil
}

func (r *PerfilRepository) Create(ctx context.Context, p *model.Perfil) (int64, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO perfiles (perfil, estatus, admin) VALUES (?, ?, ?)", p.Perfil, p.Estatus, p.Admin)
	if err != nil {
		return 0, fmt.Errorf("crear perfil: %w", err)
	}
	return result.LastInsertId()
}

func (r *PerfilRepository) Update(ctx context.Context, p *model.Perfil) error {
	_, err := r.db.ExecContext(ctx, "UPDATE perfiles SET perfil = ?, estatus = ?, admin = ? WHERE id = ?", p.Perfil, p.Estatus, p.Admin, p.ID)
	if err != nil {
		return fmt.Errorf("actualizar perfil: %w", err)
	}
	return nil
}

func (r *PerfilRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE perfiles SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar perfil: %w", err)
	}
	return nil
}



func (r *PerfilRepository) GetMenus(ctx context.Context, profileID int) ([]model.Menu, error) {
	var menus []model.Menu
	err := r.db.SelectContext(ctx, &menus, `
		SELECT
			up.id AS id,
			m.id AS idmenu,
			m.caption AS nombre,
			COALESCE(m.link, '') AS link,
			m.padre AS idpadre,
			COALESCE(m.ordenm, 0) AS ordenm,
			m.ordensm,
			COALESCE(m.estatus, 0) AS estatus,
			COALESCE(up.permisos, '[]') AS permisosp
		FROM menu m
		INNER JOIN uperfiles up ON up.idmenu = m.id AND up.estatus = 1
		WHERE up.idperfil = ? ORDER BY m.ordenm, COALESCE(m.ordensm, 0) ASC`, profileID)
	if err != nil {
		return nil, fmt.Errorf("obtener menus de perfil: %w", err)
	}
	return menus, nil
}
