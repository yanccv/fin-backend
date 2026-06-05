package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type SessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

type ChamiloSessionWithCategory struct {
	model.ChamiloSession
	CategoryName *string `db:"category_name"`
}

func (r *SessionRepository) FindPublished(ctx context.Context) ([]model.ChamiloSession, error) {
	var sessions []model.ChamiloSession
	err := r.db.SelectContext(ctx, &sessions,
		`SELECT s.id, COALESCE(s.id_coach, 0) AS id_coach,
		        COALESCE(s.session_category_id, 0) AS session_category_id,
		        s.name, s.description, s.visibility,
		        s.display_start_date, s.display_end_date, s.access_start_date, s.access_end_date,
		        COALESCE(s.nbr_courses, 0) AS nbr_courses,
		        s.send_subscription_notification,
		        0.0 AS costo,
		        COALESCE(
		            (SELECT CONCAT('courses/', c2.directory, '/images/course_image.png')
		             FROM session_rel_course src2
		             JOIN course c2 ON c2.id = src2.c_id
		             WHERE src2.session_id = s.id
		             LIMIT 1),
		            ''
		        ) AS image
		 FROM session s
		 WHERE s.visibility > 0`)
	if err != nil {
		return nil, fmt.Errorf("listar sesiones publicadas: %w", err)
	}
	return sessions, nil
}

func (r *SessionRepository) FindPublishedWithCategory(ctx context.Context) ([]model.PublishedSession, error) {
	var rows []ChamiloSessionWithCategory
	err := r.db.SelectContext(ctx, &rows,
		`SELECT s.id, COALESCE(s.id_coach, 0) AS id_coach,
		        COALESCE(s.session_category_id, 0) AS session_category_id,
		        s.name, s.description, s.visibility,
		        s.display_start_date, s.display_end_date, s.access_start_date, s.access_end_date,
		        COALESCE(s.nbr_courses, 0) AS nbr_courses,
		        s.send_subscription_notification,
		        0.0 AS costo,
		        COALESCE(
		            (SELECT CONCAT('courses/', c2.directory, '/images/course_image.png')
		             FROM session_rel_course src2
		             JOIN course c2 ON c2.id = src2.c_id
		             WHERE src2.session_id = s.id
		             LIMIT 1),
		            ''
		        ) AS image,
		        sc.name AS category_name
		 FROM session s
		 LEFT JOIN session_category sc ON sc.id = s.session_category_id
		 WHERE s.visibility > 0
		 ORDER BY s.name`)
	if err != nil {
		return nil, fmt.Errorf("listar sesiones publicadas con categoria: %w", err)
	}

	result := make([]model.PublishedSession, 0, len(rows))
	for _, r := range rows {
		ps := model.PublishedSession{
			Session: r.ChamiloSession,
			User:    nil,
			URL:     nil,
			Courses: nil,
		}
		if r.CategoryName != nil {
			ps.Category = map[string]interface{}{
				"id":   r.ChamiloSession.SessionCategoryID,
				"name": *r.CategoryName,
			}
		}
		result = append(result, ps)
	}
	return result, nil
}

func (r *SessionRepository) FindCoursesBySessionID(ctx context.Context, sessionID int) ([]model.CourseInfo, error) {
	var courses []model.CourseInfo
	err := r.db.SelectContext(ctx, &courses, `
		SELECT c.id, c.title, c.code, COALESCE(c.description, '') AS description,
		       COALESCE(CAST(efv.value AS DECIMAL(10,2)), 0) AS costo,
		       'USD' AS moneda,
		       COALESCE(CONCAT('courses/', c.directory, '/images/course_image.png'), '') AS image
		FROM session_rel_course src
		JOIN course c ON c.id = src.c_id
		LEFT JOIN extra_field_values efv ON efv.item_id = c.id
		    AND efv.field_id = (SELECT id FROM extra_field WHERE variable = 'costo' LIMIT 1)
		WHERE src.session_id = ?`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("listar cursos de sesion: %w", err)
	}
	return courses, nil
}

func (r *SessionRepository) FindByIDs(ctx context.Context, ids []int) ([]model.ChamiloSession, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(
		`SELECT s.id, COALESCE(s.id_coach, 0) AS id_coach,
		        COALESCE(s.session_category_id, 0) AS session_category_id,
		        s.name, s.description, s.visibility,
		        s.display_start_date, s.display_end_date, s.access_start_date, s.access_end_date,
		        COALESCE(s.nbr_courses, 0) AS nbr_courses,
		        s.send_subscription_notification,
		        0.0 AS costo,
		        COALESCE(
		            (SELECT CONCAT('courses/', c2.directory, '/images/course_image.png')
		             FROM session_rel_course src2
		             JOIN course c2 ON c2.id = src2.c_id
		             WHERE src2.session_id = s.id
		             LIMIT 1),
		            ''
		        ) AS image
		 FROM session s
		 WHERE s.id IN (?)`, ids)
	if err != nil {
		return nil, fmt.Errorf("construir consulta de sesiones: %w", err)
	}
	query = r.db.Rebind(query)
	var sessions []model.ChamiloSession
	err = r.db.SelectContext(ctx, &sessions, query, args...)
	if err != nil {
		return nil, fmt.Errorf("buscar sesiones por ids: %w", err)
	}
	return sessions, nil
}
