package model

type Menu struct {
	ID       int    `db:"id" json:"id"`
	Nombre   string `db:"nombre" json:"nombre"`
	Icono    string `db:"icono" json:"icono"`
	Link     string `db:"link" json:"link"`
	IDPadre  *int   `db:"idpadre" json:"idpadre"`
	Orden    int    `db:"orden" json:"orden"`
	Estatus  int    `db:"estatus" json:"estatus"`
}

type MenuTreeNode struct {
	Menu
	Children []*MenuTreeNode `json:"children,omitempty"`
}
