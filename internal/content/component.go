package content

// @spec-link [[req_simplest_catalogue]]

import "github.com/kluthen/arch_gm/internal/registry"

// The component parameters (MS §11.1). The scenario loader keys its stage 3
// check of base_mem_mb against the sizes' RAM on this name.
const (
	paramBootTime         = "boot_time"
	paramBaseMemMB        = "base_mem_mb"
	paramMemPerInflightMB = "mem_per_inflight_mb"
	paramMaxQueue         = "max_queue"
)

// The disk rates of a server's or a database's size that leaves them out:
// a cloud volume's baseline (MS v0.5 §11.1).
const (
	volumeIOPS = 3000
	volumeMBs  = 125
)

// component is a box kind with a processor: server and database differ by
// their defaults and their profile.
// @spec-link [[module_content]]
type component struct{ profile registry.Profile }

// Profile is the kind's resource profile.
// @spec-link [[specification_component_resource_profile]]
// @spec-link [[rule_kind_gives_resources_step_gives_costs]]
func (c component) Profile() registry.Profile { return c.profile }

// Box reads the box's parameters.
// @spec-link [[api_registry_entry_interfaces]]
func (component) Box(p registry.Block) registry.BoxSpec {
	return registry.BoxSpec{
		BootTime:         value(p, paramBootTime, registry.Duration).Duration,
		BaseMemMB:        value(p, paramBaseMemMB, registry.Integer).Int,
		MemPerInflightMB: value(p, paramMemPerInflightMB, registry.Integer).Int,
		MaxQueue:         value(p, paramMaxQueue, registry.Integer).Int,
	}
}

// componentDefaults are what a component's parameters default to.
type componentDefaults struct {
	bootTime, baseMemMB, memPerInflightMB, maxQueue string
}

// componentParams is a component's parameter specification with its
// defaults. base_mem_mb's maximum here is the largest RAM a size may have;
// the box's own sizes bound it at stage 3.
// @spec-link [[module_content]]
func componentParams(d componentDefaults, inflight string) registry.Spec {
	return registry.Spec{
		{Name: paramBootTime, Type: registry.Duration, Unit: "s", Min: "5s", Max: "30m", Default: d.bootTime,
			Doc: "Time from a restart, a resize or running out of memory until the box is up again."},
		{Name: paramBaseMemMB, Type: registry.Integer, Unit: "MB", Min: "0", Max: "1048576", Default: d.baseMemMB,
			Doc: "Memory used at idle; at most the RAM of the box's size and of every size it may be resized to."},
		{Name: paramMemPerInflightMB, Type: registry.Integer, Unit: "MB", Min: "0", Max: "4096", Default: d.memPerInflightMB,
			Doc: "Memory per " + inflight + " in flight."},
		{Name: paramMaxQueue, Type: registry.Integer, Unit: "requests", Min: "1", Max: "100000", Default: d.maxQueue,
			Doc: "Backlog beyond which requests are rejected."},
	}
}
