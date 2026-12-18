package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fin-ai/api/internal/config"
	"github.com/fin-ai/api/internal/model"
	"github.com/fin-ai/api/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	cfg    *config.Config
	repos  *repository.Repositories
	secret []byte
}

func NewAuthService(cfg *config.Config, repos *repository.Repositories) *AuthService {
	return &AuthService{
		cfg:   cfg,
		repos: repos,
		secret: []byte(cfg.JWTSecret),
	}
}

type TokenPayload struct {
	ID        int                   `json:"id"`
	DNI       string                `json:"dni"`
	Correo    string                `json:"correo"`
	Nombres   string                `json:"nombres"`
	Apellidos string                `json:"apellidos"`
	Foto      string                `json:"foto,omitempty"`
	Perfiles  []model.Perfil        `json:"perfiles,omitempty"`
	Admin     bool                  `json:"admin"`
	Permisos  map[int]map[string]bool `json:"permisos,omitempty"`
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, *TokenPayload, error) {
	user, err := s.repos.Usuarios.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, fmt.Errorf("credenciales inválidas")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Clave), []byte(password)); err != nil {
		return "", nil, fmt.Errorf("credenciales inválidas")
	}

	payload, err := s.ResolvePayload(ctx, user.ID)
	if err != nil {
		return "", nil, fmt.Errorf("credenciales inválidas")
	}

	token, err := s.GenerateToken(ctx, payload)
	if err != nil {
		return "", nil, fmt.Errorf("error al generar token")
	}

	return token, payload, nil
}

// ResolvePayload construye el payload del token con el contexto RBAC del
// usuario: perfiles (roles), flag admin y mapa de permisos por menú.
func (s *AuthService) ResolvePayload(ctx context.Context, userID int) (*TokenPayload, error) {
	user, err := s.repos.Usuarios.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("usuario: %w", err)
	}

	profiles, err := s.repos.Perfil.FindByUser(ctx, userID)
	if err != nil {
		profiles = []model.Perfil{}
	}

	admin := false
	for _, p := range profiles {
		if p.Admin == 1 {
			admin = true
			break
		}
	}

	permisos, err := s.repos.Menu.FindPermissionsByUser(ctx, userID)
	if err != nil {
		permisos = map[int]map[string]bool{}
	}

	return &TokenPayload{
		ID:        user.ID,
		DNI:       user.DNI,
		Correo:    user.Correo,
		Nombres:   user.Nombres,
		Apellidos: user.Apellidos,
		Foto:      user.Foto,
		Perfiles:  profiles,
		Admin:     admin,
		Permisos:  permisos,
	}, nil
}

func (s *AuthService) GenerateToken(ctx context.Context, payload *TokenPayload) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"iat":       now.Unix(),
		"jti":       fmt.Sprintf("%x", now.UnixNano()),
		"iss":       "fin-api",
		"nbf":       now.Add(1 * time.Second).Unix(),
		"exp":       now.Add(s.cfg.JWTExpiry).Unix(),
		"id":        payload.ID,
		"dni":       payload.DNI,
		"correo":    payload.Correo,
		"nombres":   payload.Nombres,
		"apellidos": payload.Apellidos,
		"foto":      payload.Foto,
		"perfiles":  payload.Perfiles,
		"admin":     payload.Admin,
		"permisos":  payload.Permisos,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *AuthService) HashPassword(ctx context.Context, password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *AuthService) VerifyPassword(ctx context.Context, password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
