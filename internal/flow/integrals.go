package flow

// BoxMinute is one box's sums over the ticks of the minute it was up, for
// the basic host metrics sensor.
type BoxMinute struct {
	Up          int64   // the ticks it was up
	BusySum     float64 // Σ busy_b
	MemShareSum float64 // Σ mem_b / RAM_b
}
