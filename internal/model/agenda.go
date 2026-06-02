package model

import "time"

type Agenda struct {
	ID        int       `db:"id" json:"id"`
	IDUsuario int       `db:"idusuario" json:"idusuario"`
	Fecha     time.Time `db:"fecha" json:"fecha"`
	Horas     string    `db:"horas" json:"horas"` // JSON string de slots
	Estatus   int       `db:"estatus" json:"estatus"`
}

type Cita struct {
	ID        int       `db:"id" json:"id"`
	IDAgenda  int       `db:"idagenda" json:"idagenda"`
	Nombre    string    `db:"nombre" json:"nombre"`
	Correo    string    `db:"correo" json:"correo"`
	Telefono  string    `db:"telefono" json:"telefono"`
	Hora      string    `db:"hora" json:"hora"`
	Estatus   int       `db:"estatus" json:"estatus"`
}

type HoraSlot struct {
	Hora    string `json:"hora"`
	Check   bool   `json:"check"`
	Ocupado bool   `json:"ocupado"`
}
