package customers

// @spec-link [[rule_segment_traits_are_models]]
// @spec-link [[rule_real_utc_calendar]]

import "time"

// Activity is the activity trait: the share of a segment's customers using
// the service at a local time, in [0, 1].
// @spec-link [[module_customer_segment]]
type Activity interface {
	Level(local time.Time) float64
}

// ModelWeeklyTable is the v0.1 activity model's name.
const ModelWeeklyTable = "weekly_table"

// WeeklyTable is the activity model `weekly_table` (MS §10.4): one value per
// local hour, from the weekdays list Monday to Friday and the weekend list
// on Saturday and Sunday, for the whole hour.
type WeeklyTable struct {
	weekdays, weekend [24]float64
}

// NewWeeklyTable builds the model from its checked lists, each value in
// [0, 1].
func NewWeeklyTable(weekdays, weekend [24]float64) *WeeklyTable {
	return &WeeklyTable{weekdays: weekdays, weekend: weekend}
}

// Level reads the table at local, a time already shifted to the segment's
// UTC offset (its location is ignored).
// @spec-link [[module_customer_segment]]
func (w *WeeklyTable) Level(local time.Time) float64 {
	switch local.Weekday() {
	case time.Saturday, time.Sunday:
		return w.weekend[local.Hour()]
	}
	return w.weekdays[local.Hour()]
}
