package acppayment_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/sumup/acp"
	"github.com/sumup/acp/acpauth"
	"github.com/sumup/acp/acppayment"
)

func TestDelegatedPaymentHandler_Create(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)

	mockProvider := NewMockProvider(ctrl)
	mockProvider.EXPECT().
		DelegatePayment(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, req acppayment.DelegatePaymentRequest) (*acppayment.DelegatePaymentResponse, error) {
			requestCtx := acp.RequestContextFromContext(ctx)
			if requestCtx == nil {
				t.Fatal("expected request context on handler context")
			}
			if requestCtx.Authorization != "Bearer test-key" {
				t.Fatalf("unexpected authorization %q", requestCtx.Authorization)
			}
			if requestCtx.APIVersion != acp.APIVersion {
				t.Fatalf("unexpected api version %q", requestCtx.APIVersion)
			}
			requestCtx.IdempotentReplayed = true
			return &acppayment.DelegatePaymentResponse{
				Id:       "vt_1",
				Created:  time.Now().UTC(),
				Metadata: map[string]string{"source": "test"},
			}, nil
		})

	h := acppayment.NewHandler(mockProvider, acpauth.StaticTokenAuthorizer("test-key"))

	body := []byte(`{"payment_method":{"type":"card","card_number_type":"fpan","number":"4242424242424242","display_card_funding_type":"credit","metadata":{}},"allowance":{"reason":"one_time","max_amount":1000,"currency":"usd","checkout_session_id":"cs_1","merchant_id":"m_1","expires_at":"2026-12-31T00:00:00Z"},"risk_signals":[{"type":"card_testing","action":"authorized","score":0}],"metadata":{}}`)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/agentic_commerce/delegate_payment", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-key")
	req.Header.Set("API-Version", acp.APIVersion)
	req.Header.Set("Idempotency-Key", "idem-1")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Idempotent-Replayed"); got != "true" {
		t.Fatalf("Idempotent-Replayed = %q", got)
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDelegatedPaymentHandler(t *testing.T) {
	t.Parallel()

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)

		h := acppayment.NewHandler(NewMockProvider(ctrl), acpauth.StaticTokenAuthorizer("test-key"))

		body := []byte(`{"payment_method":{"type":"card","card_number_type":"fpan","number":"4242424242424242","display_card_funding_type":"credit","metadata":{}},"allowance":{"reason":"one_time","max_amount":1000,"currency":"usd","checkout_session_id":"cs_1","merchant_id":"m_1","expires_at":"2026-12-31T00:00:00Z"},"risk_signals":[{"type":"card_testing","action":"authorized","score":0}],"metadata":{}}`)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/agentic_commerce/delegate_payment", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("API-Version", acp.APIVersion)
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 got %d body=%s", rec.Code, rec.Body.String())
		}

		var got acp.Error
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode error response: %v", err)
		}
		if got.Code != acp.ErrorCode("missing_authorization") {
			t.Fatalf("expected missing_authorization got %q", got.Code)
		}
		if got.Message != "Authorization header is required" {
			t.Fatalf("unexpected message: %q", got.Message)
		}
	})

	t.Run("invalid request", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)

		h := acppayment.NewHandler(NewMockProvider(ctrl), acpauth.StaticTokenAuthorizer("test-key"))

		body := []byte(`{"payment_method":{"type":"card","card_number_type":"fpan","number":"4242424242424242","display_card_funding_type":"credit","display_last4":"42","metadata":{}},"allowance":{"reason":"one_time","max_amount":1000,"currency":"usd","checkout_session_id":"cs_1","merchant_id":"m_1","expires_at":"2026-12-31T00:00:00Z"},"risk_signals":[{"type":"card_testing","action":"authorized","score":0}],"metadata":{}}`)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/agentic_commerce/delegate_payment", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test-key")
		req.Header.Set("API-Version", acp.APIVersion)
		req.Header.Set("Idempotency-Key", "idem-1")
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422 got %d body=%s", rec.Code, rec.Body.String())
		}

		var got acp.Error
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode error response: %v", err)
		}
		if got.Code != acp.InvalidCard {
			t.Fatalf("expected invalid_card got %q", got.Code)
		}
		if got.Param == nil || *got.Param != "$.payment_method.display_last4" {
			t.Fatalf("unexpected param: %#v", got.Param)
		}
	})
}
