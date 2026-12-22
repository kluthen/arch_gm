package live

// @spec-link [[req_blocking_wait]]
// @spec-link [[specification_player_location_state]]

import (
	"context"
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// The wait's timeout: by default, and at most.
const (
	DefaultWaitTimeout = 60 * time.Second
	MaxWaitTimeout     = 300 * time.Second
)

// The reasons a wait returns for (MS §14.4).
const (
	WaitAlert        = "alert"
	WaitOffer        = "offer"
	WaitArrived      = "arrived"
	WaitEnded        = "ended"
	WaitUntilReached = "until_reached"
	WaitStopped      = "stopped"
	WaitTimeout      = "timeout"
)

// WaitResult is what a wait returns: why, where the game stands, and what
// happened since its since.
type WaitResult struct {
	Reason   string
	Tick     int64
	Time     time.Time // the tick's instant
	Status   Status
	Target   string
	Achieved float64
	// Alerts are the alerts firing, acknowledged or not.
	Alerts []view.Alert
	// AlertChanges and Notices are the alert log's and the notices'
	// entries at or after since.
	AlertChanges []session.AlertChange
	Notices      []session.Notice
	// AlertChangesFirst and NoticesFirst are the n, the index in its
	// journal from 1, of AlertChanges' and Notices' first entry.
	AlertChangesFirst int
	NoticesFirst      int
	Since             int64 // the since the wait used
}

// waiter is a wait in progress.
type waiter struct {
	since    int64
	deadline time.Time
	reply    chan WaitResult
}

// Wait blocks until the first of: an alert firing and unacknowledged, or
// one fired since since, even resolved since; an offer opened since since;
// the player reached a site since since; the game ended; a run-until
// bound reached since since; the game not running; the timeout elapsed on
// the driver's clock. It returns at once when one already holds, and never
// holds the clock. timeout 0 is the default, 60 s, and at most 300 s; since
// nil is the game's: the tick the game was at when the previous wait on it
// returned or, before any, the tick of the last join. A ctx done before
// the wait returns ends the call with ctx's error; the game answers it all
// the same.
// @spec-link [[module_live_driver]]
func (g *Game) Wait(ctx context.Context, timeout time.Duration, since *int64) (WaitResult, error) {
	if timeout == 0 {
		timeout = DefaultWaitTimeout
	}
	if timeout < 0 || timeout > MaxWaitTimeout {
		return WaitResult{}, &session.Error{Code: session.CodeInvalidParams, Path: "timeout",
			Message: fmt.Sprintf("the timeout %v is not between 0 and %v", timeout, MaxWaitTimeout)}
	}
	if since != nil && *since < 0 {
		return WaitResult{}, &session.Error{Code: session.CodeInvalidParams, Path: "since",
			Message: fmt.Sprintf("since %d is not a tick", *since)}
	}
	w := &waiter{reply: make(chan WaitResult, 1)}
	if err := g.do(func() {
		now := g.clock.Now()
		w.deadline = now.Add(timeout)
		w.since = g.since
		if since != nil {
			w.since = *since
		}
		if reason := g.waitReason(w, now); reason != "" {
			g.answer(w, reason)
			return
		}
		g.waiters = append(g.waiters, w)
	}); err != nil {
		return WaitResult{}, err
	}
	select {
	case r := <-w.reply:
		return r, nil
	case <-ctx.Done():
		return WaitResult{}, ctx.Err()
	case <-g.done:
		select {
		case r := <-w.reply:
			return r, nil
		default:
			return WaitResult{}, g.gone
		}
	}
}

// waitReason is why w returns now, or empty.
// @spec-link [[rule_offer_wakes_the_wait]]
// @spec-link [[specification_offer_speed_wait_and_strides]]
// @spec-link [[rule_wait_returns_on_arrival]]
func (g *Game) waitReason(w *waiter, now time.Time) string {
	if g.alerted(w.since) {
		return WaitAlert
	}
	switch {
	case g.s.OfferOpenedSince(w.since):
		return WaitOffer
	case g.s.ArrivedSince(w.since):
		return WaitArrived
	case g.status == Ended:
		return WaitEnded
	case g.untilAt > w.since:
		return WaitUntilReached
	case g.status == Stopped:
		return WaitStopped
	case !now.Before(w.deadline):
		return WaitTimeout
	}
	return ""
}

// alerted reports whether an alert is firing and unacknowledged (and no
// acknowledgement or deletion of its rule is accepted for this tick), or
// one fired at or after tick since.
func (g *Game) alerted(since int64) bool {
	if len(g.holding()) > 0 {
		return true
	}
	for _, c := range g.s.AlertLog(since) {
		if c.Change == session.ChangeFired {
			return true
		}
	}
	return false
}

// answerWaiters answers every wait that returns now.
// @spec-link [[module_live_driver]]
func (g *Game) answerWaiters(now time.Time) {
	if len(g.waiters) == 0 {
		return
	}
	kept := g.waiters[:0]
	for _, w := range g.waiters {
		if reason := g.waitReason(w, now); reason != "" {
			g.answer(w, reason)
		} else {
			kept = append(kept, w)
		}
	}
	clear(g.waiters[len(kept):])
	g.waiters = kept
}

// answer returns wait w for reason, and makes the tick the game is at the
// next wait's since.
func (g *Game) answer(w *waiter, reason string) {
	tick := g.s.Tick()
	r := WaitResult{
		Reason: reason, Tick: tick, Time: g.timeAt(tick), Status: g.status,
		Target: g.target(), Achieved: g.achieved(), Alerts: []view.Alert{},
		AlertChanges: g.s.AlertLog(w.since), Notices: g.s.Notices(w.since), Since: w.since,
		AlertChangesFirst: g.s.AlertLogFirst(w.since), NoticesFirst: g.s.NoticesFirst(w.since),
	}
	for _, a := range g.s.Alerts(view.Player) {
		if a.State != session.AlertResolved.String() {
			r.Alerts = append(r.Alerts, a)
		}
	}
	g.since, g.waited = tick, true
	w.reply <- r
}
