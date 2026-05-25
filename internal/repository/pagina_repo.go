package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PaginaRepository struct {
	db *sqlx.DB
}

func NewPaginaRepository(db *sqlx.DB) *PaginaRepository {
	return &PaginaRepository{db: db}
}

func (r *PaginaRepository) ListAll() ([]model.Pagina, error) {
	var items []model.Pagina
	err := r.db.Select(&items, "SELECT id, pagina, estatus FROM paginas ORDER BY pagina")
	return items, err
}

func (r *PaginaRepository) ListActive() ([]model.Pagina, error) {
	var items []model.Pagina
	err := r.db.Select(&items, "SELECT id, pagina, estatus FROM paginas WHERE estatus = 1 ORDER BY pagina")
	return items, err
}

func (r *PaginaRepository) FindByID(id int) (*model.Pagina, error) {
	var p model.Pagina
	err := r.db.Get(&p, "SELECT id, pagina, estatus FROM paginas WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaginaRepository) Create(p *model.Pagina) (int64, error) {
	result, err := r.db.Exec("INSERT INTO paginas (pagina, estatus) VALUES (?, ?)", p.Pagina, p.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *PaginaRepository) Update(p *model.Pagina) error {
	_, err := r.db.Exec("UPDATE paginas SET pagina = ?, estatus = ? WHERE id = ?", p.Pagina, p.Estatus, p.ID)
	return err
}

func (r *PaginaRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE paginas SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *PaginaRepository) Search(search string, page, numRows int) ([]model.Pagina, int, error) {
	var total int
	err := r.db.Get(&total, "SELECT COUNT(*) FROM paginas WHERE pagina LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * numRows
	var items []model.Pagina
	err = r.db.Select(&items,
		"SELECT id, pagina, estatus FROM paginas WHERE pagina LIKE ? ORDER BY pagina LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	return items, total, err
}
