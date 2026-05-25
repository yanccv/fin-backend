package repository

import (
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

func (r *CourseRepository) ListAll() ([]model.ChamiloCourse, error) {
	var courses []model.ChamiloCourse
	err := r.db.Select(&courses,
		"SELECT id, title, code, course_language, visibility FROM course ORDER BY title")
	return courses, err
}

func (r *CourseRepository) ListPublished() ([]model.ChamiloCourse, error) {
	var courses []model.ChamiloCourse
	err := r.db.Select(&courses,
		"SELECT id, title, code, course_language, visibility, description FROM course WHERE visibility > 0 ORDER BY title")
	return courses, err
}

func (r *CourseRepository) GetCourseCost(courseID int) (float64, error) {
	var value string
	err := r.db.Get(&value,
		`SELECT value FROM extra_field_values
		 WHERE item_id = ? AND field_id = (SELECT id FROM extra_field WHERE variable = 'costo' LIMIT 1)
		 LIMIT 1`, courseID)
	if err != nil {
		return 0, err
	}
	var cost float64
	_, scanErr := fmt.Sscanf(value, "%f", &cost)
	if scanErr != nil {
		return 0, scanErr
	}
	return cost, nil
}

func (r *CourseRepository) UpdateCoursePrice(courseID int, cost float64) error {
	_, err := r.db.Exec(
		`UPDATE extra_field_values SET value = ?
		 WHERE item_id = ? AND field_id = (SELECT id FROM extra_field WHERE variable = 'costo' LIMIT 1)`,
		fmt.Sprintf("%.2f", cost), courseID)
	return err
}
