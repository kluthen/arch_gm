package hardware

// @spec-link [[req_hardware_catalogue]]
// @spec-link [[rule_failure_rate_presets]]

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The limits of a model's fields (MS v0.4 §7.3).
const (
	maxIDLength    = 64
	maxLabelLength = 80 // characters
	maxBands       = 8
	maxAFR         = "100" // a percent per year, exclusive
	maxPerYear     = "52"  // outages a year
)

var idSyntax = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// Fault is one reason a model is refused: where in its file, and why.
type Fault struct {
	File string // the model file, empty for a model read from elsewhere
	Line int    // from 1; 0 when unknown
	Path string // the field, "failure.modern[1].from"; empty for the whole model
	Msg  string
}

func (f Fault) String() string {
	var b strings.Builder
	if f.File != "" {
		b.WriteString(f.File + ": ")
	}
	if f.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", f.Line)
	}
	if f.Path != "" {
		b.WriteString(f.Path + ": ")
	}
	b.WriteString(f.Msg)
	return b.String()
}

// Faults is every fault found, as an error.
type Faults []Fault

func (fs Faults) Error() string {
	lines := make([]string, len(fs))
	for i, f := range fs {
		lines[i] = f.String()
	}
	return strings.Join(lines, "\n")
}

// Spec is the fields a model of the kind takes, with their types, units and
// ranges: the fields every model has, those of them the kind's terms take,
// then the kind's own fields from its entry. A model is checked against it,
// and the game master's reference of kinds can be generated from it.
// @spec-link [[specification_hardware_kind_registries]]
func Spec(kind registry.Entry[registry.PartKind]) registry.Spec {
	t := kind.Impl.Terms()
	price := "the price at order"
	if t.Monthly {
		price = "the price per month"
	}
	s := registry.Spec{
		{Name: "id", Type: registry.Text, Required: true,
			Doc: "the model's id, its file name: lowercase kebab-case, at most 64 characters"},
		{Name: "kind", Type: registry.Text, Required: true, Doc: "the part kind"},
		{Name: "label", Type: registry.Text, Required: true, Doc: "what the player sees, at most 80 characters"},
		{Name: "price", Type: registry.Money, Min: "0", Required: true, Doc: price},
	}
	if t.LeadTime {
		s = append(s, registry.Param{Name: "lead_time", Type: registry.Duration, Unit: "s", Min: "0s", Max: "365d",
			Required: true, Doc: "order to delivery, or to installation for a line"})
	}
	if t.Life {
		s = append(s, registry.Param{Name: "life", Type: registry.Duration, Unit: "s", Min: "30d", Max: "10950d",
			Required: true, Doc: "the service life, 1 month (30 days) to 30 years (10,950 days)"})
	}
	if t.Curve != registry.CurveNone {
		curve := func(preset string) registry.Param {
			return registry.Param{Name: preset, Type: registry.List, MinItems: 1, MaxItems: maxBands,
				Fields: bandSpec(t.Curve), Doc: "the curve of the " + preset + " preset: bands from an age, the first from 0d"}
		}
		s = append(s, registry.Param{Name: "failure", Type: registry.Record, Required: true,
			Fields: registry.Spec{curve(PresetModern), curve(PresetHarsh)},
			Doc:    "the failure curves, one per preset the model covers"})
	}
	s = append(s,
		registry.Param{Name: "sources", Type: registry.List, Elem: &registry.Param{Type: registry.Text},
			Doc: "the research note's references for the model's numbers"},
		registry.Param{Name: "assumption", Type: registry.Text,
			Doc: "what was assumed, for any number without a source; required when there is no source"},
	)
	if t.Provider {
		s = append(s, registry.Param{Name: "provider", Type: registry.Text,
			Doc: "the supplier's name the player sees; the label when absent"})
	}
	s = append(s, registry.Param{Name: "notes", Type: registry.Text, Doc: "for the game master"})
	return append(s, kind.Params...)
}

