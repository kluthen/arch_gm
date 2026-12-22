package durability

import (
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// A record naming no mode or no phase fails loud, naming the field, and one
// naming both keeps the hidden state's other fields.
//
// @test-link [[specification_sim_restore_state]]
func TestRestoreRecStateFailsLoudOnAnUnnamedModeOrPhase(t *testing.T) {
	for _, c := range []struct {
		rec  RestoreRec
		want string
	}{
		{RestoreRec{Phase: "start"}, "RestoreRec.Mode"},
		{RestoreRec{Mode: registry.ModeFull}, "RestoreRec.Phase"},
		{RestoreRec{Mode: "sideways", Phase: "start"}, "RestoreRec.Mode"},
	} {
		func() {
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, c.want) {
					t.Errorf("record %+v: panic %q, want one naming %s", c.rec, got, c.want)
				}
			}()
			c.rec.state()
		}()
	}
	s := RestoreRec{Mode: registry.ModePartial, Phase: "copy", Box: 3}.state()
	if s.mode != restorePartial || s.stage.phase != restorePhase(2) || s.box != 3 {
		t.Errorf("state = %+v", s)
	}
}
