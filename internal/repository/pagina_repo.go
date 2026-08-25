package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PaginaRepository struct {
	db *sqlx.DB
}

func NewPaginaRepository(db *sqlx.DB) *PaginaRepository {
	return &PaginaRepository{db: db}
}

func (r *PaginaRepository) FindAll(ctx context.Context) ([]model.Pagina, error) {
	var items []model.Pagina
	err := r.db.SelectContext(ctx, &items, "SELECT id, pagina, estatus FROM paginas ORDER BY pagina")
	if err != nil {
		return nil, fmt.Errorf("listar paginas: %w", err)
	}
	return items, nil
}



func (r *PaginaRepository) FindActive(ctx context.Context) ([]model.Pagina, error) {
	var items []model.Pagina
	err := r.db.SelectContext(ctx, &items, "SELECT id, pagina, estatus FROM paginas WHERE estatus = 1 ORDER BY pagina")
	if err != nil {
		return nil, fmt.Errorf("listar paginas activas: %w", err)
	}
	return items, nil
}

func (r *PaginaRepository) FindByID(ctx context.Context, id int) (*model.Pagina, error) {
	var p model.Pagina
	err := r.db.GetContext(ctx, &p, "SELECT id, pagina, estatus FROM paginas WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("pagina %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar pagina por id: %w", err)
	}
	return &p, nil
}

func (r *PaginaRepository) Create(ctx context.Context, p *model.Pagina) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id, "INSERT INTO paginas (pagina, estatus) VALUES ($1, $2) RETURNING id", p.Pagina, p.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear pagina: %w", err)
	}
	return id, nil
}

func (r *PaginaRepository) Update(ctx context.Context, p *model.Pagina) error {
	_, err := r.db.ExecContext(ctx, "UPDATE paginas SET pagina = $1, estatus = $2 WHERE id = $3", p.Pagina, p.Estatus, p.ID)
	if err != nil {
		return fmt.Errorf("actualizar pagina: %w", err)
	}
	return nil
}

func (r *PaginaRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE paginas SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar pagina: %w", err)
	}
	return nil
}



func (r *PaginaRepository) Search(ctx context.Context, search string, page, numRows int) ([]model.Pagina, int, error) {
	var total int
	err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM paginas WHERE pagina LIKE $1", "%"+search+"%")
	if err != nil {
		return nil, 0, fmt.Errorf("contar paginas: %w", err)
	}

	offset := (page - 1) * numRows
	var items []model.Pagina
	err = r.db.SelectContext(ctx, &items,
		"SELECT id, pagina, estatus FROM paginas WHERE pagina LIKE $1 ORDER BY pagina LIMIT $2 OFFSET $3",
		"%"+search+"%", numRows, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("buscar paginas: %w", err)
	}
	return items, total, nil
}
