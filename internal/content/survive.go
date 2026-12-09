package content

// @spec-link [[rule_objective_survive]]
// @spec-link [[api_registry_entry_interfaces]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// survive is the objective `survive` (MS §11.6).
type survive struct{}

// Due: survive is not dated.
func (survive) Due(_, _ time.Time, _ registry.Block) (int64, bool) { return 0, false }

// CashFloor: survive is judged on bankruptcy, not on a floor of its own.
func (survive) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Judge: failed at bankruptcy, met at the end, pending until then.
func (survive) Judge(c registry.ObjectiveCheck, _ registry.Block) registry.Judgment {
	switch {
	case c.Bankrupt:
		return registry.Failed
	case c.End:
		return registry.Met
	}
	return registry.Pending
}

func surviveEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name:   "survive",
		Params: registry.NoParams,
		Impl:   survive{},
		Doc: registry.Doc{
			Summary:       "Stay in business until the end: met at the end if the game was not lost, failed at bankruptcy.",
			Teaches:       "A business that runs out of cash is over, however good its service: every choice is paid for.",
			WhenToUse:     "The usual first objective of every scenario.",
			TypicalValues: "None: it takes no parameter.",
			PlayerSees:    "The objective in the briefing and the result; the objective_failed notice at bankruptcy.",
		},
	}
}
