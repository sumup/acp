package acpcheckout_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/sumup/acp"
	"github.com/sumup/acp/acpauth"
	"github.com/sumup/acp/acpcheckout"
)

func TestCheckoutHandler_Create(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	mockProvider := NewMockProvider(ctrl)
	mockProvider.EXPECT().
		CreateSession(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, req acpcheckout.CheckoutSessionCreateRequest) (*acpcheckout.CheckoutSessionBase, error) {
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
			return &acpcheckout.CheckoutSessionBase{
				Id:                 "cs_1",
				Currency:           "USD",
				Status:             acpcheckout.CheckoutSessionBaseStatusInProgress,
				FulfillmentOptions: []acpcheckout.CheckoutSessionBase_FulfillmentOptions_Item{},
				LineItems:          []acpcheckout.LineItem{},
				Links:              []acpcheckout.Link{},
				Messages:           []acpcheckout.CheckoutSessionBase_Messages_Item{},
			}, nil
		})

	h := acpcheckout.NewHandler(mockProvider, acpauth.StaticTokenAuthorizer("test-key"))

	body := []byte(`{"capabilities":{},"currency":"USD","line_items":[{"id":"sku_1"}]}`)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout_sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-key")
	req.Header.Set("API-Version", acp.APIVersion)
	req.Header.Set("Idempotency-Key", "idem-1")
	req.Header.Set("Idempotent-Replayed", "true")
	req.Header.Set("Timestamp", "2026-04-17T10:30:00.123+02:00")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)
	if rec.Header().Get("Idempotent-Replayed") != "" {
		t.Fatal("client cannot mark a replay")
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCheckoutHandler_WithServeMux(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	mockProvider := NewMockProvider(ctrl)
	mockProvider.EXPECT().
		CreateSession(gomock.Any(), gomock.Any()).
		Return(&acpcheckout.CheckoutSessionBase{
			Id:                 "cs_1",
			Currency:           "USD",
			Status:             acpcheckout.CheckoutSessionBaseStatusInProgress,
			FulfillmentOptions: []acpcheckout.CheckoutSessionBase_FulfillmentOptions_Item{},
			LineItems:          []acpcheckout.LineItem{},
			Links:              []acpcheckout.Link{},
			Messages:           []acpcheckout.CheckoutSessionBase_Messages_Item{},
		}, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	h := acpcheckout.NewHandler(mockProvider, acpauth.StaticTokenAuthorizer("test-key"), acpcheckout.WithServeMux(mux))

	healthReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	healthRec := httptest.NewRecorder()
	h.ServeHTTP(healthRec, healthReq)

	if healthRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 got %d body=%s", healthRec.Code, healthRec.Body.String())
	}

	checkoutBody := []byte(`{"capabilities":{},"currency":"USD","line_items":[{"id":"sku_1"}]}`)
	checkoutReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout_sessions", bytes.NewReader(checkoutBody))
	checkoutReq.Header.Set("Content-Type", "application/json")
	checkoutReq.Header.Set("Authorization", "Bearer test-key")
	checkoutReq.Header.Set("API-Version", acp.APIVersion)
	checkoutReq.Header.Set("Idempotency-Key", "idem-1")
	checkoutRec := httptest.NewRecorder()

	h.ServeHTTP(checkoutRec, checkoutReq)

	if checkoutRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d body=%s", checkoutRec.Code, checkoutRec.Body.String())
	}
}

func TestCheckoutHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid timestamp", func(t *testing.T) {
		t.Parallel()

		h := acpcheckout.NewHandler(NewMockProvider(gomock.NewController(t)), acpauth.StaticTokenAuthorizer("test-key"))
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/checkout_sessions/cs_1", nil)
		req.Header.Set("Authorization", "Bearer test-key")
		req.Header.Set("API-Version", acp.APIVersion)
		req.Header.Set("Timestamp", "2026-04-17")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var got acp.Error
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Code != acp.ErrorCode(acp.InvalidRequest) {
			t.Fatalf("unexpected error: %v", &got)
		}
	})

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)

		h := acpcheckout.NewHandler(NewMockProvider(ctrl), acpauth.StaticTokenAuthorizer("test-key"))

		body := []byte(`{"capabilities":{},"currency":"USD","line_items":[{"id":"sku_1"}]}`)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout_sessions", bytes.NewReader(body))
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
		if got.Code != "missing_authorization" {
			t.Fatalf("expected missing_authorization got %q", got.Code)
		}
	})

	t.Run("semantic validation error", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)

		h := acpcheckout.NewHandler(NewMockProvider(ctrl), acpauth.StaticTokenAuthorizer("test-key"))

		body := []byte(`{"capabilities":{},"currency":"USD","line_items":[]}`)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout_sessions", bytes.NewReader(body))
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
		if got.Param == nil || *got.Param != "$.line_items" {
			t.Fatalf("unexpected param: %#v", got.Param)
		}
	})
}

