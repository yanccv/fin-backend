package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type AasesoriaRepository struct {
	db *sqlx.DB
}

func NewAasesoriaRepository(db *sqlx.DB) *AasesoriaRepository {
	return &AasesoriaRepository{db: db}
}



func (r *AasesoriaRepository) FindActive(ctx context.Context) ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.SelectContext(ctx, &items, "SELECT id, area, estatus FROM aasesoria WHERE estatus = 1 ORDER BY area")
	if err != nil {
		return nil, fmt.Errorf("listar areas activas: %w", err)
	}
	return items, nil
}

func (r *AasesoriaRepository) FindAll(ctx context.Context) ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.SelectContext(ctx, &items, "SELECT id, area, estatus FROM aasesoria ORDER BY area")
	if err != nil {
		return nil, fmt.Errorf("listar areas: %w", err)
	}
	return items, nil
}



func (r *AasesoriaRepository) FindByID(ctx context.Context, id int) (*model.Aasesoria, error) {
	var a model.Aasesoria
	err := r.db.GetContext(ctx, &a, "SELECT id, area, estatus FROM aasesoria WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("area %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar area por id: %w", err)
	}
	return &a, nil
}

func (r *AasesoriaRepository) Create(ctx context.Context, a *model.Aasesoria) (int64, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO aasesoria (area, estatus) VALUES (?, ?)", a.Area, a.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear area: %w", err)
	}
	return result.LastInsertId()
}

func (r *AasesoriaRepository) Update(ctx context.Context, a *model.Aasesoria) error {
	_, err := r.db.ExecContext(ctx, "UPDATE aasesoria SET area = ?, estatus = ? WHERE id = ?", a.Area, a.Estatus, a.ID)
	if err != nil {
		return fmt.Errorf("actualizar area: %w", err)
	}
	return nil
}

func (r *AasesoriaRepository) FindAvailableByUser(ctx context.Context, userID int) ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.SelectContext(ctx, &items,
		`SELECT a.id, a.area, a.estatus
		 FROM aasesoria a
		 WHERE a.estatus = 1
		 AND a.id NOT IN (
		     SELECT au.idaasesoria FROM asesoria_usuario au WHERE au.idusuario = ?
		 )
		 ORDER BY a.area`, userID)
	if err != nil {
		return nil, fmt.Errorf("buscar areas disponibles por usuario: %w", err)
	}
	return items, nil
}

func (r *AasesoriaRepository) FindByUser(ctx context.Context, userID int) ([]model.Aasesoria, error) {
	var items []model.Aasesoria
	err := r.db.SelectContext(ctx, &items,
		`SELECT a.id, a.area, a.estatus
		 FROM aasesoria a
		 INNER JOIN asesoria_usuario au ON au.idaasesoria = a.id
		 WHERE au.idusuario = ? AND a.estatus = 1
		 ORDER BY a.area`, userID)
	if err != nil {
		return nil, fmt.Errorf("buscar areas por usuario: %w", err)
	}
	return items, nil
}



func (r *AasesoriaRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE aasesoria SET estatus = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar area: %w", err)
	}
	return nil
}

func (r *AasesoriaRepository) Search(ctx context.Context, search string, page, numRows int) ([]model.Aasesoria, int, error) {
	var total int
	err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM aasesoria WHERE area LIKE ?", "%"+search+"%")
	if err != nil {
		return nil, 0, fmt.Errorf("contar areas: %w", err)
	}
	offset := (page - 1) * numRows
	var items []model.Aasesoria
	err = r.db.SelectContext(ctx, &items,
		"SELECT id, area, estatus FROM aasesoria WHERE area LIKE ? ORDER BY area LIMIT ? OFFSET ?",
		"%"+search+"%", numRows, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("buscar areas: %w", err)
	}
	return items, total, nil
}
