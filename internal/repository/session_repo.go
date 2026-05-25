package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type SessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) FindPublished() ([]model.ChamiloSession, error) {
	var sessions []model.ChamiloSession
	err := r.db.Select(&sessions,
		`SELECT id, COALESCE(id_coach, 0) AS id_coach,
		        COALESCE(session_category_id, 0) AS session_category_id,
		        name, description, visibility,
		        display_start_date, display_end_date, access_start_date, access_end_date,
		        COALESCE(nbr_courses, 0) AS nbr_courses,
		        send_subscription_notification
		 FROM session WHERE visibility > 0`)
	return sessions, err
}

func (r *SessionRepository) FindByIDs(ids []int) ([]model.ChamiloSession, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(
		`SELECT id, COALESCE(id_coach, 0) AS id_coach,
		        COALESCE(session_category_id, 0) AS session_category_id,
		        name, description, visibility,
		        display_start_date, display_end_date, access_start_date, access_end_date,
		        COALESCE(nbr_courses, 0) AS nbr_courses,
		        send_subscription_notification
		 FROM session WHERE id IN (?)`, ids)
	if err != nil {
		return nil, err
	}
	query = r.db.Rebind(query)
	var sessions []model.ChamiloSession
	err = r.db.Select(&sessions, query, args...)
	return sessions, err
}
