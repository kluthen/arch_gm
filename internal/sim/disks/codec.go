package disks

// The disks' saved parts (MS v0.5.2 §11.2), free functions of the package:
// the type keeps its methods to its commands and reads.
//

import (
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// AnyData tells whether the data section is present: a box declares data or
// object storage exists.
// @spec-link [[specification_state_data_section]]
func AnyData(d *Disks) bool { return len(d.data) > 0 || len(d.clouds) > 0 || d.boxes.AnyStores() }

// EncodeIO writes each I/O box's backlog, in the boxes' order
// (specification_state_io_backlog_section).
// @spec-link [[specification_state_io_backlog_section]]
func EncodeIO(d *Disks, e *codec.Encoder) {
	for i, io := range d.ioBox {
		if io {
			e.Float(d.ioBacklog[i])
		}
	}
}

// DecodeIO reads what EncodeIO writes, refusing a backlog outside its
// queue.
// @spec-link [[specification_state_io_backlog_section]]
func DecodeIO(d *Disks, dec *codec.Decoder) {
	for i, io := range d.ioBox {
		if !io {
			continue
		}
		v := dec.Float()
		if dec.Err() == nil && (!detmath.IsFinite(v) || v < 0 || v > float64(d.boxes.BoxSpec(i).MaxQueue)) {
			dec.Fail("io_backlog: box %s: backlog %v outside [0, %d]", d.boxes.ID(i), v, d.boxes.BoxSpec(i).MaxQueue)
		}
		d.ioBacklog[i] = v
	}
}

// EncodeData writes each data's size and its writes of the minute under way,
// then each cloud object storage box's GB-days of the month
// (specification_state_data_section).
// @spec-link [[specification_state_data_section]]
func EncodeData(d *Disks, e *codec.Encoder) {
	for _, x := range d.data {
		e.Float(x.gb)
		e.Float(x.writesKB)
	}
	for _, v := range d.gbDays {
		e.Float(v)
	}
}

// DecodeData reads what EncodeData writes, refusing a negative or not
// finite figure.
// @spec-link [[specification_state_data_section]]
func DecodeData(d *Disks, dec *codec.Decoder) {
	check := func(what string, v float64) float64 {
		if dec.Err() == nil && (!detmath.IsFinite(v) || v < 0) {
			dec.Fail("data: %s %v: negative or not finite", what, v)
		}
		return v
	}
	for k := range d.data {
		x := &d.data[k]
		x.gb = check(x.id+"'s size", dec.Float())
		x.writesKB = check(x.id+"'s writes", dec.Float())
	}
	for n := range d.gbDays {
		d.gbDays[n] = check(d.boxes.ID(d.clouds[n])+"'s GB-days", dec.Float())
	}
}
