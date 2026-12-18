package middleware

import (
	"context"
	"net/http"
)

// PermissionResolver devuelve el mapa de permisos (menuID -> acciones) de un
// usuario. Se usa como fallback cuando el token no trae el contexto RBAC.
type PermissionResolver func(ctx context.Context, userID int) (map[int]map[string]bool, error)

// RequirePermission valida que el usuario tenga la acción `action` sobre el
// menú `menuID`. Los usuarios admin (perfiles.admin = 1) siempre pasan.
// Si el token no incluye permisos (sesión antigua), resuelve desde la BD vía
// `resolve`.
func RequirePermission(menuID int, action string, resolve PermissionResolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r)
			if claims == nil {
				http.Error(w, `{"success":false,"message":"No autorizado"}`, http.StatusUnauthorized)
				return
			}

			if claims.Admin {
				next.ServeHTTP(w, r)
				return
			}

			permisos := claims.Permisos
			if permisos == nil && resolve != nil {
				resolved, err := resolve(r.Context(), claims.ID)
				if err == nil {
					permisos = resolved
				}
			}

			if !permisos[menuID][action] {
				http.Error(w, `{"success":false,"message":"No tiene permisos para esta acción"}`, http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}