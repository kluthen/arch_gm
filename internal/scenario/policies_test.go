package scenario

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// backupsBox adds cloud object storage to the six-box fixture.
var backupsBox = []string{
	`    - {id: db-1, for: database`,
	"    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
	`    - {id: db-auth-1,     kind: database, label: "Auth database", size: db-1, data: {id: accounts, gb: 2}}`,
	`    - {id: db-auth-1,     kind: database, label: "Auth database", size: db-1, data: {id: accounts, gb: 2}}
    - {id: backups-1, kind: object_storage, label: "Backups", size: s3}`,
	"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    backups-1: [s3]",
}

// withPolicies is the six-box fixture with cloud object storage, the
// policies given in YAML, and further edits.
func withPolicies(t testing.TB, policies string, edits ...string) []byte {
	t.Helper()
	data := readFile(t, sixBoxes)
	all := append(append([]string{}, backupsBox...), "\ncustomers:\n", "\npolicies:\n"+policies+"\ncustomers:\n")
	for i := 0; i+1 < len(append(all, edits...)); i += 2 {
		e := append(all, edits...)
		if bytes.Count(data, []byte(e[i])) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", e[i])
		}
		data = bytes.Replace(data, []byte(e[i]), []byte(e[i+1]), 1)
	}
	return data
}

// nightly is a policy with every setting given, method and at at their
// defaults; its copy is a day old.
const nightly = `  - id: nightly
    what: data.main
    kind: incremental
    full_every: 7d
    method: image
    every: 1d
    at: "00:00"
    where: [backups-1, db-auth-1]
    retention: 14d
    object_lock: 30d
    throttle_mb_s: 50
    test_every: 7d
    test_into: db-auth-1
    copies:
      - {at: "2027-01-03T00:00:00Z", target: backups-1}
`

// A policy saved with every setting round-trips through the canonical
// JSON; method and at at their default are left out, a dump and a time
// other than midnight written.
//
// @test-link [[specification_scenario_policies]]
// @test-link [[rule_backup_policy]]
func TestPolicyCanonicalRoundTrip(t *testing.T) {
	reg := registered(t)
	s := mustLoad(t, reg, withPolicies(t, nightly+`  - {id: image, what: image.api-gateway-1, kind: full, every: 1d, at: "02:30", where: [backups-1], retention: 7d}
  - {id: dump, what: data.accounts, kind: full, method: dump, every: 12h, where: [db-auth-1], retention: 2d}
`), Input{})
	if len(s.Policies) != 3 || s.Policies[0].ID != "nightly" || len(s.Policies[0].Copies) != 1 {
		t.Fatalf("policies %+v", s.Policies)
	}
	set := s.Policies[0].Settings()
	want := registry.PolicySettings{What: "data.main", Kind: "incremental", FullEvery: 7 * 24 * 3600e9, Method: "image",
		Every: 24 * 3600e9, Where: []string{"backups-1", "db-auth-1"}, Retention: 14 * 24 * 3600e9,
		ObjectLock: 30 * 24 * 3600e9, ThrottleMBs: 50, TestEvery: 7 * 24 * 3600e9, TestInto: "db-auth-1"}
	if !reflect.DeepEqual(set, want) {
		t.Errorf("settings %+v, want %+v", set, want)
	}
	c := canonical(t, reg, s)
	back := mustLoad(t, reg, c, Input{JSON: true})
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s")
	}
	text := string(c)
	for _, w := range []string{
		`"policies":[{"id":"nightly","what":"data.main","kind":"incremental","full_every":"7d","every":"1d","where":["backups-1","db-auth-1"],"retention":"14d","object_lock":"30d","throttle_mb_s":"50","test_every":"7d","test_into":"db-auth-1","copies":[{"at":"2027-01-03T00:00:00Z","target":"backups-1"}]}`,
		`{"id":"image","what":"image.api-gateway-1","kind":"full","every":"1d","at":"02:30","where":["backups-1"],"retention":"7d"}`,
		`"method":"dump"`,
		`],"customers":`,
	} {
		if !strings.Contains(text, w) {
			t.Errorf("the canonical JSON lacks %s:\n%s", w, text)
		}
	}
	if strings.Contains(text, `"image_gb"`) {
		t.Error("a box's default image_gb is written")
	}
}

// image_gb is a server's and a database's, 20 GB by default and left out
// there; another size is written.
//
// @test-link [[rule_what_a_backup_holds]]
func TestImageGBDefault(t *testing.T) {
	reg := registered(t)
	s := mustLoad(t, reg, withPolicies(t, nightly,
		`{id: service-a-1,   kind: server,   label: "Auth service",  size: vm-1}`,
		`{id: service-a-1,   kind: server,   label: "Auth service",  size: vm-1, params: {image_gb: 35}}`), Input{})
	for _, b := range s.Architecture.Boxes {
		v, ok := b.Params[registry.ImageGB]
		switch {
		case b.Kind == "object_storage" && ok:
			t.Errorf("%s has an image", b.ID)
		case b.ID == "service-a-1" && v.Decimal != 35, b.ID != "service-a-1" && b.Kind != "object_storage" && v.Decimal != 20:
			t.Errorf("%s's image_gb %v", b.ID, v.Decimal)
		}
	}
	if !strings.Contains(string(canonical(t, reg, s)), `"max_queue":500,"image_gb":"35"}`) {
		t.Error("an image_gb other than 20 is not written")
	}
}

