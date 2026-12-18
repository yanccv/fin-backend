package model

import "time"

type Pedido struct {
	ID         int       `db:"id" json:"id"`
	IDUsuario  int       `db:"idusuario" json:"idusuario"`
	IDServicio int       `db:"idservicio" json:"idservicio"`
	IDDServicio string   `db:"iddservicio" json:"iddservicio"`
	Cantidad   int       `db:"cantidad" json:"cantidad"`
	Monto      float64   `db:"monto" json:"monto,omitempty"`
	Fecha      time.Time `db:"fecha" json:"fecha,omitempty"`
	Estatus    int       `db:"estatus" json:"estatus"`
}
