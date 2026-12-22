package registry

// @spec-link [[req_generated_references]]
// @spec-link [[module_registry]]

import (
	"fmt"
	"slices"
	"strings"
)

// CatalogSection is one registry's part of the game master's catalogue: its
// entries in registration order.
type CatalogSection struct {
	Title   string         `json:"title"`
	Entries []CatalogEntry `json:"entries"`
}

// CatalogEntry is one registry entry as the catalogue gives it: its name,
// its five documentation fields and its parameters.
type CatalogEntry struct {
	Name          string         `json:"name"`
	Summary       string         `json:"summary"`
	Teaches       string         `json:"teaches"`
	WhenToUse     string         `json:"when_to_use"`
	TypicalValues string         `json:"typical_values"`
	PlayerSees    string         `json:"player_sees"`
	Params        []CatalogParam `json:"params"`
	// TraitDefaults are a segment kind's own defaults for its trait models'
	// parameters, each beside the model's (MS v0.3 §7.5).
	TraitDefaults []CatalogTraitDefault `json:"trait_defaults,omitempty"`
}

// CatalogTraitDefault is one of a segment kind's defaults for a trait
// model's parameter, with the model's own default it overrides.
type CatalogTraitDefault struct {
	Trait        string `json:"trait"`
	Model        string `json:"model"`
	Param        string `json:"param"`
	Default      string `json:"default"`
	ModelDefault string `json:"model_default"`
}

// CatalogParam is one row of an entry's parameter table. A list of blocks
// is a row, then one row per field, named <list>[].<field>.
type CatalogParam struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Unit     string `json:"unit,omitempty"`
	Range    string `json:"range,omitempty"`
	Default  string `json:"default,omitempty"`
	Required bool   `json:"required"`
	Doc      string `json:"doc"`
}

// Catalog is the game master's catalogue: one section per registry, in the
// set's order.
// @spec-link [[specification_generated_references_layout]]
func (s *Set) Catalog() []CatalogSection {
	return []CatalogSection{
		{"Components", CatalogOf(s.Components)},
		{"Segment kinds", s.segmentKindCatalog()},
		{"Segment trait models", CatalogOf(s.TraitModels)},
		{"Actions", CatalogOf(s.Actions)},
		{"Event kinds", CatalogOf(s.EventKinds)},
		{"Event timings", CatalogOf(s.EventTimings)},
		{"Objectives", catalogObjectives(s.Objectives)},
		{"Sensors", CatalogOf(s.Sensors)},
		{"Notice kinds", CatalogOf(s.NoticeKinds)},
		{"Ledger entry kinds", CatalogOf(s.LedgerEntryKinds)},
		{"Offer effects", CatalogOf(s.Effects)},
		{"Part kinds", CatalogOf(s.PartKinds)},
		{"Array levels", CatalogOf(s.ArrayLevels)},
		{"Site kinds", CatalogOf(s.SiteKinds)},
		{"Supplier kinds", CatalogOf(s.SupplierKinds)},
		{"Workload drivers", CatalogOf(s.WorkloadDrivers)},
	}
}

// CatalogOf gives a registry's entries, in registration order, as the
// catalogue does.
func CatalogOf[T any](r *Registry[T]) []CatalogEntry {
	out := []CatalogEntry{}
	for _, e := range r.Registered() {
		out = append(out, CatalogEntry{
			Name: e.Name, Summary: e.Doc.Summary, Teaches: e.Doc.Teaches, WhenToUse: e.Doc.WhenToUse,
			TypicalValues: e.Doc.TypicalValues, PlayerSees: e.Doc.PlayerSees,
			Params: catalogParams("", e.Params),
		})
	}
	return out
}

// segmentKindCatalog gives the segment kinds as the catalogue does, each
// with its own defaults for its trait models' parameters.
func (s *Set) segmentKindCatalog() []CatalogEntry {
	out := CatalogOf(s.SegmentKinds)
	for i, k := range s.SegmentKinds.Registered() {
		if k.Impl == nil {
			continue
		}
		for _, r := range k.Impl.Traits() {
			for _, d := range r.ParamDefaults {
				own := ""
				if m, err := s.TraitModels.Lookup(d.Model); err == nil {
					if j := slices.IndexFunc(m.Params, func(p Param) bool { return p.Name == d.Param }); j >= 0 {
						own = m.Params[j].Default
					}
				}
				out[i].TraitDefaults = append(out[i].TraitDefaults, CatalogTraitDefault{
					Trait: r.Trait, Model: d.Model, Param: d.Param, Default: d.Default, ModelDefault: own,
				})
			}
		}
	}
	return out
}

