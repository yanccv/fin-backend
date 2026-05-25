package model

type Pais struct {
	ID      int    `db:"id" json:"id"`
	Pais    string `db:"pais" json:"pais"`
	Estatus int    `db:"estatus" json:"estatus"`
	ISO     string `db:"codigo" json:"iso,omitempty"`
	ISO3    string `db:"siglas" json:"iso3,omitempty"`
}

type Ciudad struct {
	ID      int    `db:"id" json:"id"`
	Ciudad  string `db:"ciudad" json:"ciudad"`
	IDPais  int    `db:"idpais" json:"idpais"`
	Estatus int    `db:"estatus" json:"estatus,omitempty"`
}
