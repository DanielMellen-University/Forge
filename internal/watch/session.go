package watch

import (
	"context"
	"time"
)

// Session coordinates observations and builds. Calls to Step are serial.
// The clock is supplied to Step so debounce tests never wait on timers.
type Session struct {
	problem string
	gate    gate
	observe func() (Project, error)
	build   func(Project) error
	report  func(error)
}

func New(quiet time.Duration, observe func() (Project, error), build func(Project) error, report func(error)) *Session {
	return &Session{gate: gate{quiet: quiet}, observe: observe, build: build, report: report}
}

func (s *Session) Step(now time.Time) {
	s.step(context.Background(), now)
}

func (s *Session) step(ctx context.Context, now time.Time) {
	p, err := s.observe()
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		s.gate.pending = nil
		if text := err.Error(); s.problem != text {
			s.problem = text
			s.report(err)
		}
		return
	}
	s.problem = ""
	// Record attempts before building: a failed build should be reported
	// once and retried on the next edit, not repeated on every poll.
	if s.gate.accept(now, p.Snapshot) {
		if err := s.build(p); err != nil {
			s.report(err)
		}
	}
}

// Run builds immediately, then polls until ctx is cancelled. An in-flight
// build is allowed to finish before Run returns.
func (s *Session) Run(ctx context.Context, poll time.Duration) {
	if ctx.Err() != nil {
		return
	}
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	s.step(ctx, time.Now())
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			// Measure the actual observation time, not an old queued tick
			// from while the build was active.
			s.step(ctx, time.Now())
		}
	}
}
