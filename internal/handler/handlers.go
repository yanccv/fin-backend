package handler

import (
	"github.com/fin-ai/api/internal/repository"
	"github.com/fin-ai/api/internal/service"
)

type Handlers struct {
	svc   *service.Services
	repos *repository.Repositories
}

func NewHandlers(svc *service.Services, repos *repository.Repositories) *Handlers {
	return &Handlers{svc: svc, repos: repos}
}
