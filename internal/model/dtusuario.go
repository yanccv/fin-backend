package model

type Dtusuario struct {
	ID        int `db:"id" json:"id"`
	IDUsuario int `db:"idusuario" json:"idusuario"`
	IDPerfil  int `db:"idperfil" json:"idperfil"`
	Estatus   int `db:"estatus" json:"estatus"`
}
