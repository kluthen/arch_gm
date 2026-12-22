package disks

// The stored totals' holders (MS v0.5.2 §8, §7.4): whatever keeps bytes on
// a box beside its own data tells the disks so, and the disks never import
// what is above them.
//

// Holder is whatever keeps bytes on the boxes beside their own data: the
// copies, the transfers' reservations, the test restores, the continuous
// policies' logs. The disks define it and sum it; the types above implement
// it.
// @spec-link [[specification_sim_disk_holder]]
type Holder interface {
	// Hold adds what it keeps on each box, in GB, into s.
	Hold(s Stored)
}

// Stored is the boxes' stored totals as a Holder adds into them, for the one
// call of Hold.
type Stored struct{ gb []float64 }

// Add adds gb to what box i holds beside its own data.
func (s Stored) Add(i int, gb float64) { s.gb[i] += gb }

// AskHolders recomputes what each box holds beside its own data, when a
// holder changes: every total from 0, then each holder adding its bytes, in
// the order given. The order fixes each total's sum to the last digit: the
// engine gives copies, transfers, tests, then logs (MS v0.5.2 §7.4).
// @spec-link [[specification_sim_disk_holder]]
func AskHolders(d *Disks, holders ...Holder) {
	clear(d.stored)
	s := Stored{d.stored}
	for _, h := range holders {
		h.Hold(s)
	}
}
