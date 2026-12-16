// Package routine starts Claude Code routines through their API trigger.
//
// A routine is a saved Claude Code configuration (prompt, repositories,
// connectors) that runs in the cloud. Its API trigger is a per-routine URL
// and bearer token; each call starts a new session. See
// https://platform.claude.com/docs/en/api/claude-code/routines-fire.
package routine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// anthropicVersion is the API version header. The fire endpoint behaves the
// same for every version from this one on.
const anthropicVersion = "2023-06-01"

// MaxTextLen is the most characters the endpoint accepts in text.
const MaxTextLen = 65536

const maxErrorBody = 64 << 10

// Client fires one routine.
type Client struct {
	http    *http.Client
	fireURL string
	token   string
}

// NewClient returns a client for the routine's fire URL, as the Claude Code
// web UI shows it, and the token generated for it.
func NewClient(httpClient *http.Client, fireURL, token string) *Client {
	return &Client{http: httpClient, fireURL: fireURL, token: token}
}

// Session is the cloud session a fire started.
type Session struct {
	ID  string `json:"claude_code_session_id"`
	URL string `json:"claude_code_session_url"`
}

// APIError is a non-2xx answer from the fire endpoint.
type APIError struct {
	Status int
	Type   string
	// Message is the server's explanation.
	Message string
	// RetryAfter is set on 429 when the server says when to try again.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("routine fire: %d %s: %s", e.Status, e.Type, e.Message)
}

// Fire starts a new session of the routine with text as run-specific context.
// The routine receives text wrapped as untrusted data, so its saved prompt
// decides what to do with it. Text longer than MaxTextLen is cut.
func (c *Client) Fire(ctx context.Context, text string) (Session, error) {
	if r := []rune(text); len(r) > MaxTextLen {
		text = string(r[:MaxTextLen])
	}
	body, err := json.Marshal(struct {
		Text string `json:"text"`
	}{Text: text})
	if err != nil {
		return Session{}, fmt.Errorf("encode body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.fireURL, bytes.NewReader(body))
	if err != nil {
		return Session{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Anthropic-Version", anthropicVersion)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return Session{}, fmt.Errorf("fire routine: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Session{}, fmt.Errorf("fire routine: %w", decodeError(resp))
	}

	var s Session
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return Session{}, fmt.Errorf("decode session: %w", err)
	}
	return s, nil
}

func decodeError(resp *http.Response) *APIError {
	var envelope struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	// The body is best effort: a proxy may answer with HTML.
	_ = json.NewDecoder(io.LimitReader(resp.Body, maxErrorBody)).Decode(&envelope)

	apiErr := &APIError{Status: resp.StatusCode, Type: envelope.Error.Type, Message: envelope.Error.Message}
	if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
		apiErr.RetryAfter = time.Duration(secs) * time.Second
	}
	return apiErr
}
