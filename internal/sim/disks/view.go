package disks

// @spec-link [[specification_sim_package_views]]

// View is the disks' read-only view: it holds no state and changes none.
type View struct{ d *Disks }

// ViewOf gives the disks' view.
func ViewOf(d *Disks) View { return View{d} }

// DataGB is the disk box i's data and the copies kept there use, in GB.
func (v View) DataGB(i int) float64 { return v.d.UsedGB(i) }

// DiskCapacityGB is box i's disk capacity in GB, and whether it is bounded: a
// site box's array's usable capacity, a cloud database's size's disk; cloud
// object storage's is unbounded.
func (v View) DiskCapacityGB(i int) (float64, bool) { return v.d.CapacityGB(i) }
