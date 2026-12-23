package run

import (
	"io"
	"sync"
)

// syncWriter serializes writes from tasks running in parallel, so
// progress lines and command output never interleave inside one write
// and writers that are not safe for concurrent use, such as
// bytes.Buffer in tests, stay safe.
type syncWriter struct {
	mu *sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.w == nil {
		return len(p), nil
	}
	return s.w.Write(p)
}
