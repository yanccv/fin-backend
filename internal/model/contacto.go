package model

import "time"

type Contacto struct {
	ID        int       `db:"id" json:"id"`
	Nombres   string    `db:"nombres" json:"nombres"`
	Correo    string    `db:"correo" json:"correo"`
	Telefono  string    `db:"telefono" json:"telefono"`
	Mensaje   string    `db:"mensaje" json:"mensaje"`
	FRegistro time.Time `db:"fregistro" json:"fregistro"`
}
