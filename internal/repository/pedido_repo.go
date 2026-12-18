package repository

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PedidoRepository struct {
	db *sqlx.DB
}

func NewPedidoRepository(db *sqlx.DB) *PedidoRepository {
	return &PedidoRepository{db: db}
}

func (r *PedidoRepository) Create(ctx context.Context, p *model.Pedido) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id,
		"INSERT INTO pedidos (idusuario, idservicio, iddservicio, cantidad, monto, estatus) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		p.IDUsuario, p.IDServicio, p.IDDServicio, p.Cantidad, p.Monto, p.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear pedido: %w", err)
	}
	return id, nil
}

func (r *PedidoRepository) UpdateStatus(ctx context.Context, id int, status int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE pedidos SET estatus = $1 WHERE id = $2", status, id)
	if err != nil {
		return fmt.Errorf("actualizar estado de pedido: %w", err)
	}
	return nil
}
