package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type MenuPermissionItem struct {
	IDMenu   int    `json:"idmenu"`
	Permisos string `json:"permisos"`
}

type MenuRepository struct {
	db *sqlx.DB
}

func NewMenuRepository(db *sqlx.DB) *MenuRepository {
	return &MenuRepository{db: db}
}

func (r *MenuRepository) FindAll(ctx context.Context) ([]model.Menu, error) {
	var menus []model.Menu
	err := r.db.SelectContext(ctx, &menus, `
		SELECT
			id,
			caption AS nombre,
			COALESCE(link, '') AS link,
			padre AS idpadre,
			ordenm AS orden,
			COALESCE(ordensm, 0) AS ordensm,
			COALESCE(estatus, 0) AS estatus,
			COALESCE(permisos, '[]') AS permisos
		FROM menu
		WHERE estatus = 1
		ORDER BY ordenm, COALESCE(ordensm, 0) ASC`)
	if err != nil {
		return nil, fmt.Errorf("listar menus: %w", err)
	}
	return menus, nil
}



func (r *MenuRepository) FindByID(ctx context.Context, id int) (*model.Menu, error) {
	var m model.Menu
	err := r.db.GetContext(ctx, &m, `
		SELECT
			id,
			caption AS nombre,
			COALESCE(link, '') AS link,
			padre AS idpadre,
			ordenm AS orden,
			COALESCE(ordensm, 0) AS ordensm,
			COALESCE(estatus, 0) AS estatus,
			COALESCE(permisos, '[]') AS permisos
		FROM menu WHERE id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("menu %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar menu por id: %w", err)
	}
	return &m, nil
}

func (r *MenuRepository) Create(ctx context.Context, m *model.Menu) (int64, error) {
	var id int64
	permisos := m.Permisos
	if permisos == "" {
		permisos = "[]"
	}
	err := r.db.GetContext(ctx, &id,
		"INSERT INTO menu (caption, icono, link, target, permisos, ordenm, ordensm, padre, estatus) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id",
		m.Caption, m.Icono, m.Link, "", permisos, m.Orden, 0, m.IDPadre, m.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear menu: %w", err)
	}
	return id, nil
}

func (r *MenuRepository) Update(ctx context.Context, m *model.Menu) error {
	ordensm := 0
	if m.OrdenSM != nil {
		ordensm = *m.OrdenSM
	}
	permisos := m.Permisos
	if permisos == "" {
		permisos = "[]"
	}
	_, err := r.db.ExecContext(ctx,
		"UPDATE menu SET caption=$1, icono=$2, link=$3, ordenm=$4, ordensm=$5, padre=$6, estatus=$7, permisos=$8 WHERE id=$9",
		m.Caption, m.Icono, m.Link, m.Orden, ordensm, m.IDPadre, m.Estatus, permisos, m.ID)
	if err != nil {
		return fmt.Errorf("actualizar menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) Reorder(ctx context.Context, id, newOrder int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu SET ordenm = $1 WHERE id = $2", newOrder, id)
	if err != nil {
		return fmt.Errorf("reordenar menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) ReorderSub(ctx context.Context, id, newOrder int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu SET ordensm = $1 WHERE id = $2", newOrder, id)
	if err != nil {
		return fmt.Errorf("reordenar submenu: %w", err)
	}
	return nil
}



func (r *MenuRepository) FindByUser(ctx context.Context, userID int) ([]*model.MenuTreeNode, error) {
	var menus []struct {
		model.Menu
		Permisos string `db:"permisos"`
	}

	err := r.db.SelectContext(ctx, &menus, `
		SELECT
			m.id,
			m.caption AS nombre,
			COALESCE(m.link, '') AS link,
			m.padre AS idpadre,
		m.ordenm,
		m.ordensm,
			COALESCE(m.estatus, 0) AS estatus,
			ANY_VALUE(mp.permisos) AS permisos
		FROM menu m
		INNER JOIN uperfiles up ON up.idmenu = m.id AND up.estatus = 1
		INNER JOIN musuarios mp ON mp.iduperfiles = up.id AND mp.idusuario = $1 AND mp.estatus = 1
		WHERE m.estatus = 1
		GROUP BY m.id
		ORDER BY m.ordenm, COALESCE(m.ordensm, 0) ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar menus por usuario: %w", err)
	}

	menuMap := make(map[int]*model.MenuTreeNode)
	for _, item := range menus {
		menu := item.Menu
		node := &model.MenuTreeNode{
			Menu:     menu,
			Children: []*model.MenuTreeNode{},
		}
		menuMap[menu.ID] = node
	}

	var roots []*model.MenuTreeNode
	for _, item := range menus {
		node := menuMap[item.Menu.ID]
		if node.Menu.IDPadre != nil && *node.Menu.IDPadre > 0 {
			if parent, ok := menuMap[*node.Menu.IDPadre]; ok {
				parent.Children = append(parent.Children, node)
			} else {
				roots = append(roots, node)
			}
		} else {
			roots = append(roots, node)
		}
	}

	return roots, nil
}

