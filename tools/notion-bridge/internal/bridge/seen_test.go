package bridge

import (
	"testing"
	"time"
)

func TestSeenSet(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	s := newSeenSet(time.Hour, func() time.Time { return now })

	if !s.claim("a") {
		t.Fatal("first claim of a = false, want true")
	}
	if s.claim("a") {
		t.Fatal("second claim of a = true, want false")
	}

	s.release("a")
	if !s.claim("a") {
		t.Fatal("claim after release = false, want true")
	}

	now = now.Add(2 * time.Hour)
	if !s.claim("a") {
		t.Fatal("claim after TTL = false, want true")
	}
}
