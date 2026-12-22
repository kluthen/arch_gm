package content

// @spec-link [[req_simplest_catalogue]]

import "github.com/kluthen/arch_gm/internal/registry"

// server is the component `server` (MS §11.1): the application server.
// @spec-link [[module_content]]
func server() registry.Entry[registry.Component] {
	return registry.Entry[registry.Component]{
		Name: "server",
		Params: append(componentParams(componentDefaults{bootTime: "60s", baseMemMB: "512", memPerInflightMB: "2", maxQueue: "500"}, "request"),
			imageGB(), reinstallTime()),
		Impl: component{registry.Profile{CPU: true, Memory: true, Caller: true, Entry: true,
			IOPS: volumeIOPS, MBs: volumeMBs}},
		Doc: registry.Doc{
			Summary: "An application server: a machine that runs the service's code and answers the customers' requests.",
			Teaches: "A box has a finite capacity: its vCPUs bound how many requests it serves at once, " +
				"its RAM how many it can hold in flight. Past that, requests queue, wait, are rejected, " +
				"or the box runs out of memory and restarts.",
			WhenToUse: "Every v0.1 scenario has exactly one server, between the customers and the database.",
			TypicalValues: "boot_time 60s (a cloud machine starting), base_mem_mb 512, mem_per_inflight_mb 2, " +
				"max_queue 500; sizes of 1 vCPU / 2 GB at about $15 a month, 2 / 4 GB at about $30, 4 / 8 GB at about $60.",
			PlayerSees: "A box on the map with its size and price, its basic host metrics (cpu and mem each minute), " +
				"and the restart and resize actions the scenario allows on it.",
		},
	}
}
