package scenario

// @spec-link [[req_scenario_contract]]
// @spec-link [[req_scenario_structure]]

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/version"
)

// Input says how to read a scenario's bytes.
type Input struct {
	// JSON reads the bytes as the scenario's JSON rather than YAML.
	JSON bool
	// Folder is the name of the folder whose scenario.yaml the file is, or
	// empty when the file is not read as a folder's scenario.yaml. Stage 3
	// checks the scenario's id against it (MS §10.7).
	Folder string
	// Hardware is the hardware catalogue the scenario's models with use are
	// resolved against; nil for none, as for a canonical document, whose
	// models are written in full.
	Hardware *hardware.Catalogue
}

// FolderFile is the name of a scenario folder's scenario file (MS §10.7).
const FolderFile = "scenario.yaml"

// Load reads a scenario against the engine's registries and returns it, or
// the findings of the first validator stage (1 to 3) that has any, as
// Findings. Nothing else is returned: no partial value.
// @spec-link [[entity_scenario]]
func Load(reg *registry.Set, data []byte, in Input) (*Scenario, error) {
	var root *Node
	if in.JSON {
		var fs Findings
		if root, fs = readJSON(data); fs != nil {
			return nil, fs
		}
	} else {
		var err error
		if root, err = Read(data); err != nil {
			var rs Refusals
			if errors.As(err, &rs) {
				return nil, fromRefusals(rs)
			}
			return nil, err
		}
	}
	if fs := checkFormat(root); fs != nil {
		return nil, fs
	}
	d := &decoder{reg: reg}
	s := d.scenario(root)
	if d.fs != nil {
		sortFindings(d.fs)
		return nil, d.fs
	}
	s.fillInstalled()
	if fs := checkSemantics(reg, s, root, in); fs != nil {
		return nil, fs
	}
	s.dropStepDefaults()
	return s, nil
}

// dropStepDefaults holds every call tree step's id and from as absent
// where they are at their default, an id equal to its box id and a from
// naming the step just before it, so that a file giving them hashes as
// one leaving them out (MS v0.5 §5). The tree is unchanged.
//
// @spec-link [[specification_scenario_canonical_v05_defaults]]
func (s *Scenario) dropStepDefaults() {
	var trees [][]registry.Block
	for i, g := range s.Customers.Segments {
		for _, jn := range segmentJourneys(i, g) {
			trees = append(trees, jn.block[paramSteps].Blocks)
		}
	}
	for _, w := range s.Architecture.Workloads {
		trees = append(trees, w.Steps)
	}
	for _, steps := range trees {
		for k, st := range steps {
			if f, ok := st[registry.StepFrom]; ok && k > 0 && f.Text == stepID(steps[k-1]) {
				delete(st, registry.StepFrom)
			}
		}
		for _, st := range steps {
			if id, ok := st[registry.StepID]; ok && id.Text == st[paramStepBox].Text {
				delete(st, registry.StepID)
			}
		}
	}
}

// LoadFile reads the scenario file at path: as JSON when its name ends in
// .json, as YAML otherwise, and as a folder's scenario when it is named
// scenario.yaml, its models resolved against cat (nil for none). An I/O
// error is returned as it is, not as Findings.
// @spec-link [[rule_scenario_input_bounded]]
// @spec-link [[specification_hardware_directory]]
func LoadFile(reg *registry.Set, cat *hardware.Catalogue, path string) (*Scenario, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	in := Input{JSON: strings.EqualFold(filepath.Ext(path), ".json"), Hardware: cat}
	if filepath.Base(path) == FolderFile {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		in.Folder = filepath.Base(filepath.Dir(abs))
	}
	return Load(reg, data, in)
}

