package model

type Estado struct {
	ID     int    `db:"id" json:"id"`
	Estado string `db:"estado" json:"estado"`
	IDPais int    `db:"idpais" json:"idpais"`
	Estatus int   `db:"estatus" json:"estatus,omitempty"`
}

type Permiso struct {
	ID       int    `db:"id" json:"id"`
	Permiso  string `db:"permiso" json:"permiso"`
	IDPerfil int    `db:"idperfil" json:"idperfil"`
}
