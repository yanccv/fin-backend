package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/fin-ai/api/internal/config"
)

type CaptchaService struct {
	cfg *config.Config
}

type captchaResponse struct {
	Success bool `json:"success"`
}

func NewCaptchaService(cfg *config.Config) *CaptchaService {
	return &CaptchaService{cfg: cfg}
}

func (s *CaptchaService) Verify(token string) error {
	if s.cfg.CaptchaSecret == "" {
		return nil
	}

	data := url.Values{
		"secret":   {s.cfg.CaptchaSecret},
		"response": {token},
	}

	resp, err := http.Post(s.cfg.CaptchaURL,
		"application/x-www-form-urlencoded",
		strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("captcha request: %w", err)
	}
	defer resp.Body.Close()

	var result captchaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("captcha decode: %w", err)
	}

	if !result.Success {
		return fmt.Errorf("captcha inválido")
	}

	return nil
}
