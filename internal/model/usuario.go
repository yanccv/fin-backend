package model

import "time"

type Usuario struct {
	ID          int        `db:"id" json:"id"`
	DNI         string     `db:"dni" json:"dni"`
	Nombres     string     `db:"nombres" json:"nombres"`
	Apellidos   string     `db:"apellidos" json:"apellidos"`
	Correo      string     `db:"correo" json:"correo"`
	TMovil      string     `db:"tmovil" json:"tmovil"`
	TFijo       string     `db:"tfijo" json:"tfijo"`
	Ciudad      string     `db:"ciudad" json:"ciudad"`
	Direccion   string     `db:"direccion" json:"direccion"`
	Clave       string     `db:"clave" json:"-"`
	FRegistro   time.Time  `db:"fregistro" json:"fregistro"`
	LConexion   *time.Time `db:"lconexion" json:"lconexion"`
	Soy         string     `db:"soy" json:"soy,omitempty"`
	Estatus     int        `db:"estatus" json:"estatus"`
	Foto        string     `db:"foto" json:"foto,omitempty"`
	IDCiudad    *int       `db:"idciudad" json:"idciudad"`
	IDProfesion *int       `db:"idprofesion" json:"idprofesion"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Captcha  string `json:"captcha" validate:"required"`
}

type LoginResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Token   string      `json:"token,omitempty"`
	Message string      `json:"message,omitempty"`
}

type AsesorConAgenda struct {
	ID        int            `json:"id"`
	Nombres   string         `json:"nombres"`
	Apellidos string         `json:"apellidos"`
	Agenda    []AgendaDia    `json:"agenda"`
}

type AgendaDia struct {
	Fecha string     `json:"fecha"`
	Horas []HoraSlot `json:"horas"`
}
