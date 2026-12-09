package live

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// leased is a game with a current lease.
func leased(in Info) bool { return in.Leased }

// left is a game left: stopped, with no lease.
func left(in Info) bool { return in.Status == Stopped && !in.Leased }

// stillPlayed checks the game is still running and leased.
func stillPlayed(t *testing.T, g *Game, when string) {
	t.Helper()
	if in := info(t, g); in.Status != Running || !in.Leased {
		t.Fatalf("%s: %+v", when, in)
	}
}

// A leased game whose only stream closes is left 30 seconds after, and
// not before: stopped, the save written, lease_expired in the live log and
// as the speed message's reason. The id is 128 bits in hexadecimal.
//
// @test-link [[specification_join_lease]]
// @test-link [[rule_join_lease]]
// @test-link [[rule_closing_the_browser_leaves_the_game]]
// @test-link [[module_live_driver]]
func TestLeaseExpiresAfterTheLastStream(t *testing.T) {
	st := newSetup(t, t.TempDir(), noEvents)
	g := st.create(t)
	r := &recorder{clk: st.clk}
	ok(t, g.Observe(r))
	id, err := g.JoinLeased()
	ok(t, err)
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id) {
		t.Fatalf("the lease id %q", id)
	}
	release, err := g.Hold(id)
	ok(t, err)
	second, err := g.Hold(id) // several streams may hold it
	ok(t, err)
	st.clk.Advance(10 * time.Second)
	release()
	release() // a second release changes nothing
	st.clk.Advance(40 * time.Second)
	stillPlayed(t, g, "one stream still holds the lease")
	second()
	st.clk.Advance(LeaseExpiry - time.Millisecond)
	stillPlayed(t, g, "a millisecond before the expiry")
	st.clk.Advance(time.Millisecond)
	in := settled(t, g, left)
	if in.Tick != 80 {
		t.Fatalf("left at tick %d", in.Tick)
	}
	sameSave(t, st, g, "on the lease's expiry")
	if doc := readSave(t, st, g.ID()); doc.Tick != 80 {
		t.Fatalf("the save on expiry: tick %d", doc.Tick)
	}
	if got := r.reasons(); got[len(got)-1] != ReasonLeaseExpired {
		t.Fatalf("the speed messages' reasons: %v", got)
	}
	want := []string{
		"join 0 2026-12-08T12:00:00.000Z running 1 join",
		"leave 80 2026-12-08T12:01:20.000Z stopped 1 lease_expired",
	}
	if got := logLines(t, st, g.ID()); !slices.Equal(got, want) {
		t.Fatalf("the live log:\n%s", strings.Join(got, "\n"))
	}
	_, err = g.Hold(id)
	refused(t, err, CodeNoSuchLease)
}

// A new holding stream before the 30 seconds keeps the game; a lease no
// stream ever holds expires 30 seconds after the join.
//
// @test-link [[specification_join_lease]]
// @test-link [[rule_join_lease]]
// @test-link [[rule_closing_the_browser_leaves_the_game]]
func TestLeaseKeptByAReconnection(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	id, err := g.JoinLeased()
	ok(t, err)
	st.clk.Advance(29 * time.Second)
	release, err := g.Hold(id)
	ok(t, err)
	st.clk.Advance(time.Minute)
	stillPlayed(t, g, "held from 29 s")
	release()
	st.clk.Advance(29 * time.Second)
	stillPlayed(t, g, "reconnected within 30 s")
	release, err = g.Hold(id)
	ok(t, err)
	release()
	st.clk.Advance(LeaseExpiry - time.Millisecond)
	stillPlayed(t, g, "29.999 s after the last stream closed")
	st.clk.Advance(time.Millisecond)
	settled(t, g, left)

	// Joined again with a lease that is never held.
	_, err = g.JoinLeased()
	ok(t, err)
	st.clk.Advance(LeaseExpiry - time.Millisecond)
	stillPlayed(t, g, "29.999 s after the join")
	st.clk.Advance(time.Millisecond)
	settled(t, g, left)
}

