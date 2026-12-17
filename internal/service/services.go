package service

import (
	"github.com/fin-ai/api/internal/config"
	"github.com/fin-ai/api/internal/repository"
)

type Services struct {
	Auth     *AuthService
	PayPal   *PayPalService
	Mail     *MailService
	File     *FileService
	Captcha  *CaptchaService
	Permisos *PermisosService
}

func NewServices(cfg *config.Config, repos *repository.Repositories) *Services {
	return &Services{
		Auth:     NewAuthService(cfg, repos),
		PayPal:   NewPayPalService(cfg),
		Mail:     NewMailService(cfg),
		File:     NewFileService(cfg),
		Captcha:  NewCaptchaService(cfg),
		Permisos: NewPermisosService(repos),
	}
}
