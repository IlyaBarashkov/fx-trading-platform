package bridge

import (
	"sync"
	"time"
)

// seenSet remembers which comments already started a run, so Notion's retries
// do not start another. It lives in memory: a restart forgets it, which is
// fine for one replica. Several replicas would need a shared store such as
// Redis (SET NX with a TTL).
type seenSet struct {
	mu   sync.Mutex
	ttl  time.Duration
	now  func() time.Time
	seen map[string]time.Time
}

func newSeenSet(ttl time.Duration, now func() time.Time) *seenSet {
	return &seenSet{ttl: ttl, now: now, seen: make(map[string]time.Time)}
}

// claim marks id as taken and reports whether it was free.
func (s *seenSet) claim(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	for k, at := range s.seen {
		if now.Sub(at) > s.ttl {
			delete(s.seen, k)
		}
	}
	if _, ok := s.seen[id]; ok {
		return false
	}
	s.seen[id] = now
	return true
}

// release frees id after a failure, so a retry can try again.
func (s *seenSet) release(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.seen, id)
}
