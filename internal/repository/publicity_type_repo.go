package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicityTypeRepository struct {
	db *sqlx.DB
}

func NewPublicityTypeRepository(db *sqlx.DB) *PublicityTypeRepository {
	return &PublicityTypeRepository{db: db}
}

func (r *PublicityTypeRepository) ListActive() ([]model.Tpublicidad, error) {
	var items []model.Tpublicidad
	err := r.db.Select(&items, "SELECT * FROM tpublicidad WHERE estatus = 1 ORDER BY tpublicidad")
	return items, err
}

func (r *PublicityTypeRepository) ListAll() ([]model.Tpublicidad, error) {
	var items []model.Tpublicidad
	err := r.db.Select(&items, "SELECT * FROM tpublicidad ORDER BY tpublicidad")
	return items, err
}

func (r *PublicityTypeRepository) ListAllWithServicio() ([]model.TpublicidadWithServicio, error) {
	var items []model.TpublicidadWithServicio
	err := r.db.Select(&items, `
		SELECT t.*, s.id AS `+"`servicio.id`"+`, s.servicio AS `+"`servicio.servicio`"+`
		FROM tpublicidad t
		JOIN servicios s ON s.id = t.idservicio
		ORDER BY t.tpublicidad`)
	return items, err
}

func (r *PublicityTypeRepository) ListActiveWithServicio() ([]model.TpublicidadWithServicio, error) {
	var items []model.TpublicidadWithServicio
	err := r.db.Select(&items, `
		SELECT t.*, s.id AS `+"`servicio.id`"+`, s.servicio AS `+"`servicio.servicio`"+`
		FROM tpublicidad t
		JOIN servicios s ON s.id = t.idservicio
		WHERE t.estatus = 1
		ORDER BY t.tpublicidad`)
	return items, err
}

func (r *PublicityTypeRepository) FindByIDWithServicio(id int) (*model.TpublicidadWithServicio, error) {
	var item model.TpublicidadWithServicio
	err := r.db.Get(&item, `
		SELECT t.*, s.id AS `+"`servicio.id`"+`, s.servicio AS `+"`servicio.servicio`"+`
		FROM tpublicidad t
		JOIN servicios s ON s.id = t.idservicio
		WHERE t.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PublicityTypeRepository) FindByID(id int) (*model.Tpublicidad, error) {
	var item model.Tpublicidad
	err := r.db.Get(&item, "SELECT * FROM tpublicidad WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PublicityTypeRepository) Create(t *model.Tpublicidad) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO tpublicidad (tpublicidad, maxfiles, maxwidth, maxweightmb, maxheight, estatus, idservicio) VALUES (?, ?, ?, ?, ?, ?, ?)",
		t.Tpublicidad, t.MaxFiles, t.MaxWidth, t.MaxWeightMB, t.MaxHeight, t.Estatus, t.IDServicio)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *PublicityTypeRepository) Update(t *model.Tpublicidad) error {
	_, err := r.db.Exec(
		"UPDATE tpublicidad SET tpublicidad=?, maxfiles=?, maxwidth=?, maxweightmb=?, maxheight=?, estatus=?, idservicio=? WHERE id=?",
		t.Tpublicidad, t.MaxFiles, t.MaxWidth, t.MaxWeightMB, t.MaxHeight, t.Estatus, t.IDServicio, t.ID)
	return err
}

func (r *PublicityTypeRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE tpublicidad SET estatus = 0 WHERE id = ?", id)
	return err
}