// bandSpec is a band's fields for the kind's curve unit.
func bandSpec(unit registry.CurveUnit) registry.Spec {
	from := registry.Param{Name: "from", Type: registry.Duration, Unit: "s", Min: "0s", Max: "10950d", Required: true,
		Doc: "the age the band starts at"}
	if unit == registry.CurvePerYear {
		return registry.Spec{from, {Name: "per_year", Type: registry.Decimal, Unit: "outages a year", Min: "0", Max: maxPerYear,
			Required: true, Doc: "outages a year needing a ticket, used directly as the hazard"}}
	}
	return registry.Spec{from, {Name: "afr", Type: registry.Decimal, Unit: "percent a year", Min: "0", Max: maxAFR,
		Required: true, Doc: "the annual failure rate, below 100"}}
}

// Check checks a model, as read from its file or written inline in a
// scenario, against its kind's fields and ranges in the part kinds
// registry, and returns it with every fault found. A model with a fault is
// not to be used.
// @spec-link [[module_hardware_catalogue]]
func Check(kinds *registry.Registry[registry.PartKind], raw registry.Raw) (Model, Faults) {
	if raw.Kind != registry.RawBlock {
		return Model{}, Faults{{Line: raw.Line, Msg: "a model is a mapping of its fields"}}
	}
	kr, ok := raw.Fields["kind"]
	if !ok {
		return Model{}, Faults{{Line: raw.Line, Path: "kind", Msg: "missing required field"}}
	}
	if kr.Kind != registry.RawString {
		return Model{}, Faults{{Line: kr.Line, Path: "kind", Msg: "the kind is a part kind's name, written as text"}}
	}
	entry, err := kinds.Lookup(kr.Text)
	if err != nil {
		return Model{}, Faults{{Line: kr.Line, Path: "kind", Msg: err.Error()}}
	}
	block, perrs := Spec(entry).Check(raw)
	var faults Faults
	for _, e := range perrs {
		faults = append(faults, Fault{Line: e.Line, Path: e.Path, Msg: e.Msg})
	}
	m := build(entry, block)
	faults = append(faults, rules(entry, m, block, raw)...)
	if faults != nil {
		return Model{}, faults
	}
	return m, nil
}

// build reads the checked fields into a model; a field refused is absent.
// @spec-link [[specification_hardware_rate_fields]]
func build(entry registry.Entry[registry.PartKind], b registry.Block) Model {
	m := Model{
		ID: b["id"].Text, Kind: entry.Name, Label: b["label"].Text,
		Price: b["price"].Money, LeadTime: b["lead_time"].Duration, Life: b["life"].Duration,
		Assumption: b["assumption"].Text, Provider: b["provider"].Text, Notes: b["notes"].Text,
	}
	for _, s := range b["sources"].Items {
		m.Sources = append(m.Sources, s.Text)
	}
	if entry.Impl.Terms().Provider && m.Provider == "" {
		m.Provider = m.Label
	}
	if f, ok := b["failure"]; ok {
		m.Failure.Modern = curveOf(f.Record[PresetModern])
		m.Failure.Harsh = curveOf(f.Record[PresetHarsh])
	}
	m.Fields = registry.Block{}
	for _, p := range entry.Params {
		if v, ok := b[p.Name]; ok {
			m.Fields[p.Name] = v
		}
	}
	clock := func(v registry.Value) Clock {
		return Clock{Clock: v.Record["clock"].Text, Hours: v.Record["hours"].Int}
	}
	f := m.Fields
	switch entry.Name {
	case "disk":
		m.Disk = &Disk{CapacityGB: f["capacity_gb"].Int, Medium: f["medium"].Text,
			UREClass: f["ure_class"].Int, RebuildMBs: f["rebuild_mb_s"].Int, IOPS: f["iops"].Int, MBs: f["mb_s"].Int}
	case "isp_line":
		m.Line = &Line{Class: f["class"].Text, Repair: clock(f["repair"]), Mbps: f["mbps"].Int}
	case "switch":
		m.Switch = &Switch{Mbps: f["mbps"].Int}
	case "ups":
		m.UPS = &UPS{Runtime: f["runtime"].Duration}
	case "support_contract":
		m.Support = &Support{Response: clock(f["response"])}
	case "removable_disk":
		m.Removable = &Removable{CapacityGB: f["capacity_gb"].Int, MBs: f["mb_s"].Int}
	case "enclosure":
		m.Enclosure = &Enclosure{Bays: f["bays"].Int}
	}
	return m
}

func curveOf(v registry.Value) Curve {
	var c Curve
	for _, b := range v.Blocks {
		rate := b["afr"]
		if r, ok := b["per_year"]; ok {
			rate = r
		}
		c = append(c, Band{From: b["from"].Duration, Rate: rate.Decimal})
	}
	return c
}

