package scenario

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// contractExample is a valid scenario with a contract segment: the
// account-not-in-term fixture with its second account's term started
// before the start.
func contractExample(t *testing.T) []byte {
	t.Helper()
	data := readFile(t, filepath.Join(invalidDir, "account-not-in-term-started.yaml"))
	return bytes.Replace(data, []byte(`started: "2027-01-05T00:00:00Z"`), []byte(`started: "2026-10-15T00:00:00Z"`), 1)
}

func editContract(t *testing.T, old, new string) []byte {
	t.Helper()
	data := contractExample(t)
	if bytes.Count(data, []byte(old)) != 1 {
		t.Fatalf("%q is not in the contract example exactly once", old)
	}
	return bytes.Replace(data, []byte(old), []byte(new), 1)
}

// A contract segment loads with its accounts, a term started before the
// start included, its satisfaction peak_end, its renewal logistic_renewal
// and its signals delayed_signals by default, the last with the kind's own
// defaults in place of the model's. Refused: an account without started,
// 101 accounts in a segment, a churn or an acquisition block.
//
// @test-link [[req_contract_segments]]
// @test-link [[rule_traits_renewal_and_signals]]
func TestContractSegmentLoads(t *testing.T) {
	reg := standIns(t)
	s, err := Load(reg, contractExample(t), Input{})
	if err != nil {
		t.Fatal(err)
	}
	g := s.Customers.Segments[0]
	if g.Kind != "contract" || len(g.Params["accounts"].Blocks) != 2 {
		t.Fatalf("segment %+v", g)
	}
	if a := g.Params["accounts"].Blocks[1]; a["payment_terms_days"].Int != 30 || a["started"].Instant.After(s.Start) {
		t.Errorf("the second account: %+v", a)
	}
	var models []string
	for _, tr := range g.Traits {
		models = append(models, tr.Trait+":"+tr.Model)
	}
	if got := strings.Join(models, " "); got != "activity:weekly_table journey:request_response satisfaction:peak_end renewal:logistic_renewal signals:delayed_signals" {
		t.Errorf("traits %s", got)
	}
	if p := g.Traits[len(g.Traits)-1].Params; p["ticket_delay"].Duration != 10*time.Minute || p["social_delay"].Duration != 5*time.Minute || p["refund_share"].Decimal != 0 {
		t.Errorf("signals %+v, want ticket_delay 10m and refund_share 0 (the kind's), social_delay 5m (the model's)", p)
	}

	one(t, findings(t, reg, editContract(t, `term_months: 12,
           started: "2026-09-01T00:00:00Z", `, `term_months: 12, `), Input{}),
		StageSemantics, CodeMissingField, "customers.segments[0].accounts[0].started")
	one(t, findings(t, reg, editContract(t, "      activity:", "      signals: {model: delayed_signals, refund_share: 0.2}\n      activity:"), Input{}),
		StageSemantics, CodeRefundOnContract, "customers.segments[0].signals.refund_share")

	var many strings.Builder
	for i := range 101 {
		fmt.Fprintf(&many, "        - {id: a%d, label: \"A\", users: 1, contract_value: \"1.00\", term_months: 12, started: \"2026-09-01T00:00:00Z\", invoicing: annual}\n", i)
	}
	data := contractExample(t)
	i, j := bytes.Index(data, []byte("        - {id: crumb")), bytes.Index(data, []byte("      activity:"))
	data = append(append(append([]byte{}, data[:i]...), many.String()...), data[j:]...)
	one(t, findings(t, reg, data, Input{}), StageSchema, CodeOutOfRange, "customers.segments[0].accounts")

	for _, trait := range []string{"churn: {model: linear_hazard}", "acquisition: {model: steady_rate}"} {
		data := editContract(t, `      journey: {model`, "      "+trait+"\n      journey: {model")
		one(t, findings(t, reg, data, Input{}), StageSchema, CodeUnknownField, "customers.segments[0]."+strings.SplitN(trait, ":", 2)[0])
	}
}
