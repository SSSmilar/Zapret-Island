package netcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckEndpoint_MeasuresPureTCPRTT(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tlsCfg := srv.Client().Transport.(*http.Transport).TLSClientConfig
	ep := checkEndpointWithTLS(context.Background(), srv.URL, false, tlsCfg)
	if !ep.OK {
		t.Fatalf("expected OK, got error: %s", ep.Error)
	}
	if ep.Status != http.StatusOK {
		t.Fatalf("status = %d, want 200", ep.Status)
	}
	if ep.LatencyMs <= 0 {
		t.Fatalf("expected positive LatencyMs, got %v", ep.LatencyMs)
	}
	if ep.RTTMs < 0 {
		t.Fatalf("unexpected negative RTTMs: %v", ep.RTTMs)
	}
}

func TestCheckEndpoint_HTTP403CountsAsOK(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	tlsCfg := srv.Client().Transport.(*http.Transport).TLSClientConfig
	ep := checkEndpointWithTLS(context.Background(), srv.URL, false, tlsCfg)
	if !ep.OK || ep.Status != http.StatusForbidden {
		t.Fatalf("expected OK on HTTP 403 CDN response, got %+v", ep)
	}
}
