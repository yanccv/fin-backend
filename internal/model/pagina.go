package model

type Pagina struct {
	ID      int    `db:"id" json:"id"`
	Pagina  string `db:"pagina" json:"pagina"`
	Estatus int    `db:"estatus" json:"estatus"`
}
