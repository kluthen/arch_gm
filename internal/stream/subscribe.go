package stream

import (
	"errors"
	"sync"
)

// ErrFellBehind is why a subscriber was dropped: its buffer was full when
// a message came. It must reconnect, to a stream that starts afresh.
var ErrFellBehind = errors.New("stream: the subscriber fell behind and was dropped: reconnect")

// Subscriber is one reader of a stream, with a bounded buffer of messages.
// The producer, on the game's goroutine, never waits on it: a message for
// a full buffer drops the subscriber, and the game goes on at its speed.
// Its reader reads Messages until the channel closes, then Err says
// whether it fell behind. Send and Close are safe for concurrent use; a
// message handed to Send is never changed afterwards.
type Subscriber struct {
	mu     sync.Mutex
	ch     chan Message
	closed bool
	err    error
}

// NewSubscriber is a subscriber whose buffer holds size messages, at
// least 1.
// @spec-link [[rule_slow_subscriber_dropped]]
func NewSubscriber(size int) *Subscriber {
	return &Subscriber{ch: make(chan Message, max(size, 1))}
}

// Send offers message m without waiting. It reports false when the
// subscriber is closed, or is dropped now because its buffer is full.
// @spec-link [[specification_state_stream]]
// @spec-link [[rule_slow_subscriber_dropped]]
func (s *Subscriber) Send(m Message) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	select {
	case s.ch <- m:
		return true
	default:
		s.closed, s.err = true, ErrFellBehind
		close(s.ch)
		return false
	}
}

// Messages is the channel the reader reads, closed once the subscriber is
// closed or dropped; the messages already buffered are read first.
func (s *Subscriber) Messages() <-chan Message { return s.ch }

// Err is ErrFellBehind once the subscriber has been dropped, nil
// otherwise.
func (s *Subscriber) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Close closes the subscriber: the stream has ended, or its reader has
// gone. Closing it again does nothing.
func (s *Subscriber) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.ch)
	}
}
