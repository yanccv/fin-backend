package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type RsocialesRepository struct {
	db *sqlx.DB
}

func NewRsocialesRepository(db *sqlx.DB) *RsocialesRepository {
	return &RsocialesRepository{db: db}
}

func (r *RsocialesRepository) ListAll() ([]model.Rsociale, error) {
	var items []model.Rsociale
	err := r.db.Select(&items, "SELECT * FROM rsociales ORDER BY nombre")
	return items, err
}

func (r *RsocialesRepository) FindByID(id int) (*model.Rsociale, error) {
	var item model.Rsociale
	err := r.db.Get(&item, "SELECT * FROM rsociales WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *RsocialesRepository) Create(rs *model.Rsociale) (int64, error) {
	result, err := r.db.Exec("INSERT INTO rsociales (nombre, estatus, icon) VALUES (?, ?, ?)",
		rs.Nombre, rs.Estatus, rs.Icon)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *RsocialesRepository) Update(rs *model.Rsociale) error {
	_, err := r.db.Exec("UPDATE rsociales SET nombre=?, estatus=?, icon=? WHERE id=?",
		rs.Nombre, rs.Estatus, rs.Icon, rs.ID)
	return err
}

func (r *RsocialesRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM rsociales WHERE id = ?", id)
	return err
}

// UrsocialesRepository handles user-social network links
type UrsocialesRepository struct {
	db *sqlx.DB
}

func NewUrsocialesRepository(db *sqlx.DB) *UrsocialesRepository {
	return &UrsocialesRepository{db: db}
}

type RsocialeWithURL struct {
	model.Rsociale
	URL string `db:"url" json:"url"`
}

func (r *UrsocialesRepository) ListByUser(userID int) ([]RsocialeWithURL, error) {
	var items []RsocialeWithURL
	err := r.db.Select(&items,
		`SELECT r.*, COALESCE(u.url, '') as url
		 FROM rsociales r
		 LEFT JOIN ursociales u ON u.idrsocial = r.id AND u.idusuario = ? AND u.estatus = 1
		 WHERE r.estatus = 1
		 ORDER BY r.nombre`, userID)
	return items, err
}

func (r *UrsocialesRepository) Upsert(userID, socialID int, url string) error {
	_, err := r.db.Exec(
		`INSERT INTO ursociales (idrsocial, idusuario, url, estatus)
		 VALUES (?, ?, ?, 1)
		 ON DUPLICATE KEY UPDATE url = VALUES(url), estatus = 1`,
		socialID, userID, url)
	return err
}

func (r *UrsocialesRepository) Delete(userID, socialID int) error {
	_, err := r.db.Exec(
		"DELETE FROM ursociales WHERE idrsocial = ? AND idusuario = ?",
		socialID, userID)
	return err
}
