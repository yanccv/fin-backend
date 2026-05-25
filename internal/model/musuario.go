package model

type Musuario struct {
	IDUsuario   int    `db:"idusuario" json:"idusuario"`
	IDUperfiles int    `db:"iduperfiles" json:"iduperfiles"`
	Permisos    string `db:"permisos" json:"permisos"`
	Estatus     int    `db:"estatus" json:"estatus"`
}
