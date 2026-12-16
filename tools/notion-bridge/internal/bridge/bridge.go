// Package bridge turns Notion comment webhooks into Claude Code routine runs.
//
// A comment that contains the trigger word (for example "@claude") starts one
// routine session per comment. The routine reads the page and answers in the
// same discussion through the Notion connector.
package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/notion"
	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/routine"
)

// BotMarker starts every reply the routine writes. Comments that start with it
// are ignored, so Claude's own answers never trigger a new run: the Notion
// connector posts as the user, so the author alone cannot tell them apart.
const BotMarker = "🤖"

// maxBody bounds a webhook body; Notion events are a few kilobytes.
const maxBody = 1 << 20

// dedupTTL covers Notion's retries, the last of which comes about a day later.
const dedupTTL = 25 * time.Hour

// CommentGetter reads a comment from Notion.
type CommentGetter interface {
	Comment(ctx context.Context, id string) (notion.Comment, error)
}

// Firer starts a routine run.
type Firer interface {
	Fire(ctx context.Context, text string) (routine.Session, error)
}

// Config controls what the handler accepts.
type Config struct {
	// Secret is the subscription's verification token, which keys every
	// signature. Empty means setup mode: the handler logs the token from
	// the verification request and rejects everything else.
	Secret string
	// Trigger is the word that calls Claude, matched case-insensitively.
	Trigger string
}

// Handler is the webhook endpoint.
type Handler struct {
	cfg      Config
	comments CommentGetter
	routine  Firer
	logger   *slog.Logger
	seen     *seenSet
}

// New returns a webhook handler.
func New(cfg Config, comments CommentGetter, r Firer, logger *slog.Logger) *Handler {
	return &Handler{
		cfg:      cfg,
		comments: comments,
		routine:  r,
		logger:   logger,
		seen:     newSeenSet(dedupTTL, time.Now),
	}
}

// ServeHTTP handles one webhook delivery. Notion retries a delivery that does
// not get a 2xx, so the handler answers 5xx only for failures worth retrying.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		http.Error(w, "cannot read body", http.StatusRequestEntityTooLarge)
		return
	}

	var ev notion.Event
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if ev.VerificationToken != "" {
		h.handleVerification(ctx, ev.VerificationToken)
		w.WriteHeader(http.StatusOK)
		return
	}

	if h.cfg.Secret == "" {
		h.logger.WarnContext(ctx, "rejected webhook: NOTION_WEBHOOK_SECRET is not set", slog.String("type", ev.Type))
		http.Error(w, "webhook secret is not configured", http.StatusServiceUnavailable)
		return
	}
	if !notion.VerifySignature(h.cfg.Secret, body, r.Header.Get(notion.SignatureHeader)) {
		h.logger.WarnContext(ctx, "rejected webhook with a bad signature")
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}

	h.logger.InfoContext(ctx, "webhook received",
		slog.String("event_id", ev.ID),
		slog.String("type", ev.Type),
		slog.String("entity_id", ev.Entity.ID),
		slog.Int("attempt", ev.AttemptNumber))

	if ev.Type != notion.EventCommentCreated {
		w.WriteHeader(http.StatusOK)
		return
	}

	status, err := h.handleComment(ctx, &ev)
	if err != nil {
		h.logger.ErrorContext(ctx, "handle comment",
			slog.String("comment_id", ev.Entity.ID), slog.String("error", err.Error()))
		http.Error(w, http.StatusText(status), status)
		return
	}
	w.WriteHeader(status)
}

func (h *Handler) handleVerification(ctx context.Context, token string) {
	if h.cfg.Secret != "" {
		h.logger.InfoContext(ctx, "verification request ignored: secret already configured")
		return
	}
	// The token must reach the operator, who pastes it into Notion and sets
	// it as NOTION_WEBHOOK_SECRET. Logging it is acceptable only in this
	// one-time setup mode.
	h.logger.WarnContext(ctx, "notion verification token received: paste it into the Notion webhook form and set NOTION_WEBHOOK_SECRET",
		slog.String("verification_token", token))
}

// handleComment returns the status to answer with and, for failures, why.
func (h *Handler) handleComment(ctx context.Context, ev *notion.Event) (int, error) {
	id := ev.Entity.ID
	if id == "" {
		return http.StatusBadRequest, errors.New("event has no comment id")
	}
	// Claim the comment before the slow calls, so a retry that arrives
	// meanwhile does not start a second session.
	if !h.seen.claim(id) {
		h.logger.InfoContext(ctx, "comment skipped: already handled", slog.String("comment_id", id))
		return http.StatusOK, nil
	}

	cm, err := h.comments.Comment(ctx, id)
	if err != nil {
		h.seen.release(id)
		return http.StatusBadGateway, fmt.Errorf("fetch comment: %w", err)
	}

	text := cm.Text()
	if !Triggers(text, h.cfg.Trigger) {
		// Span types tell why a visible "@claude" did not match: Notion may
		// have turned it into a mention, whose plain text differs.
		h.logger.InfoContext(ctx, "comment skipped: no trigger",
			slog.String("comment_id", id),
			slog.Int("text_len", len(text)),
			slog.String("span_types", cm.SpanTypes()))
		return http.StatusOK, nil
	}

	session, err := h.routine.Fire(ctx, FireText(ev, &cm))
	if err != nil {
		h.seen.release(id)
		return http.StatusBadGateway, fmt.Errorf("fire routine: %w", err)
	}

	h.logger.InfoContext(ctx, "routine started",
		slog.String("comment_id", id),
		slog.String("page_id", ev.Data.PageID),
		slog.String("session_url", session.URL))
	return http.StatusOK, nil
}

// Triggers reports whether a comment should call Claude: it contains trigger
// (case-insensitive) and is not one of Claude's own replies.
func Triggers(text, trigger string) bool {
	text = strings.TrimSpace(text)
	if trigger == "" || strings.HasPrefix(text, BotMarker) {
		return false
	}
	return strings.Contains(strings.ToLower(text), strings.ToLower(trigger))
}

// FireText is the run context sent to the routine: where the comment is and
// what it says. The routine's prompt refers to these fields by name.
func FireText(ev *notion.Event, cm *notion.Comment) string {
	pageID := ev.Data.PageID
	if pageID == "" {
		pageID = cm.Parent.PageID
	}
	var b strings.Builder
	b.WriteString("A Notion comment called Claude.\n")
	fmt.Fprintf(&b, "page_id: %s\n", pageID)
	fmt.Fprintf(&b, "page_url: https://www.notion.so/%s\n", strings.ReplaceAll(pageID, "-", ""))
	if cm.Parent.BlockID != "" {
		fmt.Fprintf(&b, "block_id: %s\n", cm.Parent.BlockID)
	}
	fmt.Fprintf(&b, "discussion_id: %s\n", cm.DiscussionID)
	fmt.Fprintf(&b, "comment_id: %s\n", cm.ID)
	fmt.Fprintf(&b, "author_id: %s\n", cm.CreatedBy.ID)
	b.WriteString("comment:\n")
	b.WriteString(cm.Text())
	return b.String()
}
