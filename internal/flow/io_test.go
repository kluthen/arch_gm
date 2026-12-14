package flow

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/rng"
)

// dbInput is a database with a calm processor and a disk of 1,000
// operations per second: a query of 2 operations of 8 KB costs 2 ms of
// disk (D^io = 2 · max(1/1000, 8/(1024·125))), so the disk serves 500
// queries a second. A second journey's step there reads no disk.
func dbInput(queries float64) Input {
	return Input{
		Activity: 1,
		Boxes: []Box{{
			Serves: true, VCPUs: 4, RAM: 1e6, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 100,
			IOPS: 1000, MBps: 125,
		}},
		Journeys: []Journey{
			{Arrivals: queries, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.0001, Calls: 1, IOOps: 2, IOKB: 8}}},
			{Arrivals: 10, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, CPU: 0.0001, Calls: 1}}},
		},
	}
}

// @test-link [[specification_flow_io_queue]]
// @test-link [[rule_disk_io_is_a_queue]]
// @test-link [[req_flow_model]]
func TestIOQueueWaitsAndRejects(t *testing.T) {
	// Below saturation: ρ_io = 400 · 0.002 = 0.8, the M/M/1 wait.
	in := dbInput(400)
	out := runTree(t, &in)
	q, other := out[0].Boxes[0], out[1].Boxes[0]
	wantWait := ErlangCWait(1, 400.0/500*1, 0.002)
	if q.IOBacklog != 0 || !closeTo(q.IOUtilisation, 0.8) || q.IOWait != wantWait {
		t.Errorf("I/O backlog %v, utilisation %v, wait %v; want 0, 0.8, %v", q.IOBacklog, q.IOUtilisation, q.IOWait, wantWait)
	}
	if want := q.Response - q.IOWait - 0.002; !closeTo(want, other.Response) {
		t.Errorf("the I/O class's response %v, the other's %v: want the I/O wait and service apart", q.Response, other.Response)
	}
	if other.IOWait != q.IOWait || other.IOBacklog != q.IOBacklog {
		t.Errorf("the box's I/O figures differ between its classes")
	}

	// Saturated: Q = 800 − 500 = 300 past a queue of 100: 200 rejected,
	// by the I/O queue alone, while the processor is nearly idle.
	in = dbInput(800)
	out = runTree(t, &in)
	q, other = out[0].Boxes[0], out[1].Boxes[0]
	if q.IOBacklog != 100 || q.Admitted != 600 || q.Share != 0.75 || out[0].PAdmit != 0.75 {
		t.Errorf("I/O backlog %v, admitted %v, a_n %v, p_admit %v; want 100, 600, 0.75, 0.75",
			q.IOBacklog, q.Admitted, q.Share, out[0].PAdmit)
	}
	if !(q.Busy < 0.05) || q.Backlog != 0 {
		t.Errorf("processor busy %v, backlog %v; want idle", q.Busy, q.Backlog)
	}
	if other.Share != 1 || out[1].PAdmit != 1 || other.Admitted != other.Arrivals {
		t.Errorf("a class without I/O: a_n %v, p_admit %v; want 1, 1", other.Share, out[1].PAdmit)
	}

	// The backlog carried in drains at the disk's rate.
	in = dbInput(0)
	in.Boxes[0].IOBacklog = 100
	out = runTree(t, &in)
	if out[0].Boxes[0].IOBacklog != 0 {
		t.Errorf("an I/O backlog of 100 at 500 a second, nothing arriving: %v left", out[0].Boxes[0].IOBacklog)
	}
	in.Boxes[0].IOBacklog = 100
	in.Journeys[0].Arrivals = 550
	out = runTree(t, &in)
	if out[0].Boxes[0].IOBacklog != 100 || out[0].Boxes[0].Admitted != 500 {
		t.Errorf("a full I/O queue with 550 arriving: backlog %v, admitted %v; want 100, 500",
			out[0].Boxes[0].IOBacklog, out[0].Boxes[0].Admitted)
	}
}

