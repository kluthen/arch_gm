package clock

import (
	"strings"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		panic(err)
	}
	return t
}

// @test-link [[specification_sim_clock]]
func TestNewRefusesABadSpan(t *testing.T) {
	ok := at("2027-01-01T00:00:00Z")
	for name, c := range map[string]struct {
		start, end time.Time
		want       string
	}{
		"start off a minute": {at("2027-01-01T00:00:01Z"), at("2027-01-02T00:00:00Z"), "start"},
		"end off a minute":   {ok, at("2027-01-02T00:00:30Z"), "end"},
		"nanoseconds":        {ok, at("2027-01-02T00:00:00.5Z"), "end"},
		"empty":              {ok, ok, "must span"},
		"backwards":          {at("2027-01-02T00:00:00Z"), ok, "must span"},
		"over 366 days":      {ok, ok.AddDate(0, 0, 367), "must span"},
	} {
		_, err := New(c.start, c.end)
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "sim: ") {
			t.Errorf("%s: err %v", name, err)
		}
	}
	if _, err := New(ok, ok.AddDate(0, 0, 366)); err != nil {
		t.Errorf("366 days: %v", err)
	}
}

// @test-link [[specification_sim_clock]]
func TestTickAndInstantAgree(t *testing.T) {
	c, err := New(at("2027-01-31T23:00:00Z"), at("2027-02-02T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Start() != at("2027-01-31T23:00:00Z").Unix() || c.EndTick() != 25*3600 {
		t.Errorf("start %d, end %d", c.Start(), c.EndTick())
	}
	for tick := int64(0); tick <= c.EndTick(); tick += 37 {
		if got := c.TicksTo(c.Instant(tick)); got != tick {
			t.Fatalf("tick %d came back as %d", tick, got)
		}
	}
	if got := c.TicksTo(c.Instant(5).Add(900 * time.Millisecond)); got != 5 {
		t.Errorf("a fraction of a second rounded to %d", got)
	}
}

// @test-link [[specification_sim_clock]]
func TestMinuteAndDayEnds(t *testing.T) {
	c, _ := New(at("2027-01-31T23:00:00Z"), at("2027-02-02T00:00:00Z"))
	if !EndsMinute(59) || EndsMinute(60) || EndsMinute(0) {
		t.Error("EndsMinute")
	}
	if !c.EndsDay(3599) || c.EndsDay(3600) || c.EndsDay(3598) {
		t.Error("EndsDay")
	}
}
