package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type FormacionRepository struct {
	db *sqlx.DB
}

func NewFormacionRepository(db *sqlx.DB) *FormacionRepository {
	return &FormacionRepository{db: db}
}

func (r *FormacionRepository) ListByUser(userID int) ([]model.Formacion, error) {
	var items []model.Formacion
	err := r.db.Select(&items, `
		SELECT
			id,
			COALESCE(idusuario, 0) AS idusuario,
			COALESCE(iniperiodo, '') AS iniperiodo,
			COALESCE(finperiodo, '') AS finperiodo,
			institucion,
			titulo,
			tipo,
			estatus
		FROM formacion
		WHERE idusuario = ? AND estatus = 1
		ORDER BY iniperiodo DESC`, userID)
	return items, err
}

func (r *FormacionRepository) Create(f *model.Formacion) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO formacion (idusuario, iniperiodo, finperiodo, institucion, titulo, tipo, orden, estatus)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.IDUsuario, f.IniPeriodo, f.FinPeriodo, f.Institucion, f.Titulo, f.Tipo, 0, f.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *FormacionRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE formacion SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *FormacionRepository) DeleteByUser(userID int) error {
	_, err := r.db.Exec("DELETE FROM formacion WHERE idusuario = ?", userID)
	return err
}
