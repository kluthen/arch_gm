package httpapi

// @spec-link [[req_state_stream]]

import (
	"net/http"
	"time"

	"github.com/kluthen/arch_gm/internal/stream"
)

// SubscriberBuffer is the messages a stream's subscriber may have waiting
// before it is dropped as too slow.
// @spec-link [[rule_slow_subscriber_dropped]]
const SubscriberBuffer = 1 << 14

// MaxCadence bounds a stream's game-time cadence: a day.
// @spec-link [[rule_stream_cadence]]
const MaxCadence = 24 * time.Hour

// stream answers GET stream: the game's state stream as server-sent
// events, in ?view=, frames at ?cadence= of game time or, without one,
// about every 100 ms of real time. Every connection starts afresh, at
// hello with seq 1: the server keeps no past message, and Last-Event-ID is
// ignored. With ?lease=, the stream holds the game's lease while it is
// open; a lease id that is not the game's current lease is refused
// no_such_lease before the stream opens. The response lifts the server's
// deadlines for as long as its subscriber reads; it ends when the client
// goes, the subscriber falls behind, the game ends, is deleted, or the
// server shuts down.
// @spec-link [[api_http_server]]
// @spec-link [[rule_stream_cadence]]
// @spec-link [[specification_join_lease]]
func (s *Server) stream(w http.ResponseWriter, r *http.Request) error {
	v, err := queryView(r)
	if err != nil {
		return err
	}
	cadence, err := queryDuration(r, "cadence", time.Second, MaxCadence)
	if err != nil {
		return err
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	if q := r.URL.Query(); q.Has("lease") {
		release, err := g.Hold(q.Get("lease"))
		if err != nil {
			return err
		}
		defer release()
	}
	sub := stream.NewSubscriber(SubscriberBuffer)
	l := stream.NewLive(g.ID(), v, cadence, sub)
	if err := g.Observe(l); err != nil {
		return err
	}
	defer func() {
		l.Close()
		_ = g.Unobserve(l) // a game gone has dropped it already
	}()
	if err := extendDeadlines(w, time.Time{}); err != nil {
		return err
	}
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	for {
		select {
		case m, open := <-sub.Messages():
			if !open {
				return nil
			}
			if err := stream.WriteSSE(w, m); err != nil {
				return nil // the client has gone
			}
			// Write what is buffered at once, the messages already waiting
			// included, then flush.
			for more := true; more; {
				select {
				case m, open := <-sub.Messages():
					if !open {
						_ = rc.Flush()
						return nil
					}
					if err := stream.WriteSSE(w, m); err != nil {
						return nil
					}
				default:
					more = false
				}
			}
			if err := rc.Flush(); err != nil {
				return nil
			}
		case <-r.Context().Done():
			return nil
		}
	}
}
