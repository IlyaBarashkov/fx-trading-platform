package notion

// EventCommentCreated is the webhook event type for a new comment.
const EventCommentCreated = "comment.created"

// Event is a Notion webhook delivery. Notion sends two kinds of body to the
// same URL: a one-time verification request that holds only
// VerificationToken, and signed events that hold everything else.
type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Timestamp string    `json:"timestamp"`
	Entity    Entity    `json:"entity"`
	Data      EventData `json:"data"`
	// AttemptNumber is 1 for the first delivery and grows with each retry.
	AttemptNumber int `json:"attempt_number"`

	// VerificationToken is set only on the verification request sent when
	// a subscription is created. It is also the key of every later signature.
	VerificationToken string `json:"verification_token"`
}

// Entity names the object the event is about, such as a comment.
type Entity struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// EventData holds the event's extra fields; for comments, the page they are on.
type EventData struct {
	PageID string `json:"page_id"`
}
