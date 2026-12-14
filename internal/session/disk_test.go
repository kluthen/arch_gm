package session

import (
	"errors"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// A resize to a disk smaller than the box's data is refused disk_too_small
// on params.size, naming the box, the size and its disk; a size whose disk
// holds it is accepted.
//
// @test-link [[rule_disk_full_rejects_writes]]
// @test-link [[rule_resize_action]]
func TestResizeBelowTheDataRefused(t *testing.T) {
	s := newSession(t, "../../testdata/scenarios/valid/gateway-six-boxes/scenario.yaml",
		`    - {id: db-1, for: database`, "    - {id: db-small, for: database, vcpu: 2, ram_mb: 4096, disk_gb: 40, price_per_month: \"30.00\"}\n    - {id: db-1, for: database",
		"    db-main-1: [db-1]", "    db-main-1: [db-1, db-small]",
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1, db-small]")
	before := saved(t, s)
	_, err := s.Act("resize", "db-main-1", size("db-small"))
	refused(t, s, before, err, registry.RefusalDiskTooSmall)
	var e *Error
	if !errors.As(err, &e) || e.Path != "params.size" ||
		!strings.Contains(e.Message, `"db-main-1"`) || !strings.Contains(e.Message, `"db-small"`) || !strings.Contains(e.Message, "40 GB") {
		t.Errorf("refusal %+v; want its path params.size and its message naming the box, the size and its 40 GB disk", e)
	}
	if _, err := s.Act("resize", "db-auth-1", size("db-small")); err != nil {
		t.Errorf("a resize whose disk holds the 2 GB of data: %v", err)
	}
}
