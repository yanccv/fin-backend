package service

import (
	"bytes"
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

type enterpriseAssessmentResponse struct {
	TokenProperties struct {
		Valid         bool   `json:"valid"`
		Action        string `json:"action"`
		InvalidReason string `json:"invalidReason"`
	} `json:"tokenProperties"`
	RiskAnalysis struct {
		Score float64 `json:"score"`
	} `json:"riskAnalysis"`
}

func NewCaptchaService(cfg *config.Config) *CaptchaService {
	return &CaptchaService{cfg: cfg}
}

func (s *CaptchaService) Verify(ctx context.Context, token string) error {
	if s.cfg.CaptchaProject != "" && s.cfg.CaptchaAPIKey != "" && s.cfg.CaptchaSiteKey != "" {
		return s.verifyEnterprise(ctx, token)
	}
	if s.cfg.CaptchaSecret == "" {
		return nil
	}
	return s.verifyLegacy(ctx, token)
}

func (s *CaptchaService) verifyLegacy(ctx context.Context, token string) error {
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

func (s *CaptchaService) verifyEnterprise(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("captcha inválido")
	}

	payload := map[string]interface{}{
		"event": map[string]string{
			"token":          token,
			"siteKey":        s.cfg.CaptchaSiteKey,
			"expectedAction": "subscribe",
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("captcha encode: %w", err)
	}

	endpoint := fmt.Sprintf(
		"https://recaptchaenterprise.googleapis.com/v1/projects/%s/assessments?key=%s",
		url.PathEscape(s.cfg.CaptchaProject),
		url.QueryEscape(s.cfg.CaptchaAPIKey),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("captcha request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("captcha request: %w", err)
	}
	defer resp.Body.Close()

	var result enterpriseAssessmentResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("captcha decode: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("captcha inválido")
	}

	if !result.TokenProperties.Valid || result.TokenProperties.Action != "subscribe" {
		return fmt.Errorf("captcha inválido")
	}
	if result.RiskAnalysis.Score < s.cfg.CaptchaMinScore {
		return fmt.Errorf("captcha inválido")
	}

	return nil
}
