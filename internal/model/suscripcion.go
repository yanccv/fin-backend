package model

import "time"

type Suscrito struct {
	ID          int       `db:"id" json:"id"`
	Correo      string    `db:"correo" json:"correo"`
	IDProfesion *int      `db:"idprofesion" json:"idprofesion"`
	FRegistro   time.Time `db:"fregistro" json:"fregistro"`
	Estatus     int       `db:"estatus" json:"estatus"`
}
