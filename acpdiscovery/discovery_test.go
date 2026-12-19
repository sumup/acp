package acpdiscovery

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sumup/acp"
)

func TestHandlerServesDiscoveryDocument(t *testing.T) {
	t.Parallel()

	handler, err := NewHandler(Document{
		Protocol: Protocol{
			Name:              ProtocolName,
			Version:           acp.APIVersion,
			SupportedVersions: []string{"2026-01-30", acp.APIVersion},
		},
		APIBaseURL: "https://merchant.example/acp",
		Transports: []Transport{TransportREST, TransportMCP},
		Capabilities: Capabilities{
			Services: []Service{ServiceCheckout, ServiceCarts},
		},
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, Path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=3600" {
		t.Fatalf("Cache-Control = %q", got)
	}
	var got Document
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Protocol.Version != acp.APIVersion {
		t.Fatalf("version = %q", got.Protocol.Version)
	}
}

func TestNewHandler(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		change func(*Document)
	}{
		{"latest version mismatch", func(d *Document) { d.Protocol.Version = "2026-01-30" }},
		{"invalid current date", func(d *Document) {
			d.Protocol.Version = "2026-02-30"
			d.Protocol.SupportedVersions = []string{d.Protocol.Version}
		}},
		{"invalid earlier date", func(d *Document) {
			d.Protocol.SupportedVersions = []string{"2026-1-30", acp.APIVersion}
		}},
		{"versions out of order", func(d *Document) {
			d.Protocol.SupportedVersions = []string{"2026-01-30", "2026-01-16", acp.APIVersion}
		}},
		{"missing transports", func(d *Document) { d.Transports = nil }},
		{"missing REST", func(d *Document) { d.Transports = []Transport{TransportMCP} }},
		{"unknown transport", func(d *Document) { d.Transports = []Transport{TransportREST, "other"} }},
		{"unknown service", func(d *Document) { d.Capabilities.Services = []Service{"other"} }},
		{"unknown intervention", func(d *Document) {
			d.Capabilities.InterventionTypes = []InterventionType{"other"}
		}},
		{"missing extension name", func(d *Document) { d.Capabilities.Extensions = []Extension{{}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			document := Document{
				Protocol: Protocol{
					Name:              ProtocolName,
					Version:           acp.APIVersion,
					SupportedVersions: []string{acp.APIVersion},
				},
				APIBaseURL:   "https://merchant.example/acp",
				Transports:   []Transport{TransportREST},
				Capabilities: Capabilities{Services: []Service{ServiceCheckout}},
			}
			tc.change(&document)
			if _, err := NewHandler(document); err == nil {
				t.Fatal("NewHandler() accepted invalid document")
			}
		})
	}
}
