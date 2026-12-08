package fixture

import (
	"math"
	"time"
)

// Other math functions, and time's types and calendar, are allowed.
func clean(x float64, start time.Time) (float64, time.Time) {
	return math.Sqrt(math.Abs(x)) + math.Log(1+x*x), start.Add(90 * time.Second)
}

// A local name that only looks like a refused call.
type clock struct{}

func (clock) Now() int64 { return 0 }

var now = clock{}.Now
