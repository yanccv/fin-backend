package model

type Tpublicidad struct {
	ID          int    `db:"id" json:"id"`
	Tpublicidad string `db:"tpublicidad" json:"tpublicidad"`
	MaxFiles    int    `db:"maxfiles" json:"maxfiles"`
	MaxWidth    int    `db:"maxwidth" json:"maxwidth"`
	MaxWeightMB int    `db:"maxweightmb" json:"maxweightmb"`
	MaxHeight   int    `db:"maxheight" json:"maxheight"`
	Estatus     int    `db:"estatus" json:"estatus"`
	IDServicio  int    `db:"idservicio" json:"idservicio"`
}

type TpublicidadWithServicio struct {
	Tpublicidad
	Servicio Servicio `db:"servicio" json:"servicio"`
}

type PublicidadPrecioFormateado struct {
	ID          int     `db:"id" json:"id"`
	Descripcion string  `db:"descripcion" json:"descripcion"`
	Dias        int     `db:"dias" json:"dias"`
	Monto       float64 `db:"monto" json:"monto"`
	MaxFiles    int     `db:"maxfiles" json:"maxfiles"`
	MaxWeightMB int     `db:"maxweightmb" json:"maxweightmb"`
	MaxWidth   int     `db:"maxwidth" json:"maxwidth"`
	MaxHeight  int     `db:"maxheight" json:"maxheight"`
}

type Psecciones struct {
	ID       int    `db:"id" json:"id"`
	Seccion  string `db:"seccion" json:"seccion"`
	Estatus  int    `db:"estatus" json:"estatus"`
	IDPagina int    `db:"idpagina" json:"idpagina"`
}
