package model

import "time"

type Contacto struct {
	ID       int       `db:"id" json:"id"`
	Nombre   string    `db:"nombre" json:"nombre"`
	Phone    string    `db:"phone" json:"phone"`
	Correo   string    `db:"correo" json:"correo"`
	Mensaje  string    `db:"mensaje" json:"mensaje"`
	SendAt   time.Time `db:"send_at" json:"send_at"`
}