// checkFormat is stage 1's last check: the file names this format, and a
// version this engine reads (MS §10.2).
// @spec-link [[rule_scenario_format_version]]
func checkFormat(root *Node) Findings {
	at := func(n *Node, code, msg string) Findings {
		f := Finding{Stage: StageParse, Code: code, Message: msg}
		if n != nil {
			f.Path, f.Line, f.Column = n.Path(), n.Line, n.Column
		}
		return Findings{f}
	}
	notScenario := fmt.Sprintf("this is not a scenario: a scenario file starts with format: %s", FormatName)
	if root.Kind != MappingNode {
		return at(root, CodeUnknownFormat, notScenario)
	}
	format, ver := field(root, "format"), field(root, "version")
	if format == nil {
		return at(root, CodeUnknownFormat, notScenario)
	}
	if format.Kind != ScalarNode || format.Value != FormatName || rawKind(format) != registry.RawString {
		return at(format, CodeUnknownFormat, fmt.Sprintf("unknown format %q: %s", format.Value, notScenario))
	}
	supported := make([]string, len(Versions))
	for i, v := range Versions {
		supported[i] = strconv.FormatInt(v, 10)
	}
	supports := "(" + strings.Join(supported, ", ") + ")"
	if ver == nil {
		return at(root, CodeUnsupportedVersion, fmt.Sprintf("no format version: this engine (archgm %s) supports %s", version.EngineVersion, supports))
	}
	if ver.Kind != ScalarNode || rawKind(ver) != registry.RawNumber || !integerText.MatchString(ver.Value) {
		return at(ver, CodeUnsupportedVersion, fmt.Sprintf("the format version is an integer: this engine (archgm %s) supports %s", version.EngineVersion, supports))
	}
	n, err := strconv.ParseInt(ver.Value, 10, 64)
	if slices.Contains(Versions, n) && err == nil {
		return nil
	}
	if (err != nil && !strings.HasPrefix(ver.Value, "-")) || (err == nil && n > Versions[len(Versions)-1]) {
		return at(ver, CodeUnsupportedVersion, fmt.Sprintf("scenario format version %s is newer than this engine (archgm %s) supports %s", ver.Value, version.EngineVersion, supports))
	}
	return at(ver, CodeUnsupportedVersion, fmt.Sprintf("scenario format version %s is not one this engine (archgm %s) supports %s", ver.Value, version.EngineVersion, supports))
}

var integerText = regexp.MustCompile(`^-?[0-9]+$`)

// field is a mapping's value for key, or nil.
func field(m *Node, key string) *Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if k := m.Content[i]; k.Kind == ScalarNode && k.Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// rawKind is what a scalar was in the file. A plain << in value position
// reaches here tagged !!merge and is text, as a quoted string is.
func rawKind(n *Node) registry.RawKind {
	switch n.Kind {
	case SequenceNode:
		return registry.RawList
	case MappingNode:
		return registry.RawBlock
	}
	switch n.Tag {
	case "!!int", "!!float":
		return registry.RawNumber
	case "!!bool":
		return registry.RawBool
	case "!!null":
		return registry.RawNull
	}
	return registry.RawString
}

// decoder is stage 2: it turns the node tree into a Scenario, refusing
// unknown fields, missing ones, values outside their type, syntax or range,
// and names its registries do not know.
type decoder struct {
	reg *registry.Set
	fs  Findings
}

func (d *decoder) add(path string, line, col int, code, msg string) {
	d.fs = append(d.fs, Finding{Stage: StageSchema, Code: code, Path: path, Line: line, Column: col, Message: msg})
}

func (d *decoder) addAt(n *Node, code, msg string) { d.add(n.Path(), n.Line, n.Column, code, msg) }

func join(base, name string) string {
	if base == "" {
		return name
	}
	return base + "." + name
}

// mapping reads a mapping's fields: every key must be one of known, and is
// otherwise refused with the list of known ones. It returns nil, after a
// finding, when n is not a mapping.
// @spec-link [[rule_unknown_rejected_with_known_list]]
func (d *decoder) mapping(n *Node, known ...string) map[string]*Node {
	if n.Kind != MappingNode {
		d.addAt(n, CodeWrongType, "expected a block of fields, found "+describe(n))
		return nil
	}
	out := map[string]*Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Kind != ScalarNode {
			d.addAt(k, CodeBadValue, "a key is a name, not "+describe(k))
			continue
		}
		if known != nil && !slices.Contains(known, k.Value) {
			u := &registry.UnknownError{What: "field", Name: k.Value, Known: sortedCopy(known)}
			d.addAt(v, CodeUnknownField, u.Error())
			continue
		}
		out[k.Value] = v
	}
	return out
}

// require refuses each of names that fields lacks, at the path it would have.
func (d *decoder) require(n *Node, fields map[string]*Node, names ...string) {
	for _, name := range names {
		if fields[name] == nil {
			d.add(join(n.Path(), name), n.Line, n.Column, CodeMissingField, fmt.Sprintf("missing required field %q", name))
		}
	}
}

func (d *decoder) list(n *Node) []*Node {
	if n.Kind != SequenceNode {
		d.addAt(n, CodeWrongType, "expected a list, found "+describe(n))
		return nil
	}
	return n.Content
}

func describe(n *Node) string {
	switch rawKind(n) {
	case registry.RawString:
		return "a string"
	case registry.RawNumber:
		return "a number"
	case registry.RawBool:
		return "a boolean"
	case registry.RawNull:
		return "null"
	case registry.RawList:
		return "a list"
	}
	return "a block"
}

// text reads a text field: a string, block scalars included.
func (d *decoder) text(n *Node) (string, bool) {
	if n.Kind != ScalarNode || rawKind(n) != registry.RawString {
		d.addAt(n, CodeWrongType, "expected text, found "+describe(n))
		return "", false
	}
	return n.Value, true
}

// textField reads an optional text field into s.
func (d *decoder) textField(n *Node, s *string) {
	if n != nil {
		*s, _ = d.text(n)
	}
}

