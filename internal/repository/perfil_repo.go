package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PerfilRepository struct {
	db *sqlx.DB
}

func NewPerfilRepository(db *sqlx.DB) *PerfilRepository {
	return &PerfilRepository{db: db}
}

func (r *PerfilRepository) List() ([]model.Perfil, error) {
	var items []model.Perfil
	err := r.db.Select(&items, "SELECT id, perfil, estatus, admin FROM perfiles ORDER BY perfil")
	return items, err
}

func (r *PerfilRepository) ListByUser(userID int) ([]model.Perfil, error) {
	items := []model.Perfil{}
	err := r.db.Select(&items, `SELECT p.id, p.perfil, p.estatus, p.admin
		FROM perfiles p
		INNER JOIN dtusuarios d ON d.idperfil = p.id
		WHERE d.idusuario = ? AND d.estatus = 1
		ORDER BY p.perfil`, userID)
	return items, err
}

func (r *PerfilRepository) FindByID(id int) (*model.Perfil, error) {
	var p model.Perfil
	err := r.db.Get(&p, "SELECT id, perfil, estatus, admin FROM perfiles WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PerfilRepository) Create(p *model.Perfil) (int64, error) {
	result, err := r.db.Exec("INSERT INTO perfiles (perfil, estatus, admin) VALUES (?, ?, ?)", p.Perfil, p.Estatus, p.Admin)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *PerfilRepository) Update(p *model.Perfil) error {
	_, err := r.db.Exec("UPDATE perfiles SET perfil = ?, estatus = ?, admin = ? WHERE id = ?", p.Perfil, p.Estatus, p.Admin, p.ID)
	return err
}

func (r *PerfilRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE perfiles SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *PerfilRepository) GetMenus(profileID int) ([]model.Menu, error) {
	var menus []model.Menu
	err := r.db.Select(&menus, `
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
	return menus, err
}
