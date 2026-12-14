package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDefaultKuroClientRejectsPlaintextHTTP(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(proxyScanResponse{Decision: "PASSED"})
	}))
	defer server.Close()

	t.Setenv("KURO_URL", server.URL)
	t.Setenv("KURO_ALLOW_INSECURE_HTTP", "")

	blocked, _, err := (&defaultKuroClient{}).Scan("/tmp/test", "owner/repo", "sha-http", "main")

	if err == nil {
		t.Fatal("expected plaintext KURO_URL to be rejected, got nil error")
	}
	if !strings.Contains(err.Error(), "KURO_ALLOW_INSECURE_HTTP") {
		t.Fatalf("error should mention KURO_ALLOW_INSECURE_HTTP, got %q", err)
	}
	if blocked {
		t.Fatal("rejected request should not be reported as a scan block")
	}
	if hits.Load() != 0 {
		t.Fatalf("plaintext request reached the API server %d time(s)", hits.Load())
	}
}

func TestDefaultKuroClientAllowsExplicitPlaintextHTTP(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(proxyScanResponse{Decision: "PASSED"})
	}))
	defer server.Close()

	t.Setenv("KURO_URL", server.URL)
	t.Setenv("KURO_ALLOW_INSECURE_HTTP", "1")

	blocked, findings, err := (&defaultKuroClient{}).Scan("/tmp/test", "owner/repo", "sha-http-ok", "main")

	if err != nil {
		t.Fatalf("expected explicit plaintext opt-in to succeed, got %v", err)
	}
	if blocked || len(findings) != 0 {
		t.Fatalf("expected clean pass, got blocked=%v findings=%d", blocked, len(findings))
	}
	if hits.Load() != 1 {
		t.Fatalf("expected one API request, got %d", hits.Load())
	}
}

func TestResolveKuroURL(t *testing.T) {
	plaintextEndpoint := "http" + "://api:8080"
	cases := []struct {
		name     string
		url      string
		insecure string
		want     string
		wantErr  bool
	}{
		{name: "default", url: "", insecure: "", want: "https://api:8080"},
		{name: "https", url: "https://api.internal:8443", insecure: "", want: "https://api.internal:8443"},
		{name: "http rejected", url: plaintextEndpoint, insecure: "", wantErr: true},
		{name: "http allowed with 1", url: plaintextEndpoint, insecure: "1", want: plaintextEndpoint},
		{name: "http allowed with true", url: plaintextEndpoint, insecure: "TRUE", want: plaintextEndpoint},
		{name: "unsupported scheme", url: "ftp://api:8080", insecure: "1", wantErr: true},
		{name: "missing host", url: "https://", insecure: "", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("KURO_URL", tc.url)
			t.Setenv("KURO_ALLOW_INSECURE_HTTP", tc.insecure)

			got, err := resolveKuroURL()

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.url)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("resolveKuroURL() = %q, want %q", got, tc.want)
			}
		})
	}
}
