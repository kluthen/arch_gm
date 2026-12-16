package disks

// The forces below are a test seam (specification_sim_disks_api, spec D611):
// each is a plain assignment that only test files call, held by a guard test
// that fails on any other caller.

// ForceIOBacklog sets box i's I/O backlog.
func (d *Disks) ForceIOBacklog(i int, v float64) { d.ioBacklog[i] = v }

// ForceStored sets what box i holds beside its own data, in GB.
func (d *Disks) ForceStored(i int, gb float64) { d.stored[i] = gb }

// ForceWritesKB sets the KB written to data k in the minute under way.
func (d *Disks) ForceWritesKB(k int, kb float64) { d.data[k].writesKB = kb }