// minute reads start or end: an instant on a whole minute.
func (d *decoder) minute(n *Node, p registry.Param) time.Time {
	v := d.value(n, p)
	if v.Type == registry.Instant && v.Instant.Second() != 0 {
		d.addAt(n, CodeNotWholeMin, fmt.Sprintf("%s is not on a whole minute", n.Value))
	}
	return v.Instant
}

// ref reads a reference to an id.
// eventTarget reads an event's target: an id, or for the data-loss events
// data.<id> or image.<box> (MS v0.5 §17).
func (d *decoder) eventTarget(n *Node) string {
	if n == nil {
		return ""
	}
	for _, p := range []string{registry.WhatData, registry.WhatImage} {
		if rest, ok := strings.CutPrefix(n.Value, p); ok {
			c := *n
			c.Value = rest
			if id := d.value(&c, pRef).Text; id != "" {
				return p + id
			}
			return ""
		}
	}
	return d.ref(n)
}

func (d *decoder) ref(n *Node) string {
	if n == nil {
		return ""
	}
	return d.value(n, pRef).Text
}

// value checks a typed field against its declaration; it is the zero Value,
// after a finding, when the field is refused.
func (d *decoder) value(n *Node, p registry.Param) registry.Value {
	v, errs := p.CheckValue(d.raw(n))
	d.paramErrors(n, n.Path(), errs)
	return v
}

// block checks a parameter block against a registry entry's specification.
// fields are the block's parameters, already sorted from any fixed field;
// at is the block's node, or its parent's when the block is absent, and
// path its path.
func (d *decoder) block(spec registry.Spec, at *Node, path string, fields map[string]*Node) registry.Block {
	raw := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}, Line: at.Line}
	for name, n := range fields {
		raw.Fields[name] = d.raw(n)
	}
	b, errs := spec.Check(raw)
	d.paramErrors(at, path, errs)
	// An offer's effects and an effect's objective name entries of other
	// registries: the registry checked their shape, the loader reads them.
	for _, p := range spec {
		v, ok := b[p.Name]
		if !ok || fields[p.Name] == nil {
			continue
		}
		switch p.Type {
		case registry.EffectList:
			v.Effects = d.effects(fields[p.Name])
		case registry.ObjectiveDef:
			o := d.objectiveDef(fields[p.Name], true)
			v.Objective = &registry.ObjectiveValue{Kind: o.Kind, Params: o.Params}
		default:
			continue
		}
		b[p.Name] = v
	}
	return b
}

// effects reads an offer's effects: each a mapping of its kind, an entry of
// the effects registry, and its fields, checked against the entry.
func (d *decoder) effects(n *Node) []registry.EffectValue {
	out := []registry.EffectValue{}
	for _, item := range d.list(n) {
		var ev registry.EffectValue
		f := d.mapping(item)
		if f == nil {
			out = append(out, ev)
			continue
		}
		d.require(item, f, "kind")
		if x := f["kind"]; x != nil {
			if e, ok := lookup(d, x, d.reg.Effects, CodeUnknownKind); ok {
				ev.Kind = e.Name
				delete(f, "kind")
				ev.Params = d.block(e.Params, item, item.Path(), f)
			}
		}
		out = append(out, ev)
	}
	return out
}

// paramErrors turns the registry's errors on the value at n, whose path is
// base, into findings: the error's path is relative to base ("steps[1].cpu_ms"
// under a block, "[2]" under a list), and its place is the node it names, or
// for an absent field the nearest node above it.
func (d *decoder) paramErrors(n *Node, base string, errs []*registry.ParamError) {
	for _, e := range errs {
		at := descend(n, e.Path)
		path := base + e.Path
		if e.Path != "" && !strings.HasPrefix(e.Path, "[") {
			path = join(base, e.Path)
		}
		code := CodeBadValue
		switch e.Kind {
		case registry.ErrType:
			code = CodeWrongType
		case registry.ErrRange:
			code = CodeOutOfRange
		case registry.ErrRequired:
			code = CodeMissingField
		case registry.ErrUnknown:
			code = CodeUnknownValue
			var u *registry.UnknownError
			if errors.As(e.Err, &u) && u.What == "parameter" {
				code = CodeUnknownField
				e.Msg = (&registry.UnknownError{What: "field", Name: u.Name, Known: u.Known}).Error()
			}
		}
		d.add(path, at.Line, at.Column, code, e.Msg)
	}
}

// descend follows a relative path (".a[2].b", "a", "[0]") down from n, as far
// as the tree goes.
func descend(n *Node, rel string) *Node {
	for rel != "" {
		if rel[0] == '[' {
			j := strings.IndexByte(rel, ']')
			i, err := strconv.Atoi(rel[1:max(j, 1)])
			if j < 0 || err != nil || n.Kind != SequenceNode || i >= len(n.Content) {
				return n
			}
			n, rel = n.Content[i], rel[j+1:]
			continue
		}
		rel = strings.TrimPrefix(rel, ".")
		j := strings.IndexAny(rel, ".[")
		if j < 0 {
			j = len(rel)
		}
		c := (*Node)(nil)
		if n.Kind == MappingNode {
			c = field(n, rel[:j])
		}
		if c == nil {
			return n
		}
		n, rel = c, rel[j:]
	}
	return n
}

