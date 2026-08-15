package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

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

func (r *UsuarioRepository) FindByEmail(ctx context.Context, email string) (*model.Usuario, error) {
	var u model.Usuario
	err := r.db.GetContext(ctx, &u,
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
		return nil, fmt.Errorf("buscar usuario por email: %w", err)
	}
	return &u, nil
}

func (r *UsuarioRepository) FindByID(ctx context.Context, id int) (*model.Usuario, error) {
	var u model.Usuario
	err := r.db.GetContext(ctx, &u,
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
		return nil, fmt.Errorf("buscar usuario por id: %w", err)
	}
	return &u, nil
}

func (r *UsuarioRepository) Create(ctx context.Context, u *model.Usuario) (int64, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO usuarios (dni, nombres, apellidos, correo, tmovil, clave, ciudad, direccion, idciudad, idprofesion, estatus, fregistro)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
		u.DNI, u.Nombres, u.Apellidos, u.Correo, u.TMovil, u.Clave, u.Ciudad, u.Direccion, u.IDCiudad, u.IDProfesion, u.Estatus)
	if err != nil {
		return 0, fmt.Errorf("crear usuario: %w", err)
	}
	return result.LastInsertId()
}

func (r *UsuarioRepository) Update(ctx context.Context, u *model.Usuario) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE usuarios SET dni=?, nombres=?, apellidos=?, correo=?, tmovil=?, tfijo=?, ciudad=?, direccion=?, foto=?, soy=?, idciudad=?, idprofesion=?
		WHERE id=?`,
		u.DNI, u.Nombres, u.Apellidos, u.Correo, u.TMovil, u.TFijo, u.Ciudad, u.Direccion, u.Foto, u.Soy, u.IDCiudad, u.IDProfesion, u.ID)
	if err != nil {
		return fmt.Errorf("actualizar usuario: %w", err)
	}
	return nil
}

func (r *UsuarioRepository) UpdatePassword(ctx context.Context, id int, hash string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE usuarios SET clave = ? WHERE id = ?", hash, id)
	if err != nil {
		return fmt.Errorf("actualizar clave de usuario: %w", err)
	}
	return nil
}

func (r *UsuarioRepository) Search(ctx context.Context) ([]model.Usuario, error) {
	var users []model.Usuario
	err := r.db.SelectContext(ctx, &users,
		`SELECT id, COALESCE(dni,'') AS dni, nombres, apellidos, correo,
		        COALESCE(tmovil,'') AS tmovil, COALESCE(tfijo,'') AS tfijo,
		        COALESCE(ciudad,'') AS ciudad, COALESCE(direccion,'') AS direccion,
		        clave, fregistro, lconexion, estatus, COALESCE(foto,'') AS foto,
		        COALESCE(soy,'') AS soy, idciudad, idprofesion
		 FROM usuarios WHERE estatus = 1`)
	if err != nil {
		return nil, fmt.Errorf("listar usuarios: %w", err)
	}
	return users, nil
}

var allowedUserSearchFields = map[string]bool{
	"dni": true, "nombres": true, "apellidos": true, "correo": true,
}

func (r *UsuarioRepository) SearchFiltered(ctx context.Context, searchPhrase string, fields []string, page, numRows int) ([]model.Usuario, int, error) {
	baseSelect := `SELECT id, COALESCE(dni,'') AS dni, nombres, apellidos, correo,
		COALESCE(tmovil,'') AS tmovil, COALESCE(tfijo,'') AS tfijo,
		COALESCE(ciudad,'') AS ciudad, COALESCE(direccion,'') AS direccion,
		clave, fregistro, lconexion, estatus, COALESCE(foto,'') AS foto,
		COALESCE(soy,'') AS soy, idciudad, idprofesion
		FROM usuarios`

	searchPhrase = strings.TrimSpace(searchPhrase)
	hasSearch := searchPhrase != "" && len(fields) > 0

	var whereClause string
	var args []interface{}

	if hasSearch {
		var conditions []string
		for _, f := range fields {
			if !allowedUserSearchFields[f] {
				continue
			}
			conditions = append(conditions, fmt.Sprintf("%s LIKE ?", f))
			args = append(args, "%"+searchPhrase+"%")
		}
		if len(conditions) > 0 {
			whereClause = " WHERE " + strings.Join(conditions, " OR ")
		}
	}

	var total int
	countSQL := "SELECT COUNT(*) FROM usuarios" + whereClause
	if err := r.db.GetContext(ctx, &total, countSQL, args...); err != nil {
		return nil, 0, fmt.Errorf("contar usuarios: %w", err)
	}

	offset := (page - 1) * numRows
	dataSQL := baseSelect + whereClause + " ORDER BY id ASC LIMIT ? OFFSET ?"
	dataArgs := append(args, numRows, offset)

	var users []model.Usuario
	if err := r.db.SelectContext(ctx, &users, dataSQL, dataArgs...); err != nil {
		return nil, 0, fmt.Errorf("buscar usuarios: %w", err)
	}
	if users == nil {
		users = []model.Usuario{}
	}
	return users, total, nil
}

func (r *UsuarioRepository) AssignProfiles(ctx context.Context, userID int, profileIDs []int) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "DELETE FROM dtusuarios WHERE idusuario = ?", userID)
	if err != nil {
		return fmt.Errorf("eliminar perfiles: %w", err)
	}

	for _, pid := range profileIDs {
		_, err = tx.ExecContext(ctx, "INSERT INTO dtusuarios (idusuario, idperfil, estatus) VALUES (?, ?, 1)", userID, pid)
		if err != nil {
			return fmt.Errorf("insertar perfil %d: %w", pid, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transaccion: %w", err)
	}
	return nil
}

func (r *UsuarioRepository) AssignAreas(ctx context.Context, userID int, areaIDs []int) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "DELETE FROM asesoria_usuario WHERE idusuario = ?", userID)
	if err != nil {
		return fmt.Errorf("eliminar areas: %w", err)
	}

	for _, aid := range areaIDs {
		_, err = tx.ExecContext(ctx, "INSERT INTO asesoria_usuario (idaasesoria, idusuario) VALUES (?, ?)", aid, userID)
		if err != nil {
			return fmt.Errorf("insertar area %d: %w", aid, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transaccion: %w", err)
	}
	return nil
}

func (r *UsuarioRepository) FindByArea(ctx context.Context, areaID int) ([]model.Usuario, error) {
	var users []model.Usuario
	err := r.db.SelectContext(ctx, &users,
		`SELECT u.id, COALESCE(u.dni,'') AS dni, u.nombres, u.apellidos, u.correo,
		        COALESCE(u.tmovil,'') AS tmovil, COALESCE(u.tfijo,'') AS tfijo,
		        COALESCE(u.ciudad,'') AS ciudad, COALESCE(u.direccion,'') AS direccion,
		        u.clave, u.fregistro, u.lconexion, u.estatus, COALESCE(u.foto,'') AS foto,
		        COALESCE(u.soy,'') AS soy, u.idciudad, u.idprofesion
		 FROM usuarios u
		 INNER JOIN asesoria_usuario au ON au.idusuario = u.id
		 WHERE au.idaasesoria = ? AND u.estatus = 1`, areaID)
	if err != nil {
		return nil, fmt.Errorf("buscar usuarios por area: %w", err)
	}
	return users, nil
}
