package model

type Menu struct {
	ID        int    `db:"id" json:"id"`
	IDMenu    int    `db:"idmenu" json:"idmenu,omitempty"`
	Caption   string `db:"nombre" json:"caption"`
	Icono     string `db:"icono" json:"icono,omitempty"`
	Link      string `db:"link" json:"link"`
	Target    string `db:"target" json:"target,omitempty"`
	IDPadre   *int   `db:"idpadre" json:"idpadre"`
	Orden     int    `db:"orden" json:"orden,omitempty"`
	OrdenM    int    `db:"ordenm" json:"ordenm,omitempty"`
	OrdenSM   *int   `db:"ordensm" json:"ordensm,omitempty"`
	Estatus   int    `db:"estatus" json:"estatus"`
	Permisos  string `db:"permisos" json:"permisos,omitempty"`
	Permisosp string `db:"permisosp" json:"permisosp,omitempty"`
	Permisosm string `db:"permisosm" json:"permisosm,omitempty"`
}

type MenuTreeNode struct {
	Menu     Menu            `json:"menu"`
	Children []*MenuTreeNode `json:"children,omitempty"`
}
