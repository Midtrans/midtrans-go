package midtrans

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHttpClientCallUsesOptionsContext(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"status_code\":\"200\"}"))
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := &HttpClientImplementation{
		HttpClient: server.Client(),
		Logger:     GetDefaultLogger(Sandbox),
	}

	var response map[string]interface{}
	err := client.Call(http.MethodGet, server.URL, nil, &ConfigOptions{Ctx: ctx}, nil, &response)
	if err == nil {
		t.Fatalf("expected error from canceled Options.Ctx, got nil (server hits=%d)", hits)
	}
	if hits != 0 {
		t.Fatalf("expected canceled context to prevent request, got %d hits", hits)
	}
}
