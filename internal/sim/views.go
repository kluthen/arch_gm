package sim

import (
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// packageViews are the packages' read-only views (spec D643), embedded in
// gameReads so that a caller outside sim reads a package's state as a read of the
// game's. Each holds pointers into the game and no state of its own; they are
// bound once, at build.
// @spec-link [[specification_sim_package_views]]
type packageViews struct {
	boxesView
	booksView
	boxlifeView
	disksView
	monitoringView
	durabilityView
	marketView
	siteView
	// The coordinator's own types' reads from outside sim, each over one of
	// the game's own fields; no package's View.
	scheduleReads
	objectiveReads
	availabilityReads
}

// gameReads are what a caller outside sim reads of the game, embedded in it:
// the two join types (spec D644), a level above the packages' views, so that
// their Segments and Offers hide the market's getters.
// @spec-link [[module_simulation]]
type gameReads struct {
	playerReads
	resultReads
	packageViews
}

// readsOf binds the joins and the views to the game's subsystems and fields;
// the hardware must have been built. Their pointers reach into the game's
// own fields, safe because a Game is never copied.
// @spec-link [[module_simulation]]
func readsOf(g *Game) gameReads {
	views := viewsOf(g)
	player := newPlayerReads(g.sc, g.set, &g.clock, &g.tick, &g.actions, &g.optional, &g.fleet, &g.hardware, &g.disk,
		&g.boxlife, &g.books, &g.monitoring, &g.traffic, &g.workloads, views.marketView, views.siteView)
	result := newResultReads(g.sc, &g.clock, &g.tick, &g.status, &g.failures, &g.optional, &g.reads, &g.fleet,
		&g.hardware, &g.books, &g.market, &g.monitoring, &g.traffic, &g.workloads, views.marketView, views.siteView,
		views.durabilityView, views.objectiveReads)
	return gameReads{player, result, views}
}

// The views' embedded names: every package's type is named View, two embedded
// under one name do not compile, and an exported one would be an exported
// field.
type (
	boxesView      = boxes.View
	booksView      = books.View
	boxlifeView    = boxlife.View
	disksView      = disks.View
	monitoringView = monitoring.View
	durabilityView = durability.View
	marketView     = market.View
	siteView       = site.View
)

// viewsOf binds the views to the game's subsystems; the hardware must have
// been built.
// @spec-link [[specification_sim_package_views]]
func viewsOf(g *Game) packageViews {
	return packageViews{
		boxes.ViewOf(&g.fleet), books.ViewOf(&g.books), boxlife.ViewOf(&g.boxlife), disks.ViewOf(&g.disk),
		monitoring.ViewOf(&g.monitoring), durability.ViewOf(&g.front), market.ViewOf(&g.market), g.hardware.View(), scheduleReads{&g.schedule}, objectiveReads{&g.objectives}, availabilityReads{&g.availability},
	}
}
