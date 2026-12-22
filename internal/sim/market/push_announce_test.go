package market

// A white-box test of which events the pushes read on a tick for their
// announcements, over a counting event book.

import (
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// countingBook is an event book that records the index of each event read.
type countingBook struct {
	events []Event
	read   []int
}

func (b *countingBook) Len() int { return len(b.events) }
func (b *countingBook) Event(i int) Event {
	b.read = append(b.read, i)
	return b.events[i]
}
func (b *countingBook) OccurrenceNotFired(int, int) bool        { return true }
func (b *countingBook) OccurrenceFiredWithEffect(int, int) bool { return false }
func (b *countingBook) OccurrenceID(int, int) string            { return "" }

// announcedEvent is a push event at tick, announced as announce, an hour
// ahead.
func announcedEvent(announce string, tick int64) Event {
	return Event{Tick: tick, NotFired: true, Push: &registry.Push{Announce: announce, Ahead: time.Hour}}
}

// due is the events pushes tells of at tick t, and the indexes it read.
func due(ps *pushes, b *countingBook, t int64) (told, read []int) {
	b.read = nil
	ps.dueAnnouncements(t, func(event, _ int64) { told = append(told, int(event)) })
	return told, b.read
}

// A tick reads only the events whose push is announced ahead and that are
// not conditional, kept at the hand-over, and every event added after it,
// in file order; the read keeps nothing.
//
// @test-link [[rule_push_announcement]]
// @test-link [[specification_sim_market_api]]
func TestDueAnnouncementsReadsOnlyTheAnnouncedAhead(t *testing.T) {
	conditional := announcedEvent(registry.AnnounceAhead, 7200)
	conditional.Conditional = true
	never := []Event{{Tick: 7200, NotFired: true}, announcedEvent(registry.AnnounceAtStart, 7200), announcedEvent(registry.AnnounceNone, 7200), conditional}

	b := &countingBook{events: never}
	ps := &pushes{}
	ps.handEvents(b)
	if told, read := due(ps, b, 3600); len(told) != 0 || len(read) != 0 {
		t.Errorf("none announced ahead: told %v, read %v; want neither", told, read)
	}

	b = &countingBook{events: slices.Concat([]Event{announcedEvent(registry.AnnounceAhead, 7200)}, never, []Event{announcedEvent(registry.AnnounceAhead, 7200)})}
	ps = &pushes{}
	ps.handEvents(b)
	if told, read := due(ps, b, 3600); !slices.Equal(told, []int{0, 5}) || !slices.Equal(read, []int{0, 5}) {
		t.Errorf("at the hand-over: told %v, read %v; want 0 and 5", told, read)
	}

	b.events = append(b.events, Event{}, announcedEvent(registry.AnnounceAhead, 7200))
	for range 2 {
		if told, read := due(ps, b, 3600); !slices.Equal(told, []int{0, 5, 7}) || !slices.Equal(read, []int{0, 5, 6, 7}) {
			t.Errorf("events added: told %v, read %v; want 0, 5, 7 told and 0, 5, 6, 7 read", told, read)
		}
	}
}