// raw is a node as the registry reads it. A non-scalar key inside a
// parameter block is refused here.
func (d *decoder) raw(n *Node) registry.Raw {
	r := registry.Raw{Kind: rawKind(n), Text: n.Value, Line: n.Line}
	switch n.Kind {
	case SequenceNode:
		for _, c := range n.Content {
			r.Items = append(r.Items, d.raw(c))
		}
	case MappingNode:
		r.Fields = map[string]registry.Raw{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if k := n.Content[i]; k.Kind != ScalarNode {
				d.addAt(k, CodeBadValue, "a key is a name, not "+describe(k))
			} else {
				r.Fields[k.Value] = d.raw(n.Content[i+1])
			}
		}
	}
	return r
}

// lookup reads a registry name (a kind, a size's for) and looks it up,
// refusing an unknown one with the list of known names.
// @spec-link [[rule_unknown_rejected_with_known_list]]
func lookup[T any](d *decoder, n *Node, r *registry.Registry[T], code string) (registry.Entry[T], bool) {
	name, ok := d.text(n)
	if !ok {
		return registry.Entry[T]{}, false
	}
	e, err := r.Lookup(name)
	if err != nil {
		d.addAt(n, code, err.Error())
		return registry.Entry[T]{}, false
	}
	return e, true
}

func sortedCopy(s []string) []string {
	c := slices.Clone(s)
	slices.Sort(c)
	return c
}

var topFields = []string{
	"format", "version", "id", "title", "seed", "start", "end", "currency", "briefing", "gm_notes",
	"catalogue", "hardware", "architecture", "policies", "settle_after", "customers", "economy", "availability", "objectives", "events",
}

// @spec-link [[entity_scenario]]
func (d *decoder) scenario(root *Node) *Scenario {
	f := d.mapping(root, topFields...)
	if f == nil {
		return nil
	}
	d.require(root, f, "id", "title", "seed", "start", "end", "briefing", "gm_notes",
		"catalogue", "architecture", "customers", "economy", "availability", "objectives", "events")
	s := &Scenario{Format: FormatName, Currency: money.DefaultCurrency}
	s.Version, _ = strconv.ParseInt(f["version"].Value, 10, 64) // checked at stage 1
	if n := f["id"]; n != nil {
		s.ID = d.value(n, pID).Text
	}
	d.textField(f["title"], &s.Title)
	if n := f["seed"]; n != nil {
		s.Seed = d.value(n, pSeed).Int
	}
	if n := f["start"]; n != nil {
		s.Start = d.minute(n, pStart)
	}
	if n := f["end"]; n != nil {
		s.End = d.minute(n, pEnd)
	}
	if n := f["currency"]; n != nil {
		if c, ok := d.text(n); ok {
			if !currencySyntax.MatchString(c) {
				d.addAt(n, CodeBadValue, fmt.Sprintf("%q is not an ISO 4217 currency code such as USD", c))
			}
			s.Currency = c
		}
	}
	d.textField(f["briefing"], &s.Briefing)
	d.textField(f["gm_notes"], &s.GMNotes)
	if n := f["catalogue"]; n != nil {
		s.Catalogue = d.catalogue(n)
	}
	if n := f["hardware"]; n != nil {
		s.Hardware = d.hardware(n)
	}
	if n := f["architecture"]; n != nil {
		s.Architecture = d.architecture(n)
	}
	if n := f["policies"]; n != nil {
		for _, item := range d.list(n) {
			s.Policies = append(s.Policies, d.policy(item))
		}
	}
	if n := f["settle_after"]; n != nil {
		s.SettleAfter = d.value(n, pSettle).Duration
	}
	if n := f["customers"]; n != nil {
		s.Customers = d.customers(n)
	}
	if n := f["economy"]; n != nil {
		s.Economy = d.economy(n)
	}
	if n := f["availability"]; n != nil {
		s.Availability = d.availability(n)
	}
	if n := f["objectives"]; n != nil {
		s.Objectives = []Objective{}
		for _, o := range d.list(n) {
			s.Objectives = append(s.Objectives, d.objective(o))
		}
	}
	if n := f["events"]; n != nil {
		s.Events = []Event{}
		for _, e := range d.list(n) {
			s.Events = append(s.Events, d.event(e))
		}
	}
	return s
}

