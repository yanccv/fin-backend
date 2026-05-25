package model

type Aasesoria struct {
	ID        int    `db:"id" json:"id"`
	Aasesoria string `db:"area" json:"aasesoria"`
	Estatus   int    `db:"estatus" json:"estatus"`
}
