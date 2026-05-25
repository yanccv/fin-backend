package model

import "time"

type Formacion struct {
	ID          int        `db:"id" json:"id"`
	IDUsuario   int        `db:"idusuario" json:"idusuario"`
	IniPeriodo  *time.Time `db:"iniperiodo" json:"iniperiodo,omitempty"`
	FinPeriodo  *time.Time `db:"finperiodo" json:"finperiodo,omitempty"`
	Institucion string     `db:"institucion" json:"institucion"`
	Titulo      string     `db:"titulo" json:"titulo"`
	Tipo        string     `db:"tipo" json:"tipo,omitempty"`
	Estatus     int        `db:"estatus" json:"estatus"`
}
