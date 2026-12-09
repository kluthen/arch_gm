package live

import (
	"math"
	"testing"
	"time"
)

// The achieved speed holds steady at a steady target: the driver sleeps
// until the next tick is owed and wakes a little late, by a jitter of a few
// milliseconds, and the measure never counts one batch more or less
// because of where the last second's edge falls (at x1, one tick a second
// never reads x2; at x1000, never x1,001 or x999): rounded to a whole
// number, as the UI shows it, it reads the target. A request round between
// two ticks, a batch owed nothing, does not pull it down.
//
// @test-link [[module_live_driver]]
func TestAchievedSpeedSteady(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	late := []time.Duration{0, 2, 1, 3, 0, 1, 2, 0, 3, 1}
	for _, ladder := range []int64{1, 10, 1000, 10000} {
		t.Run(Speed{Ladder: ladder}.String(), func(t *testing.T) {
			p := &pacer{runningSince: t0}
			p.reset(Speed{Ladder: ladder}, t0)
			at := t0
			want := float64(ladder)
			for i := range 3000 {
				sleep := max(p.untilNextTick(), minSleep)
				if sleep >= 100*time.Millisecond {
					// A request round between two ticks: a batch owed nothing.
					p.record(at.Add(sleep/2), p.owed(at.Add(sleep/2)))
				}
				at = at.Add(sleep + late[i%len(late)]*time.Millisecond)
				p.record(at, p.owed(at))
				if at.Sub(t0) <= 2*achievedWindow {
					continue
				}
				if got := p.achieved(); math.Round(got) != want {
					t.Fatalf("batch %d: achieved %v at %v after the start, want %v once rounded",
						i, got, at.Sub(t0), want)
				}
				if at.Sub(t0) > 20*time.Second {
					break
				}
			}
		})
	}
}

// A machine that delivers half its target reads half, and the first
// second is measured since the game started running.
//
// @test-link [[module_live_driver]]
// @test-link [[rule_slow_machine_never_catches_up]]
func TestAchievedSpeedSlow(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := &pacer{runningSince: t0}
	if got := p.achieved(); got != 0 {
		t.Fatalf("achieved %v before any tick ran", got)
	}
	for i := range 300 {
		p.record(t0.Add(time.Duration(i+1)*10*time.Millisecond), 50) // x5,000
	}
	if got := p.achieved(); math.Abs(got-5000) > 50 {
		t.Fatalf("achieved %v at a machine running 5,000 ticks a second", got)
	}
	q := &pacer{runningSince: t0}
	q.record(t0.Add(500*time.Millisecond), 250)
	if got := q.achieved(); got != 500 {
		t.Fatalf("achieved %v half a second after the start with 250 ticks run, want 500", got)
	}
}
