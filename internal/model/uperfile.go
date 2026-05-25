package model

type Uperfile struct {
	ID        int    `db:"id" json:"id"`
	IDPerfil  int    `db:"idperfil" json:"idperfil"`
	IDMenu    int    `db:"idmenu" json:"idmenu"`
	Permisos  string `db:"permisos" json:"permisos"`
	Estatus   int    `db:"estatus" json:"estatus"`
}
