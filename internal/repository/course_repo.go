package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type CourseRepository struct {
	db *sqlx.DB
}

func NewCourseRepository(db *sqlx.DB) *CourseRepository {
	return &CourseRepository{db: db}
}

func (r *CourseRepository) FindAll(ctx context.Context) ([]model.ChamiloCourse, error) {
	var courses []model.ChamiloCourse
	err := r.db.SelectContext(ctx, &courses,
		"SELECT id, title, code, course_language, visibility FROM course ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("listar cursos: %w", err)
	}
	return courses, nil
}



func (r *CourseRepository) ListPublished(ctx context.Context) ([]model.ChamiloCourse, error) {
	var courses []model.ChamiloCourse
	err := r.db.SelectContext(ctx, &courses,
		"SELECT id, title, code, course_language, visibility, description FROM course WHERE visibility > 0 ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("listar cursos publicados: %w", err)
	}
	return courses, nil
}

func (r *CourseRepository) GetCourseCost(ctx context.Context, courseID int) (float64, error) {
	var value string
	err := r.db.GetContext(ctx, &value,
		`SELECT value FROM extra_field_values
		 WHERE item_id = ? AND field_id = (SELECT id FROM extra_field WHERE variable = 'costo' LIMIT 1)
		 LIMIT 1`, courseID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("course %d: %w", courseID, ErrNotFound)
		}
		return 0, fmt.Errorf("obtener costo de curso: %w", err)
	}
	var cost float64
	_, scanErr := fmt.Sscanf(value, "%f", &cost)
	if scanErr != nil {
		return 0, fmt.Errorf("escanear costo de curso: %w", scanErr)
	}
	return cost, nil
}

func (r *CourseRepository) UpdateCoursePrice(ctx context.Context, courseID int, cost float64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE extra_field_values SET value = ?
		 WHERE item_id = ? AND field_id = (SELECT id FROM extra_field WHERE variable = 'costo' LIMIT 1)`,
		fmt.Sprintf("%.2f", cost), courseID)
	if err != nil {
		return fmt.Errorf("actualizar precio de curso: %w", err)
	}
	return nil
}
