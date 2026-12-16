package bridge_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/bridge"
	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/notion"
	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/routine"
)

const secret = "secret_test"

// fakeNotion returns comments by id and can fail on demand.
type fakeNotion struct {
	mu       sync.Mutex
	comments map[string]notion.Comment
	fail     error
}

func (f *fakeNotion) Comment(_ context.Context, id string) (notion.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return notion.Comment{}, f.fail
	}
	return f.comments[id], nil
}

// fakeRoutine records every fire.
type fakeRoutine struct {
	mu    sync.Mutex
	texts []string
}

func (f *fakeRoutine) Fire(_ context.Context, text string) (routine.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.texts = append(f.texts, text)
	return routine.Session{URL: "https://claude.ai/code/s"}, nil
}

func (f *fakeRoutine) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.texts)
}

const commentID = "c1"

func comment(text string) notion.Comment {
	id := commentID
	return notion.Comment{
		ID:           id,
		DiscussionID: "disc-" + id,
		Parent:       notion.Parent{Type: "page_id", PageID: "page-1"},
		RichText:     []notion.RichText{{PlainText: text}},
	}
}

func commentEvent() string {
	return `{"id":"evt-` + commentID + `","type":"comment.created","entity":{"id":"` + commentID +
		`","type":"comment"},"data":{"page_id":"1f2e-3d4c"}}`
}

func post(t *testing.T, h http.Handler, body, signature string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/notion", strings.NewReader(body))
	if signature != "" {
		req.Header.Set(notion.SignatureHeader, signature)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		secret    string
		body      string
		badSig    bool
		comments  map[string]notion.Comment
		want      int
		wantFires int
	}{
		{
			name:   "verification request in setup mode",
			secret: "",
			body:   `{"verification_token":"secret_new"}`,
			want:   http.StatusOK,
		},
		{
			name:   "event before secret is configured",
			secret: "",
			body:   commentEvent(),
			want:   http.StatusServiceUnavailable,
		},
		{
			name:   "bad signature",
			secret: secret,
			body:   commentEvent(),
			badSig: true,
			want:   http.StatusUnauthorized,
		},
		{
			name:   "invalid json",
			secret: secret,
			body:   `{`,
			want:   http.StatusBadRequest,
		},
		{
			name:   "other event type is acknowledged",
			secret: secret,
			body:   `{"id":"e","type":"page.content_updated","entity":{"id":"p","type":"page"}}`,
			want:   http.StatusOK,
		},
		{
			name:     "comment without trigger",
			secret:   secret,
			body:     commentEvent(),
			comments: map[string]notion.Comment{commentID: comment("looks good")},
			want:     http.StatusOK,
		},
		{
			name:      "comment with trigger fires the routine",
			secret:    secret,
			body:      commentEvent(),
			comments:  map[string]notion.Comment{commentID: comment("@Claude can you review this ADR?")},
			want:      http.StatusOK,
			wantFires: 1,
		},
		{
			name:     "Claude's own reply is ignored",
			secret:   secret,
			body:     commentEvent(),
			comments: map[string]notion.Comment{commentID: comment(bridge.BotMarker + " Done, @claude here")},
			want:     http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := &fakeRoutine{}
			h := bridge.New(bridge.Config{Secret: tt.secret, Trigger: "@claude"},
				&fakeNotion{comments: tt.comments}, r, slog.New(slog.DiscardHandler))

			sig := notion.Sign(tt.secret, []byte(tt.body))
			if tt.badSig {
				sig = notion.Sign("secret_wrong", []byte(tt.body))
			}
			if got := post(t, h, tt.body, sig); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
			if got := r.count(); got != tt.wantFires {
				t.Errorf("fires = %d, want %d", got, tt.wantFires)
			}
		})
	}
}

func TestHandlerFiresOncePerComment(t *testing.T) {
	t.Parallel()

	r := &fakeRoutine{}
	h := bridge.New(bridge.Config{Secret: secret, Trigger: "@claude"},
		&fakeNotion{comments: map[string]notion.Comment{commentID: comment("@claude hi")}},
		r, slog.New(slog.DiscardHandler))

	body := commentEvent()
	sig := notion.Sign(secret, []byte(body))

	// Notion retries deliveries, sometimes while the first is still running.
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if got := post(t, h, body, sig); got != http.StatusOK {
				t.Errorf("status = %d, want 200", got)
			}
		})
	}
	wg.Wait()

	if got := r.count(); got != 1 {
		t.Errorf("fires = %d, want 1", got)
	}
}

func TestHandlerRetriesAfterFailure(t *testing.T) {
	t.Parallel()

	n := &fakeNotion{
		comments: map[string]notion.Comment{commentID: comment("@claude hi")},
		fail:     errors.New("notion is down"),
	}
	r := &fakeRoutine{}
	h := bridge.New(bridge.Config{Secret: secret, Trigger: "@claude"}, n, r, slog.New(slog.DiscardHandler))

	body := commentEvent()
	sig := notion.Sign(secret, []byte(body))

	if got := post(t, h, body, sig); got != http.StatusBadGateway {
		t.Fatalf("first delivery status = %d, want 502 so Notion retries", got)
	}

	n.mu.Lock()
	n.fail = nil
	n.mu.Unlock()

	if got := post(t, h, body, sig); got != http.StatusOK {
		t.Fatalf("retry status = %d, want 200", got)
	}
	if got := r.count(); got != 1 {
		t.Errorf("fires = %d, want 1", got)
	}
}

func TestTriggers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		text, trigger string
		want          bool
	}{
		{"@claude please check", "@claude", true},
		{"Hey @CLAUDE, look", "@claude", true},
		{"no mention here", "@claude", false},
		{"  " + bridge.BotMarker + " reply mentioning @claude", "@claude", false},
		{"@claude", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			t.Parallel()
			if got := bridge.Triggers(tt.text, tt.trigger); got != tt.want {
				t.Errorf("Triggers(%q, %q) = %v, want %v", tt.text, tt.trigger, got, tt.want)
			}
		})
	}
}

func TestFireText(t *testing.T) {
	t.Parallel()

	ev := notion.Event{Data: notion.EventData{PageID: "1f2e-3d4c"}}
	cm := comment("@claude summarize")
	got := bridge.FireText(&ev, &cm)

	for _, want := range []string{
		"page_id: 1f2e-3d4c",
		"page_url: https://www.notion.so/1f2e3d4c",
		"discussion_id: disc-c1",
		"comment_id: c1",
		"comment:\n@claude summarize",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("FireText() is missing %q:\n%s", want, got)
		}
	}
}
