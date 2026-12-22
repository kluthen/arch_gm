package httpapi

import (
	"errors"
	"io/fs"
	"net/http"
	"time"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/view"
)

// ScenariosDocument is GET /v1/scenarios: the scenarios a player can
// start, in id order.
type ScenariosDocument struct {
	API       int             `json:"api"`
	Scenarios []ScenarioEntry `json:"scenarios"`
}

// ScenarioEntry is a scenario as a player may know it before starting it,
// and nothing else of it: no event, no game master's notes, no seed.
// @spec-link [[rule_scenarios_listing]]
type ScenarioEntry struct {
	ID         string               `json:"id"`
	Title      string               `json:"title"`
	Start      string               `json:"start"`
	End        string               `json:"end"`
	Currency   string               `json:"currency"`
	Briefing   string               `json:"briefing"`
	Objectives []view.ObjectiveSpec `json:"objectives"`
	// v0.3's (MS v0.3 §11.1 item 1): the segments active at the start and
	// the accounts present then.
	Segments []view.ListedSegment `json:"segments"`
	Accounts []view.ListedAccount `json:"accounts"`
	// v0.4's (MS v0.4 §12.3 item 17), only with a hardware block: its
	// sites, and the site the player starts on, null for elsewhere.
	Sites    []view.ListedSite `json:"sites,omitempty"`
	PlayerAt **string          `json:"player_at,omitempty"`
}

// ScenarioEntryOf is scenario sc as the scenarios listing gives it.
// @spec-link [[rule_scenarios_listing]]
// @spec-link [[specification_v03_view_documents]]
// @spec-link [[specification_v04_view_documents]]
func ScenarioEntryOf(sc *scenario.Scenario) ScenarioEntry {
	segments, accounts := view.ScenarioSegments(sc)
	e := ScenarioEntry{ID: sc.ID, Title: sc.Title, Start: sc.Start.UTC().Format(time.RFC3339),
		End: sc.End.UTC().Format(time.RFC3339), Currency: sc.Currency, Briefing: sc.Briefing,
		Objectives: view.ScenarioObjectives(sc), Segments: segments, Accounts: accounts}
	if sites, at, ok := view.ScenarioSites(sc); ok {
		e.Sites, e.PlayerAt = sites, &at
	}
	return e
}

// scenarios answers the scenarios that load under the scenarios root, a
// playtest server's own only; each that does not load is logged with its
// error.
// @spec-link [[api_http_server]]
// @spec-link [[rule_scenarios_listing]]
// @spec-link [[rule_playtest_mode_server]]
func (s *Server) scenarios(w http.ResponseWriter, r *http.Request) error {
	var ids []string
	if s.cfg.Playtest != "" {
		ids = []string{s.cfg.Playtest}
	}
	loaded, broken, err := s.cfg.Driver.Scenarios(ids...)
	if errors.Is(err, fs.ErrNotExist) {
		s.cfg.Logf("httpapi: the scenarios root: %v", err)
	} else if err != nil {
		return err
	}
	for _, b := range broken {
		s.cfg.Logf("httpapi: scenario %s does not load: %v", b.ID, b.Err)
	}
	d := ScenariosDocument{API: API, Scenarios: []ScenarioEntry{}}
	for _, sc := range loaded {
		d.Scenarios = append(d.Scenarios, ScenarioEntryOf(sc))
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}
