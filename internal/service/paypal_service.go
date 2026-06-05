package service

import (
	"context"
	"fmt"

	"github.com/fin-ai/api/internal/config"
	paypal "github.com/plutov/paypal/v4"
)

type PayPalService struct {
	cfg *config.Config
}

func NewPayPalService(cfg *config.Config) *PayPalService {
	return &PayPalService{cfg: cfg}
}

func (s *PayPalService) CreatePayment(ctx context.Context, amount float64, returnURL, cancelURL string) (string, string, error) {
	apiBase := paypal.APIBaseLive
	if s.cfg.PayPalMode == "sandbox" {
		apiBase = paypal.APIBaseSandBox
	}

	client, err := paypal.NewClient(s.cfg.PayPalClientID, s.cfg.PayPalSecret, apiBase)
	if err != nil {
		return "", "", fmt.Errorf("paypal client: %w", err)
	}

	order, err := client.CreateOrder(
		ctx,
		string(paypal.OrderIntentCapture),
		[]paypal.PurchaseUnitRequest{
			{
				Amount: &paypal.PurchaseUnitAmount{
					Currency: "USD",
					Value:    fmt.Sprintf("%.2f", amount),
				},
			},
		},
		nil,
		&paypal.ApplicationContext{
			ReturnURL: returnURL,
			CancelURL: cancelURL,
			UserAction: paypal.UserActionPayNow,
		},
	)
	if err != nil {
		return "", "", fmt.Errorf("paypal create order: %w", err)
	}

	var approvalURL string
	for _, link := range order.Links {
		if link.Rel == "payer-action" {
			approvalURL = link.Href
			break
		}
	}

	return order.ID, approvalURL, nil
}

func (s *PayPalService) CapturePayment(ctx context.Context, orderID string) (string, error) {
	apiBase := paypal.APIBaseLive
	if s.cfg.PayPalMode == "sandbox" {
		apiBase = paypal.APIBaseSandBox
	}

	client, err := paypal.NewClient(s.cfg.PayPalClientID, s.cfg.PayPalSecret, apiBase)
	if err != nil {
		return "", fmt.Errorf("paypal client: %w", err)
	}

	capture, err := client.CaptureOrder(ctx, orderID, paypal.CaptureOrderRequest{})
	if err != nil {
		return "", fmt.Errorf("paypal capture order: %w", err)
	}

	captureID := ""
	if len(capture.PurchaseUnits) > 0 && capture.PurchaseUnits[0].Payments != nil {
		captures := capture.PurchaseUnits[0].Payments.Captures
		if len(captures) > 0 {
			captureID = captures[0].ID
		}
	}

	return captureID, nil
}
