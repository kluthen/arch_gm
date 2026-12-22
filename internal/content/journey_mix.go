package content

// @spec-link [[rule_segment_feels_weighted_journeys]]
// @spec-link [[rule_journey_requires_another]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
)

// modelJourneyMix is the journey model of several weighted journeys (MS
// v0.3 §6.2).
const modelJourneyMix = "journey_mix"

// The journey_mix parameters the scenario loader keys its stage 3 checks
// on, beside request_response's own in each journey.
const (
	paramJourneys  = "journeys"
	paramJourneyID = "id"
	paramRequires  = "requires"
)

// journeyMix is the journey model `journey_mix`: journeys up to the
// scenario's cap per segment, each with request_response's parameters, an
// id, a label, a weight and the journey it requires, if any.
type journeyMix struct{}

// @spec-link [[rule_segment_traits_are_models]]
func (journeyMix) Trait() string { return registry.TraitJourney }

// Journeys reads the journeys, in file order, each one's requires resolved
// to the index of the journey it names.
// @spec-link [[specification_scenario_journey_requires]]
func (journeyMix) Journeys(p registry.Block) []registry.Journey {
	var out []registry.Journey
	blocks := value(p, paramJourneys, registry.List).Blocks
	for _, b := range blocks {
		j := readJourney(b)
		j.ID = value(b, paramJourneyID, registry.Identifier).Text
		j.Label = value(b, "label", registry.Text).Text
		j.Weight = value(b, "weight", registry.Decimal).Decimal
		out = append(out, j)
	}
	for i, b := range blocks {
		if r, ok := b[paramRequires]; ok {
			out[i].Requires = slices.IndexFunc(out, func(j registry.Journey) bool { return j.ID == r.Text })
		}
	}
	return out
}

// @spec-link [[rule_journey_mix_model]]
// @spec-link [[module_content]]
// @spec-link [[specification_scenario_journey_requires]]
func journeyMixEntry() registry.Entry[registry.TraitModel] {
	fields := append(registry.Spec{
		{Name: paramJourneyID, Type: registry.Identifier, Required: true,
			Doc: "The journey's id, unique in its segment; its observables are <segment>.<id>.*."},
		{Name: "label", Type: registry.Text, Required: true, Doc: "The journey's name: the endpoint or operation it is."},
		{Name: "weight", Type: registry.Decimal, Min: "0.1", Max: "100", Default: "1",
			Doc: "How much the journey matters to the customer, whatever its share of requests."},
	}, journeyParams()...)
	fields = append(fields, registry.Param{Name: paramRequires, Type: registry.Identifier,
		Doc: "The id of the journey of the same segment that must succeed first (a login); its blocked requests count as failed."})
	return registry.Entry[registry.TraitModel]{
		Name: modelJourneyMix,
		Params: registry.Spec{
			{Name: paramJourneys, Type: registry.List, MinItems: 1, Required: true,
				Doc: "The segment's journeys, each one endpoint of the service.", Fields: fields},
		},
		Impl: journeyMix{},
		Doc: registry.Doc{
			Summary: "Several journeys, each one endpoint of the service with its own rate, cost at each box, " +
				"Apdex threshold and timeout, and a weight saying how much it matters to the customer.",
			Teaches: "Every journey meets the others in the same boxes: a rare, heavy operation can be most of a box's " +
				"load and makes cheap requests wait behind it. Customers feel each minute through the journeys they " +
				"care about, weighted by how much each matters, not by how many requests each makes.",
			WhenToUse: "A segment that uses the service through several operations, such as browsing and a month-end " +
				"export; the read/write ratio is written as journeys, a write journey costing more at the database.",
			TypicalValues: "journeys [{id: browse, label: \"Browse invoices\", weight: 1, requests_per_customer_per_second: 0.4, " +
				"apdex_t: \"300ms\", timeout: \"10s\", steps: [{box: app, cpu_ms: 20}, {box: db, cpu_ms: 2, calls: 2}]}, " +
				"{id: export, label: \"Month-end export\", weight: 3, requests_per_customer_per_second: 0.005, " +
				"apdex_t: \"5s\", timeout: \"60s\", steps: [{box: app, cpu_ms: 400}, {box: db, cpu_ms: 150, calls: 4}]}].",
			PlayerSees: "Nothing directly: the journeys' load shows in the boxes' cpu and mem, and their service in whether customers stay.",
		},
	}
}
