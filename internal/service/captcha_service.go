package service

import (
	"context"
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

func (s *CaptchaService) Verify(ctx context.Context, token string) error {
	if s.cfg.CaptchaSecret == "" {
		return nil
	}

	data := url.Values{
		"secret":   {s.cfg.CaptchaSecret},
		"response": {token},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.CaptchaURL,
		strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("captcha request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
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
