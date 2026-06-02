package model

type Pais struct {
	ID          int    `db:"id" json:"id"`
	Pais        string `db:"pais" json:"pais"`
	Codigo      string `db:"codigo" json:"codigo"`
	Siglas      string `db:"siglas" json:"siglas"`
	Cphone      *int   `db:"cphone" json:"cphone,omitempty"`
	Continente  string `db:"continente" json:"continente,omitempty"`
	Region      string `db:"region" json:"region,omitempty"`
	Nombrelocal string `db:"nombrelocal" json:"nombrelocal,omitempty"`
	Estatus     int    `db:"estatus" json:"estatus"`
}

type Ciudad struct {
	ID      int    `db:"id" json:"id"`
	Ciudad  string `db:"ciudad" json:"ciudad"`
	IDPais  int    `db:"idpais" json:"idpais"`
	Estatus int    `db:"estatus" json:"estatus,omitempty"`
}
