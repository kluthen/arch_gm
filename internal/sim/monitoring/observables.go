package monitoring

import "fmt"

// Unit is an observable's unit.
// @spec-link [[specification_observable_names]]
type Unit uint8

// The units.
const (
	UnitPercent Unit = iota + 1 // an integer percent, in Value.Int
	UnitCount                   // an integer, in Value.Int
	UnitMoney                   // an amount in micro-units, in Value.Int
	UnitNumber                  // a float64, in Value.Float
)

var unitNames = map[Unit]string{UnitPercent: "percent", UnitCount: "count", UnitMoney: "money", UnitNumber: "number"}

func (u Unit) String() string {
	if n, ok := unitNames[u]; ok {
		return n
	}
	return fmt.Sprintf("Unit(%d)", int(u))
}

// GrantGame is the grant of a business observable: the game itself grants
// it. A technical observable's grant is its sensor's registry name; an
// omniscient-only observable has none.
// @spec-link [[rule_observables_granted_by_sensors]]
const GrantGame = "game"

// DiskMetric is the disk gauge's short name among a box's metrics, after the
// box's id: produced by the disk model, not sampled by the sensor.
const DiskMetric = "disk"

// ObservableInfo is one observable: its stable name, its unit and what
// grants it to the player view, empty for an omniscient-only observable.
// @spec-link [[specification_observable_names]]
type ObservableInfo struct {
	Name  string
	Unit  Unit
	Grant string
}

// Value is an observable's value: a reading in its unit, or no data (Data
// false). A percent, a count and money (in micro-units) are in Int, a
// number in Float.
// @spec-link [[rule_absent_data_is_data]]
type Value struct {
	Data  bool
	Int   int64
	Float float64
}

// InPlayerView reports whether observable i is in the player view now: it
// has a grant, and is not a business observable of a segment not active.
// @spec-link [[specification_observable_names]]
// @spec-link [[rule_observables_granted_by_sensors]]
func (m *Monitoring) InPlayerView(i int) bool {
	o := &m.observables[i]
	return o.info.Grant != "" && (o.seg < 0 || m.active(o.seg))
}

// Infos lists the observables in their fixed order: a player observable has
// a grant, an omniscient-only one none.
func (m *Monitoring) Infos() []ObservableInfo {
	out := make([]ObservableInfo, len(m.observables))
	for i := range m.observables {
		out[i] = m.observables[i].info
	}
	return out
}

// Lookup is the index in Infos of the observable named name.
func (m *Monitoring) Lookup(name string) (int, bool) {
	i, ok := m.byName[name]
	return i, ok
}

// Value is observable i's value once ticks 0 … at−1 have run, in the player
// view or the omniscient one.
func (m *Monitoring) Value(i int, at int64, player bool) Value {
	o := &m.observables[i]
	return o.src.Read(o.ref, at, player)
}
