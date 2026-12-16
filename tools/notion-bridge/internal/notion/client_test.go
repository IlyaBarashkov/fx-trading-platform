package notion_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/notion"
)

func TestClientComment(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		body       string
		wantText   string
		wantDisc   string
		wantStatus int // APIError status, 0 when no error is expected
	}{
		{
			name:   "ok",
			status: http.StatusOK,
			body: `{"object":"comment","id":"c1","discussion_id":"d1",
				"parent":{"type":"page_id","page_id":"p1"},"created_by":{"object":"user","id":"u1"},
				"rich_text":[{"type":"text","plain_text":"@claude "},{"type":"mention","plain_text":"review this"}]}`,
			wantText: "@claude review this",
			wantDisc: "d1",
		},
		{
			name:       "not found",
			status:     http.StatusNotFound,
			body:       `{"object":"error","status":404,"code":"object_not_found","message":"no such comment"}`,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "html error page",
			status:     http.StatusBadGateway,
			body:       `<html>bad gateway</html>`,
			wantStatus: http.StatusBadGateway,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v1/comments/c1" {
					t.Errorf("request = %s %s, want GET /v1/comments/c1", r.Method, r.URL.Path)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer tok" {
					t.Errorf("Authorization = %q", got)
				}
				if r.Header.Get("Notion-Version") == "" {
					t.Error("Notion-Version header is missing")
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			c := notion.NewClient(srv.Client(), srv.URL+"/", "tok")
			cm, err := c.Comment(t.Context(), "c1")

			if tt.wantStatus != 0 {
				var apiErr *notion.APIError
				if !errors.As(err, &apiErr) {
					t.Fatalf("err = %v, want *notion.APIError", err)
				}
				if apiErr.Status != tt.wantStatus {
					t.Errorf("status = %d, want %d", apiErr.Status, tt.wantStatus)
				}
				return
			}
			if err != nil {
				t.Fatalf("Comment() error = %v", err)
			}
			if got := cm.Text(); got != tt.wantText {
				t.Errorf("Text() = %q, want %q", got, tt.wantText)
			}
			if got := cm.SpanTypes(); got != "text,mention" {
				t.Errorf("SpanTypes() = %q, want %q", got, "text,mention")
			}
			if cm.DiscussionID != tt.wantDisc {
				t.Errorf("DiscussionID = %q, want %q", cm.DiscussionID, tt.wantDisc)
			}
		})
	}
}
