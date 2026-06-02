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
			COALESCE(ordensm, 0) AS ordensm,
			COALESCE(estatus, 0) AS estatus,
			COALESCE(permisos, '[]') AS permisos
		FROM menu
		WHERE estatus = 1
		ORDER BY ordenm, COALESCE(ordensm, 0) ASC`)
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
			COALESCE(ordensm, 0) AS ordensm,
			COALESCE(estatus, 0) AS estatus,
			COALESCE(permisos, '[]') AS permisos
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
	ordensm := 0
	if m.OrdenSM != nil {
		ordensm = *m.OrdenSM
	}
	_, err := r.db.Exec(
		"UPDATE menu SET caption=?, icono=?, link=?, ordenm=?, ordensm=?, padre=?, estatus=? WHERE id=?",
		m.Caption, m.Icono, m.Link, m.Orden, ordensm, m.IDPadre, m.Estatus, m.ID)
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

func (r *MenuRepository) ReorderSub(id, newOrder int) error {
	_, err := r.db.Exec("UPDATE menu SET ordensm = ? WHERE id = ?", newOrder, id)
	return err
}

func (r *MenuRepository) ListByUser(userID int) ([]*model.MenuTreeNode, error) {
	var menus []struct {
		model.Menu
		Permisos  string `db:"permisos"`
	}

	err := r.db.Select(&menus, `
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

	// Build tree: attach children to parents in the sorted order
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