// FindPermissionsByUser resuelve el mapa de permisos por menú de un usuario,
// fusionando los permisos base de sus perfiles (uperfiles) con los overrides
// por-usuario (musuarios). El override del usuario tiene prioridad sobre el
// default del perfil para el mismo menú.
func (r *MenuRepository) FindPermissionsByUser(ctx context.Context, userID int) (map[int]map[string]bool, error) {
	var base []struct {
		IDMenu   int    `db:"idmenu"`
		Permisos string `db:"permisos"`
	}
	err := r.db.SelectContext(ctx, &base, `
		SELECT up.idmenu, COALESCE(up.permisos, '[]') AS permisos
		FROM uperfiles up
		INNER JOIN dtusuarios d ON d.idperfil = up.idperfil AND d.estatus = 1
		WHERE d.idusuario = $1 AND up.estatus = 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("resolver permisos base por usuario: %w", err)
	}

	var overrides []struct {
		IDMenu   int    `db:"idmenu"`
		Permisos string `db:"permisos"`
	}
	err = r.db.SelectContext(ctx, &overrides, `
		SELECT up.idmenu, COALESCE(mp.permisos, '[]') AS permisos
		FROM musuarios mp
		INNER JOIN uperfiles up ON up.id = mp.iduperfiles AND up.estatus = 1
		WHERE mp.idusuario = $1 AND mp.estatus = 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("resolver overrides por usuario: %w", err)
	}

	result := make(map[int]map[string]bool)

	mergeJSON := func(menuID int, raw string) {
		var items []map[string]bool
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			return
		}
		if result[menuID] == nil {
			result[menuID] = make(map[string]bool)
		}
		for _, item := range items {
			for k, v := range item {
				result[menuID][k] = result[menuID][k] || v
			}
		}
	}

	for _, row := range base {
		mergeJSON(row.IDMenu, row.Permisos)
	}

	overrideByMenu := make(map[int]map[string]bool)
	for _, row := range overrides {
		var items []map[string]bool
		if err := json.Unmarshal([]byte(row.Permisos), &items); err != nil {
			continue
		}
		if overrideByMenu[row.IDMenu] == nil {
			overrideByMenu[row.IDMenu] = make(map[string]bool)
		}
		for _, item := range items {
			for k, v := range item {
				overrideByMenu[row.IDMenu][k] = v
			}
		}
	}

	for menuID, perms := range overrideByMenu {
		result[menuID] = perms
	}

	return result, nil
}

func (r *MenuRepository) AssignToProfile(ctx context.Context, profileID int, menus []MenuPermissionItem) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE uperfiles SET estatus = 0 WHERE idperfil = $1", profileID)
	if err != nil {
		return fmt.Errorf("desactivar perfiles: %w", err)
	}

	for _, item := range menus {
		permisos := item.Permisos
		if permisos == "" {
			permisos = "[]"
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO uperfiles (idperfil, idmenu, permisos, estatus)
			 VALUES ($1, $2, $3, 1)
			 ON CONFLICT (idperfil, idmenu) DO UPDATE SET permisos = EXCLUDED.permisos, estatus = 1`,
			profileID, item.IDMenu, permisos)
		if err != nil {
			return fmt.Errorf("asignar permiso de menu: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transaccion: %w", err)
	}
	return nil
}
