package model

import "time"

type Experiencia struct {
	ID         int        `db:"id" json:"id"`
	IDUsuario  int        `db:"idusuario" json:"idusuario"`
	Imagen     string     `db:"imagen" json:"imagen,omitempty"`
	IniPeriodo *time.Time `db:"iniperiodo" json:"iniperiodo,omitempty"`
	FinPeriodo *time.Time `db:"finperiodo" json:"finperiodo,omitempty"`
	Empresa    string     `db:"empresa" json:"empresa"`
	Ubicacion  string     `db:"ubicacion" json:"ubicacion,omitempty"`
	Experiencia string    `db:"experiencia" json:"experiencia"`
	Orden      int        `db:"orden" json:"orden"`
	Estatus    int        `db:"estatus" json:"estatus"`
}
