package live

// @spec-link [[module_live_driver]]
// @spec-link [[req_state_stream]]
// @spec-link [[specification_offer_speed_wait_and_strides]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/session"
)

// Observer watches one game, on the game's goroutine, which owns the
// session it is handed: it may read the session while it is called and
// never after. It must never block, and never call the game's methods
// (they wait on the goroutine that is calling it). The live stream
// (internal/stream) is the observer the server attaches for each
// subscriber; live never imports it. A game with no observer calls none,
// and steps without stopping after every tick.
type Observer interface {
	// Attach is called once, when the observer is added, with the game as
	// it stands.
	Attach(s *session.Session, st State)
	// Tick is called after every tick the game runs.
	Tick(s *session.Session)
	// Change is called at every change of status or speed, after it, and
	// when the last alert holding the speed is released.
	Change(s *session.Session, c Change)
	// Batch is called after every batch of ticks, with the real time it
	// started and ended at on the driver's clock.
	Batch(s *session.Session, b Batch)
	// Done reports that the observer wants no more calls (its subscriber
	// has gone or fell behind): the driver removes it.
	Done() bool
}

// Status is a game's status.
type Status string

// The statuses (MS §14.2).
const (
	Stopped Status = "stopped" // nobody has joined, or the player left
	Running Status = "running"
	Ended   Status = "ended"
)

// Reason is why a game's status or speed changed, or what holds it.
type Reason string

// The reasons, as the live log and the stream's speed messages give them.
const (
	ReasonJoin     Reason = "join"          // the player joined: running at x1
	ReasonLeave    Reason = "leave"         // the player left: stopped
	ReasonShutdown Reason = "shutdown"      // the server left the game on a normal shutdown
	ReasonPlayer   Reason = "player"        // the player changed the speed
	ReasonAlert    Reason = "alert"         // an alert fired: the drop to x1
	ReasonOffer    Reason = "offer"         // an offer opened: the drop to x1, held by nothing
	ReasonUntil    Reason = "until_reached" // a run-until bound was reached: back to x1
	ReasonEnded    Reason = "ended"         // the game ended
	// ReasonLeaseExpired: no stream held the join's lease for LeaseExpiry,
	// so the server left the game.
	ReasonLeaseExpired Reason = "lease_expired"
	// ReasonAlertReleased: the player acknowledged the last alert holding
	// the speed at x1, or deleted its rule; nothing holds it any more.
	ReasonAlertReleased Reason = "alert_released"
)

// Reasons are the reasons, the closed list the stream schema states: it
// grows only by addition.
var Reasons = []Reason{
	ReasonJoin, ReasonLeave, ReasonPlayer, ReasonAlert, ReasonUntil, ReasonEnded, ReasonShutdown,
	ReasonAlertReleased, ReasonLeaseExpired, ReasonOffer,
}

// State is where a game stands for its observers.
type State struct {
	Status Status
	// Target is the speed set: 1, 10, 100, 1000, 10000 or max; 1 while the
	// game is not running, since a game always resumes at x1.
	Target string
	// Achieved is the ticks run per real second over the last second.
	Achieved float64
	// Real is the driver's clock now.
	Real time.Time
}

// Change is a change of status or speed, or the release of the speed's
// hold: the new status and target speed, the run-until bound in force,
// the rules holding the speed, and why.
type Change struct {
	Status Status
	Target string
	// Until is the run-until bound in force, in RFC 3339 UTC; nil when
	// none.
	Until *string
	// HeldBy are the ids of the alert rules holding the speed at x1, in
	// the order they were set; empty when none.
	HeldBy []string
	Reason Reason
	Real   time.Time // the driver's clock when it happened
}

// Batch is one batch of ticks, run between two rounds of requests.
type Batch struct {
	Start, End time.Time // the driver's clock when it started and ended
	Ticks      int64     // the ticks it ran, 0 when none was owed
	Target     string
	Achieved   float64
}
