package model

type Perfil struct {
	ID      int    `db:"id" json:"id"`
	Perfil  string `db:"perfil" json:"perfil"`
	Estatus int    `db:"estatus" json:"estatus"`
	Admin   int    `db:"admin" json:"admin,omitempty"`
}
