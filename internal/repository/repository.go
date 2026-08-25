package repository

import (
	"fmt"

	"github.com/fin-ai/api/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql" // chamilo LMS permanece en MySQL
	_ "github.com/jackc/pgx/v5/stdlib" // fin migrada a PostgreSQL
)

type Repositories struct {
	FinDB     *sqlx.DB
	ChamiloDB *sqlx.DB

	Usuarios          *UsuarioRepository
	Publicidad        *PublicidadRepository
	Agenda            *AgendaRepository
	Menu              *MenuRepository
	Session           *SessionRepository
	Pais              *PaisRepository
	Ciudad            *CiudadRepository
	Categoria         *CategoriaRepository
	Subcategoria      *SubcategoriaRepository
	Aasesoria         *AasesoriaRepository
	Profesion         *ProfesionRepository
	Perfil            *PerfilRepository
	Pagina            *PaginaRepository
	PublicityType     *PublicityTypeRepository
	PublicityPrice    *PublicityPriceRepository
	PublicitySeccion  *PublicitySeccionRepository
	Contacto          *ContactoRepository
	Suscripcion       *SuscripcionRepository
	Course            *CourseRepository
	Formacion         *FormacionRepository
	Experiencia       *ExperienciaRepository
	Rsociales         *RsocialesRepository
	Ursociales        *UrsocialesRepository
	Servicio          *ServicioRepository
	Pedido            *PedidoRepository
	Entes             *EntesRepository
	Impuesto          *ImpuestoRepository
	Estado            *EstadoRepository
	Permiso           *PermisoRepository
	Musuario          *MusuarioRepository
}

func NewRepositories(cfg *config.Config) (*Repositories, error) {
	// DSN keyword=value: evita URL-encoding de caracteres especiales en la password.
	finDSN := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		cfg.DBFin.Host, cfg.DBFin.Port, cfg.DBFin.User, cfg.DBFin.Password, cfg.DBFin.DBName)

	finDB, err := sqlx.Connect("pgx", finDSN)
	if err != nil {
		return nil, fmt.Errorf("fin db: %w", err)
	}
	finDB.SetMaxOpenConns(25)
	finDB.SetMaxIdleConns(5)

	chamiloDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		cfg.DBChamilo.User, cfg.DBChamilo.Password, cfg.DBChamilo.Host, cfg.DBChamilo.Port, cfg.DBChamilo.DBName)

	chamiloDB, err := sqlx.Connect("mysql", chamiloDSN)
	if err != nil {
		return nil, fmt.Errorf("chamilo db: %w", err)
	}
	chamiloDB.SetMaxOpenConns(10)
	chamiloDB.SetMaxIdleConns(3)

	return &Repositories{
		FinDB:     finDB,
		ChamiloDB: chamiloDB,
		Usuarios:          NewUsuarioRepository(finDB),
		Publicidad:        NewPublicidadRepository(finDB),
		Agenda:            NewAgendaRepository(finDB),
		Menu:              NewMenuRepository(finDB),
		Session:           NewSessionRepository(chamiloDB),
		Pais:              NewPaisRepository(finDB),
		Ciudad:            NewCiudadRepository(finDB),
		Categoria:         NewCategoriaRepository(finDB),
		Subcategoria:      NewSubcategoriaRepository(finDB),
		Aasesoria:         NewAasesoriaRepository(finDB),
		Profesion:         NewProfesionRepository(finDB),
		Perfil:            NewPerfilRepository(finDB),
		Pagina:            NewPaginaRepository(finDB),
		PublicityType:     NewPublicityTypeRepository(finDB),
		PublicityPrice:    NewPublicityPriceRepository(finDB),
		PublicitySeccion:  NewPublicitySeccionRepository(finDB),
		Contacto:          NewContactoRepository(finDB),
		Suscripcion:       NewSuscripcionRepository(finDB),
		Course:            NewCourseRepository(chamiloDB),
		Formacion:         NewFormacionRepository(finDB),
		Experiencia:       NewExperienciaRepository(finDB),
		Rsociales:         NewRsocialesRepository(finDB),
		Ursociales:        NewUrsocialesRepository(finDB),
		Servicio:          NewServicioRepository(finDB),
		Pedido:            NewPedidoRepository(finDB),
		Entes:             NewEntesRepository(finDB),
		Impuesto:          NewImpuestoRepository(finDB),
		Estado:            NewEstadoRepository(finDB),
		Permiso:           NewPermisoRepository(finDB),
		Musuario:          NewMusuarioRepository(finDB),
	}, nil
}

func (r *Repositories) Close() {
	if r.FinDB != nil {
		r.FinDB.Close()
	}
	if r.ChamiloDB != nil {
		r.ChamiloDB.Close()
	}
}
