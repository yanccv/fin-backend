package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ServicioRepository struct {
	db *sqlx.DB
}

func NewServicioRepository(db *sqlx.DB) *ServicioRepository {
	return &ServicioRepository{db: db}
}

func (r *ServicioRepository) ListActive() ([]model.Servicio, error) {
	var items []model.Servicio
	err := r.db.Select(&items, "SELECT * FROM servicios WHERE estatus = 1 ORDER BY servicio")
	return items, err
}

func (r *ServicioRepository) ListAll() ([]model.Servicio, error) {
	var items []model.Servicio
	err := r.db.Select(&items, "SELECT * FROM servicios ORDER BY servicio")
	return items, err
}

func (r *ServicioRepository) FindByID(id int) (*model.Servicio, error) {
	var item model.Servicio
	err := r.db.Get(&item, "SELECT * FROM servicios WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ServicioRepository) Create(s *model.Servicio) (int64, error) {
	result, err := r.db.Exec("INSERT INTO servicios (servicio, estatus) VALUES (?, ?)", s.Servicio, s.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ServicioRepository) Update(s *model.Servicio) error {
	_, err := r.db.Exec("UPDATE servicios SET servicio = ?, estatus = ? WHERE id = ?", s.Servicio, s.Estatus, s.ID)
	return err
}

func (r *ServicioRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE servicios SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *ServicioRepository) Search(search string, page, numRows int) ([]model.Servicio, int, error) {
	var total int
	err := r.db.Get(&total, "SELECT COUNT(*) FROM servicios WHERE servicio LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * numRows
	var items []model.Servicio
	err = r.db.Select(&items,
		"SELECT * FROM servicios WHERE servicio LIKE ? ORDER BY servicio LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	return items, total, err
}
