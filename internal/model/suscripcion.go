package model

import "time"

type Suscrito struct {
	Correo    string    `db:"correo" json:"correo"`
	Inserted  time.Time `db:"inserted" json:"inserted"`
	Estatus   int       `db:"estatus" json:"estatus"`
}
