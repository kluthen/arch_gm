package content

import "github.com/kluthen/arch_gm/internal/registry"

// The disk rates of an object storage size that leaves them out (MS v0.5
// §11.5): tuning assumptions.
const (
	objectStorageIOPS = 5500
	objectStorageMBs  = 1000
)

// paramLatencyMs is object storage's first-byte latency per call.
const paramLatencyMs = "latency_ms"

// objectStorage is the component `object_storage`: disk I/O and disk space
// only, a leaf of a call tree that a customer journey may start at.
type objectStorage struct{}

// Box reads the box's parameters: no boot and no memory.
// @spec-link [[rule_object_storage_kind]]
func (objectStorage) Box(p registry.Block) registry.BoxSpec {
	return registry.BoxSpec{
		MaxQueue:  value(p, paramMaxQueue, registry.Integer).Int,
		LatencyMs: value(p, paramLatencyMs, registry.Decimal).Decimal,
	}
}

// Profile is object storage's: I/O and space, no processor, no memory; on a
// site, a NAS standing in its enclosure, its first-byte latency 1 ms by
// default (MS v0.5 §11.5).
// @spec-link [[rule_object_storage_kind]]
// @spec-link [[specification_component_resource_profile]]
func (objectStorage) Profile() registry.Profile {
	return registry.Profile{IO: true, Space: true, Entry: true, IOPS: objectStorageIOPS, MBs: objectStorageMBs,
		Housed: true, SiteDefaults: map[string]string{paramLatencyMs: siteLatencyMs}}
}

// siteLatencyMs is a NAS's first-byte latency by default.
const siteLatencyMs = "1"

// objectStorageEntry is the component `object_storage` (MS v0.5 §11.5).
// @spec-link [[module_content]]
// @spec-link [[specification_object_storage_component]]
func objectStorageEntry() registry.Entry[registry.Component] {
	return registry.Entry[registry.Component]{
		Name: "object_storage",
		Params: registry.Spec{
			{Name: paramMaxQueue, Type: registry.Integer, Unit: "requests", Min: "1", Max: "100000", Default: "1000",
				Doc: "Backlog of disk I/O beyond which calls are rejected."},
			{Name: paramLatencyMs, Type: registry.Decimal, Unit: "ms", Min: "0", Max: "10000", Default: "20", OmitDefault: true,
				Doc: "The fixed first-byte latency of each call, using no capacity: 20 ms in the cloud, 1 ms on a site (a NAS) by default."},
		},
		Impl: objectStorage{},
		Doc: registry.Doc{
			Summary: "Object storage: a bucket of files rented in the cloud, holding backups and serving static files.",
			Teaches: "Storage has limits of its own: operations per second and throughput, not processor time. " +
				"A call to it waits for its disk queue and a fixed first-byte latency, however idle the servers are.",
			WhenToUse: "A scenario with backups to keep, or a static-file journey (a customer journey may start at it); " +
				"it makes no calls. Its data is named by each data's id, never by the box.",
			TypicalValues: "A size for object_storage carries iops (default 5500), mb_s (default 1000) and " +
				"price_gb_month (0.023), and no vcpu, ram_mb, disk_gb or price_per_month; the box's latency_ms " +
				"defaults to 20, and to 1 on a site, where the box is a NAS in an enclosure with its disks; max_queue 1000.",
			PlayerSees: "A box on the map with its size and price; its disk queue and space once monitoring shows them.",
		},
	}
}
