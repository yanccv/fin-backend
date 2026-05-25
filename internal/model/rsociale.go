package model

type Rsociale struct {
	ID      int    `db:"id" json:"id"`
	Nombre  string `db:"nombre" json:"nombre"`
	Estatus int    `db:"estatus" json:"estatus"`
	Icon    string `db:"icon" json:"icon,omitempty"`
}

type Ursociale struct {
	IDRsocial int    `db:"idrsocial" json:"idrsocial"`
	IDUsuario int    `db:"idusuario" json:"idusuario"`
	URL       string `db:"url" json:"url"`
	Estatus   int    `db:"estatus" json:"estatus"`
}
