package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicityPriceRepository struct {
	db *sqlx.DB
}

func NewPublicityPriceRepository(db *sqlx.DB) *PublicityPriceRepository {
	return &PublicityPriceRepository{db: db}
}





func (r *PublicityPriceRepository) FindActive(ctx context.Context) ([]model.Ppublicidad, error) {
	var items []model.Ppublicidad
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM ppublicidad WHERE estatus = 1 ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar precios de publicidad activos: %w", err)
	}
	return items, nil
}

func (r *PublicityPriceRepository) ListActiveFormatted(ctx context.Context) ([]model.PublicidadPrecioFormateado, error) {
	var items []model.PublicidadPrecioFormateado
	err := r.db.SelectContext(ctx, &items, `
		SELECT
			p.id,
			CONCAT(t.tpublicidad, ' / ', p.dias, ' días / $', p.monto) AS descripcion,
			p.dias,
			p.monto,
			t.maxfiles,
			t.maxweightmb,
			t.maxwidth,
			t.maxheight
		FROM ppublicidad p
		JOIN tpublicidad t ON t.id = p.idtpublicidad
		WHERE p.estatus = 1
		ORDER BY t.tpublicidad, p.dias`)
	if err != nil {
		return nil, fmt.Errorf("listar precios de publicidad formateados: %w", err)
	}
	return items, nil
}

func (r *PublicityPriceRepository) FindFormattedByID(ctx context.Context, id int) (*model.PublicidadPrecioFormateado, error) {
	var item model.PublicidadPrecioFormateado
	err := r.db.GetContext(ctx, &item, `
		SELECT
			p.id,
			CONCAT(t.tpublicidad, ' / ', p.dias, ' días / $', p.monto) AS descripcion,
			p.dias,
			p.monto,
			t.maxfiles,
			t.maxweightmb,
			t.maxwidth,
			t.maxheight
		FROM ppublicidad p
		JOIN tpublicidad t ON t.id = p.idtpublicidad
		WHERE p.id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("precio de publicidad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar precio de publicidad por id: %w", err)
	}
	return &item, nil
}

func (r *PublicityPriceRepository) FindAll(ctx context.Context) ([]model.Ppublicidad, error) {
	var items []model.Ppublicidad
	err := r.db.SelectContext(ctx, &items, "SELECT * FROM ppublicidad ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar precios de publicidad: %w", err)
	}
	return items, nil
}



func (r *PublicityPriceRepository) FindByID(ctx context.Context, id int) (*model.Ppublicidad, error) {
	var item model.Ppublicidad
	err := r.db.GetContext(ctx, &item, "SELECT * FROM ppublicidad WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("precio de publicidad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar precio de publicidad por id: %w", err)
	}
	return &item, nil
}

func (r *PublicityPriceRepository) Create(ctx context.Context, p *model.Ppublicidad) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id,
		"INSERT INTO ppublicidad (dias, monto, estatus, idusuario, idpseccion, idtpublicidad) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		p.Dias, p.Monto, p.Estatus, p.IDUsuario, p.IDPseccion, p.IDTpublicidad)
	if err != nil {
		return 0, fmt.Errorf("crear precio de publicidad: %w", err)
	}
	return id, nil
}

func (r *PublicityPriceRepository) Update(ctx context.Context, p *model.Ppublicidad) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ppublicidad SET dias=$1, monto=$2, estatus=$3, idusuario=$4, idpseccion=$5, idtpublicidad=$6 WHERE id=$7",
		p.Dias, p.Monto, p.Estatus, p.IDUsuario, p.IDPseccion, p.IDTpublicidad, p.ID)
	if err != nil {
		return fmt.Errorf("actualizar precio de publicidad: %w", err)
	}
	return nil
}

func (r *PublicityPriceRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE ppublicidad SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar precio de publicidad: %w", err)
	}
	return nil
}
