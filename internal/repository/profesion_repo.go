package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ProfesionRepository struct {
	db *sqlx.DB
}

func NewProfesionRepository(db *sqlx.DB) *ProfesionRepository {
	return &ProfesionRepository{db: db}
}

func (r *ProfesionRepository) ListActive() ([]model.Profesion, error) {
	var items []model.Profesion
	err := r.db.Select(&items, "SELECT id, profesion, sigla, estatus FROM profesiones WHERE estatus = 1 ORDER BY profesion")
	return items, err
}

func (r *ProfesionRepository) ListAll() ([]model.Profesion, error) {
	var items []model.Profesion
	err := r.db.Select(&items, "SELECT id, profesion, sigla, estatus FROM profesiones ORDER BY profesion")
	return items, err
}

func (r *ProfesionRepository) FindByID(id int) (*model.Profesion, error) {
	var p model.Profesion
	err := r.db.Get(&p, "SELECT id, profesion, sigla, estatus FROM profesiones WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProfesionRepository) Create(p *model.Profesion) (int64, error) {
	result, err := r.db.Exec("INSERT INTO profesiones (profesion, sigla, estatus) VALUES (?, ?, ?)", p.Profesion, p.Sigla, p.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ProfesionRepository) Update(p *model.Profesion) error {
	_, err := r.db.Exec("UPDATE profesiones SET profesion = ?, sigla = ?, estatus = ? WHERE id = ?", p.Profesion, p.Sigla, p.Estatus, p.ID)
	return err
}

func (r *ProfesionRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE profesiones SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *ProfesionRepository) Search(search string, page, numRows int) ([]model.Profesion, int, error) {
	var total int
	err := r.db.Get(&total, "SELECT COUNT(*) FROM profesiones WHERE profesion LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * numRows
	var items []model.Profesion
	err = r.db.Select(&items,
		"SELECT id, profesion, sigla, estatus FROM profesiones WHERE profesion LIKE ? ORDER BY profesion LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	return items, total, err
}
