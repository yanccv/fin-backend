package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type ContactoRepository struct {
	db *sqlx.DB
}

func NewContactoRepository(db *sqlx.DB) *ContactoRepository {
	return &ContactoRepository{db: db}
}

func (r *ContactoRepository) Create(ctx context.Context, c *model.Contacto) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id,
		"INSERT INTO contactos (nombre, correo, phone, mensaje, send_at) VALUES ($1, $2, $3, $4, NOW()) RETURNING id",
		c.Nombre, c.Correo, c.Phone, c.Mensaje)
	if err != nil {
		return 0, fmt.Errorf("crear contacto: %w", err)
	}
	return id, nil
}