func (d *decoder) catalogue(n *Node) Catalogue {
	c := Catalogue{}
	f := d.mapping(n, "sizes")
	if f == nil {
		return c
	}
	d.require(n, f, "sizes")
	if f["sizes"] == nil {
		return c
	}
	c.Sizes = []Size{}
	for _, item := range d.list(f["sizes"]) {
		c.Sizes = append(c.Sizes, d.size(item))
	}
	return c
}

// size reads a catalogue size. Its fields follow its component's profile:
// a machine's for a kind with a processor, an offer priced per GB-month for
// one without (MS v0.5 §11.5); its disk rates default to the profile's.
func (d *decoder) size(item *Node) Size {
	var z Size
	g := d.mapping(item, "id", "for", "vcpu", "ram_mb", "disk_gb", "price_per_month", "shop", "reason",
		"iops", "mb_s", "price_gb_month")
	if g == nil {
		return z
	}
	machine := true
	var prof registry.Profile
	if x := g["for"]; x != nil {
		if e, ok := lookup(d, x, d.reg.Components, CodeUnknownKind); ok {
			z.For, prof = e.Name, e.Impl.Profile()
			machine = prof.CPU
		}
	}
	own, other := []string{"vcpu", "ram_mb", "disk_gb", "price_per_month"}, []string{pPriceGB.Name}
	if !machine {
		own, other = other, own
	}
	d.require(item, g, append([]string{"id", "for"}, own...)...)
	for _, name := range other {
		if x := g[name]; x != nil {
			d.addAt(x, CodeBadValue, fmt.Sprintf("a size for %s has no %s; it takes %s", z.For, name, strings.Join(own, ", ")))
		}
	}
	if x := g["id"]; x != nil {
		z.ID = d.value(x, pID).Text
	}
	if machine {
		d.machine(g, &z)
	} else if x := g[pPriceGB.Name]; x != nil {
		z.PriceGBMonth = d.value(x, pPriceGB).Money
	}
	z.IOPS, z.MBs = prof.IOPS, prof.MBs
	if x := g[pIOPS.Name]; x != nil {
		z.IOPS = d.value(x, pIOPS).Int
	}
	if x := g[pMBs.Name]; x != nil {
		z.MBs = d.value(x, pMBs).Int
	}
	// A size marked shown reads as one left unmarked (MS v0.4 §5).
	if x := g["shop"]; x != nil {
		if z.Shop = d.value(x, pShop).Text; z.Shop == ShopShown {
			z.Shop = ""
		}
	}
	d.textField(g["reason"], &z.Reason)
	return z
}

// machine reads a machine size's vCPUs, memory, disk and monthly price.
func (d *decoder) machine(g map[string]*Node, z *Size) {
	for _, t := range []struct {
		p    registry.Param
		into *int64
	}{{pVCPU, &z.VCPU}, {pRAM, &z.RAMMB}, {pDisk, &z.DiskGB}} {
		if x := g[t.p.Name]; x != nil {
			*t.into = d.value(x, t.p).Int
		}
	}
	if x := g["price_per_month"]; x != nil {
		z.PricePerMonth = d.value(x, pSizePPM).Money
	}
}

func (d *decoder) architecture(n *Node) Architecture {
	a := Architecture{}
	f := d.mapping(n, "boxes", "lines", "third_parties", "workloads")
	if f == nil {
		return a
	}
	if x := f["third_parties"]; x != nil {
		for _, item := range d.list(x) {
			var t ThirdParty
			if g := d.mapping(item, "id", "label"); g != nil {
				d.require(item, g, "id", "label")
				if y := g["id"]; y != nil {
					t.ID = d.value(y, pID).Text
				}
				d.textField(g["label"], &t.Label)
			}
			a.ThirdParties = append(a.ThirdParties, t)
		}
	}
	if x := f["workloads"]; x != nil {
		for _, item := range d.list(x) {
			a.Workloads = append(a.Workloads, d.workload(item))
		}
	}
	d.require(n, f, "boxes", "lines")
	if f["boxes"] != nil {
		a.Boxes = []Box{}
		for _, item := range d.list(f["boxes"]) {
			a.Boxes = append(a.Boxes, d.box(item))
		}
	}
	if f["lines"] != nil {
		a.Lines = []Line{}
		for _, item := range d.list(f["lines"]) {
			var l Line
			if g := d.mapping(item, "from", "to"); g != nil {
				d.require(item, g, "from", "to")
				l.From, l.To = d.ref(g["from"]), d.ref(g["to"])
			}
			a.Lines = append(a.Lines, l)
		}
	}
	return a
}

