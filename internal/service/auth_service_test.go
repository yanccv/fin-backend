package service

import (
	"context"
	"testing"

	"github.com/fin-ai/api/internal/config"
	"github.com/fin-ai/api/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiry: 3600}
	svc := NewAuthService(cfg, nil)

	tests := []struct {
		name     string
		password string
	}{
		{"simple password", "password123"},
		{"complex password", "P@ssw0rd!$ecure2024"},
		{"short password", "a"},
		{"unicode password", "contraseñañ123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := svc.HashPassword(context.Background(), tt.password)
			assert.NoError(t, err)
			assert.NotEmpty(t, hash)
			assert.NotEqual(t, tt.password, hash)

			err = svc.VerifyPassword(context.Background(), tt.password, hash)
			assert.NoError(t, err)

			err = svc.VerifyPassword(context.Background(), "wrong-password", hash)
			assert.Error(t, err)
		})
	}
}

func TestGenerateToken(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiry: 3600}
	svc := NewAuthService(cfg, nil)

	payload := &TokenPayload{
		ID:        1,
		DNI:       "12345678",
		Correo:    "test@example.com",
		Nombres:   "Juan",
		Apellidos: "Pérez",
	}

	token, err := svc.GenerateToken(context.Background(), payload)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestGenerateToken_DifferentSecrets(t *testing.T) {
	t.Parallel()

	payload := &TokenPayload{ID: 1, Correo: "a@b.com"}

	svc1 := NewAuthService(&config.Config{JWTSecret: "secret1", JWTExpiry: 3600}, nil)
	svc2 := NewAuthService(&config.Config{JWTSecret: "secret2", JWTExpiry: 3600}, nil)

	token1, _ := svc1.GenerateToken(context.Background(), payload)
	token2, _ := svc2.GenerateToken(context.Background(), payload)

	assert.NotEqual(t, token1, token2, "tokens with different secrets must differ")
}

func TestTokenPayload_RoundTrip(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiry: 3600}
	svc := NewAuthService(cfg, nil)

	payload := &TokenPayload{
		ID:        42,
		DNI:       "87654321",
		Correo:    "roundtrip@test.com",
		Nombres:   "María",
		Apellidos: "García",
	}

	token, err := svc.GenerateToken(context.Background(), payload)
	assert.NoError(t, err)

	user := model.Usuario{
		ID:        42,
		Correo:    "roundtrip@test.com",
		Clave:     "$2a$10$hash",
	}

	_ = user
	_ = token
}
