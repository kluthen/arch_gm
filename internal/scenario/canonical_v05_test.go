package scenario

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// The six-box fixture round-trips its canonical JSON: loading it gives
// the same scenario, which encodes to the same bytes; the fields it gives
// are written after the earlier ones, the defaults it leaves out are not.
//
// @test-link [[specification_scenario_canonical_v05_defaults]]
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_box_data]]
func TestSixBoxesCanonicalRoundTrip(t *testing.T) {
	reg := registered(t)
	s, err := LoadFile(reg, nil, sixBoxes)
	if err != nil {
		t.Fatal(err)
	}
	c := canonical(t, reg, s)
	back := mustLoad(t, reg, c, Input{JSON: true})
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
	if again := canonical(t, reg, back); !bytes.Equal(again, c) {
		t.Fatalf("canonical(load(canonical(s))) differs:\n%s\n%s", again, c)
	}
	text := string(c)
	for _, want := range []string{
		`"price_per_month":"50.00","iops":6000,"mb_s":250}`,
		`"params":{"boot_time":"2m","base_mem_mb":512,"mem_per_inflight_mb":8,"max_queue":100},"data":{"id":"main","gb":"50"}}`,
		`"third_parties":[{"id":"payment-provider","label":"Payment provider"}]`,
		`{"box":"service-b-1","cpu_ms":"20","calls":1,"from":"api-gateway-1"}`,
		`{"box":"service-a-1","cpu_ms":"5","calls":1,"mem_mb":"4"}`,
		`{"box":"db-main-1","cpu_ms":"30","calls":1,"io_ops":"40","io_kb":"64"}`,
		`"driver":{"kind":"per_active_customer","segments":["bakeries","cafes"],"rate":"0.002"},"source":"payment-provider"}`,
		`"timeout":"10s","steps":[{"box":"api-gateway-1","cpu_ms":"2","calls":1},{"box":"service-a-1","cpu_ms":"5","calls":1,"mem_mb":"4"},{"box":"db-auth-1","cpu_ms":"1","calls":1},{"box":"service-b-1","cpu_ms":"20","calls":1,"from":"api-gateway-1"},{"box":"db-main-1","cpu_ms":"3","calls":2,"io_ops":"4"}],"requires":"login"}`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the canonical JSON lacks %s", want)
		}
	}
}

// A field v0.5 added, written at its default, is read, held and written
// as absent: a step's from naming the step before it, an id equal to its
// box id, io_ops 0, io_kb 16 and writes_kb 0, a size's iops 3000 and mb_s
// 125, an object storage size's 5500 and 1000, its box's latency_ms 20.
// A scenario using none of v0.5's fields writes none of them.
//
// @test-link [[specification_scenario_canonical_v05_defaults]]
// @test-link [[rule_more_boxes_changes_nothing_for_old_games]]
// @test-link [[specification_object_storage_component]]
// @test-link [[specification_component_resource_profile]]
func TestV05DefaultsHashAsAbsent(t *testing.T) {
	reg := registered(t)
	hash := func(data []byte) string {
		t.Helper()
		h, err := Hash(reg, mustLoad(t, reg, data, Input{}))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	steps := "steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]"
	base := hash(readFile(t, example))
	for name, data := range map[string][]byte{
		"from and id at their defaults": edit(t, steps, "steps: [{box: app, cpu_ms: 40, id: app}, {box: db, cpu_ms: 4, calls: 3, from: app, id: db}]"),
		"costs at their defaults":       edit(t, steps, "steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3, io_ops: 0, io_kb: 16, writes_kb: 0}]"),
		"a size's rates at their defaults": edit(t, `{id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}`,
			`{id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00", iops: 3000, mb_s: 125}`),
	} {
		if got := hash(data); got != base {
			t.Errorf("%s: hash %s, want %s", name, got, base)
		}
	}
	c := string(canonical(t, reg, mustLoad(t, reg, readFile(t, example), Input{})))
	for _, field := range []string{`"third_parties"`, `"workloads"`, `"iops"`, `"mb_s"`, `"price_gb_month"`, `"data"`, `,"from":`,
		`"requires"`, `"io_ops"`, `"io_kb"`, `"writes_kb"`, `"mem_mb"`, `"latency_ms"`} {
		if strings.Contains(c, field) {
			t.Errorf("the example's canonical JSON writes %s", field)
		}
	}

	stored := hash(objectStorageScenario(t, "{box: assets-1, io_ops: 1}"))
	written := objectStorageScenario(t, "{box: assets-1, io_ops: 1}")
	for _, r := range [][2]string{
		{`price_gb_month: "0.023"}`, `price_gb_month: "0.023", iops: 5500, mb_s: 1000}`},
		{`size: obj-1}`, `size: obj-1, params: {latency_ms: 20}}`},
	} {
		written = bytes.Replace(written, []byte(r[0]), []byte(r[1]), 1)
	}
	if got := hash(written); got != stored {
		t.Errorf("object storage at its defaults: hash %s, want %s", got, stored)
	}
	slow := bytes.Replace(objectStorageScenario(t, "{box: assets-1, io_ops: 1}"), []byte(`size: obj-1}`), []byte(`size: obj-1, params: {latency_ms: 35}}`), 1)
	if c := canonical(t, reg, mustLoad(t, reg, slow, Input{})); !bytes.Contains(c, []byte(`"params":{"max_queue":1000,"latency_ms":"35"}`)) {
		t.Errorf("a latency_ms departing from its default is not written: %s", c)
	}
}
