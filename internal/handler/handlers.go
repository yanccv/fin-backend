package handler

import (
	"github.com/fin-ai/api/internal/config"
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
