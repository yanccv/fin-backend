package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fin-ai/api/internal/config"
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
	ID        int    `json:"id"`
	DNI       string `json:"dni"`
	Correo    string `json:"correo"`
	Nombres   string `json:"nombres"`
	Apellidos string `json:"apellidos"`
	Foto      string `json:"foto,omitempty"`
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, *TokenPayload, error) {
	user, err := s.repos.Usuarios.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, fmt.Errorf("credenciales inválidas")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Clave), []byte(password)); err != nil {
		return "", nil, fmt.Errorf("credenciales inválidas")
	}

	payload := &TokenPayload{
		ID:        user.ID,
		DNI:       user.DNI,
		Correo:    user.Correo,
		Nombres:   user.Nombres,
		Apellidos: user.Apellidos,
		Foto:      user.Foto,
	}

	token, err := s.GenerateToken(ctx, payload)
	if err != nil {
		return "", nil, fmt.Errorf("error al generar token")
	}

	return token, payload, nil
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
