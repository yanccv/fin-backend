package model

type Ente struct {
	ID        int    `db:"id" json:"id"`
	Nombre    string `db:"nombre" json:"nombre"`
	Siglas    string `db:"siglas" json:"siglas,omitempty"`
	Logo      string `db:"logo" json:"logo,omitempty"`
	Tipo      string `db:"tipo" json:"tipo,omitempty"`
	RIF       string `db:"rif" json:"rif,omitempty"`
	Decreto   string `db:"decreto" json:"decreto,omitempty"`
	Direccion string `db:"direccion" json:"direccion,omitempty"`
	Estatus   int    `db:"estatus" json:"estatus,omitempty"`
	IDUsuario int    `db:"idusuario" json:"idusuario"`
	IDPais    int    `db:"idpais" json:"idpais"`
}

type Impuesto struct {
	ID          int     `db:"id" json:"id"`
	Descripcion string  `db:"descripcion" json:"descripcion"`
	Tasa        float64 `db:"tasa" json:"tasa"`
	Estatus     int     `db:"estatus" json:"estatus"`
}
