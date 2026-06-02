package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ExperienciaRepository struct {
	db *sqlx.DB
}

func NewExperienciaRepository(db *sqlx.DB) *ExperienciaRepository {
	return &ExperienciaRepository{db: db}
}

func (r *ExperienciaRepository) ListByUser(userID int) ([]model.Experiencia, error) {
	var items []model.Experiencia
	err := r.db.Select(&items, `
		SELECT
			id,
			COALESCE(idusuario, 0) AS idusuario,
			COALESCE(imagen, '') AS imagen,
			COALESCE(iniperiodo, '') AS iniperiodo,
			COALESCE(finperiodo, '') AS finperiodo,
			empresa,
			ubicacion,
			experiencia,
			COALESCE(orden, 0) AS orden,
			COALESCE(estatus, 0) AS estatus
		FROM uexperiencia
		WHERE idusuario = ? AND estatus = 1
		ORDER BY orden ASC, iniperiodo DESC`, userID)
	return items, err
}

func (r *ExperienciaRepository) Create(e *model.Experiencia) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO uexperiencia (idusuario, imagen, iniperiodo, finperiodo, empresa, ubicacion, experiencia, orden, estatus)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.IDUsuario, e.Imagen, e.IniPeriodo, e.FinPeriodo, e.Empresa, e.Ubicacion, e.Experiencia, e.Orden, e.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ExperienciaRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE uexperiencia SET estatus = 0 WHERE id = ?", id)
	return err
}

func (r *ExperienciaRepository) DeleteByUser(userID int) error {
	_, err := r.db.Exec("DELETE FROM uexperiencia WHERE idusuario = ?", userID)
	return err
}