// Two I/O classes share one device at their arrival-weighted mean demand,
// the unweighted mean when nothing arrives, and lose the same share.
//
// @test-link [[specification_flow_io_queue]]
// @test-link [[rule_one_queue_per_box]]
func TestIOQueueTwoClasses(t *testing.T) {
	// 100 IOPS: a query of 2 operations costs 20 ms, one of 4, 40 ms.
	in := dbInput(0)
	in.Boxes[0].IOPS = 100
	in.Journeys[1].Path[0].IOOps, in.Journeys[1].Path[0].IOKB = 4, 8
	in.Journeys[1].Arrivals = 0
	in.Boxes[0].IOBacklog = 100
	out := runTree(t, &in)
	// D̄ = (0.02 + 0.04) / 2 = 0.03: μ = 33.3…, Q = 100 − μ.
	mu := 1 / ((0.02 + 0.04) / 2)
	if q := out[0].Boxes[0]; !closeTo(q.IOBacklog, 100-mu) || !closeTo(q.IOWait, (100-mu)/mu) {
		t.Errorf("nothing arriving: I/O backlog %v, wait %v; want %v, %v", q.IOBacklog, q.IOWait, 100-mu, (100-mu)/mu)
	}

	in.Boxes[0].IOBacklog = 0
	in.Journeys[0].Arrivals, in.Journeys[1].Arrivals = 150, 50 // D̄ = 0.025, μ = 40
	out = runTree(t, &in)
	a, b := out[0].Boxes[0], out[1].Boxes[0]
	if !closeTo(a.IOUtilisation, 200*0.025) || a.Share != b.Share || !(a.Share < 1) {
		t.Errorf("I/O utilisation %v, a_n %v and %v; want 5, equal, below 1", a.IOUtilisation, a.Share, b.Share)
	}
	if !closeTo(a.Admitted, 150*a.Share) || !closeTo(b.Admitted, 50*b.Share) {
		t.Errorf("admitted %v and %v, want each its arrivals times %v", a.Admitted, b.Admitted, a.Share)
	}
	if !closeTo(b.Response-a.Response, 0.02) {
		t.Errorf("responses %v and %v: want 20 ms of I/O demand apart", a.Response, b.Response)
	}
}

// Each operation costs whichever limit binds: reading 50 GB in 1 MB
// operations at 125 MB/s holds the disk 409.6 s, about seven minutes.
//
// @test-link [[specification_flow_io_queue]]
// @test-link [[rule_disk_io_is_a_queue]]
func TestIODemand(t *testing.T) {
	box := Box{IOPS: 3000, MBps: 125}
	for _, c := range []struct {
		name      string
		ops, kb   float64
		want      float64
		tolerance bool
	}{
		{"small operations, IOPS-bound", 4, 4, 4.0 / 3000, false},
		{"a backup's read, throughput-bound", 51200, 1024, 409.6, true},
	} {
		got := ioDemand(&box, &Class{IOOps: c.ops, IOKB: c.kb})
		if got != c.want && !(c.tolerance && closeTo(got, c.want)) {
			t.Errorf("%s: D^io %v, want %v", c.name, got, c.want)
		}
	}
}

// A box with I/O capacity and no I/O class has no I/O queue: its outputs
// are those of a box without disk.
//
// @test-link [[specification_flow_io_queue]]
// @test-link [[rule_more_boxes_changes_nothing_for_old_games]]
func TestNoIOClassNoIOQueue(t *testing.T) {
	v := v01Input()
	plain := classes(&v)
	disk := classes(&v)
	for b := range disk.Boxes {
		disk.Boxes[b].IOPS, disk.Boxes[b].MBps = 3000, 125
	}
	a, b := runTree(t, &plain), runTree(t, &disk)
	if d := diffBits(reflect.ValueOf(a), reflect.ValueOf(b), "Output"); d != "" {
		t.Error(d)
	}
	// io_ops at a box whose kind has no I/O is not an I/O class.
	disk = classes(&v)
	disk.Journeys[0].Path[1].IOOps, disk.Journeys[0].Path[1].IOKB = 3, 8
	b = runTree(t, &disk)
	if d := diffBits(reflect.ValueOf(a), reflect.ValueOf(b), "Output"); d != "" {
		t.Error(d)
	}
}

// objectInput is a static-file journey starting at a bucket: 5,500
// operations a second, 1,000 MB/s, 20 ms to the first byte; a 256 KB read
// costs max(1/5500, 256/(1024·1000)) = 0.25 ms of disk.
func objectInput(rate float64) Input {
	return Input{
		Activity: 1,
		Boxes: []Box{{
			Serves: true, ObjectStorage: true, MaxQueue: 1000,
			IOPS: 5500, MBps: 1000, Latency: 0.02,
		}},
		Journeys: []Journey{{Arrivals: rate, ApdexT: 0.3, Timeout: 3, Path: []Class{{Box: 0, Calls: 1, IOOps: 1, IOKB: 256}}}},
	}
}

