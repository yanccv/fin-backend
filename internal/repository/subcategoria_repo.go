package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type SubcategoriaRepository struct {
	db *sqlx.DB
}

func NewSubcategoriaRepository(db *sqlx.DB) *SubcategoriaRepository {
	return &SubcategoriaRepository{db: db}
}

func (r *SubcategoriaRepository) FindActive(ctx context.Context) ([]model.Subcategoria, error) {
	var subs []model.Subcategoria
	err := r.db.SelectContext(ctx, &subs, "SELECT * FROM subcategorias WHERE estatus = 1 ORDER BY subcategoria")
	if err != nil {
		return nil, fmt.Errorf("listar subcategorias activas: %w", err)
	}
	return subs, nil
}

func (r *SubcategoriaRepository) FindAll(ctx context.Context) ([]model.Subcategoria, error) {
	var subs []model.Subcategoria
	err := r.db.SelectContext(ctx, &subs, "SELECT * FROM subcategorias ORDER BY subcategoria")
	if err != nil {
		return nil, fmt.Errorf("listar subcategorias: %w", err)
	}
	return subs, nil
}

func (r *SubcategoriaRepository) FindByCategoria(ctx context.Context, categoriaID int) ([]model.Subcategoria, error) {
	var subs []model.Subcategoria
	err := r.db.SelectContext(ctx, &subs, "SELECT * FROM subcategorias WHERE idcategoria = $1 AND estatus = 1 ORDER BY subcategoria", categoriaID)
	if err != nil {
		return nil, fmt.Errorf("buscar subcategorias por categoria: %w", err)
	}
	return subs, nil
}

func (r *SubcategoriaRepository) FindByID(ctx context.Context, id int) (*model.Subcategoria, error) {
	var s model.Subcategoria
	err := r.db.GetContext(ctx, &s, "SELECT * FROM subcategorias WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("subcategoria %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar subcategoria por id: %w", err)
	}
	return &s, nil
}

func (r *SubcategoriaRepository) Create(ctx context.Context, s *model.Subcategoria) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id, "INSERT INTO subcategorias (subcategoria, idcategoria, estatus) VALUES ($1, $2, $3) RETURNING id", s.Subcategoria, s.IDCategoria, s.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear subcategoria: %w", err)
	}
	return id, nil
}

func (r *SubcategoriaRepository) Update(ctx context.Context, s *model.Subcategoria) error {
	_, err := r.db.ExecContext(ctx, "UPDATE subcategorias SET subcategoria = $1, idcategoria = $2, estatus = $3 WHERE id = $4", s.Subcategoria, s.IDCategoria, s.Estatus, s.ID)
	if err != nil {
		return fmt.Errorf("actualizar subcategoria: %w", err)
	}
	return nil
}

func (r *SubcategoriaRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE subcategorias SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar subcategoria: %w", err)
	}
	return nil
}
