package acpfeed

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientCreateFeed(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/feeds" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"feed_1","target_country":"US"}`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClientWithResponses(server.URL)
	if err != nil {
		t.Fatalf("NewClientWithResponses() error = %v", err)
	}
	response, err := client.CreateFeedWithResponse(t.Context(), CreateFeedRequest{TargetCountry: new("US")})
	if err != nil {
		t.Fatalf("CreateFeedWithResponse() error = %v", err)
	}
	if response.JSON201 == nil || response.JSON201.Id != "feed_1" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestClientFeedUpdateIDs(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"products":[{"id":"prod_1","variants":[],"last_update_id":"upd_1"}]}`))
		case http.MethodPatch:
			var body struct {
				Products []map[string]any `json:"products"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode upsert: %v", err)
			} else if len(body.Products) != 1 || body.Products[0]["id"] != "prod_1" {
				t.Errorf("unexpected products: %v", body.Products)
			} else if _, ok := body.Products[0]["last_update_id"]; ok {
				t.Error("upsert sent read-only last_update_id")
			}
			_, _ = w.Write([]byte(`{"id":"feed_1","accepted":true,"feed_update_id":"upd_2"}`))
		default:
			t.Errorf("unexpected method: %s", r.Method)
		}
	}))
	t.Cleanup(server.Close)

	client, err := NewClientWithResponses(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	list, err := client.GetFeedProductsWithResponse(t.Context(), "feed_1")
	if err != nil {
		t.Fatal(err)
	}
	if list.JSON200 == nil || len(list.JSON200.Products) != 1 {
		t.Fatalf("unexpected products: %#v", list.JSON200)
	}
	products := list.JSON200.Products
	result, err := client.UpsertFeedProductsWithResponse(t.Context(), "feed_1", UpsertProductsRequest{Products: products})
	if err != nil {
		t.Fatal(err)
	}
	if result.JSON200 == nil || result.JSON200.FeedUpdateId == nil || *result.JSON200.FeedUpdateId != "upd_2" {
		t.Fatalf("unexpected upsert response: %#v", result.JSON200)
	}
	if id := products[0].LastUpdateId; id == nil || *id != "upd_1" {
		t.Error("expected original product to retain last_update_id")
	}
}
