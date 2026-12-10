package content

// @spec-link [[req_simplest_catalogue]]
// @spec-link [[rule_segment_traits_are_models]]
// @spec-link [[module_content]]

import "github.com/kluthen/arch_gm/internal/registry"

// modelRequestResponse is the v0.1 journey model's name.
const modelRequestResponse = "request_response"

// requestResponse is the journey model `request_response` (MS §7, §11.2):
// data the flow reads. The scenario loader keys its stage 3 checks on the
// names steps[].box, timeout and apdex_t.
type requestResponse struct{}

func (requestResponse) Trait() string { return registry.TraitJourney }

// Journeys reads the one journey, of weight 1.
func (requestResponse) Journeys(p registry.Block) []registry.Journey {
	j := readJourney(p)
	j.Weight = 1
	return []registry.Journey{j}
}

// readJourney reads a journey's request_response parameters, which
// journey_mix's journeys share.
func readJourney(p registry.Block) registry.Journey {
	j := registry.Journey{
		RequestsPerCustomerPerSecond: value(p, "requests_per_customer_per_second", registry.Decimal).Decimal,
		ApdexT:                       value(p, "apdex_t", registry.Duration).Duration,
		Timeout:                      value(p, "timeout", registry.Duration).Duration,
	}
	for _, step := range value(p, "steps", registry.List).Blocks {
		j.Steps = append(j.Steps, registry.JourneyStep{
			Box:   value(step, "box", registry.Identifier).Text,
			CPUms: value(step, "cpu_ms", registry.Decimal).Decimal,
			Calls: value(step, "calls", registry.Integer).Int,
		})
	}
	return j
}

// journeyParams are request_response's parameters, which each of
// journey_mix's journeys takes too.
func journeyParams() registry.Spec {
	return registry.Spec{
		{Name: "requests_per_customer_per_second", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "1000", Required: true,
			Doc: "Requests each active customer sends per second."},
		{Name: "apdex_t", Type: registry.Duration, Unit: "ms", Min: "10ms", Max: "60s", Required: true,
			Doc: "The Apdex threshold T: a response within T satisfies, within 4T is tolerated, later frustrates."},
		{Name: "timeout", Type: registry.Duration, Unit: "ms", Max: "300s", Required: true,
			Doc: "When a waiting request gives up; at least 4 × apdex_t."},
		{Name: "steps", Type: registry.List, MinItems: 1, Required: true,
			Doc: "The boxes a request goes through, in order.",
			Fields: registry.Spec{
				{Name: "box", Type: registry.Identifier, Required: true, Doc: "The box this step calls."},
				{Name: "cpu_ms", Type: registry.Decimal, Unit: "ms", Min: "0.01", Max: "60000", Required: true,
					Doc: "CPU time one call takes on the box."},
				{Name: "calls", Type: registry.Integer, Unit: "calls", Min: "0", Max: "1000", Default: "1",
					Doc: "Calls to the box per request."},
			}},
	}
}

func requestResponseEntry() registry.Entry[registry.TraitModel] {
	return registry.Entry[registry.TraitModel]{
		Name:   modelRequestResponse,
		Params: journeyParams(),
		Impl:   requestResponse{},
		Doc: registry.Doc{
			Summary: "What a customer's request asks of the boxes: a rate per active customer, the CPU each box spends, and how fast is fast enough.",
			Teaches: "A request is as slow as the slowest box it goes through, and its users judge it by Apdex: " +
				"satisfied, tolerating or frustrated, against a threshold set by what they expect.",
			WhenToUse: "A segment of one journey names it: its steps are the server, then optionally the database.",
			TypicalValues: "requests_per_customer_per_second 0.5; apdex_t \"500ms\"; timeout \"30s\"; " +
				"steps [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}].",
			PlayerSees: "Nothing directly: its load shows in the boxes' cpu and mem, and its response times in whether customers stay.",
		},
	}
}
