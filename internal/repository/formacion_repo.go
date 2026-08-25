package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type FormacionRepository struct {
	db *sqlx.DB
}

func NewFormacionRepository(db *sqlx.DB) *FormacionRepository {
	return &FormacionRepository{db: db}
}

func (r *FormacionRepository) FindByUser(ctx context.Context, userID int) ([]model.Formacion, error) {
	var items []model.Formacion
	err := r.db.SelectContext(ctx, &items, `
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
		WHERE idusuario = $1 AND estatus = 1
		ORDER BY iniperiodo DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar formacion por usuario: %w", err)
	}
	return items, nil
}



func (r *FormacionRepository) Create(ctx context.Context, f *model.Formacion) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id,
		`INSERT INTO formacion (idusuario, iniperiodo, finperiodo, institucion, titulo, tipo, orden, estatus)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		f.IDUsuario, f.IniPeriodo, f.FinPeriodo, f.Institucion, f.Titulo, f.Tipo, 0, f.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear formacion: %w", err)
	}
	return id, nil
}



func (r *FormacionRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE formacion SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar formacion: %w", err)
	}
	return nil
}

func (r *FormacionRepository) DeleteByUser(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM formacion WHERE idusuario = $1", userID)
	if err != nil {
		return fmt.Errorf("eliminar formacion por usuario: %w", err)
	}
	return nil
}
