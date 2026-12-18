package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/fin-ai/api/internal/model"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserDataKey contextKey = "user-data"

type UserClaims struct {
	ID        int                     `json:"id"`
	DNI       string                  `json:"dni"`
	Correo    string                  `json:"correo"`
	Nombres   string                  `json:"nombres"`
	Apellidos string                  `json:"apellidos"`
	Perfiles  []model.Perfil          `json:"perfiles,omitempty"`
	Admin     bool                    `json:"admin"`
	Permisos  map[int]map[string]bool `json:"permisos,omitempty"`
	jwt.RegisteredClaims
}

func Auth(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"success":false,"message":"Token requerido"}`, http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				http.Error(w, `{"success":false,"message":"Formato de token inválido"}`, http.StatusUnauthorized)
				return
			}

			claims := &UserClaims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
				return secret, nil
			}, jwt.WithLeeway(60*time.Second))

			if err != nil || !token.Valid {
				http.Error(w, `{"success":false,"message":"Token inválido o expirado"}`, http.StatusUnauthorized)
				return
			}

			now := time.Now()
			totalLife := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
			remaining := claims.ExpiresAt.Time.Sub(now)

			if remaining < totalLife/2 {
				newClaims := *claims
				newClaims.IssuedAt = jwt.NewNumericDate(now)
				newClaims.NotBefore = nil
				newClaims.ExpiresAt = jwt.NewNumericDate(now.Add(10 * time.Hour))

				newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &newClaims)
				if signed, err := newToken.SignedString(secret); err == nil {
					w.Header().Set("X-Renewed-Token", signed)
				}
			}

			ctx := context.WithValue(r.Context(), UserDataKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserClaims(r *http.Request) *UserClaims {
	if claims, ok := r.Context().Value(UserDataKey).(*UserClaims); ok {
		return claims
	}
	return nil
}

// OptionalAuth adjunta los claims al contexto cuando la petición trae un JWT
// válido, pero no rechaza las peticiones sin token. Permite que el alta desde
// el panel (autenticada) no exija captcha, mientras el registro público sí.
func OptionalAuth(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				next.ServeHTTP(w, r)
				return
			}

			claims := &UserClaims{}
			token, err := jwt.ParseWithClaims(strings.TrimPrefix(header, "Bearer "), claims, func(t *jwt.Token) (interface{}, error) {
				return secret, nil
			}, jwt.WithLeeway(60*time.Second))
			if err != nil || !token.Valid {
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), UserDataKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
