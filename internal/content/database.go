package content

// @spec-link [[req_simplest_catalogue]]

import "github.com/kluthen/arch_gm/internal/registry"

// imageGB is a server's or a database's image size (MS v0.5 §12): its
// installed state without the data, 20 GB by default (a tuning default),
// left out of the canonical form there so an earlier box keeps its text.
//
// @spec-link [[rule_what_a_backup_holds]]
func imageGB() registry.Param {
	return registry.Param{Name: registry.ImageGB, Type: registry.Decimal, Unit: "GB", Min: "0.1", Max: "100000",
		Default: "20", OmitDefault: true,
		Doc: "The size of the box's image, its installed state without the data, which a backup of image.<box> copies."}
}

// reinstallTime is a cloud server's or database's reinstall time (MS v0.5
// §15.4, §12): the time of a reinstall, the source of the restore button when
// no usable image exists. A site box's is its hardware's; 4 h by default,
// left out of the canonical form there.
//
// @spec-link [[rule_server_image]]
// @spec-link [[rule_bringing_a_box_back]]
func reinstallTime() registry.Param {
	return registry.Param{Name: registry.ReinstallTime, Type: registry.Duration, Unit: "s", Min: "10m", Max: "7d",
		Default: "4h", OmitDefault: true,
		Doc: "How long a reinstall of this cloud box takes, when no usable image restores it; a box on a site takes its hardware's reinstall_time."}
}

// database is the component `database` (MS §11.1).
// @spec-link [[module_content]]
func database() registry.Entry[registry.Component] {
	return registry.Entry[registry.Component]{
		Name: "database",
		Params: append(componentParams(componentDefaults{bootTime: "120s", baseMemMB: "512", memPerInflightMB: "8", maxQueue: "100"}, "active query"),
			imageGB(), reinstallTime()),
		Impl: component{registry.Profile{CPU: true, Memory: true, IO: true, Space: true, Data: true,
			IOPS: volumeIOPS, MBs: volumeMBs}},
		Doc: registry.Doc{
			Summary: "A database: the machine the application server queries for the service's data.",
			Teaches: "Every request that needs data waits on the database too: a slow or stopped database " +
				"makes the whole service slow or stopped, however healthy the server in front of it.",
			WhenToUse: "Every v0.1 scenario has exactly one database, behind the server.",
			TypicalValues: "boot_time 120s (a database takes longer to start than a server), base_mem_mb 512, " +
				"mem_per_inflight_mb 8 per active query, max_queue 100 connections; a small managed database " +
				"at about $25 a month, the next size at about $50.",
			PlayerSees: "A box on the map with its size and price, its basic host metrics (cpu and mem each minute), " +
				"and the restart and resize actions the scenario allows on it.",
		},
	}
}
