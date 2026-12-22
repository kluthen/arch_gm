package view

// @spec-link [[rule_customer_count_objective_is_a_floor]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// ObjectiveSpec is one objective of a scenario as a player may know it
// before any game: the state document's objective without its status.
type ObjectiveSpec struct {
	Index  int            `json:"index"`
	Kind   string         `json:"kind"`
	Params map[string]any `json:"params"`
	Mode
	Count
	Names
}

// ScenarioObjectives are scenario sc's objectives in file order, indexed
// from 0, their parameters written as the state document writes them,
// each with its mode and its names as the state shows them.
// @spec-link [[specification_v03_view_documents]]
func ScenarioObjectives(sc *scenario.Scenario) []ObjectiveSpec {
	out := make([]ObjectiveSpec, 0, len(sc.Objectives))
	for i, o := range sc.Objectives {
		out = append(out, ObjectiveSpec{Index: i, Kind: o.Kind, Params: params(o.Params), Mode: scenarioMode(o),
			Count: countOf(o.Kind, o.Params, sc), Names: namesOf(o.Kind, o.Params, sc)})
	}
	return out
}

// scenarioMode is a scenario objective's mode as modeOf gives it, read from
// its resolved mode: a mode written in the file as written.
// @spec-link [[specification_v03_view_documents]]
func scenarioMode(o scenario.Objective) Mode {
	if on, ok := o.Params[registry.ParamOn]; ok {
		return Mode{On: registry.InstantText(on.Instant)}
	}
	switch m := o.Mode; m.Mode {
	case registry.ModeOn:
		return Mode{On: registry.InstantText(m.On)}
	case registry.ModeDuring:
		return Mode{During: &Period{From: registry.InstantText(m.From), To: registry.InstantText(m.To)}}
	default:
		return Mode{Judged: m.Mode.String()}
	}
}

// ListedSegment is a segment active at the start, as the scenarios listing
// names it.
type ListedSegment struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Kind      string `json:"kind"`
	UTCOffset string `json:"utc_offset"`
	// CustomersStart is its customers at the start, its accounts for a
	// contract segment (MS §12.3 item 19).
	CustomersStart int64 `json:"customers_start"`
}

// ListedAccount is an account present at the start, as the scenarios
// listing names it.
type ListedAccount struct {
	Segment string `json:"segment"`
	ID      string `json:"id"`
	Label   string `json:"label"`
}

// ListedSite is a site as the scenarios listing names it: what going there
// takes and who else may act there.
type ListedSite struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Kind        string `json:"kind"`
	Travel      Travel `json:"travel"`
	RemoteHands *Cost  `json:"remote_hands"`
	Contractor  *Cost  `json:"contractor"`
}

// ScenarioSites are scenario sc's sites in file order and the site the
// player starts on (nil for elsewhere), so a briefing names the places the
// game happens before a game exists; false without a hardware block.
// @spec-link [[rule_scenarios_listing]]
// @spec-link [[specification_v04_view_documents]]
func ScenarioSites(sc *scenario.Scenario) ([]ListedSite, *string, bool) {
	if sc.Hardware == nil {
		return nil, nil, false
	}
	sites := []ListedSite{}
	for _, st := range sc.Hardware.Sites {
		sites = append(sites, ListedSite{ID: st.ID, Label: st.Label, Kind: st.Kind,
			Travel:      Travel{Time: int64(st.Travel.Time / time.Second), Cost: st.Travel.Cost.Display()},
			RemoteHands: costOf(st.RemoteHands), Contractor: costOf(st.Contractor)})
	}
	if sc.Hardware.PlayerAt == scenario.PlayerElsewhere {
		return sites, nil, true
	}
	at := sc.Hardware.PlayerAt
	return sites, &at, true
}

// ScenarioSegments are scenario sc's segments active at the start, in file
// order, and their accounts (MS v0.3 §11.1 item 1), so a briefing names
// the segments and the accounts its objectives name before a game exists.
// @spec-link [[rule_scenarios_listing]]
// @spec-link [[rule_segment_customers_at_start_shown]]
func ScenarioSegments(sc *scenario.Scenario) ([]ListedSegment, []ListedAccount) {
	segments, accounts := []ListedSegment{}, []ListedAccount{}
	for _, s := range sc.Customers.Segments {
		if !s.Active {
			continue
		}
		segments = append(segments, ListedSegment{
			ID: s.ID, Label: s.Label, Kind: s.Kind, UTCOffset: registry.FormatUTCOffset(s.Params["utc_offset"].UTCOffset),
			CustomersStart: sc.StartingCustomers(s.ID),
		})
		for _, a := range s.Params["accounts"].Blocks {
			accounts = append(accounts, ListedAccount{Segment: s.ID, ID: a["id"].Text, Label: a["label"].Text})
		}
	}
	return segments, accounts
}