// @test-link [[specification_flow_object_storage_response]]
// @test-link [[rule_object_storage_kind]]
func TestObjectStorageResponse(t *testing.T) {
	in := objectInput(2000) // ρ_io = 0.5
	o := runTree(t, &in)[0].Boxes[0]
	if want := o.IOWait + 0.00025 + 0.02; !closeTo(o.Response, want) || o.Hold != o.Response {
		t.Errorf("response %v, hold %v; want the I/O wait %v, the service 0.25 ms and 20 ms", o.Response, o.Hold, o.IOWait)
	}
	if o.IOWait != ErlangCWait(1, 0.5, 0.00025) {
		t.Errorf("I/O wait %v, want the M/M/1 wait", o.IOWait)
	}
	if o.Busy != 0 || o.Utilisation != 0 || o.Backlog != 0 || o.Mem != 0 || o.OOM {
		t.Errorf("no processor or memory: busy %v, ρ %v, backlog %v, mem %v, OOM %v", o.Busy, o.Utilisation, o.Backlog, o.Mem, o.OOM)
	}
	if o.InFlight != o.Admitted*o.Hold {
		t.Errorf("in flight %v, want λadm · hold", o.InFlight)
	}

	// Saturated, its admitted share is the I/O queue's alone.
	in = objectInput(5000) // μ = 4000: Q = 1000, 0 rejected; then past it
	in.Boxes[0].IOBacklog = 1000
	out := runTree(t, &in)
	if o = out[0].Boxes[0]; o.Admitted != 4000 || !closeTo(out[0].PAdmit, 0.8) {
		t.Errorf("a full bucket: admitted %v, p_admit %v; want 4000, 0.8", o.Admitted, out[0].PAdmit)
	}

	in = objectInput(10)
	in.Boxes[0].Serves = false
	if out = runTree(t, &in); out[0].PAdmit != 0 || !out[0].Boxes[0].Down {
		t.Errorf("a bucket down: p_admit %v", out[0].PAdmit)
	}
	in.Boxes[0].Serves = true
	in.Journeys[0].Path[0].Unreached = true
	if out = runTree(t, &in); out[0].PAdmit != 0 || out[0].Boxes[0].Admitted != 0 || out[0].Boxes[0].IOUtilisation != 0 {
		t.Errorf("a bucket unreached: p_admit %v, admitted %v, I/O utilisation %v",
			out[0].PAdmit, out[0].Boxes[0].Admitted, out[0].Boxes[0].IOUtilisation)
	}
}

// A write at a full disk is rejected and stops its later siblings; reads go
// on.
//
// @test-link [[specification_flow_call_tree]]
// @test-link [[rule_failure_follows_call_tree]]
func TestFullDiskRejectsWrites(t *testing.T) {
	in := treeInput()
	in.Boxes[3].DiskFull = true
	in.Journeys[0].Path[3].Writes = true
	in.Journeys = append(in.Journeys, Journey{Arrivals: 10, ApdexT: 0.3, Timeout: 3, Path: []Class{
		{Box: 1, CPU: 0.003, Calls: 1},
		{Box: 3, CPU: 0.004, Calls: 1},
	}})
	out := runTree(t, &in)
	if w := out[0].Boxes[3]; !w.Down || w.Admitted != 0 || out[0].Boxes[2].Reached || out[0].PAdmit != 0 {
		t.Errorf("a write at a full disk: down %v, admitted %v, later sibling reached %v, p_admit %v",
			w.Down, w.Admitted, out[0].Boxes[2].Reached, out[0].PAdmit)
	}
	if out[1].PAdmit != 1 || !out[1].Boxes[1].Serves {
		t.Errorf("a read at a full disk: p_admit %v", out[1].PAdmit)
	}
}

// @test-link [[specification_flow_io_queue]]
// @test-link [[specification_flow_object_storage_response]]
// @test-link [[api_flow_step]]
func TestIOInvalidInputRefused(t *testing.T) {
	cases := []struct {
		name string
		in   func() Input
		edit func(*Input)
		want string
	}{
		{"IOPS without throughput", func() Input { return dbInput(1) }, func(in *Input) { in.Boxes[0].MBps = 0 }, "box 1: I/O capacity"},
		{"I/O backlog past the queue", func() Input { return dbInput(1) }, func(in *Input) { in.Boxes[0].IOBacklog = 101 }, "box 1: I/O backlog"},
		{"I/O backlog without I/O", func() Input { return dbInput(1) }, func(in *Input) {
			in.Boxes[0].IOPS, in.Boxes[0].MBps, in.Boxes[0].IOBacklog = 0, 0, 1
		}, "box 1: I/O backlog"},
		{"negative I/O operations", func() Input { return dbInput(1) }, func(in *Input) { in.Journeys[0].Path[0].IOOps = -1 }, "journey 1 step 1: I/O operations"},
		{"negative I/O size", func() Input { return dbInput(1) }, func(in *Input) { in.Journeys[0].Path[0].IOKB = -1 }, "journey 1 step 1: I/O size"},
		{"latency at a server", func() Input { return dbInput(1) }, func(in *Input) { in.Boxes[0].Latency = 0.01 }, "box 1: latency"},
		{"object storage without I/O", func() Input { return objectInput(1) }, func(in *Input) { in.Boxes[0].IOPS, in.Boxes[0].MBps = 0, 0 }, "box 1: object storage"},
		{"object storage with negative RAM", func() Input { return objectInput(1) }, func(in *Input) { in.Boxes[0].RAM = -1 }, "box 1: RAM"},
		{"a negative latency", func() Input { return objectInput(1) }, func(in *Input) { in.Boxes[0].Latency = -1 }, "box 1: latency"},
		{"negative CPU at object storage", func() Input { return objectInput(1) }, func(in *Input) { in.Journeys[0].Path[0].CPU = -1 }, "journey 1 step 1: CPU per call"},
		{"a read of nothing at object storage", func() Input { return objectInput(1) }, func(in *Input) { in.Journeys[0].Path[0].IOOps = 0 }, "journey 1 step 1: I/O operations"},
		{"a call from object storage", func() Input { return objectInput(1) }, func(in *Input) {
			in.Boxes = append(in.Boxes, treeBox())
			in.Journeys[0].Path = append(in.Journeys[0].Path, Class{Box: 1, CPU: 0.001, Calls: 1})
		}, "journey 1 step 2: called from step 1: object storage is a leaf"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := c.in()
			c.edit(&in)
			err := Run(&in, make([]Output, len(in.Journeys)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one naming %q", err, c.want)
			}
		})
	}
}