// workload reads a workload: its call tree, its driver, a workload
// driver's name with its parameters beside it, and its source.
//
// @spec-link [[specification_scenario_workloads]]
func (d *decoder) workload(n *Node) Workload {
	var w Workload
	f := d.mapping(n, "id", "label", "steps", "driver", "source")
	if f == nil {
		return w
	}
	d.require(n, f, "id", "label", "steps", "driver")
	if x := f["id"]; x != nil {
		w.ID = d.value(x, pID).Text
	}
	d.textField(f["label"], &w.Label)
	if x := f["steps"]; x != nil {
		w.Steps = d.value(x, pSteps).Blocks
	}
	w.Source = d.ref(f["source"])
	x := f["driver"]
	if x == nil {
		return w
	}
	g := d.mapping(x)
	if g == nil {
		return w
	}
	k := g["kind"]
	if k == nil {
		d.add(join(x.Path(), "kind"), x.Line, x.Column, CodeMissingField, `missing required field "kind"`)
		return w
	}
	e, ok := lookup(d, k, d.reg.WorkloadDrivers, CodeUnknownKind)
	if !ok {
		return w
	}
	delete(g, "kind")
	w.Driver = Driver{Kind: e.Name, Params: d.block(e.Params, x, x.Path(), g)}
	return w
}

func (d *decoder) box(n *Node) Box {
	var b Box
	f := d.mapping(n, "id", "kind", "label", "size", "site", "hardware", "params", "data")
	if f == nil {
		return b
	}
	d.require(n, f, "id", "kind", "label", "size")
	if x := f["id"]; x != nil {
		b.ID = d.value(x, pID).Text
	}
	d.textField(f["label"], &b.Label)
	b.Size = d.ref(f["size"])
	b.Site = d.ref(f["site"])
	switch x := f["hardware"]; {
	case x != nil && f["site"] == nil:
		d.addAt(x, CodeBadValue, "hardware goes with a site only: a box without one is rented in the cloud")
	case x != nil:
		b.Hardware = d.boxHardware(x)
	case f["site"] != nil:
		d.add(join(n.Path(), "hardware"), n.Line, n.Column, CodeMissingField, `missing required field "hardware": a box on a site has its array and power supplies`)
	}
	if x := f["kind"]; x != nil {
		if e, ok := lookup(d, x, d.reg.Components, CodeUnknownKind); ok {
			b.Kind = e.Name
			b.Params = d.params(BoxParams(e, b.Site != ""), n, f["params"])
			if y := f["data"]; y != nil && !e.Impl.Profile().Data {
				d.addAt(y, CodeBadValue, fmt.Sprintf("a %s box holds no data of its own: data goes on a database box", e.Name))
			}
		}
	}
	if y := f["data"]; y != nil {
		b.Data = d.data(y)
	}
	return b
}

// data reads a box's data: its id and its size at the start.
//
// @spec-link [[specification_scenario_box_data]]
func (d *decoder) data(n *Node) *Data {
	dt := &Data{}
	if g := d.mapping(n, "id", "gb", "label", "targets"); g != nil {
		d.require(n, g, "id", "gb")
		d.textField(g["label"], &dt.Label)
		if x := g["targets"]; x != nil {
			dt.HasTargets = true
			if t := d.mapping(x, "rpo", "rto"); t != nil {
				if y := t["rpo"]; y != nil {
					dt.Targets.RPO = d.value(y, pTargetRPO).Duration
				}
				if y := t["rto"]; y != nil {
					dt.Targets.RTO = d.value(y, pTargetRTO).Duration
				}
			}
		}
		if x := g["id"]; x != nil {
			dt.ID = d.value(x, pID).Text
		}
		if x := g["gb"]; x != nil {
			dt.GB = d.value(x, pDataGB).Decimal
		}
	}
	return dt
}

// params checks a typed entry's params: block (an event's, an objective's,
// a box's), absent when it has none to give.
func (d *decoder) params(spec registry.Spec, entry, n *Node) registry.Block {
	if n == nil {
		return d.block(spec, entry, join(entry.Path(), "params"), nil)
	}
	if n.Kind != MappingNode {
		d.addAt(n, CodeWrongType, "expected a block of parameters, found "+describe(n))
		return nil
	}
	return d.block(spec, n, n.Path(), d.mapping(n))
}

func (d *decoder) customers(n *Node) Customers {
	c := Customers{}
	f := d.mapping(n, "segments", "reputation")
	if f == nil {
		return c
	}
	d.require(n, f, "segments")
	if f["segments"] != nil {
		c.Segments = []Segment{}
		for _, item := range d.list(f["segments"]) {
			c.Segments = append(c.Segments, d.segment(item))
		}
	}
	if x := f["reputation"]; x != nil {
		if g := d.mapping(x); g != nil {
			c.Reputation = d.block(ReputationSpec, x, x.Path(), g)
		}
	}
	return c
}

