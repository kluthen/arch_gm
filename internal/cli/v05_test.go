package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/view"
)

// The state's text prints each lane's source, name and route, not
// monitored and with no number, the third parties, a box's disk capacity
// and its data by name; the listing's, a resize's disk in use and the
// sizes too small for it.
//
// @test-link [[specification_v05_view_documents]]
// @test-link [[rule_resize_offer_shows_disk_usage]]
func TestMoreBoxesText(t *testing.T) {
	disk, capacity := int64(50), int64(100)
	d := view.Document{
		Boxes: []view.Box{{ID: "db-main-1", Kind: "database", Size: view.Size{ID: "db-2"},
			Metrics: map[string]*int64{"disk": &disk}, CapacityGB: &capacity,
			Data: []view.BoxData{{ID: "orders", Name: "data.orders"}}}},
		ThirdParties: []view.ThirdParty{{ID: "payment-provider", Label: "Payment provider"}},
		Lanes: []view.Lane{
			{Source: view.LaneSource{Kind: "segment", ID: "bakeries", Label: "Bakeries"}, Journey: "login", Label: "Log in",
				Route: []view.RouteCall{{Step: "gw", Box: "gw", From: "bakeries"}, {Step: "db", Box: "db", From: "gw", Depth: 1}}},
			{Source: view.LaneSource{Kind: "internal", ID: "export", Label: "Nightly export"}, Workload: "export", Label: "Nightly export",
				Route: []view.RouteCall{{Step: "svc", Box: "svc"}, {Step: "nas", Box: "nas", From: "svc", Depth: 1}}},
		},
	}
	var b bytes.Buffer
	writeState(&b, localTimes{}, d)
	for _, want := range []string{
		"box db-main-1 (database, db-2): disk 50 of 100 GB; holds data.orders\n",
		"third party payment-provider: Payment provider\n",
		"lane segment bakeries login (Log in): bakeries>gw, gw>db; not monitored\n",
		"lane internal export (Nightly export): svc, svc>nas; not monitored\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the state's text lacks %q:\n%s", want, b.String())
		}
	}

	used, pct := 50.0, int64(50)
	b.Reset()
	writeActions(&b, avail.Listing{Actions: []avail.ListedAction{{
		Kind: "resize", Target: "db-main-1", Label: "Resize Main database",
		Params:    map[string]avail.ParamChoice{"size": {Type: "enum", Values: []avail.Option{{ID: "db-1", DiskGB: 40, TooSmall: true}, {ID: "db-3", DiskGB: 200}}}},
		DiskInUse: &avail.DiskInUse{Percent: &pct, UsedGB: &used, DiskGB: 100},
	}}})
	want := "resize db-main-1: Resize Main database; size: db-1 (too small for the disk in use, 40 GB disk), db-3 (200 GB disk); " +
		"disk in use: 50 GB of 100 GB (50%)\n"
	if !strings.Contains(b.String(), want) {
		t.Errorf("the listing's text:\n%s\nwant %q", b.String(), want)
	}
}
