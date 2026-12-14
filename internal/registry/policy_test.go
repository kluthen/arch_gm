package registry

import (
	"reflect"
	"testing"
	"time"
)

// A policy block read back: its settings typed, method image and at 00:00
// by default; a time of day HH:MM read as its seconds, anything else as
// −1.
//
// @test-link [[specification_scenario_policies]]
func TestReadPolicy(t *testing.T) {
	raw := func(s string) Raw { return Raw{Kind: RawString, Text: s} }
	b, errs := PolicyFields().Check(Raw{Kind: RawBlock, Fields: map[string]Raw{
		PolicyWhat: raw("data.main"), PolicyKind: raw(PolicyFull), PolicyEvery: raw("1d"),
		PolicyWhere:     {Kind: RawList, Items: []Raw{raw("backups-1"), raw("removable.db")}},
		PolicyRetention: raw("14d"), PolicyThrottle: {Kind: RawNumber, Text: "50"}, PolicyCarryTo: raw("home"),
	}})
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	want := PolicySettings{What: "data.main", Kind: PolicyFull, Method: MethodImage, Every: 24 * time.Hour,
		Where: []string{"backups-1", "removable.db"}, Retention: 14 * 24 * time.Hour, ThrottleMBs: 50, CarryTo: "home"}
	if got := ReadPolicy(b); !reflect.DeepEqual(got, want) {
		t.Errorf("settings %+v, want %+v", got, want)
	}
	for text, want := range map[string]int64{"": 0, "00:00": 0, "02:30": 9000, "23:59": 86340,
		"24:00": -1, "2:30": -1, "02:60": -1, "+1:30": -1, "ab:cd": -1, "0230": -1} {
		b[PolicyAt] = Value{Type: Text, Text: text}
		if got := ReadPolicy(b).At; got != want {
			t.Errorf("at %q read as %d, want %d", text, got, want)
		}
	}
}

// A reference splits at its prefix; one with no known prefix or no id does
// not.
func TestSplitRef(t *testing.T) {
	for _, c := range []struct {
		text, prefix, id string
		ok               bool
	}{
		{"data.main", WhatData, "main", true},
		{"image.db", WhatImage, "db", true},
		{"copies.nightly", WhatCopies, "nightly", true},
		{"data.", "", "", false},
		{"main", "", "", false},
	} {
		p, id, ok := SplitRef(c.text, WhatData, WhatImage, WhatCopies)
		if p != c.prefix || id != c.id || ok != c.ok {
			t.Errorf("%q: %q %q %v", c.text, p, id, ok)
		}
	}
}

// A boolean parameter takes true or false, nothing else.
func TestBooleanParameter(t *testing.T) {
	p := Param{Name: "create", Type: Boolean}
	for text, want := range map[string]bool{"true": true, "false": false} {
		v, errs := p.CheckValue(Raw{Kind: RawBool, Text: text})
		if len(errs) > 0 || v.Type != Boolean || v.Bool != want {
			t.Errorf("%s: %+v %v", text, v, errs)
		}
	}
	if _, errs := p.CheckValue(Raw{Kind: RawString, Text: "yes"}); len(errs) == 0 {
		t.Error(`"yes" taken as a boolean`)
	}
	if Boolean.String() != "boolean" {
		t.Errorf("its name %q", Boolean.String())
	}
}

// A policy as the scenario writes it: its id first, its settings, its
// starting copies last.
func TestPolicyItemFields(t *testing.T) {
	s := PolicyItemFields()
	if s[0].Name != PolicyID || s[len(s)-1].Name != PolicyCopies || len(s) != len(PolicyFields())+2 {
		t.Errorf("fields %v", s)
	}
}
