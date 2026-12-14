package session

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/view"
)

// policyGame is the six-box fixture with cloud object storage, a nightly
// policy, and set_policy available.
func policyGame(t *testing.T) *Session {
	t.Helper()
	return newSession(t, "../../testdata/scenarios/valid/gateway-six-boxes/scenario.yaml",
		`    - {id: db-1, for: database`, "    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
		`size: db-1, data: {id: accounts, gb: 2}}`, "size: db-1, data: {id: accounts, gb: 2}}\n    - {id: backups-1, kind: object_storage, label: \"Backups\", size: s3}",
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    backups-1: [s3]",
		"actions: [restart, resize]", "actions: [restart, resize, set_policy, backup, restore]",
		"\ncustomers:\n", "\npolicies:\n  - {id: nightly, what: data.main, kind: full, every: 1d, where: [backups-1], retention: 14d}\n\ncustomers:\n")
}

func params(text string) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		panic(err)
	}
	return m
}

const authSettings = `"what": "data.accounts", "kind": "full", "every": "1d", "where": ["backups-1"], "retention": "7d"`

// A policy is saved, changed and deleted through the actions listing's one
// set_policy entry; a delete with a setting is refused invalid_params on
// params.delete, a creation on an existing id policy_exists on target, the
// policy unchanged; a change of an id with no policy invalid_params on
// target; a second action on one policy in a tick already_pending.
//
// @test-link [[rule_set_policy_action]]
// @test-link [[specification_scenario_policies]]
func TestSetPolicyThroughTheSession(t *testing.T) {
	s := policyGame(t)
	listed, ok := s.Actions(view.Player).Find("set_policy", "anything")
	if !ok || listed.TargetKind != avail.TargetPolicy || listed.Target != "" || listed.Params["create"].Type != "boolean" ||
		len(listed.Params["kind"].Values) != 3 {
		t.Fatalf("the listing's set_policy entry %+v", listed)
	}
	if _, err := s.Act("set_policy", "auth", params(`{"create": true, `+authSettings+`}`)); err != nil {
		t.Fatalf("creation: %v", err)
	}
	if _, err := s.Act("set_policy", "nightly", params(`{"what": "data.main", "kind": "full", "every": "1d", "where": ["backups-1"], "retention": "14d"}`)); err != nil {
		t.Fatalf("re-saving nightly: %v", err)
	}
	before := saved(t, s)
	_, err := s.Act("set_policy", "nightly", params(`{"delete": true}`))
	refused(t, s, before, err, CodeAlreadyPending)
	step(t, s, 1)

	for _, c := range []struct {
		name, target, params, code, path string
	}{
		{"delete with a setting", "auth", `{"delete": true, "kind": "full"}`, CodeInvalidParams, "params.delete"},
		{"creation on an existing id", "nightly", `{"create": true, ` + authSettings + `}`, registry.RefusalPolicyExists, "target"},
		{"change of no policy", "weekly", `{` + authSettings + `}`, CodeInvalidParams, "target"},
		{"a target not an id", "Weekly!", `{"create": true, ` + authSettings + `}`, CodeInvalidParams, "target"},
		{"a malformed flag", "auth", `{"delete": "yes"}`, CodeInvalidParams, "params.delete"},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := saved(t, s)
			_, err := s.Act("set_policy", c.target, params(c.params))
			refused(t, s, before, err, c.code)
			var e *Error
			if !errors.As(err, &e) || e.Path != c.path {
				t.Errorf("refusal %+v; want its path %s", e, c.path)
			}
		})
	}
	if _, err := s.Act("set_policy", "auth", params(`{"what": "data.accounts", "kind": "full", "every": "12h", "where": ["backups-1"], "retention": "3d"}`)); err != nil {
		t.Fatalf("change: %v", err)
	}
	step(t, s, 1)
	if ps := s.g.Policies(); len(ps) != 2 || ps[1].ID != "auth" || ps[1].Settings.Retention.Hours() != 72 {
		t.Fatalf("policies after the change: %+v", ps)
	}
	if _, err := s.Act("set_policy", "nightly", params(`{"delete": true}`)); err != nil {
		t.Fatalf("delete: %v", err)
	}
	step(t, s, 1)
	if ps := s.g.Policies(); len(ps) != 1 || ps[0].ID != "auth" {
		t.Fatalf("policies after the delete: %+v", ps)
	}
}

// A scenario before v0.5's listing does not count set_policy as locked:
// it has no backups to set.
//
// @test-link [[rule_unavailable_actions_absent]]
func TestSetPolicyNotLockedWithoutBackups(t *testing.T) {
	s := newSession(t, "../../scenarios/first-server/scenario.yaml")
	if l := s.Actions(view.Player); l.MoreLocked {
		t.Error("first-server's listing says more actions are locked")
	}
	if l := policyGame(t).Actions(view.Player); l.MoreLocked {
		t.Error("a listing with every action available says more are locked")
	}
}

// A set_policy of a continuous policy with two targets is refused on its
// where setting (MS v0.5 §13.1, D519).
//
// @test-link [[rule_continuous_backup]]
func TestSetPolicyContinuousTakesOneTarget(t *testing.T) {
	s := policyGame(t)
	_, err := s.Act("set_policy", "pitr", params(`{"create": true, "what": "data.main", "kind": "continuous", "where": ["backups-1", "db-auth-1"], "retention": "7d"}`))
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeInvalidParams || e.Path != "params.where" {
		t.Fatalf("a continuous policy with two targets: %v", err)
	}
}

