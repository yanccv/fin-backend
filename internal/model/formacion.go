package model

type Formacion struct {
	ID          int    `db:"id" json:"id"`
	IDUsuario   int    `db:"idusuario" json:"idusuario"`
	IniPeriodo  string `db:"iniperiodo" json:"iniperiodo,omitempty"`
	FinPeriodo  string `db:"finperiodo" json:"finperiodo,omitempty"`
	Institucion string `db:"institucion" json:"institucion"`
	Titulo      string `db:"titulo" json:"titulo"`
	Tipo        string `db:"tipo" json:"tipo,omitempty"`
	Estatus     int    `db:"estatus" json:"estatus"`
}
