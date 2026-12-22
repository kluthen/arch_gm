package sim

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// lifeGame is a game whose boxes carry I/O, with the Auth service's image
// on cloud object storage: service-a-1 can be encrypted and recovered.
func lifeGame(t *testing.T) (*Game, int) {
	t.Helper()
	g := cloudRecoveryGame(t)
	return g, boxIndex(t, g, "service-a-1")
}

// loaded puts something in box i's queues: its backlog and its disk's.
func loaded(g *Game, i int) {
	g.forceBoxBacklog(i, 7)
	g.forceIOBacklog(i, 5)
}

// queuesEmpty tells whether box i's queues are empty, and fails the test on
// one emptied without the other.
func queuesEmpty(t *testing.T, g *Game, i int) bool {
	t.Helper()
	box, disk := g.fleet.Backlog(i) == 0, g.disk.IOBacklog(i) == 0
	if box != disk {
		t.Fatalf("box queue empty %v, disk queue empty %v", box, disk)
	}
	return box
}

// panics tells whether f panics.
func panics(f func()) (did bool) {
	defer func() { did = recover() != nil }()
	f()
	return false
}

// restoring puts box i restoring, by a recovery's start.
func restoring(g *Game, i int) {
	g.boxlife.StartRecovery(i)
}

// The first row: a change by command or fault, from any state but
// restoring, empties the queues, gives a new generation and does not check
// that the box can run.
// @test-link [[specification_sim_boxlife]]
// @test-link [[specification_sim_boxlife_api]]
func TestBoxlifeChangeEmptiesTheQueuesAndChecksNothing(t *testing.T) {
	g, i := lifeGame(t)
	g.boxlife.Encrypt(i)
	loaded(g, i)
	gen := g.fleet.Gen(i)
	g.boxlife.Change(i, registry.BoxChange{To: registry.BoxRestarting, For: time.Minute}, g.tick, true)
	fl := &g.fleet
	if fl.State(i) != registry.BoxRestarting || fl.Gen(i) != gen+1 || !fl.Own(i) || fl.Pending(i) != g.tick+60 || !queuesEmpty(t, g, i) {
		t.Errorf("state %v gen %d own %v pending %d; want restarting, %d, own, %d, queues empty", fl.State(i), fl.Gen(i), fl.Own(i), fl.Pending(i), gen+1, g.tick+60)
	}
	restoring(g, i)
	if !panics(func() { g.boxlife.Change(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false) }) {
		t.Error("a change of a restoring box did not panic")
	}
}

// The second row: a completion, from restarting, resizing or down for an
// auto-recovery when due, brings the box up with a new generation and its
// queues kept; one that cannot run goes down by the first row; an earlier
// generation is dropped; a due completion of a box in another state panics.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeCompletion(t *testing.T) {
	for _, from := range []registry.BoxState{registry.BoxDown, registry.BoxRestarting} {
		g, i := lifeGame(t)
		g.boxlife.Change(i, registry.BoxChange{To: from, For: time.Minute}, g.tick, false)
		gen, due := g.fleet.Gen(i), g.fleet.Pending(i)
		loaded(g, i)
		if _, own := g.boxlife.Complete(i, gen-1, due); own || g.fleet.State(i) != from {
			t.Fatalf("from %v: an earlier generation's completion applied", from)
		}
		g.boxlife.Complete(i, gen, due)
		if fl := &g.fleet; fl.State(i) != registry.BoxUp || fl.Gen(i) != gen+1 || fl.Pending(i) != -1 || queuesEmpty(t, g, i) {
			t.Errorf("from %v: state %v gen %d pending %d; want up, %d, none, queues kept", from, fl.State(i), fl.Gen(i), fl.Pending(i), gen+1)
		}
	}

	g, i := lifeGame(t)
	g.boxlife.Change(i, registry.BoxChange{To: registry.BoxResizing, Size: "vm-2", For: time.Minute}, g.tick, true)
	gen, due := g.fleet.Gen(i), g.fleet.Pending(i)
	if kind, own := g.boxlife.Complete(i, gen, due); kind != actionResize || !own || g.fleet.Size(i) != "vm-2" {
		t.Errorf("resize: kind %q own %v size %s; want resize, own, vm-2", kind, own, g.fleet.Size(i))
	}

	g, i = lifeGame(t)
	g.boxlife.Change(i, registry.BoxChange{To: registry.BoxRestarting, For: time.Minute}, g.tick, true)
	g.boxlife.Encrypt(i)
	gen, due = g.fleet.Gen(i), g.fleet.Pending(i)
	loaded(g, i)
	if _, own := g.boxlife.Complete(i, gen, due); own || g.fleet.State(i) != registry.BoxDown || g.fleet.Gen(i) != gen+1 || !queuesEmpty(t, g, i) {
		t.Errorf("unable to run: own %v state %v; want down by a change, not announced", own, g.fleet.State(i))
	}

	g, i = lifeGame(t)
	g.forceBoxPending(i, g.tick)
	if !panics(func() { g.boxlife.Complete(i, g.fleet.Gen(i), g.tick) }) {
		t.Error("a due completion of an up box did not panic")
	}
}

