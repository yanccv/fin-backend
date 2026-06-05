package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicityTypeRepository struct {
	db *sqlx.DB
}

func NewPublicityTypeRepository(db *sqlx.DB) *PublicityTypeRepository {
	return &PublicityTypeRepository{db: db}
}



func (r *PublicityTypeRepository) FindActive(ctx context.Context) ([]model.Tpublicidad, error) {
	var items []model.Tpublicidad
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM tpublicidad WHERE estatus = 1 ORDER BY tpublicidad")
	if err != nil {
		return nil, fmt.Errorf("listar tipos de publicidad activos: %w", err)
	}
	return items, nil
}

func (r *PublicityTypeRepository) FindAll(ctx context.Context) ([]model.Tpublicidad, error) {
	var items []model.Tpublicidad
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM tpublicidad ORDER BY tpublicidad")
	if err != nil {
		return nil, fmt.Errorf("listar tipos de publicidad: %w", err)
	}
	return items, nil
}

func (r *PublicityTypeRepository) ListAllWithServicio(ctx context.Context) ([]model.TpublicidadWithServicio, error) {
	var items []model.TpublicidadWithServicio
	err := r.db.SelectContext(ctx, &items, `
		SELECT t.*, s.id AS `+"`servicio.id`"+`, s.servicio AS `+"`servicio.servicio`"+`
		FROM tpublicidad t
		JOIN servicios s ON s.id = t.idservicio
		ORDER BY t.tpublicidad`)
	if err != nil {
		return nil, fmt.Errorf("listar tipos de publicidad con servicio: %w", err)
	}
	return items, nil
}

func (r *PublicityTypeRepository) ListActiveWithServicio(ctx context.Context) ([]model.TpublicidadWithServicio, error) {
	var items []model.TpublicidadWithServicio
	err := r.db.SelectContext(ctx, &items, `
		SELECT t.*, s.id AS `+"`servicio.id`"+`, s.servicio AS `+"`servicio.servicio`"+`
		FROM tpublicidad t
		JOIN servicios s ON s.id = t.idservicio
		WHERE t.estatus = 1
		ORDER BY t.tpublicidad`)
	if err != nil {
		return nil, fmt.Errorf("listar tipos de publicidad activos con servicio: %w", err)
	}
	return items, nil
}

func (r *PublicityTypeRepository) FindByIDWithServicio(ctx context.Context, id int) (*model.TpublicidadWithServicio, error) {
	var item model.TpublicidadWithServicio
	err := r.db.GetContext(ctx, &item, `
		SELECT t.*, s.id AS `+"`servicio.id`"+`, s.servicio AS `+"`servicio.servicio`"+`
		FROM tpublicidad t
		JOIN servicios s ON s.id = t.idservicio
		WHERE t.id = ?`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tipo de publicidad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar tipo de publicidad por id con servicio: %w", err)
	}
	return &item, nil
}

func (r *PublicityTypeRepository) FindByID(ctx context.Context, id int) (*model.Tpublicidad, error) {
	var item model.Tpublicidad
	err := r.db.GetContext(ctx, &item, "SELECT * FROM tpublicidad WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tipo de publicidad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar tipo de publicidad por id: %w", err)
	}
	return &item, nil
}

func (r *PublicityTypeRepository) Create(ctx context.Context, t *model.Tpublicidad) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO tpublicidad (tpublicidad, maxfiles, maxwidth, maxweightmb, maxheight, estatus, idservicio) VALUES (?, ?, ?, ?, ?, ?, ?)",
		t.Tpublicidad, t.MaxFiles, t.MaxWidth, t.MaxWeightMB, t.MaxHeight, t.Estatus, t.IDServicio)
	if err != nil {
		return 0, fmt.Errorf("crear tipo de publicidad: %w", err)
	}
	return result.LastInsertId()
}

func (r *PublicityTypeRepository) Update(ctx context.Context, t *model.Tpublicidad) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE tpublicidad SET tpublicidad=?, maxfiles=?, maxwidth=?, maxweightmb=?, maxheight=?, estatus=?, idservicio=? WHERE id=?",
		t.Tpublicidad, t.MaxFiles, t.MaxWidth, t.MaxWeightMB, t.MaxHeight, t.Estatus, t.IDServicio, t.ID)
	if err != nil {
		return fmt.Errorf("actualizar tipo de publicidad: %w", err)
	}
	return nil
}

func (r *PublicityTypeRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE tpublicidad SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar tipo de publicidad: %w", err)
	}
	return nil
}