// A leave ends the lease: its id is refused, nothing expires after, and a
// later join starts a new lease.
//
// @test-link [[specification_join_lease]]
// @test-link [[rule_join_lease]]
// @test-link [[rule_leave_is_the_only_stop]]
func TestLeaveEndsTheLease(t *testing.T) {
	st := newSetup(t, t.TempDir(), noEvents)
	g := st.create(t)
	id, err := g.JoinLeased()
	ok(t, err)
	release, err := g.Hold(id)
	ok(t, err)
	st.clk.Advance(5 * time.Second)
	ok(t, g.Leave())
	release()
	if in := info(t, g); !left(in) {
		t.Fatalf("after the leave: %+v", in)
	}
	_, err = g.Hold(id)
	refused(t, err, CodeNoSuchLease)
	st.clk.move(time.Minute)
	ok(t, g.Join())
	st.clk.Advance(time.Minute)
	if in := info(t, g); in.Status != Running || in.Leased {
		t.Fatalf("joined again without a lease: %+v", in)
	}
	ok(t, g.Leave())
	again, err := g.JoinLeased()
	ok(t, err)
	if again == id {
		t.Fatal("a later join gave the same lease id")
	}
	settled(t, g, leased)
	want := []string{
		"join 0 2026-12-08T12:00:00.000Z running 1 join",
		"leave 5 2026-12-08T12:00:05.000Z stopped 1 leave",
		"join 5 2026-12-08T12:01:05.000Z running 1 join",
		"leave 65 2026-12-08T12:02:05.000Z stopped 1 leave",
		"join 65 2026-12-08T12:02:05.000Z running 1 join",
	}
	if got := logLines(t, st, g.ID()); !slices.Equal(got, want) {
		t.Fatalf("the live log:\n%s", strings.Join(got, "\n"))
	}
}

// A stream with another lease id is refused no_such_lease and the game is
// unchanged; a join without a lease has none to hold and is never left by
// the server; a second join, leased or not, is refused.
//
// @test-link [[specification_join_lease]]
// @test-link [[rule_join_lease]]
// @test-link [[rule_no_inactivity_timeout]]
func TestNoSuchLease(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	id, err := g.JoinLeased()
	ok(t, err)
	before := info(t, g)
	_, err = g.Hold(strings.Repeat("0", 32))
	refused(t, err, CodeNoSuchLease)
	_, err = g.Hold("")
	refused(t, err, CodeNoSuchLease)
	if after := info(t, g); after != before {
		t.Fatalf("a refused stream changed the game: %+v, then %+v", before, after)
	}
	_, err = g.JoinLeased()
	refused(t, err, CodeAlreadyJoined)
	refused(t, g.Join(), CodeAlreadyJoined)
	release, err := g.Hold(id)
	ok(t, err)
	release()

	plain := st.create(t)
	ok(t, plain.Join())
	_, err = plain.Hold(id)
	refused(t, err, CodeNoSuchLease)
	for range 10 {
		st.clk.Advance(LeaseExpiry)
	}
	if in := info(t, plain); in.Status != Running || in.Leased {
		t.Fatalf("a join without a lease, 5 minutes on: %+v", in)
	}
}

// A lease is not game state: a game left by its lease's expiry has the
// same save, state hash included, as the same game left by a leave at the
// same tick.
//
// @test-link [[rule_lease_is_not_game_state]]
// @test-link [[specification_join_lease]]
func TestLeaseIsNotGameState(t *testing.T) {
	saveOf := func(leasedJoin bool) []byte {
		st := newSetup(t, t.TempDir(), noEvents)
		g := st.create(t)
		if leasedJoin {
			_, err := g.JoinLeased()
			ok(t, err)
			st.clk.Advance(LeaseExpiry)
			settled(t, g, left)
		} else {
			ok(t, g.Join())
			st.clk.Advance(LeaseExpiry)
			ok(t, g.Leave())
		}
		data, err := os.ReadFile(SavePath(st.data, g.ID()))
		ok(t, err)
		return data
	}
	expired, byLeave := saveOf(true), saveOf(false)
	if !bytes.Equal(expired, byLeave) {
		t.Fatalf("the save after an expiry differs from the save after a leave:\n%s\n%s", expired, byLeave)
	}
	if bytes.Contains(expired, []byte("lease")) {
		t.Fatal("the save names the lease")
	}
}
