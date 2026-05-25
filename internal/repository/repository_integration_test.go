//go:build integration

package repository

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/fin-ai/api/internal/model"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

var schema = `
CREATE TABLE usuarios (
    id INT AUTO_INCREMENT PRIMARY KEY,
    dni VARCHAR(20) DEFAULT '',
    nombres VARCHAR(255) NOT NULL,
    apellidos VARCHAR(255) NOT NULL,
    correo VARCHAR(255) NOT NULL UNIQUE,
    tmovil VARCHAR(50) DEFAULT '',
    tfijo VARCHAR(50) DEFAULT '',
    ciudad VARCHAR(255) DEFAULT '',
    direccion TEXT,
    clave VARCHAR(255) NOT NULL,
    fregistro DATETIME DEFAULT CURRENT_TIMESTAMP,
    lconexion DATETIME NULL,
    estatus INT DEFAULT 1,
    foto VARCHAR(500) DEFAULT '',
    soy VARCHAR(255) DEFAULT '',
    idciudad INT NULL,
    idprofesion INT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE publicidad (
    id INT AUTO_INCREMENT PRIMARY KEY,
    titulo VARCHAR(255) NOT NULL,
    subtitulo VARCHAR(255) DEFAULT '',
    info TEXT,
    imagen TEXT,
    link VARCHAR(500) DEFAULT '',
    contacto VARCHAR(255) DEFAULT '',
    fregistro DATETIME DEFAULT CURRENT_TIMESTAMP,
    factivo DATETIME NULL,
    dias INT DEFAULT 0,
    estatus INT DEFAULT 1,
    idsubcategoria INT DEFAULT 0,
    idppublicidad INT DEFAULT 0,
    idusuario INT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE pedidos (
    id INT AUTO_INCREMENT PRIMARY KEY,
    idusuario INT NOT NULL,
    idservicio INT DEFAULT 0,
    iddservicio VARCHAR(50) DEFAULT '',
    cantidad INT DEFAULT 1,
    monto DECIMAL(10,2) DEFAULT 0,
    fecha DATETIME DEFAULT CURRENT_TIMESTAMP,
    estatus INT DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE ppublicidad (
    id INT AUTO_INCREMENT PRIMARY KEY,
    dias INT DEFAULT 0,
    monto DECIMAL(10,2) DEFAULT 0,
    estatus INT DEFAULT 1,
    idusuario INT DEFAULT 0,
    idpseccion INT DEFAULT 0,
    idtpublicidad INT DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE menu (
    id INT AUTO_INCREMENT PRIMARY KEY,
    caption VARCHAR(255) NOT NULL,
    icono VARCHAR(60) DEFAULT '',
    link VARCHAR(500) DEFAULT '',
    target VARCHAR(15) DEFAULT '',
    permisos JSON,
    padre INT NULL,
    ordenm INT DEFAULT 0,
    ordensm INT DEFAULT 0,
    estatus INT DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE perfiles (
    id INT AUTO_INCREMENT PRIMARY KEY,
    perfil VARCHAR(255) NOT NULL,
    estatus INT DEFAULT 1,
    admin INT DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE dtusuarios (
    id INT AUTO_INCREMENT PRIMARY KEY,
    idusuario INT NOT NULL,
    idperfil INT NOT NULL,
    estatus INT DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE uperfiles (
    id INT AUTO_INCREMENT PRIMARY KEY,
    idperfil INT NOT NULL,
    idmenu INT NOT NULL,
    permisos JSON NOT NULL,
    estatus INT DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE musuarios (
    idusuario INT NOT NULL,
    iduperfiles INT NOT NULL,
    permisos JSON NOT NULL,
    estatus INT DEFAULT 1,
    PRIMARY KEY (idusuario, iduperfiles)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE rsociales (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nombre VARCHAR(255) NOT NULL,
    estatus INT DEFAULT 1,
    icon VARCHAR(500) DEFAULT ''
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE ursociales (
    id INT AUTO_INCREMENT PRIMARY KEY,
    idrsocial INT NOT NULL,
    idusuario INT NOT NULL,
    url VARCHAR(500) DEFAULT '',
    estatus INT DEFAULT 1,
    UNIQUE KEY uq_rsocial_user (idrsocial, idusuario)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE entes (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nombre VARCHAR(255) NOT NULL,
    siglas VARCHAR(50) DEFAULT '',
    logo VARCHAR(500) DEFAULT '',
    tipo VARCHAR(50) DEFAULT '',
    rif VARCHAR(50) DEFAULT '',
    decreto VARCHAR(255) DEFAULT '',
    direccion TEXT,
    telefono VARCHAR(25) DEFAULT '',
    impuestoid INT DEFAULT 0,
    idusuario INT NOT NULL,
    idpais INT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE impuestos (
    id INT AUTO_INCREMENT PRIMARY KEY,
    descripcion VARCHAR(255) NOT NULL,
    tasa DECIMAL(5,2) DEFAULT 0,
    estatus INT DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE formacion (
    id INT AUTO_INCREMENT PRIMARY KEY,
    idusuario INT NULL,
    iniperiodo VARCHAR(7) DEFAULT '',
    finperiodo VARCHAR(7) DEFAULT '',
    institucion VARCHAR(100) NOT NULL DEFAULT '',
    titulo VARCHAR(100) NOT NULL,
    tipo SET('E','O') DEFAULT 'E',
    orden TINYINT DEFAULT 0,
    estatus TINYINT DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE uexperiencia (
    id INT AUTO_INCREMENT PRIMARY KEY,
    idusuario INT NOT NULL,
    imagen VARCHAR(150) DEFAULT '',
    iniperiodo VARCHAR(7) DEFAULT '',
    finperiodo VARCHAR(7) DEFAULT '',
    empresa VARCHAR(100) NOT NULL,
    ubicacion VARCHAR(100) DEFAULT '',
    experiencia VARCHAR(100) DEFAULT '',
    orden TINYINT DEFAULT 0,
    estatus TINYINT DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`

