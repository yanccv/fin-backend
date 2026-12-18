package model

type Servicio struct {
	ID       int    `db:"id" json:"id"`
	Servicio string `db:"servicio" json:"servicio"`
	Estatus  int    `db:"estatus" json:"estatus"`
}
