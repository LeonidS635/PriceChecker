package errorsx

import (
	"sync"
)

type ErrorSink struct {
	err error
	mu  sync.Mutex
}

func NewErrorSink() *ErrorSink {
	return &ErrorSink{
		err: nil,
		mu:  sync.Mutex{},
	}
}

func (s *ErrorSink) Record(err error) {
	if err == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.err = err
	}
}

func (s *ErrorSink) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *ErrorSink) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = nil
}