func mustDB(t *testing.T) *sqlx.DB {
	t.Helper()

	ctx := context.Background()

	mysqlContainer, err := mysql.Run(ctx,
		"mysql:5.7.34",
		mysql.WithUsername("root"),
		mysql.WithPassword("testpass"),
		mysql.WithDatabase("fin_test"),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = mysqlContainer.Terminate(ctx)
	})

	connStr, err := mysqlContainer.ConnectionString(ctx, "charset=utf8mb4&parseTime=true&loc=Local&multiStatements=true")
	require.NoError(t, err)

	db, err := sqlx.Connect("mysql", connStr)
	require.NoError(t, err)

	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(schema)
	require.NoError(t, err)

	return db
}

func TestUsuarioRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewUsuarioRepository(db)

	user := &model.Usuario{
		DNI:       "12345678",
		Nombres:   "Juan",
		Apellidos: "Pérez",
		Correo:    "juan@test.com",
		Clave:     "$2a$10$hash",
		TMovil:    "04141234567",
		Estatus:   1,
	}

	id, err := repo.Create(user)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	found, err := repo.FindByEmail("juan@test.com")
	require.NoError(t, err)
	require.Equal(t, "Juan", found.Nombres)
	require.Equal(t, "Pérez", found.Apellidos)

	byID, err := repo.FindByID(int(id))
	require.NoError(t, err)
	require.Equal(t, "juan@test.com", byID.Correo)

	byID.Nombres = "Carlos"
	err = repo.Update(byID)
	require.NoError(t, err)

	updated, _ := repo.FindByID(int(id))
	require.Equal(t, "Carlos", updated.Nombres)

	err = repo.UpdatePassword(int(id), "newhash")
	require.NoError(t, err)
}

func TestPublicidadRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewPublicidadRepository(db)

	ad := &model.Publicidad{
		Titulo:         "Anuncio Test",
		Subtitulo:      "Subtítulo",
		Info:           "Descripción del anuncio",
		Link:           "https://example.com",
		Contacto:       "test@example.com",
		Dias:           30,
		Estatus:        1,
		IDSubcategoria: 1,
		IDPpublicidad:  1,
		IDUsuario:      1,
	}

	id, err := repo.Create(ad)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	found, err := repo.FindByID(int(id))
	require.NoError(t, err)
	require.Equal(t, "Anuncio Test", found.Titulo)

	all, err := repo.ListAll()
	require.NoError(t, err)
	require.Len(t, all, 1)

	byUser, err := repo.ListByUser(1, false)
	require.NoError(t, err)
	require.Len(t, byUser, 1)

	active, err := repo.ListActive()
	require.NoError(t, err)
	require.Len(t, active, 1)

	searchResult, err := repo.Search(1, 10, "Anuncio")
	require.NoError(t, err)
	require.GreaterOrEqual(t, searchResult.Total, 1)

	err = repo.SoftDelete(int(id))
	require.NoError(t, err)
}

func TestPedidoRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewPedidoRepository(db)

	pedido := &model.Pedido{
		IDUsuario:  1,
		IDServicio: 2,
		IDDServicio: "3",
		Cantidad:   1,
		Monto:      99.99,
		Estatus:    1,
	}

	id, err := repo.Create(pedido)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	err = repo.UpdateStatus(int(id), 2)
	require.NoError(t, err)
}

func TestPublicityPriceRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewPublicityPriceRepository(db)

	price := &model.Ppublicidad{
		Dias:          30,
		Monto:         49.99,
		Estatus:       1,
		IDUsuario:     1,
		IDPseccion:    1,
		IDTpublicidad: 1,
	}

	id, err := repo.Create(price)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	active, err := repo.ListActive()
	require.NoError(t, err)
	require.Len(t, active, 1)

	all, err := repo.ListAll()
	require.NoError(t, err)
	require.Len(t, all, 1)
}

func TestMenuRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewMenuRepository(db)

	parentIDPtr := func(v int) *int { return &v }

	parent := &model.Menu{
		Caption: "Principal",
		Icono:   "home",
		Link:    "/home",
		IDPadre: nil,
		Orden:   1,
		Estatus: 1,
	}

	pID, err := repo.Create(parent)
	require.NoError(t, err)
	require.Greater(t, pID, int64(0))

	child := &model.Menu{
		Caption: "Hijo",
		Icono:   "child",
		Link:    "/child",
		IDPadre: parentIDPtr(int(pID)),
		Orden:   2,
		Estatus: 1,
	}

	cID, err := repo.Create(child)
	require.NoError(t, err)
	require.Greater(t, cID, int64(0))

	all, err := repo.ListAll()
	require.NoError(t, err)
	require.Len(t, all, 2)

	found, err := repo.FindByID(int(pID))
	require.NoError(t, err)
	require.Equal(t, "Principal", found.Caption)

	found.Caption = "Actualizado"
	err = repo.Update(found)
	require.NoError(t, err)

	err = repo.Reorder(int(cID), 1)
	require.NoError(t, err)

	err = repo.AssignToProfile(1, []MenuPermissionItem{
		{IDMenu: int(pID), Permisos: "[\"read\"]"},
	})
	require.NoError(t, err)
}

func TestSocialRepository_Integration(t *testing.T) {
	db := mustDB(t)
	rRepo := NewRsocialesRepository(db)
	uRepo := NewUrsocialesRepository(db)

	social := &model.Rsociale{
		Nombre:  "Facebook",
		Estatus: 1,
		Icon:    "fab fa-facebook",
	}

	id, err := rRepo.Create(social)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	found, err := rRepo.FindByID(int(id))
	require.NoError(t, err)
	require.Equal(t, "Facebook", found.Nombre)

	all, err := rRepo.ListAll()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(all), 1)

	err = uRepo.Upsert(1, int(id), "https://facebook.com/user")
	require.NoError(t, err)

	list, err := uRepo.ListByUser(1)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(list), 1)
	require.Equal(t, "https://facebook.com/user", list[0].URL)

	err = uRepo.Delete(1, int(id))
	require.NoError(t, err)

	social.Nombre = "LinkedIn"
	err = rRepo.Update(social)
	require.NoError(t, err)

	err = rRepo.Delete(int(id))
	require.NoError(t, err)
}

func TestEntesRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewEntesRepository(db)

	ente := &model.Ente{
		Nombre:    "Ministerio de Prueba",
		Siglas:    "MP",
		Logo:      "/logos/mp.png",
		Tipo:      "Ministerio",
		RIF:       "G-20000000-0",
		Decreto:   "Decreto 123",
		Direccion: "Caracas, Venezuela",
	}

	id, err := repo.Create(ente)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	err = repo.AssignTax(fmt.Sprintf("%d", id), 1)
	require.NoError(t, err)
}

func TestImpuestoRepository_Integration(t *testing.T) {
	db := mustDB(t)
	repo := NewImpuestoRepository(db)

	tax := &model.Impuesto{
		Descripcion: "IVA",
		Tasa:        16.0,
		Estatus:     1,
	}

	id, err := repo.Create(tax)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	all, err := repo.ListAll()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(all), 1)
}

func TestMain(m *testing.M) {
	if os.Getenv("TESTCONTAINERS_RYUK_DISABLED") == "" {
		os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}
	os.Exit(m.Run())
}
