package repository

import (
	"context"
	"database/sql"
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
		FROM menu WHERE id = ?`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("menu %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar menu por id: %w", err)
	}
	return &m, nil
}

func (r *MenuRepository) Create(ctx context.Context, m *model.Menu) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO menu (caption, icono, link, target, permisos, ordenm, ordensm, padre, estatus) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		m.Caption, m.Icono, m.Link, "", "[]", m.Orden, 0, m.IDPadre, m.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear menu: %w", err)
	}
	return result.LastInsertId()
}

func (r *MenuRepository) Update(ctx context.Context, m *model.Menu) error {
	ordensm := 0
	if m.OrdenSM != nil {
		ordensm = *m.OrdenSM
	}
	_, err := r.db.ExecContext(ctx,
		"UPDATE menu SET caption=?, icono=?, link=?, ordenm=?, ordensm=?, padre=?, estatus=? WHERE id=?",
		m.Caption, m.Icono, m.Link, m.Orden, ordensm, m.IDPadre, m.Estatus, m.ID)
	if err != nil {
		return fmt.Errorf("actualizar menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) Reorder(ctx context.Context, id, newOrder int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu SET ordenm = ? WHERE id = ?", newOrder, id)
	if err != nil {
		return fmt.Errorf("reordenar menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) ReorderSub(ctx context.Context, id, newOrder int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu SET ordensm = ? WHERE id = ?", newOrder, id)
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
		INNER JOIN musuarios mp ON mp.iduperfiles = up.id AND mp.idusuario = ? AND mp.estatus = 1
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

func (r *MenuRepository) AssignToProfile(ctx context.Context, profileID int, menus []MenuPermissionItem) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE uperfiles SET estatus = 0 WHERE idperfil = ?", profileID)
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
			 VALUES (?, ?, ?, 1)
			 ON DUPLICATE KEY UPDATE permisos = VALUES(permisos), estatus = 1`,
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
