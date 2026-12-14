package content

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// registered lists a registry's names in registration order.
func registered[T any](r *registry.Registry[T]) []string {
	var names []string
	for _, e := range r.Registered() {
		names = append(names, e.Name)
	}
	return names
}

// paramText writes a parameter as the catalogue reads it: name, type, unit,
// range, values and whether it is required, a record's fields after it.
func paramText(p registry.Param) string {
	text := fmt.Sprintf("%s %v %q %s..%s %v %t", p.Name, p.Type, p.Unit, p.Min, p.Max, p.Values, p.Required)
	for _, f := range p.Fields {
		text += " {" + paramText(f) + "}"
	}
	return text
}

// The part kinds are MS v0.4 §7.3's, in its order, then v0.5's removable
// disk and enclosure: each one's own fields with their units and ranges,
// where its parts are installed (§8.1), and which of a model's common
// fields it takes.
//
// @test-link [[specification_hardware_kind_registries]]
// @test-link [[req_hardware_catalogue]]
// @test-link [[specification_part_kind_removable_disk]]
// @test-link [[specification_part_kind_enclosure]]
// @test-link [[specification_hardware_rate_fields]]
func TestPartKinds(t *testing.T) {
	s := set(t)
	if got, want := registered(s.PartKinds), []string{"disk", "psu", "switch", "isp_line", "ups", "support_contract",
		"removable_disk", "enclosure"}; !slices.Equal(got, want) {
		t.Fatalf("part kinds %v, want %v", got, want)
	}
	part := registry.PartTerms{LeadTime: true, Life: true, Curve: registry.CurveAFR}
	clock := func(name string) string {
		return name + ` block "" .. [] true` +
			` {clock enum "" .. [business always] true}` +
			` {hours integer "hours" 1..720 [] true}`
	}
	for _, c := range []struct {
		name   string
		place  registry.Installation
		terms  registry.PartTerms
		fields []string
	}{
		{"disk", registry.Installation{Place: registry.PlaceArray}, part, []string{
			`capacity_gb integer "GB" 1..100000 [] true`,
			`medium enum "" .. [hdd ssd] true`,
			`ure_class integer "" 14..15 [] true`,
			`rebuild_mb_s integer "MB/s" 1..10000 [] true`,
			`iops integer "operations per second" 1..1000000 [] true`,
			`mb_s integer "MB/s" 1..10000 [] true`,
		}},
		{"psu", registry.Installation{Place: registry.PlaceBox, Count: registry.Count{Min: 1, Max: 2}}, part, nil},
		{"switch", registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 2}}, part, []string{
			`mbps integer "Mbit/s" 1..100000 [] false`,
		}},
		{"isp_line", registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 2}},
			registry.PartTerms{Monthly: true, LeadTime: true, Curve: registry.CurvePerYear, Provider: true}, []string{
				`class enum "" .. [consumer pro enterprise] true`,
				clock("repair"),
				`mbps integer "Mbit/s" 1..100000 [] true`,
			}},
		{"ups", registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 1}}, part, []string{
			`runtime duration "s" 1m..24h [] true`,
		}},
		{"support_contract", registry.Installation{Place: registry.PlaceNone},
			registry.PartTerms{Monthly: true, Curve: registry.CurveNone, Provider: true}, []string{
				clock("response"),
			}},
		{"removable_disk", registry.Installation{Place: registry.PlaceBox, Count: registry.Count{Max: 8}},
			registry.PartTerms{LeadTime: true, Curve: registry.CurveNone}, []string{
				`capacity_gb integer "GB" 1..100000 [] true`,
				`mb_s integer "MB/s" 1..10000 [] true`,
			}},
		{"enclosure", registry.Installation{Place: registry.PlaceBox, Count: registry.Count{Max: 1}, Housing: true},
			registry.PartTerms{LeadTime: true, Curve: registry.CurveNone}, []string{
				`bays integer "disks" 1..24 [] true`,
			}},
	} {
		e, err := s.PartKinds.Lookup(c.name)
		if err != nil {
			t.Fatal(err)
		}
		if got := e.Impl.Installed(); got != c.place {
			t.Errorf("%s: installed %+v, want %+v", c.name, got, c.place)
		}
		if got := e.Impl.Terms(); got != c.terms {
			t.Errorf("%s: terms %+v, want %+v", c.name, got, c.terms)
		}
		var fields []string
		for _, p := range e.Params {
			fields = append(fields, paramText(p))
		}
		if !slices.Equal(fields, c.fields) {
			t.Errorf("%s: fields\n%s\nwant\n%s", c.name, strings.Join(fields, "\n"), strings.Join(c.fields, "\n"))
		}
	}
}

// A kind the part kinds registry does not know is refused with the known
// ones.
//
// @test-link [[specification_hardware_kind_registries]]
func TestUnknownPartKind(t *testing.T) {
	_, err := set(t).PartKinds.Lookup("router")
	want := `unknown part kind "router"; this engine knows: disk, enclosure, isp_line, psu, removable_disk, support_contract, switch, ups`
	if err == nil || err.Error() != want {
		t.Fatalf("error %v, want %s", err, want)
	}
}

// The array levels are MS v0.4 §6.3's, with their disk counts and their
// tolerance and the disks a rebuild reads at their fewest and most disks
// (MS v0.4 §8.3).
//
// @test-link [[specification_hardware_kind_registries]]
// @test-link [[rule_array_levels_and_states]]
// @test-link [[rule_rebuild_window]]
func TestArrayLevels(t *testing.T) {
	s := set(t)
	var got []string
	for _, e := range s.ArrayLevels.Registered() {
		d := e.Impl.Disks()
		got = append(got, fmt.Sprintf("%s %d-%d tolerates %d-%d reads %d-%d", e.Name, d.Min, d.Max,
			e.Impl.Tolerates(d.Min), e.Impl.Tolerates(d.Max), e.Impl.Reads(d.Min), e.Impl.Reads(d.Max)))
	}
	if want := "single 1-1 tolerates 0-0 reads 0-0, raid1 2-4 tolerates 1-3 reads 1-1, raid5 3-8 tolerates 1-1 reads 2-7"; strings.Join(got, ", ") != want {
		t.Fatalf("array levels %s, want %s", strings.Join(got, ", "), want)
	}
}

// The site kinds are MS v0.4 §6.1's: an office's network is the company's,
// shared premises' the landlord's.
//
// @test-link [[specification_hardware_kind_registries]]
// @test-link [[req_sites]]
func TestSiteKinds(t *testing.T) {
	s := set(t)
	var got []string
	for _, e := range s.SiteKinds.Registered() {
		got = append(got, fmt.Sprintf("%s %t", e.Name, e.Impl.OwnsNetwork()))
	}
	if want := "office true, shared false"; strings.Join(got, ", ") != want {
		t.Fatalf("site kinds %s, want %s", strings.Join(got, ", "), want)
	}
}

// The supplier kinds are MS v0.4 §12.2's, in its order.
//
// @test-link [[specification_hardware_kind_registries]]
// @test-link [[rule_supplier_kinds]]
func TestSupplierKinds(t *testing.T) {
	if got, want := registered(set(t).SupplierKinds), []string{"landlord", "isp", "vendor"}; !slices.Equal(got, want) {
		t.Fatalf("supplier kinds %v, want %v", got, want)
	}
}
