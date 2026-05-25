package repository

import (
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

func (r *MenuRepository) ListAll() ([]model.Menu, error) {
	var menus []model.Menu
	err := r.db.Select(&menus, `
		SELECT
			id,
			caption AS nombre,
			COALESCE(link, '') AS link,
			padre AS idpadre,
			ordenm AS orden,
			COALESCE(estatus, 0) AS estatus
		FROM menu
		WHERE estatus = 1
		ORDER BY ordenm`)
	return menus, err
}

func (r *MenuRepository) FindByID(id int) (*model.Menu, error) {
	var m model.Menu
	err := r.db.Get(&m, `
		SELECT
			id,
			caption AS nombre,
			COALESCE(link, '') AS link,
			padre AS idpadre,
			ordenm AS orden,
			COALESCE(estatus, 0) AS estatus
		FROM menu WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MenuRepository) Create(m *model.Menu) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO menu (caption, icono, link, target, permisos, ordenm, ordensm, padre, estatus) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		m.Caption, m.Icono, m.Link, "", "[]", m.Orden, 0, m.IDPadre, m.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *MenuRepository) Update(m *model.Menu) error {
	_, err := r.db.Exec(
		"UPDATE menu SET caption=?, icono=?, link=?, ordenm=?, padre=?, estatus=? WHERE id=?",
		m.Caption, m.Icono, m.Link, m.Orden, m.IDPadre, m.Estatus, m.ID)
	return err
}

func (r *MenuRepository) Delete(id int) error {
	_, err := r.db.Exec("UPDATE menu SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *MenuRepository) Reorder(id, newOrder int) error {
	_, err := r.db.Exec("UPDATE menu SET ordenm = ? WHERE id = ?", newOrder, id)
	return err
}

func (r *MenuRepository) ListByUser(userID int) ([]*model.MenuTreeNode, error) {
	var menus []struct {
		model.Menu
		IDPerfil  int    `db:"idperfil"`
		Permisos  string `db:"permisos"`
	}

	err := r.db.Select(&menus, `
		SELECT DISTINCT
			m.id,
			m.caption AS nombre,
			COALESCE(m.link, '') AS link,
			m.padre AS idpadre,
			m.ordenm AS orden,
			COALESCE(m.estatus, 0) AS estatus,
			up.idperfil,
			mp.permisos
		FROM menu m
		INNER JOIN uperfiles up ON up.idmenu = m.id AND up.estatus = 1
		INNER JOIN musuarios mp ON mp.iduperfiles = up.id AND mp.idusuario = ? AND mp.estatus = 1
		WHERE m.estatus = 1
		ORDER BY m.ordenm`, userID)
	if err != nil {
		return nil, err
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

	// Build tree: attach children to parents
	var roots []*model.MenuTreeNode
	for _, node := range menuMap {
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

func (r *MenuRepository) AssignToProfile(profileID int, menus []MenuPermissionItem) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, _ = tx.Exec("UPDATE uperfiles SET estatus = 0 WHERE idperfil = ?", profileID)

	for _, item := range menus {
		permisos := item.Permisos
		if permisos == "" {
			permisos = "[]"
		}
		_, err := tx.Exec(
			`INSERT INTO uperfiles (idperfil, idmenu, permisos, estatus)
			 VALUES (?, ?, ?, 1)
			 ON DUPLICATE KEY UPDATE permisos = VALUES(permisos), estatus = 1`,
			profileID, item.IDMenu, permisos)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
