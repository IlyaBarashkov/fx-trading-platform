package app

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpsHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "liveness", method: http.MethodGet, path: "/healthz", want: http.StatusOK},
		{name: "readiness", method: http.MethodGet, path: "/readyz", want: http.StatusOK},
		{name: "unknown path", method: http.MethodGet, path: "/nope", want: http.StatusNotFound},
		{name: "wrong method", method: http.MethodPost, path: "/healthz", want: http.StatusMethodNotAllowed},
		{name: "extra route", method: http.MethodPost, path: "/extra", want: http.StatusAccepted},
	}

	h := opsHandler(func(mux *http.ServeMux) {
		mux.HandleFunc("POST /extra", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		})
	})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, http.NoBody)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.want)
			}
		})
	}
}

func TestServeShutsDownOnCancel(t *testing.T) {
	t.Parallel()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	logger := slog.New(slog.DiscardHandler)
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, Config{Name: "test", ShutdownTimeout: time.Second}, logger, lis)
	}()

	url := "http://" + lis.Addr().String() + "/healthz"
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz: status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return after cancel")
	}
}

func TestEnv(t *testing.T) {
	t.Setenv("APP_TEST_SET", "value")
	t.Setenv("APP_TEST_EMPTY", "")

	if got := Env("APP_TEST_SET", "def"); got != "value" {
		t.Errorf("Env(set) = %q, want %q", got, "value")
	}
	if got := Env("APP_TEST_EMPTY", "def"); got != "def" {
		t.Errorf("Env(empty) = %q, want %q", got, "def")
	}
	if got := Env("APP_TEST_MISSING", "def"); got != "def" {
		t.Errorf("Env(missing) = %q, want %q", got, "def")
	}
}
