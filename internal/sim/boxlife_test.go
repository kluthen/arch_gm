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
	g.fleet.boxes[i].backlog = 7
	g.disk.ioBacklog[i] = 5
}

// queuesEmpty tells whether box i's queues are empty, and fails the test on
// one emptied without the other.
func queuesEmpty(t *testing.T, g *Game, i int) bool {
	t.Helper()
	box, disk := g.fleet.boxes[i].backlog == 0, g.disk.ioBacklog[i] == 0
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
	g.boxlife.startRecovery(i)
	g.markReach()
}

// The first row: a change by command or fault, from any state but
// restoring, empties the queues, gives a new generation and does not check
// that the box can run.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeChangeEmptiesTheQueuesAndChecksNothing(t *testing.T) {
	g, i := lifeGame(t)
	g.boxlife.encrypt(i)
	loaded(g, i)
	gen := g.fleet.boxes[i].gen
	g.boxlife.change(i, registry.BoxChange{To: registry.BoxRestarting, For: time.Minute}, g.tick, true)
	b := &g.fleet.boxes[i]
	if b.state != registry.BoxRestarting || b.gen != gen+1 || !b.own || b.pending != g.tick+60 || !queuesEmpty(t, g, i) {
		t.Errorf("state %v gen %d own %v pending %d; want restarting, %d, own, %d, queues empty", b.state, b.gen, b.own, b.pending, gen+1, g.tick+60)
	}
	restoring(g, i)
	if !panics(func() { g.boxlife.change(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false) }) {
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
		g.boxlife.change(i, registry.BoxChange{To: from, For: time.Minute}, g.tick, false)
		gen, due := g.fleet.boxes[i].gen, g.fleet.boxes[i].pending
		loaded(g, i)
		if _, own := g.boxlife.complete(i, gen-1, due); own || g.fleet.boxes[i].state != from {
			t.Fatalf("from %v: an earlier generation's completion applied", from)
		}
		g.boxlife.complete(i, gen, due)
		if b := g.fleet.boxes[i]; b.state != registry.BoxUp || b.gen != gen+1 || b.pending != -1 || queuesEmpty(t, g, i) {
			t.Errorf("from %v: state %v gen %d pending %d; want up, %d, none, queues kept", from, b.state, b.gen, b.pending, gen+1)
		}
	}

	g, i := lifeGame(t)
	g.boxlife.change(i, registry.BoxChange{To: registry.BoxResizing, Size: "vm-2", For: time.Minute}, g.tick, true)
	gen, due := g.fleet.boxes[i].gen, g.fleet.boxes[i].pending
	if kind, own := g.boxlife.complete(i, gen, due); kind != actionResize || !own || g.fleet.boxes[i].size != "vm-2" {
		t.Errorf("resize: kind %q own %v size %s; want resize, own, vm-2", kind, own, g.fleet.boxes[i].size)
	}

	g, i = lifeGame(t)
	g.boxlife.change(i, registry.BoxChange{To: registry.BoxRestarting, For: time.Minute}, g.tick, true)
	g.boxlife.encrypt(i)
	gen, due = g.fleet.boxes[i].gen, g.fleet.boxes[i].pending
	loaded(g, i)
	if _, own := g.boxlife.complete(i, gen, due); own || g.fleet.boxes[i].state != registry.BoxDown || g.fleet.boxes[i].gen != gen+1 || !queuesEmpty(t, g, i) {
		t.Errorf("unable to run: own %v state %v; want down by a change, not announced", own, g.fleet.boxes[i].state)
	}

	g, i = lifeGame(t)
	b := &g.fleet.boxes[i]
	b.pending = g.tick
	if !panics(func() { g.boxlife.complete(i, b.gen, g.tick) }) {
		t.Error("a due completion of an up box did not panic")
	}
}

// The third row: a recovery's start, from any state but restoring, empties
// the queues and gives a new generation.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeRecoveryStarts(t *testing.T) {
	g, i := lifeGame(t)
	loaded(g, i)
	gen := g.fleet.boxes[i].gen
	g.boxlife.startRecovery(i)
	if b := g.fleet.boxes[i]; b.state != registry.BoxRestoring || b.gen != gen+1 || !queuesEmpty(t, g, i) {
		t.Errorf("state %v gen %d; want restoring, %d, queues empty", b.state, b.gen, gen+1)
	}
	if !panics(func() { g.boxlife.startRecovery(i) }) {
		t.Error("a recovery started on a restoring box did not panic")
	}
}

// The fourth row: a recovery's end, from restoring, empties the queues,
// gives a new generation, and puts a box that would be up and cannot run
// down.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeRecoveryEnds(t *testing.T) {
	for _, encrypted := range []bool{false, true} {
		g, i := lifeGame(t)
		restoring(g, i)
		if encrypted {
			g.boxlife.encrypt(i)
		}
		loaded(g, i)
		gen := g.fleet.boxes[i].gen
		g.boxlife.endRecovery(i, registry.BoxUp)
		want := registry.BoxUp
		if encrypted {
			want = registry.BoxDown
		}
		if b := g.fleet.boxes[i]; b.state != want || b.gen != gen+1 || !queuesEmpty(t, g, i) {
			t.Errorf("encrypted %v: state %v gen %d; want %v, %d, queues empty", encrypted, b.state, b.gen, want, gen+1)
		}
		if !panics(func() { g.boxlife.endRecovery(i, registry.BoxDown) }) {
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
	g.boxlife.encrypt(i)
	loaded(g, i)
	gen := g.fleet.boxes[i].gen
	g.boxlife.endDataRestore(i)
	if b := g.fleet.boxes[i]; b.state != registry.BoxUp || b.gen != gen+1 || queuesEmpty(t, g, i) {
		t.Errorf("state %v gen %d; want up unchecked, %d, queues kept", b.state, b.gen, gen+1)
	}
	if !panics(func() { g.boxlife.endDataRestore(i) }) {
		t.Error("a data restore ended on a box not restoring did not panic")
	}
}

// A completion scheduled before any row's transition is dropped: every row
// gives a new generation.
// @test-link [[specification_sim_boxlife]]
func TestBoxlifeEveryRowDropsAnEarlierCompletion(t *testing.T) {
	rows := map[string]func(g *Game, i int){
		"change":     func(g *Game, i int) { g.boxlife.change(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false) },
		"start":      func(g *Game, i int) { g.boxlife.startRecovery(i) },
		"end":        func(g *Game, i int) { g.boxlife.startRecovery(i); g.boxlife.endRecovery(i, registry.BoxDown) },
		"data end":   func(g *Game, i int) { g.boxlife.startRecovery(i); g.boxlife.endDataRestore(i) },
		"completion": func(g *Game, i int) { g.boxlife.complete(i, g.fleet.boxes[i].gen, g.fleet.boxes[i].pending) },
	}
	for name, row := range rows {
		g, i := lifeGame(t)
		g.boxlife.change(i, registry.BoxChange{To: registry.BoxRestarting, For: time.Minute}, g.tick, true)
		gen, due := g.fleet.boxes[i].gen, g.fleet.boxes[i].pending
		row(g, i)
		after := g.fleet.boxes[i]
		if after.gen == gen {
			t.Errorf("%s: no new generation", name)
		}
		if _, own := g.boxlife.complete(i, gen, due); own || g.fleet.boxes[i].gen != after.gen || g.fleet.boxes[i].state != after.state {
			t.Errorf("%s: the earlier completion applied: %v", name, g.fleet.boxes[i].state)
		}
	}
}
