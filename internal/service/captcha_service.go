package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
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
	return s.VerifyAction(ctx, token, "subscribe")
}

func (s *CaptchaService) VerifyAction(ctx context.Context, token, action string) error {
	if action == "" {
		action = "subscribe"
	}
	if s.cfg.CaptchaProject != "" && s.cfg.CaptchaAPIKey != "" && s.cfg.CaptchaSiteKey != "" {
		return s.verifyEnterprise(ctx, token, action)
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

func (s *CaptchaService) verifyEnterprise(ctx context.Context, token, action string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("captcha inválido")
	}

	payload := map[string]interface{}{
		"event": map[string]string{
			"token":          token,
			"siteKey":        s.cfg.CaptchaSiteKey,
			"expectedAction": action,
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

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("captcha decode: %w", err)
	}

	var result enterpriseAssessmentResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("captcha decode: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Warn("captcha enterprise rechazado", "status", resp.StatusCode, "body", string(respBody))
		return fmt.Errorf("captcha inválido")
	}

	if !result.TokenProperties.Valid || result.TokenProperties.Action != action {
		slog.Warn("captcha enterprise token inválido",
			"valid", result.TokenProperties.Valid,
			"action", result.TokenProperties.Action,
			"invalidReason", result.TokenProperties.InvalidReason,
			"score", result.RiskAnalysis.Score,
		)
		return fmt.Errorf("captcha inválido")
	}
	if result.RiskAnalysis.Score < s.cfg.CaptchaMinScore {
		slog.Warn("captcha enterprise score bajo",
			"score", result.RiskAnalysis.Score,
			"minScore", s.cfg.CaptchaMinScore,
			"action", result.TokenProperties.Action,
		)
		return fmt.Errorf("captcha inválido")
	}

	return nil
}
