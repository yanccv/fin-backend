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
		"INSERT INTO contactos (nombres, correo, telefono, mensaje, fregistro) VALUES (?, ?, ?, ?, NOW())",
		c.Nombres, c.Correo, c.Telefono, c.Mensaje)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
