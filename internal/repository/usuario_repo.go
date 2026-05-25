package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("record not found")

type UsuarioRepository struct {
	db *sqlx.DB
}

func NewUsuarioRepository(db *sqlx.DB) *UsuarioRepository {
	return &UsuarioRepository{db: db}
}

func (r *UsuarioRepository) FindByEmail(email string) (*model.Usuario, error) {
	var u model.Usuario
	err := r.db.Get(&u,
		`SELECT id, COALESCE(dni,'') AS dni, nombres, apellidos, correo,
		        COALESCE(tmovil,'') AS tmovil, COALESCE(tfijo,'') AS tfijo,
		        COALESCE(ciudad,'') AS ciudad, COALESCE(direccion,'') AS direccion,
		        clave, fregistro, lconexion, estatus, COALESCE(foto,'') AS foto,
		        COALESCE(soy,'') AS soy, idciudad, idprofesion
		 FROM usuarios WHERE correo = ?`, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("usuario %s: %w", email, ErrNotFound)
		}
		return nil, fmt.Errorf("querying usuario by email: %w", err)
	}
	return &u, nil
}

func (r *UsuarioRepository) FindByID(id int) (*model.Usuario, error) {
	var u model.Usuario
	err := r.db.Get(&u,
		`SELECT id, COALESCE(dni,'') AS dni, nombres, apellidos, correo,
		        COALESCE(tmovil,'') AS tmovil, COALESCE(tfijo,'') AS tfijo,
		        COALESCE(ciudad,'') AS ciudad, COALESCE(direccion,'') AS direccion,
		        clave, fregistro, lconexion, estatus, COALESCE(foto,'') AS foto,
		        COALESCE(soy,'') AS soy, idciudad, idprofesion
		 FROM usuarios WHERE id = ?`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("usuario %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("querying usuario by id: %w", err)
	}
	return &u, nil
}

func (r *UsuarioRepository) Create(u *model.Usuario) (int64, error) {
	result, err := r.db.Exec(`
		INSERT INTO usuarios (dni, nombres, apellidos, correo, tmovil, clave, ciudad, direccion, idciudad, idprofesion, estatus, fregistro)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
		u.DNI, u.Nombres, u.Apellidos, u.Correo, u.TMovil, u.Clave, u.Ciudad, u.Direccion, u.IDCiudad, u.IDProfesion, u.Estatus)
	if err != nil {
		return 0, fmt.Errorf("creating usuario: %w", err)
	}
	return result.LastInsertId()
}

func (r *UsuarioRepository) Update(u *model.Usuario) error {
	_, err := r.db.Exec(`
		UPDATE usuarios SET dni=?, nombres=?, apellidos=?, correo=?, tmovil=?, tfijo=?, ciudad=?, direccion=?, idciudad=?, idprofesion=?
		WHERE id=?`,
		u.DNI, u.Nombres, u.Apellidos, u.Correo, u.TMovil, u.TFijo, u.Ciudad, u.Direccion, u.IDCiudad, u.IDProfesion, u.ID)
	return err
}

func (r *UsuarioRepository) UpdatePassword(id int, hash string) error {
	_, err := r.db.Exec("UPDATE usuarios SET clave = ? WHERE id = ?", hash, id)
	return err
}

func (r *UsuarioRepository) Search() ([]model.Usuario, error) {
	var users []model.Usuario
	err := r.db.Select(&users,
		`SELECT id, COALESCE(dni,'') AS dni, nombres, apellidos, correo,
		        COALESCE(tmovil,'') AS tmovil, COALESCE(tfijo,'') AS tfijo,
		        COALESCE(ciudad,'') AS ciudad, COALESCE(direccion,'') AS direccion,
		        clave, fregistro, lconexion, estatus, COALESCE(foto,'') AS foto,
		        COALESCE(soy,'') AS soy, idciudad, idprofesion
		 FROM usuarios WHERE estatus = 1`)
	if err != nil {
		return nil, fmt.Errorf("searching usuarios: %w", err)
	}
	return users, nil
}

func (r *UsuarioRepository) AssignProfiles(userID int, profileIDs []int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM dtusuarios WHERE idusuario = ?", userID)
	if err != nil {
		return fmt.Errorf("delete profiles: %w", err)
	}

	for _, pid := range profileIDs {
		_, err = tx.Exec("INSERT INTO dtusuarios (idusuario, idperfil, estatus) VALUES (?, ?, 1)", userID, pid)
		if err != nil {
			return fmt.Errorf("insert profile %d: %w", pid, err)
		}
	}

	return tx.Commit()
}