// Stage 3 refuses a policy the engine could not run, at the setting it
// names.
//
// @test-link [[specification_scenario_policies]]
// @test-link [[rule_policy_kinds]]
// @test-link [[rule_policy_targets]]
// @test-link [[rule_retention_and_lock]]
// @test-link [[rule_dump_or_image_method]]
func TestPolicyRefusals(t *testing.T) {
	reg := registered(t)
	full := func(fields string) string {
		return "  - {id: p, what: data.main, kind: full, every: 1d, where: [backups-1], retention: 7d" + fields + "}\n"
	}
	for _, c := range []struct {
		policies, code, path string
	}{

		{"  - {id: p, what: main, kind: full, every: 1d, where: [backups-1], retention: 7d}\n", CodeBadValue, "policies[0].what"},
		{"  - {id: p, what: data.nope, kind: full, every: 1d, where: [backups-1], retention: 7d}\n", CodeUnknownReference, "policies[0].what"},
		{"  - {id: p, what: image.backups-1, kind: full, every: 1d, where: [backups-1], retention: 7d}\n", CodeBadValue, "policies[0].what"},
		{"  - {id: p, what: copies.p, kind: full, every: 1d, where: [backups-1], retention: 7d}\n", CodeBadValue, "policies[0].what"},
		{"  - {id: p, what: image.db-main-1, kind: incremental, full_every: 7d, every: 1d, where: [backups-1], retention: 7d}\n", CodeBadValue, "policies[0].kind"},
		{"  - {id: p, what: data.main, kind: continuous, where: [backups-1], retention: 7d}\n", CodeBadValue, "policies[0].kind"},
		{"  - {id: p, what: data.main, kind: incremental, every: 1d, where: [backups-1], retention: 7d}\n", CodeMissingField, "policies[0].full_every"},
		{full(", full_every: 7d"), CodeBadValue, "policies[0].full_every"},
		{"  - {id: p, what: image.db-main-1, kind: full, method: dump, every: 1d, where: [backups-1], retention: 7d}\n", CodeBadValue, "policies[0].method"},
		{"  - {id: p, what: data.main, kind: full, where: [backups-1], retention: 7d}\n", CodeMissingField, "policies[0].every"},
		{full(`, at: "24:00"`), CodeBadValue, "policies[0].at"},
		{"  - {id: p, what: data.main, kind: full, every: 1d, where: [backups-1, backups-1], retention: 7d}\n", CodeDuplicateID, "policies[0].where[1]"},
		{`  - {id: base, what: data.main, kind: full, every: 1d, where: [backups-1], retention: 7d}
  - {id: log, what: data.main, kind: continuous, where: [backups-1, db-auth-1], retention: 7d}
`, CodeBadValue, "policies[1].where"},
		{"  - {id: p, what: data.main, kind: full, every: 1d, where: [service-a-1], retention: 7d}\n", CodeBadValue, "policies[0].where[0]"},
		{"  - {id: p, what: data.main, kind: full, every: 1d, where: [removable.db-main-1], retention: 7d}\n", CodeBadValue, "policies[0].where[0]"},
		{"  - {id: p, what: data.main, kind: full, every: 1d, where: [db-auth-1], retention: 7d, object_lock: 30d}\n", CodeBadValue, "policies[0].object_lock"},
		{full(", test_every: 7d"), CodeMissingField, "policies[0].test_into"},
		{full(", test_every: 7d, test_into: api-gateway-1"), CodeBadValue, "policies[0].test_into"},
		{full(", test_every: 7d, test_into: db-main-1"), CodeBadValue, "policies[0].test_into"},
		{full(", carry_to: home"), CodeBadValue, "policies[0].carry_to"},
		{full(", copies: [{at: \"2027-01-04T00:00:00Z\", target: backups-1}]"), CodeInstantOutside, "policies[0].copies[0].at"},
		{full(", copies: [{at: \"2026-12-20T00:00:00Z\", target: backups-1}]"), CodeInstantOutside, "policies[0].copies[0].at"},
		{full(", copies: [{at: \"2027-01-03T00:00:00Z\", target: db-auth-1}]"), CodeUnknownReference, "policies[0].copies[0].target"},
		{full("") + full(""), CodeDuplicateID, "policies[1].id"},
	} {
		t.Run(c.code+" "+c.path, func(t *testing.T) {
			one(t, findings(t, reg, withPolicies(t, c.policies), Input{}), StageSemantics, c.code, c.path)
		})
	}
	var many strings.Builder
	for k := range registry.MaxPolicies + 1 {
		many.WriteString(strings.Replace(full(""), "id: p,", "id: p"+string(rune('a'+k))+",", 1))
	}
	one(t, findings(t, reg, withPolicies(t, many.String()), Input{}), StageSemantics, CodeLimitExceeded, fmt.Sprintf("policies[%d]", registry.MaxPolicies))
}

// A continuous policy is accepted beside a full one on the same data, and
// a copies policy names another.
//
// @test-link [[rule_policy_kinds]]
func TestContinuousAndCopiesPolicies(t *testing.T) {
	reg := registered(t)
	mustLoad(t, reg, withPolicies(t, `  - {id: base, what: data.main, kind: full, every: 1d, where: [backups-1], retention: 7d}
  - {id: log, what: data.main, kind: continuous, where: [backups-1], retention: 7d}
  - {id: second, what: copies.base, kind: full, every: 1d, where: [db-auth-1], retention: 7d}
`), Input{})
}