// catalogObjectives is the objectives' section: each kind taking on and
// during lists them after its own parameters, with its default.
func catalogObjectives(r *Registry[Objective]) []CatalogEntry {
	out := CatalogOf(r)
	for i, e := range r.Registered() {
		out[i].Params = append(out[i].Params, catalogParams("", e.Impl.Modes().ModeParams())...)
	}
	return out
}

// CatalogParams gives a specification's rows as the catalogue's parameter
// tables do: the hardware references' kinds read a part kind's whole model
// specification through it.
func CatalogParams(spec Spec) []CatalogParam {
	return catalogParams("", spec)
}

func catalogParams(prefix string, spec Spec) []CatalogParam {
	out := []CatalogParam{}
	for _, p := range spec {
		unit := p.Unit
		if unit == "" && p.Elem != nil {
			unit = p.Elem.Unit
		}
		out = append(out, CatalogParam{
			Name: prefix + p.Name, Type: typeText(p), Unit: unit, Range: rangeText(p),
			Default: p.Default, Required: p.Required, Doc: p.Doc,
		})
		if p.Type == List && len(p.Fields) > 0 {
			out = append(out, catalogParams(prefix+p.Name+"[].", p.Fields)...)
		}
		if p.Type == Record {
			out = append(out, catalogParams(prefix+p.Name+".", p.Fields)...)
		}
	}
	return out
}

func typeText(p Param) string {
	switch {
	case p.Type == List && p.Elem != nil:
		return "list of " + p.Elem.Type.String()
	case p.Type == List:
		return "list of blocks"
	}
	return p.Type.String()
}

func rangeText(p Param) string {
	switch p.Type {
	case Enum:
		return "one of: " + strings.Join(p.Values, ", ")
	case EffectList:
		return p.itemRange() + " items, each an offer effect's kind and fields"
	case List:
		items := p.itemRange() + " items"
		if p.Elem != nil {
			if each := rangeText(*p.Elem); each != "" {
				items += ", each " + each
			}
		}
		return items
	}
	switch {
	case p.Min != "" && p.Max != "":
		return p.Min + " to " + p.Max
	case p.Min != "":
		return "at least " + p.Min
	case p.Max != "":
		return "at most " + p.Max
	}
	return ""
}

// CatalogMarkdown renders the catalogue's sections: a level-2 section per
// registry, a level-3 section per entry with its documentation and its
// parameter table.
// @spec-link [[specification_generated_references_layout]]
func CatalogMarkdown(sections []CatalogSection) string {
	var b strings.Builder
	for _, s := range sections {
		fmt.Fprintf(&b, "\n## %s\n", s.Title)
		if len(s.Entries) == 0 {
			b.WriteString("\nNo entry.\n")
		}
		for _, e := range s.Entries {
			fmt.Fprintf(&b, "\n### %s\n\n%s\n\n", e.Name, oneLine(e.Summary))
			fmt.Fprintf(&b, "- **Teaches:** %s\n", oneLine(e.Teaches))
			fmt.Fprintf(&b, "- **When to use:** %s\n", oneLine(e.WhenToUse))
			fmt.Fprintf(&b, "- **Typical values:** %s\n", oneLine(e.TypicalValues))
			fmt.Fprintf(&b, "- **A player sees:** %s\n\n", oneLine(e.PlayerSees))
			b.WriteString(ParamsMarkdown(e.Params))
			b.WriteString(traitDefaultsMarkdown(e.TraitDefaults))
		}
	}
	return b.String()
}

// ParamsMarkdown is a parameter table, or a line saying there is none.
func ParamsMarkdown(params []CatalogParam) string {
	if len(params) == 0 {
		return "Takes no parameter.\n"
	}
	var b strings.Builder
	b.WriteString("| Parameter | Type | Unit | Range | Default | Required | Meaning |\n")
	b.WriteString("|---|---|---|---|---|---|---|\n")
	for _, p := range params {
		required := "no"
		if p.Required {
			required = "yes"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s | %s |\n",
			p.Name, cell(p.Type), cell(p.Unit), cell(p.Range), cell(p.Default), required, cell(p.Doc))
	}
	return b.String()
}

// traitDefaultsMarkdown is a segment kind's table of its own defaults for
// its trait models' parameters, or nothing without any.
func traitDefaultsMarkdown(defaults []CatalogTraitDefault) string {
	if len(defaults) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nThe kind's own defaults for its trait models' parameters, in place of the model's:\n\n")
	b.WriteString("| Trait | Model | Parameter | Default | Model's default |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, d := range defaults {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | %s | %s |\n", d.Trait, d.Model, d.Param, cell(d.Default), cell(d.ModelDefault))
	}
	return b.String()
}

// oneLine joins a text's lines with spaces.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// cell is a text fit for a Markdown table cell.
func cell(text string) string {
	return strings.ReplaceAll(oneLine(text), "|", `\|`)
}
