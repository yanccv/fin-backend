package handler

import (
	"context"
	"net/http"

	"github.com/fin-ai/api/internal/config"
	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/repository"
	"github.com/fin-ai/api/internal/service"
)

type Handlers struct {
	cfg   *config.Config
	svc   *service.Services
	repos *repository.Repositories
}

func NewHandlers(cfg *config.Config, svc *service.Services, repos *repository.Repositories) *Handlers {
	return &Handlers{cfg: cfg, svc: svc, repos: repos}
}

// RequirePermission expone el middleware de control de accesos construido con
// el resolver de permisos del repositorio de menús.
func (h *Handlers) RequirePermission(menuID int, action string) func(http.Handler) http.Handler {
	resolve := func(ctx context.Context, userID int) (map[int]map[string]bool, error) {
		return h.repos.Menu.FindPermissionsByUser(ctx, userID)
	}
	return middleware.RequirePermission(menuID, action, resolve)
}
