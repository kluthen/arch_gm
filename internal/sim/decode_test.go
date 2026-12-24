package sim

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"testing"
)

// restoreFixture is a game played past its first billing, with a crash, a
// resize in progress and alert rules in every state, stopped between two
// ticks that end no minute.
func restoreFixture(t *testing.T) *Game {
	t.Helper()
	s := defaults()
	s.events = crashAt("night", "app", "2027-01-30T02:00:00Z", "25m")
	g := newGame(t, s, Options{})
	setRule(g, "dark", "app.cpu=nodata")
	setRule(g, "poor", "cash<1000")
	setRule(g, "few", "customers<5")
	stepTo(t, g, 26*86400+2*3600+60)
	g.QueueAlert(AlertAction{Kind: AlertAck, Rule: "dark"})
	stepTo(t, g, 29*86400)
	g.Queue(resize("app", "vm-2"))
	stepTo(t, g, 29*86400+17)
	g.TakeNotices()
	g.TakeAlertChanges()
	return g
}

// sameGame fails when two games differ in their state, their outputs or
// anything a view reads.
func sameGame(t *testing.T, got, want *Game) {
	t.Helper()
	if !bytes.Equal(got.Encode(), want.Encode()) {
		t.Fatal("the states differ")
	}
	if !bytes.Equal(got.EncodeOutputs(), want.EncodeOutputs()) {
		t.Fatal("the outputs differ")
	}
	for i := range want.Observables() {
		if got.Value(i) != want.Value(i) || got.OmniscientValue(i) != want.OmniscientValue(i) {
			t.Errorf("%s = %+v, want %+v", want.Observables()[i].Name, got.OmniscientValue(i), want.OmniscientValue(i))
		}
	}
	if !reflect.DeepEqual(got.Alerts(), want.Alerts()) || !reflect.DeepEqual(got.Events(), want.Events()) ||
		!reflect.DeepEqual(got.Segments(), want.Segments()) || !slices.Equal(got.LedgerEntries(0), want.LedgerEntries(0)) {
		t.Error("the alerts, events, segments or ledger differ")
	}
	for i := range want.Boxes() {
		if got.BoxStatus(i) != want.BoxStatus(i) {
			t.Errorf("box %d: %+v, want %+v", i, got.BoxStatus(i), want.BoxStatus(i))
		}
	}
}

// @test-link [[specification_state_encoding]]
// @test-link [[specification_snapshot_validity]]
func TestRestoreGivesTheSameGame(t *testing.T) {
	g := restoreFixture(t)
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	if n := r.TakeNotices(); len(n) != 0 {
		t.Errorf("a restored game's outbox holds %d notices", len(n))
	}
	if len(r.Checkpoints()) != 0 {
		t.Errorf("a restored game lists checkpoints: %v", r.Checkpoints())
	}
	if len(g.LedgerEntries(0)) == 0 || len(g.Alerts()) != 3 {
		t.Fatal("the fixture has no ledger entry or not its three rules")
	}

	// The next days play alike: the same states, checkpoints, notices and
	// alert changes.
	for _, n := range []int64{1, 59, 3600, 3 * 86400} {
		stepTo(t, g, g.Tick()+n)
		stepTo(t, r, r.Tick()+n)
		sameGame(t, r, g)
	}
	if !slices.Equal(r.Checkpoints(), g.Checkpoints()[len(g.Checkpoints())-3:]) {
		t.Errorf("checkpoints %v, want the last three of %v", r.Checkpoints(), g.Checkpoints())
	}
	if !reflect.DeepEqual(r.TakeNotices(), g.TakeNotices()) || !reflect.DeepEqual(r.TakeAlertChanges(), g.TakeAlertChanges()) {
		t.Error("the notices or the alert changes differ")
	}
}

// @test-link [[specification_state_encoding]]
func TestRestoreAtTickZeroAndAtTheEnd(t *testing.T) {
	s := defaults()
	s.end = "2027-01-06T00:00:00Z"
	g := newGame(t, s, Options{})
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	step(t, g, 3*86400)
	if !g.Ended() {
		t.Fatal("the game has not ended")
	}
	r, err = Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	if !r.Ended() || r.Tick() != g.EndTick() {
		t.Error("the ended game is not restored ended")
	}
}

// @test-link [[specification_state_encoding]]
// @test-link [[specification_snapshot_validity]]
func TestRestoreRefusesABadEncoding(t *testing.T) {
	g := restoreFixture(t)
	state, outputs := g.Encode(), g.EncodeOutputs()
	refused := func(name string, st, out []byte) {
		t.Helper()
		if _, err := Restore(g.sc, g.set, st, out); !errors.Is(err, errDecode) {
			t.Errorf("%s: err = %v, want a decoding error", name, err)
		}
	}
	for n := range len(state) {
		refused("the state cut", state[:n], outputs)
	}
	for n := range len(outputs) {
		refused("the outputs cut", state, outputs[:n])
	}
	refused("the state followed by a byte", append(bytes.Clone(state), 0), outputs)
	refused("the outputs followed by a byte", state, append(bytes.Clone(outputs), 0))
	refused("another header", append([]byte("archgm-statE"), state[len(encodingMagic):]...), outputs)
	refused("the outputs as the state", outputs, outputs)
	refused("the state as the outputs", state, state)

	// A changed byte is refused or decodes to another state; never a panic.
	for i := range state {
		bad := bytes.Clone(state)
		bad[i] ^= 0x41
		if r, err := Restore(g.sc, g.set, bad, outputs); err == nil && r.Hash() == g.Hash() {
			t.Errorf("byte %d changed: restored to the same hash", i)
		}
	}
}