func TestWithUnreleasedFields(t *testing.T) {
	t.Parallel()
	const create = `{"capabilities":{},"currency":"usd","line_items":[{"id":"sku","url":"https://shop.example/sku","suggested_price":{"amount":500,"source":{"feed_id":"feed","feed_update_id":"upd"},"observed_at":"2026-05-20T14:35:00Z"}}]}`
	const complete = `{"fulfillment_details":{"name":"Alice"},"payment_data":{"handler_id":"card_tokenized","instrument":{"type":"card","credential":{"type":"spt","token":"spt_demo"}}}}`
	post := func(t *testing.T, provider acpcheckout.Provider, path, body string, opts ...acpcheckout.Option) *httptest.ResponseRecorder {
		t.Helper()
		h := acpcheckout.NewHandler(provider, acpauth.StaticTokenAuthorizer("test-key"), opts...)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/checkout_sessions"+path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test-key")
		req.Header.Set("API-Version", acp.APIVersion)
		req.Header.Set("Idempotency-Key", "idem-1")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	t.Run("stable rejects draft fields", func(t *testing.T) {
		t.Parallel()
		provider := NewMockProvider(gomock.NewController(t))
		for path, body := range map[string]string{"": create, "/cs/complete": complete} {
			rec := post(t, provider, path, body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
			}
		}
	})
	t.Run("seller receives price source and URL", func(t *testing.T) {
		t.Parallel()
		provider := NewMockProvider(gomock.NewController(t))
		provider.EXPECT().CreateSession(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, req acpcheckout.CheckoutSessionCreateRequest) (*acpcheckout.CheckoutSessionBase, error) {
			item := req.LineItems[0]
			price := item.SuggestedPrice
			if item.Url == nil || *item.Url != "https://shop.example/sku" {
				t.Fatalf("item URL = %v", item.Url)
			}
			if price == nil || price.Amount != 500 || price.ObservedAt.IsZero() {
				t.Fatalf("suggested price = %+v", price)
			}
			if price.Source.FeedId != "feed" || price.Source.FeedUpdateId == nil || *price.Source.FeedUpdateId != "upd" {
				t.Fatalf("unexpected source: %+v", price.Source)
			}
			return &acpcheckout.CheckoutSessionBase{Id: "cs"}, nil
		})
		rec := post(t, provider, "", create, acpcheckout.WithUnreleasedFields())
		if rec.Code != http.StatusCreated {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("missing feed ID", func(t *testing.T) {
		t.Parallel()
		body := strings.Replace(create, `"feed_id":"feed",`, "", 1)
		rec := post(t, NewMockProvider(gomock.NewController(t)), "", body, acpcheckout.WithUnreleasedFields())
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("seller receives final fulfillment details", func(t *testing.T) {
		t.Parallel()
		provider := NewMockProvider(gomock.NewController(t))
		provider.EXPECT().CompleteSession(gomock.Any(), "cs", gomock.Any()).DoAndReturn(func(_ context.Context, _ string, req acpcheckout.CheckoutSessionCompleteRequest) (acpcheckout.CheckoutSessionWithOrder, error) {
			details := req.FulfillmentDetails
			if details == nil || details.Name == nil || *details.Name != "Alice" {
				t.Fatalf("unexpected details: %+v", details)
			}
			return acpcheckout.CheckoutSessionWithOrder{}, nil
		})
		rec := post(t, provider, "/cs/complete", complete, acpcheckout.WithUnreleasedFields())
		if rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	})
}
