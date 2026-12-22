package live

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/kluthen/arch_gm/internal/session"
)

// LeaseExpiry is how long a lease lasts with no stream holding it: from
// the join that started it, and from the close of the last stream that
// held it.
const LeaseExpiry = 30 * time.Second

// CodeNoSuchLease refuses a lease id that is not the game's current lease.
const CodeNoSuchLease = "no_such_lease"

// lease is a game's current lease, owned by the game's goroutine. It is
// not game state: the session never sees it.
// @spec-link [[rule_lease_is_not_game_state]]
type lease struct {
	id      string
	holders int       // the streams holding it
	expires time.Time // when no stream holds it: the instant it expires
}

// newLeaseID is a lease id: 128 bits from the operating system's
// randomness, never the game's seeded streams, in hexadecimal.
func newLeaseID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never fails: it panics instead
	return hex.EncodeToString(b[:])
}

// JoinLeased joins as Join does and starts a lease, whose id it answers.
// The game is left LeaseExpiry after the join unless a stream holds the
// lease by then (Hold).
// @spec-link [[specification_join_lease]]
// @spec-link [[rule_join_lease]]
func (g *Game) JoinLeased() (string, error) {
	var id string
	var err error
	if e := g.do(func() {
		if err = g.join(); err != nil {
			return
		}
		id = newLeaseID()
		g.lease = &lease{id: id, expires: g.clock.Now().Add(LeaseExpiry)}
	}); e != nil {
		return "", e
	}
	return id, err
}

// Hold holds the game's lease id for a stream, until the stream calls
// release once it closes; several streams may hold it at once. An id that
// is not the game's current lease is refused no_such_lease, and the game
// is unchanged.
// @spec-link [[specification_join_lease]]
// @spec-link [[rule_join_lease]]
// @spec-link [[rule_closing_the_browser_leaves_the_game]]
func (g *Game) Hold(id string) (release func(), err error) {
	var l *lease
	if e := g.do(func() {
		if g.lease == nil || g.lease.id != id {
			err = &session.Error{Code: CodeNoSuchLease, Path: "lease", Message: "the lease is not the game's current lease"}
			return
		}
		l = g.lease
		l.holders++
	}); e != nil {
		return nil, e
	}
	if err != nil {
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = g.do(func() { // a game gone has no lease left to release
				if g.lease != l {
					return
				}
				l.holders--
				if l.holders == 0 {
					l.expires = g.clock.Now().Add(LeaseExpiry)
				}
			})
		})
	}, nil
}

// leaseDue is how long until the game's lease expires, and false when
// nothing will expire: no lease, or a stream holds it.
func (g *Game) leaseDue() (time.Duration, bool) {
	if g.lease == nil || g.lease.holders > 0 {
		return 0, false
	}
	return g.lease.expires.Sub(g.clock.Now()), true
}

// expireLease ends a lease no stream has held for LeaseExpiry: a running
// game is left as a leave would leave it, for the reason lease_expired;
// an ended game has nothing left to stop.
// @spec-link [[specification_join_lease]]
// @spec-link [[rule_join_lease]]
// @spec-link [[rule_closing_the_browser_leaves_the_game]]
func (g *Game) expireLease() {
	if d, due := g.leaseDue(); !due || d > 0 {
		return
	}
	if g.status == Running {
		g.leave(ReasonLeaseExpired)
		return
	}
	g.lease = nil
}
