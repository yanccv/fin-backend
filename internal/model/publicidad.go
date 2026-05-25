package model

import "time"

type Publicidad struct {
	ID            int       `db:"id" json:"id"`
	Titulo        string    `db:"titulo" json:"titulo"`
	Subtitulo     string    `db:"subtitulo" json:"subtitulo"`
	Info          string    `db:"info" json:"info"`
	Imagen        string    `db:"imagen" json:"imagen"`
	Link          string    `db:"link" json:"link"`
	Contacto      string    `db:"contacto" json:"contacto"`
	FRegistro     time.Time `db:"fregistro" json:"fregistro"`
	FActivo       *time.Time `db:"factivo" json:"factivo"`
	Dias          int       `db:"dias" json:"dias"`
	Estatus       int       `db:"estatus" json:"estatus"`
	IDSubcategoria int      `db:"idsubcategoria" json:"idsubcategoria"`
	IDPpublicidad int       `db:"idppublicidad" json:"idppublicidad"`
	IDUsuario     int       `db:"idusuario" json:"idusuario"`
}

type Ppublicidad struct {
	ID             int       `db:"id" json:"id"`
	Dias           int       `db:"dias" json:"dias"`
	Monto          float64   `db:"monto" json:"monto"`
	Estatus        int       `db:"estatus" json:"estatus"`
	IDUsuario      int       `db:"idusuario" json:"idusuario"`
	IDPseccion     int       `db:"idpseccion" json:"idpseccion"`
	IDTpublicidad  int       `db:"idtpublicidad" json:"idtpublicidad"`
}

type PublicidadSearchParams struct {
	Page     int    `json:"page"`
	Limit    int    `json:"limit"`
	Search   string `json:"search,omitempty"`
	Category int    `json:"category,omitempty"`
	Status   int    `json:"status,omitempty"`
}
