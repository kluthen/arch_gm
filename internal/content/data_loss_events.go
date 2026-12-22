package content

// The data-loss events (MS v0.5 §17): data_deleted, ransomware,
// region_outage and backup_broken.
//
// @spec-link [[rule_event_declares_felt_or_unnoticed]]
// @spec-link [[rule_event_target_and_expect_by_kind]]

import "github.com/kluthen/arch_gm/internal/registry"

const (
	paramShare    = "share"
	paramNoticed  = "noticed"
	paramDataLost = "data_lost"
)

// dataDeleted is the event kind data_deleted: one data lost, whole or a
// share, copies elsewhere untouched.
type dataDeleted struct{}

func (dataDeleted) Target() registry.TargetKind { return registry.TargetData }

func (dataDeleted) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire loses the share of the target data.
// @spec-link [[rule_data_deleted_event]]
func (dataDeleted) Fire(g registry.Game, data int, p registry.Block) bool {
	return g.DeleteData(data, value(p, paramShare, registry.Decimal).Decimal, noticed(p))
}

// @spec-link [[rule_data_deleted_event]]
func dataDeletedEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "data_deleted",
		Params: registry.Spec{
			{Name: paramShare, Type: registry.Decimal, Min: "0.0001", Max: "1", Default: "1",
				Doc: "The share of the data lost, from just above 0 to 1 (the whole data)."},
			{Name: paramNoticed, Type: registry.Boolean,
				Doc: "True by default: whether the team knows what it ran and says so (a data_lost notice). False is a slow corruption: " +
					"no notice, customers' tickets the only sign, and every copy taken after it holds it."},
		},
		Impl: dataDeleted{},
		Doc: registry.Doc{
			Summary: "An operator's mistake: the target data (data.<id>) is lost, whole or a share. Copies elsewhere are untouched; " +
				"every disk of an array is alike, so a mirror copies the deletion. The box keeps serving, with nothing in that share: " +
				"that share of the calls at it fails until a restore, and the data's size, so the disk gauge, does not move.",
			Teaches: "A mirror is not a backup: it copies the deletion. Only a copy from before the loss gives the data back, " +
				"and retention long enough to reach back is what saves a silent corruption.",
			WhenToUse: "To test whether the player's copies reach back far enough: a whole deletion, noticed, for the restore drill; " +
				"a share with noticed false for the slow corruption, which only the tickets reveal. Rates for tuning: about once in 3 years.",
			TypicalValues: "target data.orders, share 0.3, noticed true; or share 0.1 with noticed false and a nightly copy kept 30 days.",
			PlayerSees: "A data_lost notice when noticed (the team knows what it ran); never one for a slow corruption. " +
				"A partial restore is then offered for the lost share.",
		},
	}
}

// noticed reads data_deleted's noticed: true when absent.
// @spec-link [[rule_slow_corruption]]
func noticed(p registry.Block) bool {
	v, ok := p[paramNoticed]
	return !ok || v.Bool
}

// ransomware is the event kind ransomware.
type ransomware struct{}

func (ransomware) Target() registry.TargetKind { return registry.TargetNone }

func (ransomware) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire lets the attacker in.
// @spec-link [[rule_ransomware_event]]
func (ransomware) Fire(g registry.Game, _ int, _ registry.Block) bool { return g.Ransomware() }

func ransomwareEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name:   "ransomware",
		Params: registry.NoParams,
		Impl:   ransomware{},
		Doc: registry.Doc{
			Summary: "An attacker with credentials: every data and every copy is lost, except the copies under an object lock " +
				"and the removable disks carried off, and every server and database box is encrypted: down until its image is " +
				"restored or it is reinstalled. A restore or a test in progress on a box it encrypts, or reading a copy it deletes, fails.",
			Teaches: "What survives an attacker is what the attacker cannot delete: locked copies and offline disks. " +
				"An off-site copy without a lock is lost with the rest.",
			WhenToUse: "To test the backups' last line: a scenario whose only surviving copies are locked or carried. " +
				"About 2% a year for a small SaaS, for tuning.",
			TypicalValues: "None: it takes no parameter and no target.",
			PlayerSees:    "A box_encrypted notice with the ransom note for each box, and a data_lost notice for each data.",
		},
	}
}

// regionOutage is the event kind region_outage.
type regionOutage struct{}

func (regionOutage) Target() registry.TargetKind { return registry.TargetNone }

func (regionOutage) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire starts the outage of the cloud region.
// @spec-link [[rule_region_outage_event]]
func (regionOutage) Fire(g registry.Game, _ int, p registry.Block) bool {
	return g.RegionOutage(value(p, paramDuration, registry.DurationOrRange).Range, p[paramDataLost].Bool)
}

func regionOutageEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "region_outage",
		Params: registry.Spec{
			durationParam("How long the region is out: a duration, or {from, to}, drawn uniformly in whole seconds at each occurrence."),
			{Name: paramDataLost, Type: registry.Boolean,
				Doc: "False by default: whether the region's data and copies are gone for good, not only unreachable."},
		},
		Impl: regionOutage{},
		Doc: registry.Doc{
			Summary: "A cloud provider's region goes out for the duration: every cloud box (no site) stops serving and cannot be " +
				"reached, its state unchanged; a restore it reaches fails, a copy on it cannot be read. With data_lost, their data " +
				"and copies are gone. Site boxes and their copies are untouched.",
			Teaches:       "A backup in the same region as the box is lost with it; a copy on a site, or in another place, is not.",
			WhenToUse:     "To test whether the copies sit in one place. About 0.3 a year, a multi-hour outage, for tuning.",
			TypicalValues: "A 2- to 6-hour outage, {from: 2h, to: 6h}; data_lost for the rare region lost for good.",
			PlayerSees:    "A region_outage notice from the provider, with its end; a data_lost notice for each data lost.",
		},
	}
}

// backupBroken is the event kind backup_broken.
type backupBroken struct{}

func (backupBroken) Target() registry.TargetKind { return registry.TargetBackup }

func (backupBroken) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire breaks the backups of the target.
// @spec-link [[rule_broken_backup]]
func (backupBroken) Fire(g registry.Game, target int, _ registry.Block) bool {
	return g.BreakBackup(target)
}

func backupBrokenEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name:   "backup_broken",
		Params: registry.NoParams,
		Impl:   backupBroken{},
		Doc: registry.Doc{
			Summary: "From its time, every policy on the target (data.<id> or image.<box>), those created while it is active included, " +
				"makes unusable copies that report success. A test or a restore that meets such a copy reveals it (a notice); " +
				"re-saving any policy on the target after the reveal ends it, as GitLab's was its tool's configuration.",
			Teaches: "A backup nobody has restored is a hope: only a test shows whether it works.",
			WhenToUse: "To teach restore tests: break the target's backups before a loss, and see whether the player tested. " +
				"It is the game master's event, never a random draw.",
			TypicalValues: "target data.orders at the start of the game's second week.",
			PlayerSees:    "Nothing at first: the runs report success. A notice when a test or a restore meets a copy it made.",
		},
	}
}
