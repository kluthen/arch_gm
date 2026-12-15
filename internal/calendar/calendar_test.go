package calendar

// @test-link [[rule_daily_state_checkpoints]]

import (
	"testing"
	"time"
)

func TestInstantAndTick(t *testing.T) {
	start := time.Date(2027, 1, 20, 10, 30, 0, 0, time.UTC)
	got := Instant(start, 3661)
	if want := time.Date(2027, 1, 20, 11, 31, 1, 0, time.UTC); !got.Equal(want) {
		t.Errorf("Instant = %v, want %v", got, want)
	}
	if n := Tick(start, got); n != 3661 {
		t.Errorf("Tick = %d, want 3661", n)
	}
	if n := Tick(start, got.Add(900*time.Millisecond)); n != 3661 {
		t.Errorf("Tick of a fraction = %d, want 3661", n)
	}
}

func TestNextMidnight(t *testing.T) {
	start := time.Date(2027, 1, 20, 23, 59, 0, 0, time.UTC)
	for _, c := range []struct{ tick, want int64 }{
		{0, 60},          // 00:00 on the 21st
		{59, 60},         // the last second before it
		{60, 60 + 86400}, // at midnight itself: the next one
		{61, 60 + 86400},
	} {
		if got := NextMidnight(start, c.tick); got != c.want {
			t.Errorf("NextMidnight(tick %d) = %d, want %d", c.tick, got, c.want)
		}
	}
	if SecondsPerYear != 365*86400 || MinutesPerYear != 365*1440 {
		t.Errorf("the year's constants are %d s, %d min", SecondsPerYear, MinutesPerYear)
	}
}
