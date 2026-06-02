package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type PublicityPriceRepository struct {
	db *sqlx.DB
}

func NewPublicityPriceRepository(db *sqlx.DB) *PublicityPriceRepository {
	return &PublicityPriceRepository{db: db}
}

func (r *PublicityPriceRepository) ListActive() ([]model.Ppublicidad, error) {
	var items []model.Ppublicidad
	err := r.db.Select(&items, "SELECT * FROM ppublicidad WHERE estatus = 1 ORDER BY id")
	return items, err
}

func (r *PublicityPriceRepository) ListActiveFormatted() ([]model.PublicidadPrecioFormateado, error) {
	var items []model.PublicidadPrecioFormateado
	err := r.db.Select(&items, `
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
	return items, err
}

func (r *PublicityPriceRepository) FindFormattedByID(id int) (*model.PublicidadPrecioFormateado, error) {
	var item model.PublicidadPrecioFormateado
	err := r.db.Get(&item, `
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
		WHERE p.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PublicityPriceRepository) ListAll() ([]model.Ppublicidad, error) {
	var items []model.Ppublicidad
	err := r.db.Select(&items, "SELECT * FROM ppublicidad ORDER BY id")
	return items, err
}

func (r *PublicityPriceRepository) FindByID(id int) (*model.Ppublicidad, error) {
	var item model.Ppublicidad
	err := r.db.Get(&item, "SELECT * FROM ppublicidad WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PublicityPriceRepository) Create(p *model.Ppublicidad) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO ppublicidad (dias, monto, estatus, idusuario, idpseccion, idtpublicidad) VALUES (?, ?, ?, ?, ?, ?)",
		p.Dias, p.Monto, p.Estatus, p.IDUsuario, p.IDPseccion, p.IDTpublicidad)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *PublicityPriceRepository) Update(p *model.Ppublicidad) error {
	_, err := r.db.Exec(
		"UPDATE ppublicidad SET dias=?, monto=?, estatus=?, idusuario=?, idpseccion=?, idtpublicidad=? WHERE id=?",
		p.Dias, p.Monto, p.Estatus, p.IDUsuario, p.IDPseccion, p.IDTpublicidad, p.ID)
	return err
}

func (r *PublicityPriceRepository) SoftDelete(id int) error {
	_, err := r.db.Exec("UPDATE ppublicidad SET estatus = 0 WHERE id = ?", id)
	return err
}