// segment reads a segment: its fixed fields, its kind's parameters inline,
// and one model per trait the kind lists, inline too.
// @spec-link [[rule_segment_traits_are_models]]
func (d *decoder) segment(n *Node) Segment {
	var s Segment
	all := d.mapping(n)
	if all == nil {
		return s
	}
	fixed := []string{"id", "kind", "label", "active"}
	d.require(n, all, "id", "kind", "label")
	if x := all["id"]; x != nil {
		s.ID = d.value(x, pID).Text
	}
	d.textField(all["label"], &s.Label)
	s.Active = true
	if x := all["active"]; x != nil {
		if x.Kind != ScalarNode || rawKind(x) != registry.RawBool {
			d.addAt(x, CodeWrongType, "expected true or false, found "+describe(x))
		} else {
			s.Active = strings.EqualFold(x.Value, "true") // true, True, TRUE
		}
	}
	kindNode := all["kind"]
	if kindNode == nil {
		return s
	}
	kind, ok := lookup(d, kindNode, d.reg.SegmentKinds, CodeUnknownKind)
	if !ok {
		return s
	}
	s.Kind = kind.Name
	rules := kind.Impl.Traits()
	known := slices.Clone(fixed)
	for _, p := range kind.Params {
		known = append(known, p.Name)
	}
	for _, r := range rules {
		known = append(known, r.Trait)
	}
	params := map[string]*Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch {
		case !slices.Contains(known, k.Value):
			u := &registry.UnknownError{What: "field", Name: k.Value, Known: sortedCopy(known)}
			d.addAt(v, CodeUnknownField, u.Error())
		case slices.ContainsFunc(kind.Params, func(p registry.Param) bool { return p.Name == k.Value }):
			params[k.Value] = v
		}
	}
	s.Params = d.block(kind.Params, n, n.Path(), params)
	s.Traits = []Trait{}
	for _, trait := range registry.Traits {
		i := slices.IndexFunc(rules, func(r registry.TraitRule) bool { return r.Trait == trait })
		if i < 0 {
			continue
		}
		rule, x := rules[i], all[trait]
		switch {
		case x != nil:
			if t, ok := d.trait(kind.Name, trait, x); ok {
				s.Traits = append(s.Traits, t)
			}
		case rule.Required:
			d.add(join(n.Path(), trait), n.Line, n.Column, CodeMissingField, fmt.Sprintf("missing required trait %q", trait))
		case rule.Default != "":
			m, err := d.reg.TraitModel(kind.Name, trait, rule.Default)
			if err != nil {
				d.add(join(n.Path(), trait), n.Line, n.Column, CodeUnknownModel, err.Error())
				continue
			}
			s.Traits = append(s.Traits, Trait{Trait: trait, Model: m.Name, Params: d.block(m.Params, n, join(n.Path(), trait), nil)})
		}
	}
	return s
}

// trait reads a segment trait: its model, and the model's parameters inline.
// @spec-link [[rule_segment_traits_are_models]]
func (d *decoder) trait(kind, trait string, n *Node) (Trait, bool) {
	all := d.mapping(n)
	if all == nil {
		return Trait{}, false
	}
	d.require(n, all, "model")
	x := all["model"]
	if x == nil {
		return Trait{}, false
	}
	name, ok := d.text(x)
	if !ok {
		return Trait{}, false
	}
	m, err := d.reg.TraitModel(kind, trait, name)
	if err != nil {
		d.addAt(x, CodeUnknownModel, err.Error())
		return Trait{}, false
	}
	known := []string{"model"}
	for _, p := range m.Params {
		known = append(known, p.Name)
	}
	params := map[string]*Node{}
	for k, v := range d.mapping(n, known...) {
		if k != "model" {
			params[k] = v
		}
	}
	return Trait{Trait: trait, Model: m.Name, Params: d.block(m.Params, n, n.Path(), params)}, true
}

func (d *decoder) economy(n *Node) Economy {
	e := Economy{}
	f := d.mapping(n, "starting_cash", "overdraft", "recurring_expenses")
	if f == nil {
		return e
	}
	d.require(n, f, "starting_cash", "recurring_expenses")
	if x := f["starting_cash"]; x != nil {
		e.StartingCash = d.value(x, pCash).Money
	}
	if x := f["overdraft"]; x != nil {
		e.Overdraft = d.value(x, pOverdraft).Money
	} else {
		e.Overdraft, _ = money.Parse(pOverdraft.Default, 0, 0)
	}
	if x := f["recurring_expenses"]; x != nil {
		e.RecurringExpenses = []Expense{}
		for _, item := range d.list(x) {
			var ex Expense
			ex.Due = pDue.Default
			if g := d.mapping(item, "id", "label", "amount", "due"); g != nil {
				d.require(item, g, "id", "label", "amount")
				if y := g["id"]; y != nil {
					ex.ID = d.value(y, pID).Text
				}
				d.textField(g["label"], &ex.Label)
				if y := g["amount"]; y != nil {
					ex.Amount = d.value(y, pAmount).Money
				}
				if y := g["due"]; y != nil {
					ex.Due = d.value(y, pDue).Text
				}
			}
			e.RecurringExpenses = append(e.RecurringExpenses, ex)
		}
	}
	return e
}

