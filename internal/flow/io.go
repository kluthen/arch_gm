package flow

// The I/O queue after a box's processor queue (MS §11.3), and object
// storage's response (MS §7.3).
//

// hasIO reports a box whose kind has disk input/output.
func hasIO(box *Box) bool {
	return box.IOPS > 0
}

// ioClass reports a class meeting the box's I/O queue.
func ioClass(box *Box, cl *Class) bool {
	return hasIO(box) && cl.IOOps > 0
}

// ioDemand returns D^io_c, the class's seconds of disk per call: each
// operation costs whichever limit binds, the device's operations per second
// or its throughput for the operation's size.
// @spec-link [[specification_flow_io_queue]]
// @spec-link [[rule_disk_io_is_a_queue]]
func ioDemand(box *Box, cl *Class) float64 {
	return cl.IOOps * max(1/box.IOPS, cl.IOKB/(1024*box.MBps))
}

// IODemand is D^io_c, the class's seconds of disk per call at the box; 0 at
// a box without disk input/output.
func IODemand(box *Box, cl *Class) float64 {
	if !hasIO(box) {
		return 0
	}
	return ioDemand(box, cl)
}

// ioStage runs box b's I/O queue on its I/O classes' calls the processor
// admitted: one device (M/M/1) at their arrival-weighted mean demand, a
// single class's own taken, with its backlog, its maximum (the box's) and
// its rejections, the same wait for every class at the box. It adds each I/O
// class's I/O wait and demand to its response time and its rejection to its
// admitted share. A box that does not serve, or has no I/O class, has no I/O
// queue.
// @spec-link [[specification_flow_io_queue]]
// @spec-link [[specification_flow_object_storage_response]]
// @spec-link [[rule_disk_io_is_a_queue]]
// @spec-link [[rule_object_storage_kind]]
func ioStage(in *Input, b int, out []Output) {
	box := &in.Boxes[b]
	if !box.Serves || !hasIO(box) {
		return
	}
	var lambda, work, dSum, onlyD float64 // Λ^io_b, Σ λ_c · D^io_c, Σ D^io_c
	n := 0
	eachClass(in, b, func(j, k int, cl *Class) {
		if !ioClass(box, cl) {
			return
		}
		d := ioDemand(box, cl)
		l := out[j].Boxes[k].Admitted // the processor's admitted calls
		lambda += l
		work += l * d
		dSum += d
		n++
		onlyD = d
	})
	if n == 0 {
		return
	}
	var d float64 // D̄^io_b
	switch {
	case n == 1:
		d = onlyD
	case lambda > 0:
		d = work / lambda
	default:
		d = dSum / float64(n)
	}
	mu := 1 / d
	q := max(0, box.IOBacklog+lambda-mu)
	rej := min(max(0, q-box.MaxQueue), lambda)
	q = min(q, box.MaxQueue)
	e := 0.0
	if lambda > 0 {
		e = rej / lambda
	}
	adm := lambda - rej
	rho := lambda / mu
	wait := q/mu + ErlangCWait(1, min(rho, maxUtilisation), d) // W^io_b
	eachClass(in, b, func(j, k int, cl *Class) {
		co := &out[j].Boxes[k]
		co.IOBacklog = q
		co.IOUtilisation = rho
		co.IOWait = wait
		if !ioClass(box, cl) {
			return
		}
		if n == 1 {
			co.Admitted = adm
		} else {
			co.Admitted *= 1 - e
		}
		r := wait + ioDemand(box, cl)
		if box.ObjectStorage {
			co.Response = r + box.Latency
		} else {
			co.Response += r
		}
		co.Share *= 1 - e
		out[j].PAdmit *= 1 - e
	})
}
