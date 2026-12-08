package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
)

// The load budgets of MS §17.4, measured at the wave gate on the reference
// machine (M3), never by go test ./...:
//
//	go test -run '^$' -bench 'LoadFromSnapshot|FullReplay' -timeout 30m ./internal/session
//
// Each figure is one load from the files, in ns/op: from the snapshot at
// day 60 and at day 366 of a synthetic year-long game (at most 1 s), and a
// full verified replay of its first 60 days, without the snapshot (at most
// 15 s). Building the game plays it once, a year of ticks, before the
// first figure.

// yearLong is few-days stretched to 366 days, without its events: the
// synthetic year-long game's scenario.
var yearLong = []string{`end:   "2027-01-07T00:00:00Z"`, `end:   "2028-01-05T00:00:00Z"`, noEvents}

// benchDays are the days the budgets are measured at.
var benchDays = []int{60, 366}

// benchGame is the synthetic game's saves and snapshots, played once per
// test binary.
var benchGame struct {
	once  sync.Once
	set   *registry.Set
	saves map[int]*save.Document
	snaps map[int]*save.Snapshot
}

// playBenchGame plays the synthetic game: two alert rules from the start,
// a resize on day 30, a restart on day 100 and a resize back on day 200.
// For each of benchDays it keeps the save an hour before that day ends and
// the snapshot of the day's start, the save's last checkpoint: a load
// replays 23 hours from it, close to the most a load from the last
// checkpoint replays.
func playBenchGame(b *testing.B) {
	benchGame.set = registries(b)
	s, err := New(benchGame.set, load(b, benchGame.set, fewDays, yearLong...))
	if err != nil {
		b.Fatal(err)
	}
	benchGame.saves, benchGame.snaps = map[int]*save.Document{}, map[int]*save.Snapshot{}
	if _, err := s.AlertSet("app-down", "app.cpu=nodata"); err != nil {
		b.Fatal(err)
	}
	if _, err := s.AlertSet("poor", "customers<5"); err != nil {
		b.Fatal(err)
	}
	actions := map[int]func() error{
		30:  func() error { _, err := s.Act("resize", "app", size("vm-2")); return err },
		100: func() error { _, err := s.Act("restart", "db", map[string]json.RawMessage{}); return err },
		200: func() error { _, err := s.Act("resize", "app", size("vm-1")); return err },
	}
	const dayTicks = 86400
	to := func(tick int64) {
		if tick > s.Tick() {
			step(b, s, tick-s.Tick())
		}
	}
	next := 1 // the next day whose noon action is due
	for _, day := range benchDays {
		for ; next < day; next++ {
			to(int64(next-1)*dayTicks + 12*3600)
			if a, ok := actions[next]; ok {
				if err := a(); err != nil {
					b.Fatalf("day %d: %v", next, err)
				}
			}
		}
		to(int64(day-1) * dayTicks)
		snap, err := s.Snapshot()
		if err != nil {
			b.Fatal(err)
		}
		to(int64(day)*dayTicks - 3600)
		benchGame.saves[day], benchGame.snaps[day] = s.Save(), snap
	}
}

// benchFiles writes the save of day and its snapshot beside it in a
// temporary directory, and returns the save's path.
func benchFiles(b *testing.B, day int) string {
	b.Helper()
	benchGame.once.Do(func() { playBenchGame(b) })
	if benchGame.saves == nil || benchGame.saves[day] == nil {
		b.Fatal("the synthetic game was not played")
	}
	path := filepath.Join(b.TempDir(), "game.json")
	if err := save.WriteFile(path, benchGame.saves[day]); err != nil {
		b.Fatal(err)
	}
	if err := save.WriteSnapshot(save.SnapshotPath(path), benchGame.snaps[day]); err != nil {
		b.Fatal(err)
	}
	return path
}

// loadFiles loads the save at path, with the snapshot beside it when
// withSnapshot, as a server start does.
func loadFiles(b *testing.B, path string, withSnapshot bool) *Session {
	doc, err := save.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	var opt LoadOptions
	if withSnapshot {
		if opt.Snapshot, err = save.ReadSnapshot(save.SnapshotPath(path)); err != nil {
			b.Fatal(err)
		}
	}
	s, err := Load(benchGame.set, doc, opt)
	if err != nil {
		b.Fatal(err)
	}
	if s.FromSnapshot() != withSnapshot {
		b.Fatalf("loaded from the snapshot: %v, want %v", s.FromSnapshot(), withSnapshot)
	}
	return s
}

// BenchmarkLoadFromSnapshot is a load from the snapshot at day 60 and at
// day 366 (MS §17.4: at most 1 s).
func BenchmarkLoadFromSnapshot(b *testing.B) {
	for _, day := range benchDays {
		b.Run(fmt.Sprintf("day%d", day), func(b *testing.B) {
			path := benchFiles(b, day)
			for b.Loop() {
				loadFiles(b, path, true)
			}
			if fi, err := os.Stat(save.SnapshotPath(path)); err == nil {
				b.ReportMetric(float64(fi.Size()), "snapshot-bytes")
			}
		})
	}
}

// BenchmarkFullReplay60Days is a full verified replay of the synthetic
// game's first 60 days, without its snapshot (MS §17.4: at most 15 s).
func BenchmarkFullReplay60Days(b *testing.B) {
	path := benchFiles(b, 60)
	for b.Loop() {
		loadFiles(b, path, false)
	}
}
