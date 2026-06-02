package model

type Aasesoria struct {
	ID        int    `db:"id" json:"id"`
	Area string `db:"area" json:"area"`
	Estatus   int    `db:"estatus" json:"estatus"`
}
