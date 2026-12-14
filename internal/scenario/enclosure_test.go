package scenario

import (
	"bytes"
	"strings"
	"testing"
)

// nasBox is a NAS on hardware-minimal's office: an object storage box in
// a two-bay enclosure, its two disks mirrored.
const nasBox = `    - id: nas
      kind: object_storage
      label: "NAS"
      size: nas-1
      site: office
      hardware:
        array:
          level: raid1
          disks:
            - {id: n1, model: hdd-4tb-nas}
            - {id: n2, model: hdd-4tb-nas}
        psus: [{id: np1, model: psu-550w}]
        enclosure: {id: e1, model: nas-2bay}
`

// nasScenario is hardware-minimal with the NAS, a size for it and the
// enclosure's model, the app's journey storing a file on it; then each old
// replaced by its new, given in pairs.
func nasScenario(t testing.TB, pairs ...string) []byte {
	t.Helper()
	data := readFile(t, hardwareMinimal)
	all := append([]string{
		"    - {use: psu-550w}\n", "    - {use: psu-550w}\n    - {use: nas-2bay}\n",
		`    - {id: db-1,    for: database`, "    - {id: nas-1, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1,    for: database",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}` + "\n",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}` + "\n" + nasBox,
		"    - {from: app, to: db}\n", "    - {from: app, to: db}\n    - {from: app, to: nas}\n",
		"{box: db, cpu_ms: 4, calls: 3}]", "{box: db, cpu_ms: 4, calls: 3}, {box: nas, from: app, io_ops: 1}]",
	}, pairs...)
	for i := 0; i < len(all); i += 2 {
		if bytes.Count(data, []byte(all[i])) != 1 {
			t.Fatalf("%q is not in the NAS scenario exactly once", all[i])
		}
		data = bytes.Replace(data, []byte(all[i]), []byte(all[i+1]), 1)
	}
	return data
}

// A NAS loads in its enclosure; its latency_ms is 1 by default on a site,
// left out of the canonical JSON at 1 there, and written at 20.
//
// @test-link [[specification_part_kind_enclosure]]
// @test-link [[rule_object_storage_kind]]
func TestNASLoadsInItsEnclosure(t *testing.T) {
	reg := registered(t)
	in := Input{Hardware: testCatalogue(t, reg)}
	s := mustLoad(t, reg, nasScenario(t), in)
	b := s.Architecture.Boxes[2]
	if b.Hardware.Enclosure == nil || b.Hardware.Enclosure.Model != "nas-2bay" || !b.Hardware.Enclosure.Installed.Equal(s.Start) {
		t.Fatalf("the NAS's enclosure %+v; want nas-2bay, installed at the start", b.Hardware.Enclosure)
	}
	if got := b.Params["latency_ms"].Decimal; got != 1 {
		t.Errorf("a NAS's latency_ms %v; want 1 on a site", got)
	}
	c := canonical(t, reg, s)
	if bytes.Contains(c, []byte(`"latency_ms"`)) {
		t.Errorf("a NAS's latency_ms at 1 is written: %s", c)
	}
	if !bytes.Contains(c, []byte(`"enclosure":{"id":"e1","model":"nas-2bay"}`)) {
		t.Errorf("the canonical JSON lacks the enclosure: %s", c)
	}
	back := mustLoad(t, reg, c, Input{JSON: true})
	if back.Architecture.Boxes[2].Params["latency_ms"].Decimal != 1 {
		t.Errorf("the canonical JSON reloads the NAS's latency_ms at %v", back.Architecture.Boxes[2].Params["latency_ms"].Decimal)
	}

	cloud := mustLoad(t, reg, nasScenario(t, "size: nas-1\n", "size: nas-1\n      params: {latency_ms: 20}\n"), in)
	if c := canonical(t, reg, cloud); !bytes.Contains(c, []byte(`"latency_ms":"20"`)) {
		t.Errorf("a NAS's latency_ms of 20 is not written: %s", c)
	}
}

// An enclosure goes only in an object storage box on a site, which needs
// one; its bays bound the array; no other model takes its place, and it
// takes no power supply's.
//
// @test-link [[specification_part_kind_enclosure]]
func TestEnclosureRefusedOutOfPlace(t *testing.T) {
	reg := registered(t)
	in := Input{Hardware: testCatalogue(t, reg)}
	for _, c := range []struct {
		name  string
		data  []byte
		code  string
		path  string
		words string
	}{
		{"a NAS without one", nasScenario(t, "        enclosure: {id: e1, model: nas-2bay}\n", ""),
			CodeMissingField, "architecture.boxes[2].hardware.enclosure", "stands in an enclosure"},
		{"a server in one", nasScenario(t, "        psus: [{id: p1, model: psu-550w}]\n",
			"        psus: [{id: p1, model: psu-550w}]\n        enclosure: {id: e2, model: nas-2bay}\n"),
			CodePartMisplaced, "architecture.boxes[0].hardware.enclosure", "houses only an object storage box"},
		{"more disks than bays", nasScenario(t, "level: raid1\n          disks:\n            - {id: n1",
			"level: raid5\n          disks:\n            - {id: n3, model: hdd-4tb-nas}\n            - {id: n1"),
			CodeArrayDisks, "architecture.boxes[2].hardware.array.disks", "has 2 bays"},
		{"a power supply as the enclosure", nasScenario(t, "{id: e1, model: nas-2bay}", "{id: e1, model: psu-550w}"),
			CodePartMisplaced, "architecture.boxes[2].hardware.enclosure.model", "does not go in a box's enclosure"},
		{"an enclosure as a power supply", nasScenario(t, "[{id: np1, model: psu-550w}]", "[{id: np1, model: nas-2bay}]"),
			CodePartMisplaced, "architecture.boxes[2].hardware.psus[0].model", "does not go in a box's power supplies"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := one(t, findings(t, reg, c.data, in), 3, c.code, c.path)
			if !strings.Contains(f.Message, c.words) {
				t.Errorf("message %q; want it to say %q", f.Message, c.words)
			}
		})
	}
}