// The invariants over seeded trees with disks: every backlog within
// [0, max_queue], a_n and p_admit within [0, 1], admitted within offered,
// carried tick to tick on random loads and outages.
//
// @test-link [[specification_flow_call_tree]]
// @test-link [[specification_flow_io_queue]]
// @test-link [[req_flow_model]]
func TestTreeInvariantsOverSeededInputs(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		st := rng.New(seed, "flow-tree-invariants")
		nb := 2 + int(st.Uint64n(5))
		in := Input{Activity: 1}
		for range nb {
			b := Box{
				VCPUs: 1 + int(st.Uint64n(16)), RAM: uniform(st, 512, 65536),
				BaseMem: uniform(st, 50, 500), MemPerInFlight: uniform(st, 0, 8),
				MaxQueue: float64(st.Uint64n(2000)),
			}
			if st.Uint64n(2) == 0 {
				b.IOPS, b.MBps = uniform(st, 100, 5000), uniform(st, 10, 500)
			}
			in.Boxes = append(in.Boxes, b)
		}
		// One class per box in index order, each called by an earlier one:
		// a random tree over the boxes.
		path := []Class{{Box: 0, CPU: uniform(st, 0.0005, 0.05), Calls: 1}}
		for b := 1; b < nb; b++ {
			cl := Class{Box: b, CPU: uniform(st, 0.0005, 0.05), Calls: uniform(st, 0.5, 6), Caller: 1 + int(st.Uint64n(uint64(b)))}
			if st.Uint64n(2) == 0 {
				cl.IOOps, cl.IOKB = uniform(st, 0.5, 8), uniform(st, 1, 1024)
			}
			if st.Uint64n(3) == 0 {
				cl.MemMB = uniform(st, 0, 64)
			}
			path = append(path, cl)
		}
		in.Journeys = []Journey{{ApdexT: 0.3, Timeout: 3, Path: path}}
		out := make([]Output, 1)
		for tick := int64(0); tick < 1000; tick++ {
			in.Tick = tick
			in.Journeys[0].Arrivals = uniform(st, 0, 3000)
			for b := range in.Boxes {
				in.Boxes[b].Serves = st.Uint64n(20) > 0
			}
			if err := Run(&in, out); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			o := &out[0]
			if !(o.PAdmit >= 0 && o.PAdmit <= 1) {
				t.Fatalf("seed %d tick %d: p_admit %v", seed, tick, o.PAdmit)
			}
			for k := range o.Boxes {
				bo := &o.Boxes[k]
				box := &in.Boxes[path[k].Box]
				if !(bo.Backlog >= 0 && bo.Backlog <= box.MaxQueue) || !(bo.IOBacklog >= 0 && bo.IOBacklog <= box.MaxQueue) {
					t.Fatalf("seed %d tick %d step %d: backlogs %v, %v outside [0, %v]", seed, tick, k+1, bo.Backlog, bo.IOBacklog, box.MaxQueue)
				}
				if !(bo.Share >= 0 && bo.Share <= 1) || !(bo.Admitted >= 0 && bo.Admitted <= bo.Arrivals) {
					t.Fatalf("seed %d tick %d step %d: a_n %v, admitted %v of %v", seed, tick, k+1, bo.Share, bo.Admitted, bo.Arrivals)
				}
				box.Backlog, box.IOBacklog = bo.Backlog, bo.IOBacklog
			}
		}
	}
}
