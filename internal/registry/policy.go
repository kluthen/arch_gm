package registry

import (
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// The fields of a backup policy (MS v0.5 §13): one format for the
// scenario's policies, set_policy's parameters and the estimate request.
const (
	PolicyID        = "id"
	PolicyWhat      = "what"
	PolicyKind      = "kind"
	PolicyFullEvery = "full_every"
	// @spec-link [[rule_dump_or_image_method]]
	PolicyMethod = "method"
	PolicyEvery  = "every"
	PolicyAt     = "at"
	PolicyWhere  = "where"
	// @spec-link [[rule_retention_and_lock]]
	PolicyRetention = "retention"
	// @spec-link [[rule_retention_and_lock]]
	PolicyObjectLock = "object_lock"
	// @spec-link [[rule_backup_throttle]]
	PolicyThrottle   = "throttle_mb_s"
	PolicyTestEvery  = "test_every"
	PolicyTestInto   = "test_into"
	PolicyCarryTo    = "carry_to"
	PolicyCopies     = "copies"
	PolicyCopyAt     = "at"
	PolicyCopyTarget = "target"
	PolicyCopyGB     = "gb"
	// @spec-link [[rule_backup_policy]]
	MaxPolicies = 16 // the policy cap (MS v0.5 §14.1)
	// @spec-link [[rule_policy_targets]]
	MaxPolicyTargets  = 3
	MaxStartingCopies = 400 // a policy's copies in the starting state
)

// The policy kinds and methods.
// @spec-link [[rule_policy_kinds]]
const (
	PolicyFull        = "full"
	PolicyIncremental = "incremental"
	PolicyContinuous  = "continuous"
	MethodImage       = "image"
	// @spec-link [[rule_dump_or_image_method]]
	MethodDump = "dump"
)

// The prefixes of what a policy protects, and of a removable target: a
// data (data.<id>), a box's image (image.<box>), the copies another policy
// made (copies.<policy>), a site box's removable disks (removable.<box>).
const (
	WhatData   = "data."
	WhatImage  = "image."
	WhatCopies = "copies."
	// @spec-link [[rule_policy_targets]]
	WhereRemovable = "removable."
)

// ImageGB is the parameter of a server's or a database's image size (MS
// v0.5 §12): a component whose parameters have it has an image.
const ImageGB = "image_gb"

// ReinstallTime is the parameter of a cloud server's or database's
// reinstall time (MS v0.5 §15.4).
const ReinstallTime = "reinstall_time"

// PolicyFields are a policy's settings, without its id, in the file's
// order: what, kind and method, the schedule, the targets, retention and
// lock, throttle, testing and carrying. method and at are left out of the
// canonical form at their default; every other optional setting has none.
// @spec-link [[specification_scenario_policies]]
func PolicyFields() Spec {
	durationDays := func(name, min, max, doc string, presets ...string) Param {
		return Param{Name: name, Type: Duration, Unit: "s", Min: min, Max: max, Presets: presets, Doc: doc}
	}
	return Spec{
		{Name: PolicyWhat, Type: Text, Required: true,
			Doc: "What the policy protects: a data (data.<id>), a server's or a database's image (image.<box>), or the copies another policy made (copies.<policy>)."},
		{Name: PolicyKind, Type: Enum, Required: true, Values: []string{PolicyFull, PolicyIncremental, PolicyContinuous},
			Doc: "full stores everything; incremental what was written since the previous copy; continuous ships the data's writes as they happen (point-in-time recovery). An image or copies are full."},
		durationDays(PolicyFullEvery, "1d", "90d", "An incremental policy's full copy, every so often; required with incremental, refused otherwise.",
			"1d", "2d", "3d", "7d", "14d", "30d"),
		{Name: PolicyMethod, Type: Enum, Values: []string{MethodImage, MethodDump}, Default: MethodImage, OmitDefault: true,
			Doc: "For a database's data: image (physical, at the disk's and line's rates) or dump (logical: read at 100 GB/h, restored at 15 GB/h)."},
		durationDays(PolicyEvery, "1h", "7d", "How often a full or incremental policy runs; refused with continuous.",
			"1h", "2h", "3h", "6h", "12h", "1d", "2d", "3d", "7d"),
		{Name: PolicyAt, Type: Text, Default: "00:00", OmitDefault: true,
			Doc: "The UTC time of day, HH:MM, the runs are scheduled from."},
		{Name: PolicyWhere, Type: List, Required: true, MinItems: 1, MaxItems: MaxPolicyTargets, Elem: &Param{Type: Text},
			Doc: "One to three targets, written in order (the first from the source, the others copied from the first): an object storage box, a database box, the source's own box, or removable.<box>."},
		durationDays(PolicyRetention, "1d", "365d", "How long copies are kept; a chain goes when its last link expires; a lock outlives it."),
		durationDays(PolicyObjectLock, "1d", "3650d", "Copies on an object storage target cannot be deleted before the lock expires; object storage targets only."),
		{Name: PolicyThrottle, Type: Decimal, Unit: "MB/s", Min: "1", Max: "100000",
			Doc: "The rate the run asks of the source; absent, the source disk's mb_s."},
		durationDays(PolicyTestEvery, "1d", "90d", "A restore test of the latest copy, every so often; given with test_into.",
			"1d", "7d", "14d", "30d"),
		{Name: PolicyTestInto, Type: Identifier, Doc: "The box a test restores into: of the source's kind, not the source."},
		{Name: PolicyCarryTo, Type: Identifier, Doc: "A site each written removable disk is carried to by a courier; removable targets only."},
	}
}

// PolicyItemFields are a policy as the scenario's policies list writes
// it: its id, its settings and the copies it has in the starting state.
// @spec-link [[specification_scenario_policies]]
func PolicyItemFields() Spec {
	out := Spec{{Name: PolicyID, Type: Identifier, Required: true, Doc: "The policy's id: its name."}}
	out = append(out, PolicyFields()...)
	return append(out, Param{Name: PolicyCopies, Type: List, MaxItems: MaxStartingCopies, Fields: Spec{
		{Name: PolicyCopyAt, Type: Instant, Required: true, Doc: "The copy's point in time, before the start and within the retention."},
		{Name: PolicyCopyTarget, Type: Text, Required: true, Doc: "Where it is kept: one of the policy's targets."},
		{Name: PolicyCopyGB, Type: Decimal, Unit: "GB", Min: "0.001", Max: "1000000",
			Doc: "Its size; absent, the size of what it protects at the start."},
	}, Doc: "The copies the policy has made before the start, each a full copy."})
}

// PolicySettings are a policy's settings, read from a checked block:
// durations in whole seconds' time.Duration, at in seconds after 00:00
// UTC (−1 when it is not a time of day), a setting absent at its zero
// value.
type PolicySettings struct {
	What        string
	Kind        string
	FullEvery   time.Duration
	Method      string
	Every       time.Duration
	At          int64
	Where       []string
	Retention   time.Duration
	ObjectLock  time.Duration
	ThrottleMBs float64
	TestEvery   time.Duration
	TestInto    string
	CarryTo     string
}

// ReadPolicy reads a checked policy block's settings.
func ReadPolicy(b Block) PolicySettings {
	p := PolicySettings{
		What: b[PolicyWhat].Text, Kind: b[PolicyKind].Text, FullEvery: b[PolicyFullEvery].Duration,
		Method: b[PolicyMethod].Text, Every: b[PolicyEvery].Duration, Retention: b[PolicyRetention].Duration,
		ObjectLock: b[PolicyObjectLock].Duration, ThrottleMBs: b[PolicyThrottle].Decimal,
		TestEvery: b[PolicyTestEvery].Duration, TestInto: b[PolicyTestInto].Text, CarryTo: b[PolicyCarryTo].Text,
	}
	if p.Method == "" {
		p.Method = MethodImage
	}
	if at, ok := ParsePolicyAt(b[PolicyAt].Text); ok {
		p.At = at
	} else {
		p.At = -1
	}
	for _, w := range b[PolicyWhere].Items {
		p.Where = append(p.Where, w.Text)
	}
	return p
}

// ParsePolicyAt reads a time of day, HH:MM from 00:00 to 23:59, as its
// seconds after 00:00; absent, 0.
func ParsePolicyAt(text string) (int64, bool) {
	if text == "" {
		return 0, true
	}
	h, m, ok := strings.Cut(text, ":")
	if !ok || len(h) != 2 || len(m) != 2 {
		return 0, false
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 || h[0] == '+' || m[0] == '+' {
		return 0, false
	}
	return int64(hh*calendar.SecondsPerHour + mm*calendar.SecondsPerMinute), true
}

// SplitRef splits a reference written <prefix><id> (data.main, image.db,
// copies.nightly, removable.db): the prefix found among prefixes, and the
// id; false when none matches or the id is empty.
func SplitRef(text string, prefixes ...string) (prefix, id string, ok bool) {
	for _, p := range prefixes {
		if rest, found := strings.CutPrefix(text, p); found && rest != "" {
			return p, rest, true
		}
	}
	return "", "", false
}