func (d *decoder) availability(n *Node) Availability {
	a := Availability{}
	f := d.mapping(n, "actions", "sizes")
	if f == nil {
		return a
	}
	d.require(n, f, "actions", "sizes")
	if x := f["actions"]; x != nil {
		a.Actions = []string{}
		for _, item := range d.list(x) {
			if e, ok := lookup(d, item, d.reg.Actions, CodeUnknownAction); ok {
				a.Actions = append(a.Actions, e.Name)
			}
		}
	}
	if x := f["sizes"]; x != nil {
		a.Sizes = []BoxSizes{}
		for box, list := range d.mapping(x) {
			bs := BoxSizes{Box: box, Sizes: []string{}}
			if _, errs := pRef.CheckValue(registry.Raw{Kind: registry.RawString, Text: box}); errs != nil {
				d.addAt(list, CodeBadValue, fmt.Sprintf("%q is not a box id", box))
			}
			for _, item := range d.list(list) {
				bs.Sizes = append(bs.Sizes, d.ref(item))
			}
			a.Sizes = append(a.Sizes, bs)
		}
		slices.SortFunc(a.Sizes, func(p, q BoxSizes) int { return strings.Compare(p.Box, q.Box) })
	}
	return a
}

func (d *decoder) objective(n *Node) Objective { return d.objectiveDef(n, false) }

// objectiveDef reads an objective; relative, as an offer effect's, its on
// and during may be offsets from the acceptance ("+30d").
func (d *decoder) objectiveDef(n *Node, relative bool) Objective {
	var o Objective
	f := d.mapping(n, "kind", "params")
	if f == nil {
		return o
	}
	d.require(n, f, "kind")
	if x := f["kind"]; x != nil {
		if e, ok := lookup(d, x, d.reg.Objectives, CodeUnknownKind); ok {
			o.Kind = e.Name
			spec := registry.ObjectiveParams(e)
			if relative {
				spec = registry.RelativeObjectiveParams(e)
			}
			o.Params = d.params(spec, n, f["params"])
		}
	}
	return o
}

func (d *decoder) event(n *Node) Event {
	var e Event
	f := d.mapping(n, "id", "kind", "target", "timing", "params", "expect")
	if f == nil {
		return e
	}
	d.require(n, f, "id", "kind", "timing", "expect")
	if x := f["id"]; x != nil {
		e.ID = d.value(x, pID).Text
	}
	if x := f["kind"]; x != nil {
		if k, ok := lookup(d, x, d.reg.EventKinds, CodeUnknownKind); ok {
			e.Kind = k.Name
			e.Params = d.params(k.Params, n, f["params"])
		}
	}
	e.Target = d.eventTarget(f["target"])
	if x := f["timing"]; x != nil {
		e.Timing = d.timing(x)
	}
	if x := f["expect"]; x != nil {
		e.Expect = d.value(x, expectParam(d.reg)).Text
	}
	return e
}

// timings are the event timings the format has a shape for.
var timings = []string{TimingAt, TimingWindow, TimingBackground, TimingWhen}

// timing reads an event's timing: one key, naming an event timing, and its
// value: an instant for at, a from and a to for window.
func (d *decoder) timing(n *Node) Timing {
	var t Timing
	f := d.mapping(n)
	if f == nil {
		return t
	}
	// delay goes beside when, 0 when absent
	if delay := f[TimingDelay]; delay != nil {
		delete(f, TimingDelay)
		t.Delay = d.value(delay, pDelay).Duration
		if _, when := f[TimingWhen]; !when {
			d.addAt(delay, CodeBadValue, "delay goes with a when timing only")
		}
	}
	if len(f) != 1 {
		if len(f) == 0 {
			d.addAt(n, CodeMissingField, "an event has a timing: "+strings.Join(d.reg.EventTimings.Names(), " or "))
		} else {
			d.addAt(n, CodeBadValue, "an event has one timing")
		}
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Value == TimingDelay {
			continue
		}
		e, err := d.reg.EventTimings.Lookup(k.Value)
		if err == nil && !slices.Contains(timings, e.Name) {
			err = &registry.UnknownError{What: "event timing", Name: k.Value, Known: timings}
		}
		if err != nil {
			d.addAt(v, CodeUnknownTiming, err.Error())
			continue
		}
		t.Kind = e.Name
		switch e.Name {
		case TimingAt:
			t.At = d.value(v, pInstant).Instant
			continue
		case TimingBackground, TimingWhen:
			t.Params = d.params(e.Params, n, v)
			continue
		}
		if g := d.mapping(v, "from", "to"); g != nil {
			d.require(v, g, "from", "to")
			if x := g["from"]; x != nil {
				t.Window.From = d.value(x, pInstant).Instant
			}
			if x := g["to"]; x != nil {
				t.Window.To = d.value(x, pInstant).Instant
			}
		}
	}
	return t
}
