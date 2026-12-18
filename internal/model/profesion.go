package model

type Profesion struct {
	ID        int    `db:"id" json:"id"`
	Profesion string `db:"profesion" json:"profesion"`
	Sigla     string `db:"sigla" json:"sigla"`
	Estatus   int    `db:"estatus" json:"estatus"`
}
