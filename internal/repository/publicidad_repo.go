package repository

import (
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

func (r *PublicidadRepository) ListAll() ([]model.Publicidad, error) {
	var ads []model.Publicidad
	err := r.db.Select(&ads, "SELECT"+publicidadColumns+"FROM publicidad ORDER BY fregistro DESC")
	return ads, err
}

func (r *PublicidadRepository) ListActive() ([]model.Publicidad, error) {
	var ads []model.Publicidad
	err := r.db.Select(&ads, "SELECT"+publicidadColumns+"FROM publicidad WHERE estatus = 1 ORDER BY fregistro DESC")
	return ads, err
}

func (r *PublicidadRepository) ListByUser(userID int, onlyMine bool) ([]model.Publicidad, error) {
	var ads []model.Publicidad
	if onlyMine {
		err := r.db.Select(&ads, "SELECT"+publicidadColumns+"FROM publicidad WHERE idusuario = ? ORDER BY fregistro DESC", userID)
		return ads, err
	}
	return r.ListAll()
}

func (r *PublicidadRepository) FindByID(id int) (*model.Publicidad, error) {
	var ad model.Publicidad
	err := r.db.Get(&ad, "SELECT"+publicidadColumns+"FROM publicidad WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &ad, nil
}

func (r *PublicidadRepository) Create(ad *model.Publicidad) (int64, error) {
	result, err := r.db.Exec(`
		INSERT INTO publicidad (titulo, subtitulo, info, link, contacto, dias, estatus, idsubcategoria, idppublicidad, idusuario, fregistro)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?,0), ?, ?, NOW())`,
		ad.Titulo, ad.Subtitulo, ad.Info, ad.Link, ad.Contacto, ad.Dias, ad.Estatus, ad.IDSubcategoria, ad.IDPpublicidad, ad.IDUsuario)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *PublicidadRepository) Update(ad *model.Publicidad) error {
	_, err := r.db.Exec(`
		UPDATE publicidad SET titulo=?, subtitulo=?, info=?, link=?, contacto=?, dias=?, estatus=?, idsubcategoria=NULLIF(?,0), idppublicidad=?
		WHERE id=?`,
		ad.Titulo, ad.Subtitulo, ad.Info, ad.Link, ad.Contacto, ad.Dias, ad.Estatus, ad.IDSubcategoria, ad.IDPpublicidad, ad.ID)
	return err
}

func (r *PublicidadRepository) UpdateImage(id int, imagen string) error {
	_, err := r.db.Exec("UPDATE publicidad SET imagen = ? WHERE id = ?", imagen, id)
	return err
}

func (r *PublicidadRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE publicidad SET estatus = 0 WHERE id = ?", id)
	return err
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

func (r *PublicidadRepository) GetUploadConstraints(adID int) (*AdUploadConstraints, error) {
	var c AdUploadConstraints
	err := r.db.Get(&c, `
		SELECT t.maxfiles, t.maxwidth, t.maxheight, t.maxweightmb
		FROM publicidad a
		JOIN ppublicidad p ON p.id = a.idppublicidad
		JOIN tpublicidad t ON t.id = p.idtpublicidad
		WHERE a.id = ?`, adID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PublicidadRepository) Search(page, numRows int, searchPhrase string) (*SearchResult, error) {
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
		filter := " AND (titulo LIKE ? OR subtitulo LIKE ? OR info LIKE ?)"
		countQuery += filter
		dataQuery += filter
		args = append(args, like, like, like)
	}

	dataQuery += " ORDER BY fregistro DESC LIMIT ? OFFSET ?"
	argsData := append(args, numRows, offset)

	var total int
	err := r.db.Get(&total, countQuery, args...)
	if err != nil {
		return nil, err
	}

	var ads []model.Publicidad
	err = r.db.Select(&ads, dataQuery, argsData...)
	if err != nil {
		return nil, err
	}

	totalPages := (total + numRows - 1) / numRows
	return &SearchResult{Ads: ads, Total: total, TotalPages: totalPages}, nil
}
