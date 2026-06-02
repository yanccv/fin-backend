package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type AasesoriaRepository struct {
	db *sqlx.DB
}

func NewAasesoriaRepository(db *sqlx.DB) *AasesoriaRepository {
	return &AasesoriaRepository{db: db}
}

func (r *AasesoriaRepository) ListActive() ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.Select(&items, "SELECT id, area, estatus FROM aasesoria WHERE estatus = 1 ORDER BY area")
	return items, err
}

func (r *AasesoriaRepository) ListAll() ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.Select(&items, "SELECT id, area, estatus FROM aasesoria ORDER BY area")
	return items, err
}

func (r *AasesoriaRepository) FindByID(id int) (*model.Aasesoria, error) {
	var a model.Aasesoria
	err := r.db.Get(&a, "SELECT id, area, estatus FROM aasesoria WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AasesoriaRepository) Create(a *model.Aasesoria) (int64, error) {
	result, err := r.db.Exec("INSERT INTO aasesoria (area, estatus) VALUES (?, ?)", a.Area, a.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *AasesoriaRepository) Update(a *model.Aasesoria) error {
	_, err := r.db.Exec("UPDATE aasesoria SET area = ?, estatus = ? WHERE id = ?", a.Area, a.Estatus, a.ID)
	return err
}

func (r *AasesoriaRepository) FindAvailableByUser(userID int) ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.Select(&items,
		`SELECT a.id, a.area, a.estatus
		 FROM aasesoria a
		 WHERE a.estatus = 1
		 AND a.id NOT IN (
		     SELECT au.idaasesoria FROM asesoria_usuario au WHERE au.idusuario = ?
		 )
		 ORDER BY a.area`, userID)
	return items, err
}

func (r *AasesoriaRepository) FindByUser(userID int) ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.Select(&items,
		`SELECT a.id, a.area, a.estatus
		 FROM aasesoria a
		 INNER JOIN asesoria_usuario au ON au.idaasesoria = a.id
		 WHERE au.idusuario = ? AND a.estatus = 1
		 ORDER BY a.area`, userID)
	return items, err
}

func (r *AasesoriaRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE aasesoria SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *AasesoriaRepository) Search(search string, page, numRows int) ([]model.Aasesoria, int, error) {
	var total int
	err := r.db.Get(&total, "SELECT COUNT(*) FROM aasesoria WHERE area LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * numRows
	var items []model.Aasesoria
	err = r.db.Select(&items,
		"SELECT id, area, estatus FROM aasesoria WHERE area LIKE ? ORDER BY area LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	return items, total, err
}
