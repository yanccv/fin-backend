package repository

import (
	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

type EntesRepository struct {
	db *sqlx.DB
}

func NewEntesRepository(db *sqlx.DB) *EntesRepository {
	return &EntesRepository{db: db}
}

func (r *EntesRepository) Create(e *model.Ente) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO entes (nombre, siglas, logo, tipo, rif, decreto, direccion, idusuario, idpais) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		e.Nombre, e.Siglas, e.Logo, e.Tipo, e.RIF, e.Decreto, e.Direccion, e.IDUsuario, e.IDPais)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *EntesRepository) AssignTax(enteID string, impuestoID int) error {
	_, err := r.db.Exec(
		"UPDATE entes SET impuestoid = ? WHERE id = ?", impuestoID, enteID)
	return err
}

type ImpuestoRepository struct {
	db *sqlx.DB
}

func NewImpuestoRepository(db *sqlx.DB) *ImpuestoRepository {
	return &ImpuestoRepository{db: db}
}

func (r *ImpuestoRepository) Create(i *model.Impuesto) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO impuestos (descripcion, tasa, estatus) VALUES (?, ?, ?)",
		i.Descripcion, i.Tasa, i.Estatus)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ImpuestoRepository) ListAll() ([]model.Impuesto, error) {
	var items []model.Impuesto
	err := r.db.Select(&items, "SELECT * FROM impuestos WHERE estatus = 1 ORDER BY descripcion")
	return items, err
}
