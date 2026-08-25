package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicidadRepository struct {
	db *sqlx.DB
}

func NewPublicidadRepository(db *sqlx.DB) *PublicidadRepository {
	return &PublicidadRepository{db: db}
}

var publicidadColumns = `
	id,
	COALESCE(titulo, '') AS titulo,
	COALESCE(subtitulo, '') AS subtitulo,
	COALESCE(info, '') AS info,
	COALESCE(imagen, '') AS imagen,
	COALESCE(link, '') AS link,
	COALESCE(contacto, '') AS contacto,
	fregistro,
	factivo,
	dias,
	estatus,
	COALESCE(idsubcategoria, 0) AS idsubcategoria,
	idppublicidad,
	idusuario
`





func (r *PublicidadRepository) FindAll(ctx context.Context) ([]model.Publicidad, error) {
	var ads []model.Publicidad
	err := r.db.SelectContext(ctx, &ads, "SELECT"+publicidadColumns+"FROM publicidad ORDER BY fregistro DESC")
	if err != nil {
		return nil, fmt.Errorf("listar publicidad: %w", err)
	}
	return ads, nil
}

func (r *PublicidadRepository) FindActive(ctx context.Context) ([]model.Publicidad, error) {
	var ads []model.Publicidad
	err := r.db.SelectContext(ctx, &ads, "SELECT"+publicidadColumns+"FROM publicidad WHERE estatus = 1 ORDER BY fregistro DESC")
	if err != nil {
		return nil, fmt.Errorf("listar publicidad activa: %w", err)
	}
	return ads, nil
}



func (r *PublicidadRepository) FindByUser(ctx context.Context, userID int, onlyMine bool) ([]model.Publicidad, error) {
	var ads []model.Publicidad
	if onlyMine {
		err := r.db.SelectContext(ctx, &ads, "SELECT"+publicidadColumns+"FROM publicidad WHERE idusuario = $1 ORDER BY fregistro DESC", userID)
		if err != nil {
			return nil, fmt.Errorf("listar publicidad por usuario: %w", err)
		}
		return ads, nil
	}
	return r.FindAll(ctx)
}



func (r *PublicidadRepository) FindByID(ctx context.Context, id int) (*model.Publicidad, error) {
	var ad model.Publicidad
	err := r.db.GetContext(ctx, &ad, "SELECT"+publicidadColumns+"FROM publicidad WHERE id = $1", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("publicidad %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("buscar publicidad por id: %w", err)
	}
	return &ad, nil
}

func (r *PublicidadRepository) Create(ctx context.Context, ad *model.Publicidad) (int64, error) {
	var id int64
	err := r.db.GetContext(ctx, &id, `
		INSERT INTO publicidad (titulo, subtitulo, info, link, contacto, dias, estatus, idsubcategoria, idppublicidad, idusuario, fregistro)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8,0), $9, $10, NOW()) RETURNING id`,
		ad.Titulo, ad.Subtitulo, ad.Info, ad.Link, ad.Contacto, ad.Dias, ad.Estatus, ad.IDSubcategoria, ad.IDPpublicidad, ad.IDUsuario)
	if err != nil {
		return 0, fmt.Errorf("crear publicidad: %w", err)
	}
	return id, nil
}

func (r *PublicidadRepository) Update(ctx context.Context, ad *model.Publicidad) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE publicidad SET titulo=$1, subtitulo=$2, info=$3, link=$4, contacto=$5, dias=$6, estatus=$7, idsubcategoria=NULLIF($8,0), idppublicidad=$9
		WHERE id=$10`,
		ad.Titulo, ad.Subtitulo, ad.Info, ad.Link, ad.Contacto, ad.Dias, ad.Estatus, ad.IDSubcategoria, ad.IDPpublicidad, ad.ID)
	if err != nil {
		return fmt.Errorf("actualizar publicidad: %w", err)
	}
	return nil
}

func (r *PublicidadRepository) UpdateImage(ctx context.Context, id int, imagen string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE publicidad SET imagen = $1 WHERE id = $2", imagen, id)
	if err != nil {
		return fmt.Errorf("actualizar imagen de publicidad: %w", err)
	}
	return nil
}

func (r *PublicidadRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "UPDATE publicidad SET estatus = 0 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("eliminar publicidad: %w", err)
	}
	return nil
}

type SearchResult struct {
	Ads        []model.Publicidad `json:"ads"`
	Total      int                `json:"total"`
	TotalPages int                `json:"totalPages"`
}

type AdUploadConstraints struct {
	MaxFiles    int `db:"maxfiles"`
	MaxWidth    int `db:"maxwidth"`
	MaxHeight   int `db:"maxheight"`
	MaxWeightMB int `db:"maxweightmb"`
}

func (r *PublicidadRepository) GetUploadConstraints(ctx context.Context, adID int) (*AdUploadConstraints, error) {
	var c AdUploadConstraints
	err := r.db.GetContext(ctx, &c, `
		SELECT t.maxfiles, t.maxwidth, t.maxheight, t.maxweightmb
		FROM publicidad a
		JOIN ppublicidad p ON p.id = a.idppublicidad
		JOIN tpublicidad t ON t.id = p.idtpublicidad
		WHERE a.id = $1`, adID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("restricciones de publicidad %d: %w", adID, ErrNotFound)
		}
		return nil, fmt.Errorf("obtener restricciones de publicidad: %w", err)
	}
	return &c, nil
}

func (r *PublicidadRepository) Search(ctx context.Context, page, numRows int, searchPhrase string) (*SearchResult, error) {
	if page < 1 {
		page = 1
	}
	if numRows < 1 {
		numRows = 10
	}

	offset := (page - 1) * numRows

	countQuery := "SELECT COUNT(*) FROM publicidad WHERE 1=1"
	dataQuery := "SELECT" + publicidadColumns + "FROM publicidad WHERE 1=1"
	var args []interface{}

	if strings.TrimSpace(searchPhrase) != "" {
		like := fmt.Sprintf("%%%s%%", searchPhrase)
		filter := " AND (titulo LIKE $1 OR subtitulo LIKE $2 OR info LIKE $3)"
		countQuery += filter
		dataQuery += filter
		args = append(args, like, like, like)
	}

	dataQuery += fmt.Sprintf(" ORDER BY fregistro DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	argsData := append(args, numRows, offset)

	var total int
	err := r.db.GetContext(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("contar publicidad: %w", err)
	}

	var ads []model.Publicidad
	err = r.db.SelectContext(ctx, &ads, dataQuery, argsData...)
	if err != nil {
		return nil, fmt.Errorf("buscar publicidad: %w", err)
	}

	totalPages := (total + numRows - 1) / numRows
	return &SearchResult{Ads: ads, Total: total, TotalPages: totalPages}, nil
}