// rules are a model's checks beyond its fields' types and ranges: the id's
// form, the label's length, the curves' bands, and a source or an
// assumption behind the numbers.
// @spec-link [[module_hardware_catalogue]]
func rules(entry registry.Entry[registry.PartKind], m Model, b registry.Block, raw registry.Raw) Faults {
	var faults Faults
	add := func(path, msg string) {
		faults = append(faults, Fault{Line: lineOf(raw, path), Path: path, Msg: msg})
	}
	if _, ok := b["id"]; ok {
		if len(m.ID) > maxIDLength || !idSyntax.MatchString(m.ID) {
			add("id", fmt.Sprintf("%q is not an id: lowercase letters and digits in words joined by hyphens, starting with a letter, at most %d characters", m.ID, maxIDLength))
		}
	}
	if _, ok := b["label"]; ok {
		if n := utf8.RuneCountInString(m.Label); strings.TrimSpace(m.Label) == "" || n > maxLabelLength {
			add("label", fmt.Sprintf("a label is 1 to %d characters, not %d", maxLabelLength, n))
		}
	}
	if f, ok := b["failure"]; ok {
		if len(f.Record) == 0 {
			add("failure", "no curve: give the modern curve, the harsh one, or both")
		}
		unit := entry.Impl.Terms().Curve
		for _, preset := range []string{PresetModern, PresetHarsh} {
			c, ok := f.Record[preset]
			if !ok {
				continue
			}
			faults = append(faults, bandRules(raw, "failure."+preset, unit, c.Blocks)...)
		}
	}
	if len(m.Sources) == 0 && strings.TrimSpace(m.Assumption) == "" {
		add("", "neither sources nor an assumption: cite the research note's references for the numbers, or say in assumption what was assumed")
	}
	return faults
}

// bandRules checks a curve's bands: the first from 0, each from after the
// one before, an afr below 100.
func bandRules(raw registry.Raw, path string, unit registry.CurveUnit, bands []registry.Block) Faults {
	var faults Faults
	for i, band := range bands {
		p := fmt.Sprintf("%s[%d]", path, i)
		from := band["from"].Duration
		switch {
		case i == 0 && from != 0:
			faults = append(faults, Fault{Line: lineOf(raw, p+".from"), Path: p + ".from",
				Msg: fmt.Sprintf("the first band starts at 0d, not at %s", rawText(raw, p+".from"))})
		case i > 0 && from <= bands[i-1]["from"].Duration:
			faults = append(faults, Fault{Line: lineOf(raw, p+".from"), Path: p + ".from",
				Msg: fmt.Sprintf("%s does not follow the band before's %s: each band starts later than the one before",
					rawText(raw, p+".from"), rawText(raw, fmt.Sprintf("%s[%d].from", path, i-1)))})
		}
		if unit == registry.CurveAFR && band["afr"].Decimal >= 100 {
			faults = append(faults, Fault{Line: lineOf(raw, p+".afr"), Path: p + ".afr",
				Msg: "an afr of 100 is certain failure, not a rate: it is below 100"})
		}
	}
	return faults
}

// rawAt is the raw value at a path of fields and list indexes
// ("failure.modern[1].from"), or false.
func rawAt(raw registry.Raw, path string) (registry.Raw, bool) {
	r := raw
	for _, step := range strings.Split(path, ".") {
		name, rest, _ := strings.Cut(step, "[")
		f, ok := r.Fields[name]
		if !ok {
			return registry.Raw{}, false
		}
		r = f
		for rest != "" {
			var i int
			n, err := fmt.Sscanf(rest, "%d]", &i)
			if err != nil || n != 1 || i < 0 || i >= len(r.Items) {
				return registry.Raw{}, false
			}
			r = r.Items[i]
			_, rest, _ = strings.Cut(rest, "[")
		}
	}
	return r, true
}

func lineOf(raw registry.Raw, path string) int {
	if path == "" {
		return raw.Line
	}
	if r, ok := rawAt(raw, path); ok {
		return r.Line
	}
	return raw.Line
}

func rawText(raw registry.Raw, path string) string {
	r, _ := rawAt(raw, path)
	return r.Text
}
