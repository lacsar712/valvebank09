package valve

import "sync"

type LiveSession struct {
	mu    sync.Mutex
	label string
	n     int
}

func NewLiveSession(label string) *LiveSession {
	return &LiveSession{label: label}
}

func (s *LiveSession) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *LiveSession) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

// CloneSession forks s into an independent LiveSession. A deep copy of the
// live session must carry the turn counter n, not just the label.
//
// Why the fork desyncs if n is left at zero: the source session has already
// rolled its sequence forward (each Inc advances n). A clone that starts from
// the zero value replays from turn 0, so the two sessions disagree on which
// round they are on. Downstream turns are then driven against an expired
// snapshot of n, and cross-request state (which round, which valve should open
// next) drifts between the original and the fork even though both hold the
// "same" label. Copying n makes the fork resume from the committed round
// instead of rewinding to the epoch boundary.
func CloneSession(s *LiveSession) *LiveSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &LiveSession{label: s.label, n: s.n}
}
