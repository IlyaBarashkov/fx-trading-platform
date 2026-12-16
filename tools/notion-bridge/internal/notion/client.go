package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// DefaultBaseURL is the Notion API host.
const DefaultBaseURL = "https://api.notion.com"

// apiVersion pins the Notion-Version header so a Notion release cannot
// change response shapes under us.
const apiVersion = "2026-03-11"

// maxErrorBody bounds how much of an error response is read.
const maxErrorBody = 64 << 10

// Client calls the Notion REST API with an integration token.
type Client struct {
	http    *http.Client
	baseURL string
	token   string
}

// NewClient returns a client for baseURL (DefaultBaseURL in production)
// that authenticates with an internal integration token.
func NewClient(httpClient *http.Client, baseURL, token string) *Client {
	return &Client{http: httpClient, baseURL: strings.TrimRight(baseURL, "/"), token: token}
}

// Comment is a Notion comment with the fields the bridge reads.
type Comment struct {
	ID           string     `json:"id"`
	DiscussionID string     `json:"discussion_id"`
	Parent       Parent     `json:"parent"`
	CreatedBy    User       `json:"created_by"`
	RichText     []RichText `json:"rich_text"`
}

// Parent is the page or block a comment is attached to.
type Parent struct {
	Type    string `json:"type"`
	PageID  string `json:"page_id"`
	BlockID string `json:"block_id"`
}

// User is a partial Notion user.
type User struct {
	ID string `json:"id"`
}

// RichText is one span of formatted text.
type RichText struct {
	// Type is "text", "mention" or "equation".
	Type      string `json:"type"`
	PlainText string `json:"plain_text"`
}

// Text returns the comment as plain text.
func (c *Comment) Text() string {
	var b strings.Builder
	for _, rt := range c.RichText {
		b.WriteString(rt.PlainText)
	}
	return b.String()
}

// SpanTypes lists the types of the comment's spans, such as "text,mention",
// for logs that must not contain the comment itself.
func (c *Comment) SpanTypes() string {
	types := make([]string, 0, len(c.RichText))
	for _, rt := range c.RichText {
		types = append(types, rt.Type)
	}
	return strings.Join(types, ",")
}

// APIError is a non-2xx answer from Notion.
type APIError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("notion api: %d %s: %s", e.Status, e.Code, e.Message)
}

// Comment fetches one comment by id. The integration needs the
// "Read comments" capability and access to the page.
func (c *Client) Comment(ctx context.Context, id string) (Comment, error) {
	u := c.baseURL + "/v1/comments/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return Comment{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Notion-Version", apiVersion)

	resp, err := c.http.Do(req)
	if err != nil {
		return Comment{}, fmt.Errorf("get comment %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		apiErr := &APIError{Status: resp.StatusCode}
		// The body is best effort: a proxy may answer with HTML.
		_ = json.NewDecoder(io.LimitReader(resp.Body, maxErrorBody)).Decode(apiErr)
		apiErr.Status = resp.StatusCode
		return Comment{}, fmt.Errorf("get comment %s: %w", id, apiErr)
	}

	var cm Comment
	if err := json.NewDecoder(resp.Body).Decode(&cm); err != nil {
		return Comment{}, fmt.Errorf("decode comment %s: %w", id, err)
	}
	return cm, nil
}
