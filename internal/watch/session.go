package watch

import "time"

// Session coordinates observations and builds. Calls to Step are serial.
// The clock is supplied to Step so debounce tests never wait on timers.
type Session struct {
	gate    gate
	observe func() (Project, error)
	build   func(Project) error
	report  func(error)
}

func New(quiet time.Duration, observe func() (Project, error), build func(Project) error, report func(error)) *Session {
	return &Session{gate: gate{quiet: quiet}, observe: observe, build: build, report: report}
}

func (s *Session) Step(now time.Time) {
	p, err := s.observe()
	if err != nil {
		s.report(err)
		return
	}
	// Record attempts before building: a failed build should be reported
	// once and retried on the next edit, not repeated on every poll.
	if s.gate.accept(now, p.Snapshot) {
		if err := s.build(p); err != nil {
			s.report(err)
		}
	}
}
