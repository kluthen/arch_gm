package scenario

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"
)

// A recurring expense's due defaults to first_of_month and is written in
// the canonical form only when it is last_working_day, so a scenario
// written before due existed keeps its canonical bytes and its hash; one
// with payroll has day-level cash, and its canonical form loads back to it.
//
// @test-link [[rule_payroll_last_working_day]]
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_daily_batch_queue_entry]]
func TestExpenseDue(t *testing.T) {
	reg := standIns(t)
	data, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	plain := mustLoad(t, reg, data, Input{})
	if due := plain.Economy.RecurringExpenses[0].Due; due != DueFirstOfMonth || plain.DayLevelCash() {
		t.Fatalf("an expense without due: due %q, day-level cash %v", due, plain.DayLevelCash())
	}
	c := canonical(t, reg, plain)
	if bytes.Contains(c, []byte(`"due"`)) {
		t.Errorf("the default due is written in the canonical form: %s", c)
	}

	line := `    - {id: tools, label: "Domain, e-mail, accounting", amount: "40.00"}`
	written := mustLoad(t, reg, []byte(strings.Replace(string(data), line, strings.TrimSuffix(line, "}")+", due: first_of_month}", 1)), Input{})
	if got := canonical(t, reg, written); !bytes.Equal(got, c) {
		t.Errorf("due: first_of_month written out changes the canonical form:\n%s\n%s", got, c)
	}

	payroll := strings.Replace(string(data), line,
		line+"\n"+`    - {id: salaries, label: "Salaries", amount: "4000.00", due: last_working_day}`, 1)
	s := mustLoad(t, reg, []byte(payroll), Input{})
	if due := s.Economy.RecurringExpenses[1].Due; due != DueLastWorkingDay || !s.DayLevelCash() {
		t.Fatalf("a payroll line: due %q, day-level cash %v", due, s.DayLevelCash())
	}
	pc := canonical(t, reg, s)
	if !bytes.Contains(pc, []byte(`"amount":"4000.00","due":"last_working_day"}`)) {
		t.Errorf("the payroll line's canonical form: %s", pc)
	}
	if back := mustLoad(t, reg, pc, Input{JSON: true}); !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back.Economy, s.Economy)
	}

	bad := strings.Replace(string(data), line, strings.TrimSuffix(line, "}")+", due: fortnightly}", 1)
	if _, err := Load(reg, []byte(bad), Input{}); err == nil {
		t.Error("an unknown due loaded")
	}
}