// The third row: a recovery's start, from any state but restoring, empties
// the queues and gives a new generation.
// @test-link [[specification_sim_boxlife]]
// @test-link [[specification_sim_boxlife_api]]
func TestBoxlifeRecoveryStarts(t *testing.T) {
	g, i := lifeGame(t)
	loaded(g, i)
	gen := g.fleet.Gen(i)
	g.boxlife.StartRecovery(i)
	if fl := &g.fleet; fl.State(i) != registry.BoxRestoring || fl.Gen(i) != gen+1 || !queuesEmpty(t, g, i) {
		t.Errorf("state %v gen %d; want restoring, %d, queues empty", fl.State(i), fl.Gen(i), gen+1)
	}
	if !panics(func() { g.boxlife.StartRecovery(i) }) {
		t.Error("a recovery started on a restoring box did not panic")
	}
}

// The fourth row: a recovery's end, from restoring, empties the queues,
// gives a new generation, and puts a box that would be up and cannot run
// down.
// @test-link [[specification_sim_boxlife]]
// @test-link [[specification_sim_boxlife_api]]
func TestBoxlifeRecoveryEnds(t *testing.T) {
	for _, encrypted := range []bool{false, true} {
		g, i := lifeGame(t)
		restoring(g, i)
		if encrypted {
			g.boxlife.Encrypt(i)
		}
		loaded(g, i)
		gen := g.fleet.Gen(i)
		g.boxlife.EndRecovery(i, registry.BoxUp)
		want := registry.BoxUp
		if encrypted {
			want = registry.BoxDown
		}
		if fl := &g.fleet; fl.State(i) != want || fl.Gen(i) != gen+1 || !queuesEmpty(t, g, i) {
			t.Errorf("encrypted %v: state %v gen %d; want %v, %d, queues empty", encrypted, fl.State(i), fl.Gen(i), want, gen+1)
		}
		if !panics(func() { g.boxlife.EndRecovery(i, registry.BoxDown) }) {
			t.Errorf("encrypted %v: a recovery ended on a box not restoring did not panic", encrypted)
		}
	}
}

// The fifth row: a data restore's end, from restoring, puts the box up with
// a new generation, its queues not emptied and whether it can run not
// checked: today's two exceptions, kept.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeDataRestoreEnds(t *testing.T) {
	g, i := lifeGame(t)
	restoring(g, i)
	g.boxlife.Encrypt(i)
	loaded(g, i)
	gen := g.fleet.Gen(i)
	g.boxlife.EndDataRestore(i)
	if fl := &g.fleet; fl.State(i) != registry.BoxUp || fl.Gen(i) != gen+1 || queuesEmpty(t, g, i) {
		t.Errorf("state %v gen %d; want up unchecked, %d, queues kept", fl.State(i), fl.Gen(i), gen+1)
	}
	if !panics(func() { g.boxlife.EndDataRestore(i) }) {
		t.Error("a data restore ended on a box not restoring did not panic")
	}
}

// A completion scheduled before any row's transition is dropped: every row
// gives a new generation.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeEveryRowDropsAnEarlierCompletion(t *testing.T) {
	rows := map[string]func(g *Game, i int){
		"change":     func(g *Game, i int) { g.boxlife.Change(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false) },
		"start":      func(g *Game, i int) { g.boxlife.StartRecovery(i) },
		"end":        func(g *Game, i int) { g.boxlife.StartRecovery(i); g.boxlife.EndRecovery(i, registry.BoxDown) },
		"data end":   func(g *Game, i int) { g.boxlife.StartRecovery(i); g.boxlife.EndDataRestore(i) },
		"completion": func(g *Game, i int) { g.boxlife.Complete(i, g.fleet.Gen(i), g.fleet.Pending(i)) },
	}
	for name, row := range rows {
		g, i := lifeGame(t)
		g.boxlife.Change(i, registry.BoxChange{To: registry.BoxRestarting, For: time.Minute}, g.tick, true)
		gen, due := g.fleet.Gen(i), g.fleet.Pending(i)
		row(g, i)
		afterGen, afterState := g.fleet.Gen(i), g.fleet.State(i)
		if afterGen == gen {
			t.Errorf("%s: no new generation", name)
		}
		if _, own := g.boxlife.Complete(i, gen, due); own || g.fleet.Gen(i) != afterGen || g.fleet.State(i) != afterState {
			t.Errorf("%s: the earlier completion applied: %v", name, g.fleet.State(i))
		}
	}
}
