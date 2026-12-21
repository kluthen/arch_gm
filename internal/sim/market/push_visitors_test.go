package market

// A white-box test of one push's arithmetic, with no game: it moves with the
// package (chunk 22b).

import (
	"math"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// Visitors arrive at prospects / duration and stay visit_length: 6,000
// prospects over a day bring about 4.2 arrivals a minute and, with
// 10-minute visits, about 42 visitors; they ramp up over the first visit
// length and down after the last arrival, and none is left once the last
// one's visit is over.
//
// @test-link [[req_marketing_pushes]]
// @test-link [[specification_marketing_push_state]]
func TestPushVisitors(t *testing.T) {
	p := push{start: 1000, p: registry.Push{Prospects: 6000, Duration: 24 * time.Hour, VisitLength: 10 * time.Minute}}
	if a := p.minuteArrivals(1000 + 3600 - 1); math.Abs(a-6000.0/1440) > 1e-9 {
		t.Errorf("arrivals in a full minute %v, want %v", a, 6000.0/1440)
	}
	for _, c := range []struct {
		t    int64
		want float64
	}{
		{1000, 0}, {1300, 300}, {1600, 600}, {50000, 600}, {1000 + 86400, 600},
		{1000 + 86400 + 300, 300}, {1000 + 86400 + 599, 1}, {1000 + 86400 + 600, 0},
	} {
		if v := p.visitors(c.t); math.Abs(v-p.rate()*c.want) > 1e-9 {
			t.Errorf("visitors at %d: %v, want %v", c.t, v, p.rate()*c.want)
		}
	}
	if v := p.visitors(50000); math.Abs(v-41.666666666666664) > 1e-9 {
		t.Errorf("visitors %v, want about 42", v)
	}
	if p.end() != 1000+86400+600 {
		t.Errorf("end %d", p.end())
	}
	// The first and the last minute are partial; the minutes add up to the
	// prospects.
	q := push{start: 30, p: registry.Push{Prospects: 600, Duration: 2 * time.Hour, VisitLength: time.Minute}}
	sum := 0.0
	for t0 := int64(59); t0 < 3*3600; t0 += 60 {
		sum += q.minuteArrivals(t0)
	}
	if math.Abs(sum-600) > 1e-9 || math.Abs(q.minuteArrivals(59)-2.5) > 1e-12 {
		t.Errorf("the minutes' arrivals add to %v, want 600; the first minute's %v", sum, q.minuteArrivals(59))
	}
}
