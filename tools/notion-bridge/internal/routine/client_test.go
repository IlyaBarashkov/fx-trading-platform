package routine_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/routine"
)

func TestClientFire(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		text           string
		status         int
		header         map[string]string
		body           string
		wantURL        string
		wantTextRunes  int
		wantErrStatus  int
		wantRetryAfter time.Duration
	}{
		{
			name:          "ok",
			text:          "hello",
			status:        http.StatusOK,
			body:          `{"type":"routine_fire","claude_code_session_id":"s1","claude_code_session_url":"https://claude.ai/code/s1"}`,
			wantURL:       "https://claude.ai/code/s1",
			wantTextRunes: 5,
		},
		{
			name:          "long text is cut by characters, not bytes",
			text:          strings.Repeat("ж", routine.MaxTextLen+10),
			status:        http.StatusOK,
			body:          `{"claude_code_session_url":"u"}`,
			wantURL:       "u",
			wantTextRunes: routine.MaxTextLen,
		},
		{
			name:           "rate limited",
			text:           "x",
			status:         http.StatusTooManyRequests,
			header:         map[string]string{"Retry-After": "120"},
			body:           `{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`,
			wantTextRunes:  1,
			wantErrStatus:  http.StatusTooManyRequests,
			wantRetryAfter: 2 * time.Minute,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("Authorization"); got != "Bearer tok" {
					t.Errorf("Authorization = %q", got)
				}
				if r.Header.Get("Anthropic-Version") == "" {
					t.Error("anthropic-version header is missing")
				}
				var req struct {
					Text string `json:"text"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if n := utf8.RuneCountInString(req.Text); n != tt.wantTextRunes {
					t.Errorf("text has %d characters, want %d", n, tt.wantTextRunes)
				}
				for k, v := range tt.header {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			c := routine.NewClient(srv.Client(), srv.URL+"/v1/claude_code/routines/trig_1/fire", "tok")
			s, err := c.Fire(t.Context(), tt.text)

			if tt.wantErrStatus != 0 {
				var apiErr *routine.APIError
				if !errors.As(err, &apiErr) {
					t.Fatalf("err = %v, want *routine.APIError", err)
				}
				if apiErr.Status != tt.wantErrStatus || apiErr.RetryAfter != tt.wantRetryAfter {
					t.Errorf("APIError = %+v, want status %d retry after %v", apiErr, tt.wantErrStatus, tt.wantRetryAfter)
				}
				return
			}
			if err != nil {
				t.Fatalf("Fire() error = %v", err)
			}
			if s.URL != tt.wantURL {
				t.Errorf("session URL = %q, want %q", s.URL, tt.wantURL)
			}
		})
	}
}
