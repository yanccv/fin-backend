package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ExperienciaRepository struct {
	db *sqlx.DB
}

func NewExperienciaRepository(db *sqlx.DB) *ExperienciaRepository {
	return &ExperienciaRepository{db: db}
}





func (r *ExperienciaRepository) FindByUser(ctx context.Context, userID int) ([]model.Experiencia, error) {
	var items []model.Experiencia
	err := r.db.SelectContext(ctx, &items, `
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
	if err != nil {
		return nil, fmt.Errorf("listar experiencias por usuario: %w", err)
	}
	return items, nil
}

func (r *ExperienciaRepository) Create(ctx context.Context, e *model.Experiencia) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO uexperiencia (idusuario, imagen, iniperiodo, finperiodo, empresa, ubicacion, experiencia, orden, estatus)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.IDUsuario, e.Imagen, e.IniPeriodo, e.FinPeriodo, e.Empresa, e.Ubicacion, e.Experiencia, e.Orden, e.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear experiencia: %w", err)
	}
	return result.LastInsertId()
}

func (r *ExperienciaRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE uexperiencia SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar experiencia: %w", err)
	}
	return nil
}

func (r *ExperienciaRepository) DeleteByUser(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM uexperiencia WHERE idusuario = ?", userID)
	if err != nil {
		return fmt.Errorf("eliminar experiencias por usuario: %w", err)
	}
	return nil
}
