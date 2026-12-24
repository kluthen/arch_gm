package live

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
)

// logSink collects the driver's log.
type logSink struct {
	mu    sync.Mutex
	lines []string
}

func (l *logSink) logf(f string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, strings.TrimSpace(fmt.Sprintf(f, a...)))
}

func (l *logSink) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

// A panic in one game ends that game and nothing else: the other game and
// the driver go on, the failed game leaves the listing, every request on
// it answers ErrFailed without hanging, its observers are closed, its
// files stay as last written until it is deleted, and a restart reloads its
// save.
// @test-link [[rule_server_reloads_unfinished_games]]
func TestPanicEndsItsGameNotTheServer(t *testing.T) {
	data := t.TempDir()
	st := newSetup(t, data, noEvents)
	st.d.Shutdown()
	sink := &logSink{}
	d, err := Open(Options{Set: st.set, Scenarios: st.root, Data: data, Clock: st.clk, Logf: sink.logf})
	if err != nil {
		t.Fatal(err)
	}
	st.d = d
	t.Cleanup(d.Shutdown)

	bad, good := st.create(t), st.create(t)
	ok(t, bad.Join())
	ok(t, good.Join())
	r := &closingRecorder{recorder: recorder{clk: st.clk}}
	ok(t, bad.Observe(r))
	savePath := SavePath(data, bad.ID())
	before, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}

	// the request that is running when the panic happens
	err = bad.do(func() { panic("injected") })
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("the request that panicked: %v", err)
	}
	if _, err := bad.Info(); !errors.Is(err, ErrFailed) {
		t.Fatalf("a later request: %v", err)
	}
	if _, err := bad.Wait(context.Background(), time.Second, nil); !errors.Is(err, ErrFailed) {
		t.Fatalf("a wait: %v", err)
	}
	if err := bad.Join(); !errors.Is(err, ErrFailed) {
		t.Fatalf("a join: %v", err)
	}
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if !closed {
		t.Fatal("the failed game's observer was not closed")
	}
	if ls := d.Games(); len(ls) != 1 || ls[0] != good {
		t.Fatalf("the listing after the failure: %v", ls)
	}
	if d.Game(bad.ID()) != bad {
		t.Fatal("the failed game is not reachable by its id")
	}
	if got := sink.text(); !strings.Contains(got, bad.ID()) || !strings.Contains(got, "tick 0") ||
		!strings.Contains(got, "injected") || !strings.Contains(got, "goroutine") {
		t.Fatalf("the log lacks the game, tick, panic or stack: %q", got)
	}

	// the other game and the server go on
	st.clk.Advance(3 * time.Second)
	settled(t, good, func(in Info) bool { return in.Tick >= 3 })
	other := st.create(t)
	if other.ID() == bad.ID() || other.ID() == good.ID() {
		t.Fatalf("a new game took id %s", other.ID())
	}

	// nothing written after the panic
	after, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("the failed game's save changed")
	}

	// a restart reloads its save, as it was last written
	d.Shutdown()
	st.open(t)
	if st.d.Game(bad.ID()) == nil {
		t.Fatalf("the restart did not reload %s", bad.ID())
	}
}

// Deleting a failed game removes it and its files, and its id is not
// refused for any other reason than being gone.
func TestDeleteRemovesAFailedGame(t *testing.T) {
	data := t.TempDir()
	st := newSetup(t, data, noEvents)
	st.d.Shutdown()
	sink := &logSink{}
	d, err := Open(Options{Set: st.set, Scenarios: st.root, Data: data, Clock: st.clk, Logf: sink.logf})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Shutdown)
	st.d = d
	g := st.create(t)
	ok(t, g.Join())
	if err := g.do(func() { panic("injected") }); !errors.Is(err, ErrFailed) {
		t.Fatalf("the panicking request: %v", err)
	}
	savePath := SavePath(data, g.ID())
	if _, err := os.Stat(savePath); err != nil {
		t.Fatalf("the failed game's save: %v", err)
	}
	ok(t, d.Delete(g.ID()))
	for _, p := range []string{savePath, save.SnapshotPath(savePath), LogPath(data, g.ID())} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s after the deletion: %v", p, err)
		}
	}
	if d.Game(g.ID()) != nil {
		t.Fatal("the deleted game is still held")
	}
	if err := d.Delete(g.ID()); !errors.Is(err, ErrNoGame) {
		t.Fatalf("a second deletion: %v", err)
	}
}

// A snapshot over the size limit is written at its checkpoint all the same
// and logged as a warning; the next load ignores it and replays the save.
//
// @test-link [[rule_server_writes_saves]]
// @test-link [[rule_snapshot_is_a_load_cache]]
func TestOversizedSnapshotIsWrittenAndWarned(t *testing.T) {
	// Restored after every driver has shut down: cleanups run last first.
	limit := save.MaxSnapshotSize
	t.Cleanup(func() { save.MaxSnapshotSize = limit })
	save.MaxSnapshotSize = 100
	st := newSetup(t, t.TempDir(), noEvents)
	st.d.Shutdown()
	sink := &logSink{}
	d, err := Open(Options{Set: st.set, Scenarios: st.root, Data: st.data, Clock: st.clk, Logf: sink.logf})
	if err != nil {
		t.Fatal(err)
	}
	st.d = d
	t.Cleanup(d.Shutdown)
	g := st.create(t)
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(9 * time.Second)
	if in := info(t, g); in.Tick <= 86400 {
		t.Fatalf("tick %d", in.Tick)
	}

	on, err := os.Stat(save.SnapshotPath(SavePath(st.data, g.ID())))
	ok(t, err)
	if on.Size() <= save.MaxSnapshotSize {
		t.Fatalf("the snapshot on disk is %d bytes, not over the limit", on.Size())
	}
	if log := sink.text(); !strings.Contains(log, "warning") || !strings.Contains(log, "too large") ||
		strings.Contains(log, "writing its snapshot") {
		t.Fatalf("the log: %q", log)
	}
	crashed := &setup{clk: st.clk, set: st.set, root: st.root, data: t.TempDir()}
	copyDir(t, GamesDir(st.data), GamesDir(crashed.data))
	crashed.open(t)
	var tick int64
	var fromSnapshot bool
	ok(t, crashed.d.Game(g.ID()).Read(func(s *session.Session) { tick, fromSnapshot = s.Tick(), s.FromSnapshot() }))
	if tick != 86400 || fromSnapshot {
		t.Fatalf("reloaded: tick %d, from its snapshot %v", tick, fromSnapshot)
	}
}