// restore is listed on a box that holds data, its mode an enum, and its
// refusals carry the path the simulation gives them: restore_running and
// box_down on target, an unknown parameter on its own.
//
// @test-link [[rule_restore_button]]
// @test-link [[module_availability]]
func TestRestoreListedOnDataBoxesAndRefusesOnPaths(t *testing.T) {
	s := policyGame(t)
	l := s.Actions(view.Player)
	a, ok := l.Find("restore", "db-main-1")
	if !ok || a.TargetKind != "box" || a.Params["mode"].Type != "enum" || len(a.Params["mode"].Values) != 3 {
		t.Fatalf("restore on the data box: %+v, %v", a, ok)
	}
	if _, ok := l.Find("restore", "app-1"); ok {
		t.Error("restore listed on a box with no data")
	}
	_, err := s.Act("restore", "db-main-1", params(`{"what": "data.main", "policy": "nope", "at": "2027-01-03T00:00:00Z", "from": "backups-1"}`))
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeInvalidParams || e.Path != "params.policy" {
		t.Fatalf("a restore naming no policy: %v", err)
	}
	if l := s.Actions(view.Player); l.MoreLocked {
		t.Error("restore counted as locked")
	}
}

// The estimate of an unsaved policy answers its lines, a projection, without
// moving time, queueing or saving anything; a create changes nothing in it;
// it is refused as set_policy refuses invalid parameters, a delete on
// params.delete, and the policy tool must be listed.
//
// @test-link [[rule_policy_estimate]]
// @test-link [[rule_estimate_reveals_nothing_hidden]]
func TestPolicyEstimateChangesNothing(t *testing.T) {
	s := policyGame(t)
	step(t, s, 10)
	before, tick := saved(t, s), s.Tick()
	e, err := s.PolicyEstimate("", params(`{`+authSettings+`}`))
	if err != nil || !e.Projection || len(e.Targets) != 1 || e.Targets[0].Target != "backups-1" || e.RunGB != 2 {
		t.Fatalf("estimate %+v, %v; want a projection of one target moving 2 GB", e, err)
	}
	withCreate, err := s.PolicyEstimate("", params(`{"create": true, `+authSettings+`}`))
	if err != nil || withCreate.RunGB != e.RunGB || len(withCreate.Targets) != 1 {
		t.Errorf("with create: %+v, %v; want the same estimate", withCreate, err)
	}
	if s.Tick() != tick || string(saved(t, s)) != string(before) {
		t.Error("an estimate moved time or changed the save")
	}
	for _, c := range []struct{ name, target, params, code, path string }{
		{"delete", "", `{"delete": true}`, CodeInvalidParams, "params.delete"},
		{"unknown kind", "", `{"what": "data.accounts", "kind": "weekly", "every": "1d", "where": ["backups-1"], "retention": "7d"}`, CodeInvalidParams, "params.kind"},
		{"no target to write", "", `{"what": "data.accounts", "kind": "full", "every": "1d", "retention": "7d"}`, CodeInvalidParams, "params.where"},
		{"a policy that protects nothing", "", `{"what": "data.nowhere", "kind": "full", "every": "1d", "where": ["backups-1"], "retention": "7d"}`, CodeInvalidParams, "params.what"},
		{"a target not an id", "Weekly!", `{` + authSettings + `}`, CodeInvalidParams, "target"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.PolicyEstimate(c.target, params(c.params))
			var e *Error
			if !errors.As(err, &e) || e.Code != c.code || e.Path != c.path {
				t.Errorf("refusal %v; want %s at %s", err, c.code, c.path)
			}
		})
	}
	if s.Tick() != tick || string(saved(t, s)) != string(before) {
		t.Error("a refused estimate changed the game")
	}
	few := newSession(t, "../../testdata/scenarios/valid/few-days/scenario.yaml")
	if _, err := few.PolicyEstimate("", params(`{`+authSettings+`}`)); code(err) != CodeActionUnavailable {
		t.Errorf("a game without the policy tool: %v; want action_unavailable", err)
	}
}

// Cloud object storage has no <box>.cpu or <box>.mem: an alert rule or a
// history request naming one is refused unknown_observable, its disk's share
// is not an observable either (no capacity to fill), and a server's cpu still
// reads.
//
// @test-link [[rule_object_storage_kind]]
func TestObjectStorageHasNoProcessorObservables(t *testing.T) {
	s := policyGame(t)
	for _, name := range []string{"backups-1.cpu", "backups-1.mem"} {
		if _, err := s.CheckCondition(view.Player, name+">80"); code(err) != CodeUnknownObservable {
			t.Errorf("alert on %s: %v; want unknown_observable", name, err)
		}
		if _, err := s.CheckCondition(view.Player, name+"=nodata"); code(err) != CodeUnknownObservable {
			t.Errorf("alert on %s=nodata: %v; want unknown_observable", name, err)
		}
		if _, err := s.History(view.Player, name, s.g.Now(), s.g.Now()); code(err) != CodeUnknownObservable {
			t.Errorf("history of %s: %v; want unknown_observable", name, err)
		}
	}
	if _, err := s.CheckCondition(view.Player, "db-auth-1.cpu>80"); err != nil {
		t.Errorf("a database's cpu: %v", err)
	}
}
