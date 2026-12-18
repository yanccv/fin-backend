package model

type Categoria struct {
	ID      int    `db:"id" json:"id"`
	Nombre  string `db:"categoria" json:"categoria"`
	Estatus int    `db:"estatus" json:"estatus"`
}

type Subcategoria struct {
	ID           int    `db:"id" json:"id"`
	Subcategoria string `db:"subcategoria" json:"subcategoria"`
	IDCategoria  int    `db:"idcategoria" json:"idcategoria"`
	Estatus      int    `db:"estatus" json:"estatus"`
}
