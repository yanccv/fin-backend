package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ContactoRepository struct {
	db *sqlx.DB
}

func NewContactoRepository(db *sqlx.DB) *ContactoRepository {
	return &ContactoRepository{db: db}
}

func (r *ContactoRepository) Create(c *model.Contacto) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO contactos (nombre, correo, phone, mensaje, send_at) VALUES (?, ?, ?, ?, NOW())",
		c.Nombre, c.Correo, c.Phone, c.Mensaje)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
