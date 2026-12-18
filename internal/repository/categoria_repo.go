package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type CategoriaRepository struct {
	db *sqlx.DB
}

func NewCategoriaRepository(db *sqlx.DB) *CategoriaRepository {
	return &CategoriaRepository{db: db}
}

func (r *CategoriaRepository) FindActive(ctx context.Context) ([]model.Categoria, error) {
	var cats []model.Categoria
	err := r.db.SelectContext(ctx, &cats, "SELECT * FROM categorias WHERE estatus = 1 ORDER BY categoria")
	if err != nil {
		return nil, fmt.Errorf("listar categorias activas: %w", err)
	}
	return cats, nil
}

func (r *CategoriaRepository) FindAll(ctx context.Context) ([]model.Categoria, error) {
	var cats []model.Categoria
	err := r.db.SelectContext(ctx, &cats, "SELECT * FROM categorias ORDER BY categoria")
	if err != nil {
		return nil, fmt.Errorf("listar categorias: %w", err)
	}
	return cats, nil
}

func (r *CategoriaRepository) FindByID(ctx context.Context, id int) (*model.Categoria, error) {
	var c model.Categoria
	err := r.db.GetContext(ctx, &c, "SELECT * FROM categorias WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("categoria %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar categoria por id: %w", err)
	}
	return &c, nil
}

func (r *CategoriaRepository) FindByNombre(ctx context.Context, nombre string) (*model.Categoria, error) {
	var c model.Categoria
	err := r.db.GetContext(ctx, &c, "SELECT * FROM categorias WHERE categoria = $1", nombre)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("categoria %s: %w", nombre, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar categoria por nombre: %w", err)
	}
	return &c, nil
}

func (r *CategoriaRepository) Create(ctx context.Context, c *model.Categoria) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id, "INSERT INTO categorias (categoria, estatus) VALUES ($1, $2) RETURNING id", c.Nombre, c.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear categoria: %w", err)
	}
	return id, nil
}

func (r *CategoriaRepository) Update(ctx context.Context, c *model.Categoria) error {
	_, err := r.db.ExecContext(ctx, "UPDATE categorias SET categoria = $1, estatus = $2 WHERE id = $3", c.Nombre, c.Estatus, c.ID)
	if err != nil {
		return fmt.Errorf("actualizar categoria: %w", err)
	}
	return nil
}





func (r *CategoriaRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE categorias SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar categoria: %w", err)
	}
	return nil
}


