package ledger

import (
	"slices"
	"testing"
	"time"
)

// nonZero lists a groups array's non-empty entries as index:count.
func nonZero(days []int64) map[int]int64 {
	out := map[int]int64{}
	for i, c := range days {
		if c != 0 {
			out[i] = c
		}
	}
	return out
}

// Ten monthly customers at the start bill on ten days spread from the 1st
// to the 26th; yearly ones on the start's date plus 1 + floor(365k / n)
// days, all within the year after the start (spec D234).
//
// @test-link [[rule_anniversary_billing]]
func TestGroupsStartSpread(t *testing.T) {
	g := NewGroups(false, at(t, "2027-01-04T00:00:00Z"), 10)
	var days []int
	for i, c := range g.Days {
		for range c {
			days = append(days, i+1)
		}
	}
	if want := []int{1, 3, 6, 9, 12, 15, 17, 20, 23, 26}; !slices.Equal(days, want) || len(g.Days) != 31 {
		t.Errorf("monthly billing days %v (of %d), want %v", days, len(g.Days), want)
	}

	g = NewGroups(true, at(t, "2027-11-20T00:00:00Z"), 12)
	if len(g.Days) != 366 || g.Customers() != 12 {
		t.Fatalf("yearly groups: %d entries, %d customers", len(g.Days), g.Customers())
	}
	// Customer k: 20 November 2027 plus 1 + floor(365k / 12) days.
	want := map[int]int64{}
	for k := range 12 {
		_, m, d := at(t, "2027-11-20T00:00:00Z").AddDate(0, 0, 1+k*365/12).Date()
		want[leapYearDay(m, d)] = 1
	}
	if got := nonZero(g.Days); len(got) != 12 || !mapsEqual(got, want) {
		t.Errorf("yearly groups %v, want %v", got, want)
	}
	if g.Days[leapYearDay(time.November, 21)] != 1 || g.Days[leapYearDay(time.October, 20)] != 1 {
		t.Errorf("the first customer bills on 21 November 2027, the last on 20 October 2028: %v", nonZero(g.Days))
	}
	// One customer a day: every date from the day after the start to the
	// start's date in the next year, 29 February 2028 included, none on
	// the start's own day.
	g = NewGroups(true, at(t, "2027-11-20T00:00:00Z"), 365)
	if got := nonZero(g.Days); len(got) != 365 || g.Days[leapYearDay(time.November, 20)] != 0 || g.Days[leapYearDay(time.February, 29)] != 1 {
		t.Errorf("365 yearly customers: %d days held, start's day %d, 29 February %d",
			len(got), g.Days[leapYearDay(time.November, 20)], g.Days[leapYearDay(time.February, 29)])
	}
	if NewGroups(false, at(t, "2027-01-04T00:00:00Z"), 0).Customers() != 0 {
		t.Error("no customer, yet groups")
	}
}

func mapsEqual(a, b map[int]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// A billing day missing from a month bills on that month's last day: the
// 31st on the 30th of a 30-day month and on the 28th or 29th of February,
// the 29th of February on the 28th in a common year.
//
// @test-link [[rule_anniversary_billing]]
func TestGroupsMissingDays(t *testing.T) {
	g := &Groups{Days: make([]int64, 31)}
	g.Days[28], g.Days[29], g.Days[30] = 1, 10, 100 // the 29th, 30th and 31st
	for _, c := range []struct {
		day  string
		want int64
	}{
		{"2027-04-30T00:00:00Z", 110}, // a 30-day month: the 30th and the 31st
		{"2027-05-30T00:00:00Z", 10},  // a 31-day month: the 31st waits
		{"2027-05-31T00:00:00Z", 100},
		{"2027-02-28T00:00:00Z", 111}, // a common February
		{"2028-02-28T00:00:00Z", 0},
		{"2028-02-29T00:00:00Z", 111}, // a leap February
	} {
		if got := g.due(at(t, c.day)); got != c.want {
			t.Errorf("monthly groups due on %s: %d, want %d", c.day, got, c.want)
		}
	}

	y := &Groups{Yearly: true, Days: make([]int64, 366)}
	y.Days[leapYearDay(time.February, 28)], y.Days[leapYearDay(time.February, 29)] = 1, 10
	for _, c := range []struct {
		day  string
		want int64
	}{
		{"2027-02-28T00:00:00Z", 11}, // the 29 February's renewal, in a common year
		{"2028-02-28T00:00:00Z", 1},
		{"2028-02-29T00:00:00Z", 10},
		{"2027-03-01T00:00:00Z", 0},
	} {
		if got := y.due(at(t, c.day)); got != c.want {
			t.Errorf("yearly groups due on %s: %d, want %d", c.day, got, c.want)
		}
	}
}

// Sign-ups pay at the next batch, with the group due, and that day becomes
// their billing day; a yearly sign-up on 29 February renews on the 28th in
// a common year.
//
// @test-link [[rule_anniversary_billing]]
func TestGroupsSettle(t *testing.T) {
	g := &Groups{Days: make([]int64, 31)}
	g.Days[13] = 4 // the 14th
	g.Join(2)
	if n := g.Settle(at(t, "2027-03-14T00:00:00Z")); n != 6 || g.Pending != 0 || g.Days[13] != 6 {
		t.Errorf("the 14th's batch: %d paying, pending %d, group %d; want 6, 0, 6", n, g.Pending, g.Days[13])
	}
	if n := g.Settle(at(t, "2027-03-15T00:00:00Z")); n != 0 {
		t.Errorf("the 15th's batch: %d paying, want none", n)
	}

	y := &Groups{Yearly: true, Days: make([]int64, 366)}
	y.Join(3)
	if n := y.Settle(at(t, "2028-02-29T00:00:00Z")); n != 3 || y.Days[leapYearDay(time.February, 29)] != 3 {
		t.Fatalf("a leap day's sign-ups: %d paying, groups %v", n, nonZero(y.Days))
	}
	if n := y.Settle(at(t, "2029-02-28T00:00:00Z")); n != 3 {
		t.Errorf("their renewal in 2029: %d paying on 28 February, want 3", n)
	}
}

// A customer who leaves is taken from the largest group, ties going to the
// earliest billing day; once the groups are empty, from the sign-ups
// pending.
//
// @test-link [[rule_anniversary_billing]]
func TestGroupsLeaveFromTheLargest(t *testing.T) {
	g := &Groups{Days: make([]int64, 31)}
	g.Days[4], g.Days[9], g.Days[20] = 2, 3, 3 // the 5th, 10th and 21st
	g.Pending = 1
	g.Leave(1)
	if want := map[int]int64{4: 2, 9: 2, 20: 3}; !mapsEqual(nonZero(g.Days), want) {
		t.Fatalf("after one leaves: %v, want the 10th's group, the earliest of the two largest", nonZero(g.Days))
	}
	g.Leave(1)
	if want := map[int]int64{4: 2, 9: 2, 20: 2}; !mapsEqual(nonZero(g.Days), want) {
		t.Fatalf("after two leave: %v, want the 21st's group, then the largest", nonZero(g.Days))
	}
	g.Leave(6)
	if len(nonZero(g.Days)) != 0 || g.Pending != 1 {
		t.Fatalf("after eight leave: %v, pending %d", nonZero(g.Days), g.Pending)
	}
	g.Leave(1)
	if g.Customers() != 0 {
		t.Fatalf("the last one, pending, left: %d remain", g.Customers())
	}
	defer func() {
		if recover() == nil {
			t.Error("leaving empty groups did not panic")
		}
	}()
	g.Leave(1)
}
