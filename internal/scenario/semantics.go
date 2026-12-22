package scenario

// @spec-link [[req_validator]]

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The finding codes of stage 3.
const (
	CodeReservedID       = "reserved_id"                         // an id that is an observable name
	CodeDuplicateID      = "duplicate_id"                        // an id given twice in its block
	CodeUnknownReference = "unknown_reference"                   // a reference to an id that does not exist
	CodeSizeForMismatch  = "size_for_mismatch"                   // a size for another component than the box's
	CodeEndNotAfterStart = "end_not_after_start"                 // end at or before start
	CodeSpanTooLong      = "span_too_long"                       // more than 366 days
	CodeInstantOutside   = "instant_outside_game"                // an instant outside [start, end)
	CodeWindowReversed   = "window_reversed"                     // window.from after window.to
	CodeTimeoutTooShort  = "timeout_too_short"                   // timeout below 4 × apdex_t
	CodeRiseBelowFall    = "rise_time_below_fall_time"           // rise_time below fall_time
	CodeCurrency         = "currency_not_two_decimals"           // a currency without two decimals
	CodeSizeNotAvailable = "size_not_available"                  // a box's size missing from its availability list
	CodeNoObjective      = "no_objective"                        // no objective
	CodeNoActiveSegment  = "no_active_segment"                   // every segment declared active: false (MS v0.3 §6.4)
	CodeLimitExceeded    = "limit_exceeded"                      // more events or objectives than a scenario may have (MS v0.3 §15.2), or a map above a cap (MS v0.5 §6)
	CodeIDNotFolderName  = "id_not_folder_name"                  // a folder's scenario.yaml whose id is not the folder's name
	CodeBaseMemAboveRAM  = "base_mem_above_ram"                  // a box's base_mem_mb above the RAM of one of its sizes
	CodeRecoverAfter     = "recover_after_with_auto_only"        // recover_after missing with recovery auto, or given without it
	CodeMarketSize       = "market_size_below_initial_customers" // a segment's market_size below its initial_customers
	CodeTargetRequired   = "target_required"                     // no target on an event whose kind acts on a box or a segment
	CodeTargetRefused    = "target_refused"                      // a target on an event whose kind acts on nothing
	CodeExpectNotForKind = "expect_not_for_kind"                 // an expect value the event's kind does not accept
	CodeAccountNotInTerm = "account_not_in_term"                 // a file account started after start, or renewing at or before it (MS v0.3 §7.3)
	CodeRefundOnContract = "refund_on_contract"                  // refund_share above 0 on a contract segment (MS v0.3 §7.5)
	CodePushTargetKind   = "push_target_not_self_serve"          // a marketing push on a segment of another kind than self_serve (MS v0.3 §8.2)
	CodePushInactive     = "push_target_inactive"                // a marketing push on a segment declared active: false
	CodeAheadWithWhen    = "announce_ahead_with_when"            // a push announced ahead whose tick is decided during the game
	CodeAheadOnly        = "ahead_with_announce_ahead_only"      // ahead missing with announce ahead, or given without it
	CodeMinApdex         = "min_apdex_not_below_adequacy"        // a push's min_apdex at or above its target's adequacy
	CodeOnWithDuring     = "on_with_during"                      // an objective with both on and during (MS v0.3 §10)
	CodeModeNotForKind   = "mode_not_for_kind"                   // on or during on an objective kind taking neither (MS v0.3 §10)
	CodeRenewalOutside   = "renewal_outside_game"                // an account_renews whose account does not renew in [start, end) (MS v0.3 §10)
	CodeOfferAnswers     = "offer_answers_not_available"         // an opportunity event, and availability.actions lacks an answer to it (MS v0.3 §8.1)
	CodePushObjective    = "push_objective_timing"               // an objective judged over a push naming one whose timing is background or conditional (MS §15.1)
)

// The finding codes of stage 3 for call trees and their costs (MS v0.5
// §7.1, §9.1, §11.2, §23).
const (
	CodeDuplicateStepID = "duplicate_step_id"        // a step id given twice in one tree
	CodeFromUnknown     = "from_unknown"             // a from naming no step of its tree
	CodeFromNotEarlier  = "from_not_earlier"         // a from naming the step itself or a later one
	CodeCallNoLine      = "call_without_line"        // a call between two nodes with no line between them
	CodeTreeStart       = "tree_start_not_allowed"   // a tree's first step at a box that cannot start it
	CodeCallFromLeaf    = "call_from_leaf"           // a call made by a box that makes none (a database, object storage)
	CodeSelfCall        = "self_call"                // a box calling itself directly
	CodeCostNotForKind  = "cost_not_for_kind"        // a step cost on a resource its box's kind lacks
	CodeCostRequired    = "cost_required"            // no cpu_ms on a step at a kind with a processor, no io_ops at one with only an I/O queue
	CodeWritesWithout   = "writes_without_data"      // writes_kb at a box that may hold data and declares none
	CodeRequiresAcross  = "requires_across_segments" // a requires naming another segment's journey
	CodeRequiresCycle   = "requires_cycle"           // a requires closing a cycle through the chain
)

// The parameters stage 3 relates to one another (MS §12.1) wherever a
// parameter block declares them: a journey's steps and their boxes, its
// timeout against its Apdex threshold, a satisfaction model's rise against
// its fall, an objective's on, which may equal end, a box's base memory
// against the RAM of its sizes, and an event's recover_after, which goes
// with recovery auto only (MS §11.4), and a segment's market size against
// its initial customers (MS §8.5).
const (
	paramSteps        = "steps"
	paramStepBox      = "box"
	paramTimeout      = "timeout"
	paramApdexT       = "apdex_t"
	paramRiseTime     = "rise_time"
	paramFallTime     = "fall_time"
	paramOn           = "on"
	paramDuringTo     = "during.to" // a period's end, which may equal end
	paramSegment      = "segment"   // an objective's segment, by its id
	paramData         = "data"      // a tier objective's data, by its id
	paramBaseMemMB    = "base_mem_mb"
	paramRecovery     = "recovery"
	paramRecoverAfter = "recover_after"
	recoveryAuto      = "auto"
	paramMarketSize   = "market_size"
	paramTicketDelay  = "ticket_delay" // delayed_signals' delays, whole minutes
	paramSocialDelay  = "social_delay"
	paramRefundShare  = "refund_share" // delayed_signals' refunds, self_serve only
	paramInitialCust  = "initial_customers"
	paramJourneys     = "journeys" // journey_mix's list of journeys, each with a journey's parameters
	paramJourneyID    = "id"
	paramRequires     = "requires" // a journey_mix journey's, the id of the journey it requires
	paramFrom         = "from"     // a background timing's first bound
	paramTo           = "to"       // and its last
	paramAccounts     = "accounts" // a contract segment's accounts, each with an id, started and term_months
	paramAccountID    = "id"
	paramStarted      = "started" // an account's current term's start, which may be before start
	paramTermMonths   = "term_months"
	paramAnnounce     = "announce" // a marketing push's, and its ahead
	paramAhead        = "ahead"
	announceAhead     = "ahead"
	paramMinApdex     = "min_apdex" // a marketing push's, against its target's adequacy
	paramAdequacy     = "adequacy"
)

// kindSelfServe is the only segment kind a marketing push may target (MS
// v0.3 §8.2).
const kindSelfServe = "self_serve"

// checkSemantics is stage 3, on a scenario stage 2 accepted: ids,
// references, the hardware (its models resolved against in's catalogue),
// the game's span and instants, the parameters' relations, the currency,
// the sizes available, an objective, the limits and caps, the call trees
// and, for a folder's scenario.yaml, the id against the folder's name.
// @spec-link [[rule_scenario_folder_layout]]
func checkSemantics(reg *registry.Set, s *Scenario, root *Node, in Input) Findings {
	folder := in.Folder
	c := &semantics{reg: reg, s: s, root: root}
	c.ids()
	c.references()
	c.hardware(in.Hardware)
	c.span()
	c.parameters()
	if !money.TwoDecimalCurrency(s.Currency) {
		c.add("currency", CodeCurrency, fmt.Sprintf("%q is not an ISO 4217 currency with two decimals, the only ones v0.1 accepts", s.Currency))
	}
	c.availability()
	c.objectives()
	c.effects()
	c.catalogueChanges()
	if len(s.Objectives) == 0 {
		c.add("objectives", CodeNoObjective, "a scenario has at least one objective; survive is the usual first")
	}
	c.limits()
	c.activeSegments()
	c.policies()
	if c.fs == nil {
		// On a map whose references hold: a broken reference says more
		// than the call tree it breaks.
		c.topology()
	}
	if folder != "" && s.ID != folder {
		c.add("id", CodeIDNotFolderName, fmt.Sprintf("the id %q is not the name of its folder, %q", s.ID, folder))
	}
	sortFindings(c.fs)
	return c.fs
}

type semantics struct {
	reg  *registry.Set
	s    *Scenario
	root *Node
	fs   Findings
	// addedAccounts are each contract segment's accounts an added objective
	// may name: the file's, and those earlier effects of its own offer add.
	addedAccounts map[string][]string
}

// add makes a finding at path, placed at the node the path names or the
// nearest one above it.
func (c *semantics) add(path, code, msg string) {
	n := descend(c.root, path)
	c.fs = append(c.fs, Finding{Stage: StageSemantics, Code: code, Path: path, Line: n.Line, Column: n.Column, Message: msg})
}

// idBlock checks one block's ids, at their paths: none reserved, none twice.
// seen maps each id to the path it first appeared at.
func (c *semantics) idBlock(seen map[string]string, ids []string, paths []string) {
	for i, id := range ids {
		if slices.Contains(ReservedNames, id) {
			c.add(paths[i], CodeReservedID, fmt.Sprintf("%q is reserved (an observable name); reserved: %s", id, strings.Join(ReservedNames, ", ")))
		}
		if first, dup := seen[id]; dup {
			c.add(paths[i], CodeDuplicateID, fmt.Sprintf("the id %q is already given at %s", id, first))
			continue
		}
		seen[id] = paths[i]
	}
}

func (c *semantics) ids() {
	s := c.s
	var ids, paths []string
	block := func() { c.idBlock(map[string]string{}, ids, paths); ids, paths = nil, nil }
	for i, z := range s.Catalogue.Sizes {
		ids, paths = append(ids, z.ID), append(paths, fmt.Sprintf("catalogue.sizes[%d].id", i))
	}
	block()
	// Boxes and segments share one namespace.
	for i, b := range s.Architecture.Boxes {
		ids, paths = append(ids, b.ID), append(paths, fmt.Sprintf("architecture.boxes[%d].id", i))
	}
	for i, g := range s.Customers.Segments {
		ids, paths = append(ids, g.ID), append(paths, fmt.Sprintf("customers.segments[%d].id", i))
	}
	// Third parties too: a line names one as it names a segment.
	for i, t := range s.Architecture.ThirdParties {
		ids, paths = append(ids, t.ID), append(paths, fmt.Sprintf("architecture.third_parties[%d].id", i))
	}
	// Parts and sites share it too (MS v0.4 §6.3): install_part names a box
	// or a site by its id alone.
	c.eachPart(func(path string, p Part) {
		ids, paths = append(ids, p.ID), append(paths, join(path, "id"))
	})
	if h := s.Hardware; h != nil {
		for k, st := range h.Sites {
			ids, paths = append(ids, st.ID), append(paths, fmt.Sprintf("hardware.sites[%d].id", k))
		}
	}
	block()
	for i, e := range s.Economy.RecurringExpenses {
		ids, paths = append(ids, e.ID), append(paths, fmt.Sprintf("economy.recurring_expenses[%d].id", i))
	}
	block()
	for i, w := range s.Architecture.Workloads {
		ids, paths = append(ids, w.ID), append(paths, fmt.Sprintf("architecture.workloads[%d].id", i))
	}
	block()
	// A data's id is unique across the scenario, named data.<id>.
	for i, b := range s.Architecture.Boxes {
		if b.Data != nil {
			ids, paths = append(ids, b.Data.ID), append(paths, fmt.Sprintf("architecture.boxes[%d].data.id", i))
		}
	}
	block()
	c.segmentIDs()
	for i, e := range s.Events {
		ids, paths = append(ids, e.ID), append(paths, fmt.Sprintf("events[%d].id", i))
	}
	block()
	if slices.Contains(ReservedNames, s.ID) {
		c.add("id", CodeReservedID, fmt.Sprintf("%q is reserved (an observable name); reserved: %s", s.ID, strings.Join(ReservedNames, ", ")))
	}
}

// segmentIDs checks the ids unique within a segment: its journeys' and a
// contract segment's accounts'.
func (c *semantics) segmentIDs() {
	s := c.s
	// A segment's journeys, unique within it; their names are prefixed by
	// the segment's, so none is reserved.
	for i, g := range s.Customers.Segments {
		seen := map[string]string{}
		for _, j := range segmentJourneys(i, g) {
			id, ok := j.block[paramJourneyID]
			if !ok {
				continue
			}
			path := join(j.path, paramJourneyID)
			if first, dup := seen[id.Text]; dup {
				c.add(path, CodeDuplicateID, fmt.Sprintf("the journey id %q is already given at %s", id.Text, first))
				continue
			}
			seen[id.Text] = path
		}
	}
	// A contract segment's accounts, unique within it.
	for i, g := range s.Customers.Segments {
		seen := map[string]string{}
		for k, a := range g.Params[paramAccounts].Blocks {
			id, ok := a[paramAccountID]
			if !ok {
				continue
			}
			path := fmt.Sprintf("customers.segments[%d].%s[%d].%s", i, paramAccounts, k, paramAccountID)
			if first, dup := seen[id.Text]; dup {
				c.add(path, CodeDuplicateID, fmt.Sprintf("the account id %q is already given at %s", id.Text, first))
				continue
			}
			seen[id.Text] = path
		}
	}
}

func (c *semantics) sizes() map[string]Size {
	m := map[string]Size{}
	for _, z := range c.s.Catalogue.Sizes {
		if _, dup := m[z.ID]; !dup {
			m[z.ID] = z
		}
	}
	return m
}

func (c *semantics) boxes() map[string]Box {
	m := map[string]Box{}
	for _, b := range c.s.Architecture.Boxes {
		if _, dup := m[b.ID]; !dup {
			m[b.ID] = b
		}
	}
	return m
}

// resolve refuses a reference to none of known, listing them.
func resolve[T any](c *semantics, path, what, id string, known map[string]T) bool {
	if _, ok := known[id]; ok {
		return true
	}
	u := &registry.UnknownError{What: what, Name: id, Known: slices.Sorted(maps.Keys(known))}
	c.add(path, CodeUnknownReference, u.Error())
	return false
}

// sizeFor refuses a size meant for another component than the box's.
func (c *semantics) sizeFor(path string, z Size, b Box) {
	if z.For != b.Kind {
		c.add(path, CodeSizeForMismatch, fmt.Sprintf("the size %q is for a %s, and the box %q is a %s", z.ID, z.For, b.ID, b.Kind))
	}
}

// @spec-link [[rule_validator_reference_checks]]
func (c *semantics) references() {
	s := c.s
	sizes, boxes := c.sizes(), c.boxes()
	ends := map[string]bool{}
	for id := range boxes {
		ends[id] = true
	}
	for _, g := range s.Customers.Segments {
		ends[g.ID] = true
	}
	thirdParties := map[string]bool{}
	for _, t := range s.Architecture.ThirdParties {
		ends[t.ID], thirdParties[t.ID] = true, true
	}
	for i, b := range s.Architecture.Boxes {
		path := fmt.Sprintf("architecture.boxes[%d].size", i)
		if resolve(c, path, "size", b.Size, sizes) {
			c.sizeFor(path, sizes[b.Size], b)
		}
	}
	for i, l := range s.Architecture.Lines {
		resolve(c, fmt.Sprintf("architecture.lines[%d].from", i), "box, segment or third party", l.From, ends)
		resolve(c, fmt.Sprintf("architecture.lines[%d].to", i), "box, segment or third party", l.To, ends)
	}
	for _, t := range c.trees() {
		for j, step := range t.steps {
			if box, ok := step[paramStepBox]; ok {
				resolve(c, fmt.Sprintf("%s[%d].%s", t.path, j, paramStepBox), "box", box.Text, boxes)
			}
		}
	}
	segments := map[string]bool{}
	for _, g := range s.Customers.Segments {
		segments[g.ID] = true
	}
	c.workloadReferences(thirdParties, segments)
	c.requiresReferences()
	parts := map[string]bool{}
	c.eachPart(func(_ string, p Part) { parts[p.ID] = true })
	sites := map[string]bool{}
	if s.Hardware != nil {
		for _, st := range s.Hardware.Sites {
			sites[st.ID] = true
		}
	}
	for i, e := range s.Events {
		c.eventTarget(i, e, boxes, segments, parts, sites)
		c.drawnDurations(i, e)
	}
	for _, bs := range s.Availability.Sizes {
		path := join("availability.sizes", bs.Box)
		box, ok := boxes[bs.Box]
		if !ok {
			resolve(c, path, "box", bs.Box, boxes)
		}
		for j, id := range bs.Sizes {
			p := fmt.Sprintf("%s[%d]", path, j)
			if resolve(c, p, "size", id, sizes) && ok {
				c.sizeFor(p, sizes[id], box)
			}
		}
	}
}

// eventTarget checks an event against its kind (specification_event_target_kind):
// a target required and resolved among the boxes, the segments, or the
// hardware block's parts or sites for a kind acting on one, refused for a
// kind acting on nothing, and an expect value the kind accepts. A kind
// stage 2 refused is left alone.
// @spec-link [[specification_event_target_kind]]
// @spec-link [[api_hardware_game_surface]]
func (c *semantics) eventTarget(i int, e Event, boxes map[string]Box, segments, parts, sites map[string]bool) {
	k, err := c.reg.EventKinds.Lookup(e.Kind)
	if err != nil || k.Impl == nil {
		return
	}
	path := fmt.Sprintf("events[%d].target", i)
	switch tk := k.Impl.Target(); tk {
	case registry.TargetNone:
		if e.Target != "" {
			c.add(path, CodeTargetRefused, fmt.Sprintf("a %s acts on nothing, so it takes no target", e.Kind))
		}
	default:
		switch {
		case e.Target == "":
			c.add(fmt.Sprintf("events[%d]", i), CodeTargetRequired, fmt.Sprintf("a %s acts on a %s: give its target", e.Kind, tk))
		case tk == registry.TargetBox:
			resolve(c, path, "box", e.Target, boxes)
		case tk == registry.TargetSegment:
			resolve(c, path, "segment", e.Target, segments)
		case tk == registry.TargetPart:
			resolve(c, path, "part", e.Target, parts)
		case tk == registry.TargetSite:
			resolve(c, path, "site", e.Target, sites)
		case tk == registry.TargetData:
			c.dataTarget(path, e.Target, false)
		case tk == registry.TargetBackup:
			c.dataTarget(path, e.Target, true)
		}
	}
	if accepted := k.Impl.Expects(); !slices.Contains(accepted, e.Expect) {
		c.add(fmt.Sprintf("events[%d].expect", i), CodeExpectNotForKind,
			fmt.Sprintf("a %s is expected %s, not %s", e.Kind, strings.Join(accepted, " or "), e.Expect))
	}
}

// span checks start before end, at most 366 days apart, and every instant
// within [start, end): event timings and instant parameters, an objective's
// on being allowed to equal end.
// @spec-link [[rule_real_utc_calendar]]
func (c *semantics) span() {
	s := c.s
	if !s.Start.Before(s.End) {
		c.add("end", CodeEndNotAfterStart, fmt.Sprintf("end %s is not after start %s", registry.InstantText(s.End), registry.InstantText(s.Start)))
		return
	}
	if s.End.Sub(s.Start) > MaxSpan {
		c.add("end", CodeSpanTooLong, fmt.Sprintf("the game spans %d days; a scenario spans at most 366", int(s.End.Sub(s.Start)/(24*time.Hour))))
	}
	within := func(path string, t time.Time, endIncluded bool) bool {
		if t.Before(s.Start) || t.After(s.End) || (t.Equal(s.End) && !endIncluded) {
			bound := "[start, end)"
			if endIncluded {
				bound = "[start, end]"
			}
			c.add(path, CodeInstantOutside, fmt.Sprintf("%s is outside the game, %s = [%s, %s)", registry.InstantText(t), bound, registry.InstantText(s.Start), registry.InstantText(s.End)))
			return false
		}
		return true
	}
	for i, e := range s.Events {
		base := fmt.Sprintf("events[%d].timing", i)
		switch e.Timing.Kind {
		case TimingAt:
			within(base+".at", e.Timing.At, false)
		case TimingWindow:
			w := e.Timing.Window
			within(base+".window.from", w.From, false)
			within(base+".window.to", w.To, false)
			if w.From.After(w.To) {
				c.add(base+".window", CodeWindowReversed, fmt.Sprintf("the window opens at %s, after it closes at %s", registry.InstantText(w.From), registry.InstantText(w.To)))
			}
		case TimingBackground:
			p := e.Timing.Params
			from, to, inside := s.Start, s.End, true
			if v, ok := p[paramFrom]; ok {
				from = v.Instant
				inside = within(base+".background.from", from, false)
			}
			if v, ok := p[paramTo]; ok {
				to = v.Instant
				inside = within(base+".background.to", to, true) && inside
			}
			if inside && !from.Before(to) {
				c.add(base+".background", CodeWindowReversed, fmt.Sprintf("the occurrences start after %s, which is not before they stop at %s", registry.InstantText(from), registry.InstantText(to)))
			}
		}
		instants(fmt.Sprintf("events[%d].params", i), e.Params, func(path, name string, t time.Time) { within(path, t, false) })
	}
	for i, o := range s.Objectives {
		instants(fmt.Sprintf("objectives[%d].params", i), o.Params, func(path, name string, t time.Time) {
			within(path, t, name == paramOn || name == paramDuringTo)
		})
		if d, ok := o.Params[registry.ParamDuring]; ok && !d.Period.From.Before(d.Period.To) {
			c.add(fmt.Sprintf("objectives[%d].params.%s", i, registry.ParamDuring), CodeWindowReversed,
				fmt.Sprintf("the period starts at %s, which is not before it ends at %s", registry.InstantText(d.Period.From), registry.InstantText(d.Period.To)))
		}
	}
	for i, b := range s.Architecture.Boxes {
		instants(fmt.Sprintf("architecture.boxes[%d].params", i), b.Params, func(path, _ string, t time.Time) { within(path, t, false) })
	}
	for i, g := range s.Customers.Segments {
		base := fmt.Sprintf("customers.segments[%d]", i)
		instants(base, g.Params, func(path, name string, t time.Time) {
			if name != paramStarted { // a term's start, checked by accountTerms
				within(path, t, false)
			}
		})
		c.accountTerms(base, g)
		c.accountStarted(base, g)
		for _, tr := range g.Traits {
			instants(join(base, tr.Trait), tr.Params, func(path, _ string, t time.Time) { within(path, t, false) })
		}
	}
}

// drawnDurations refuses a drawn duration among an event's parameters
// whose from is after its to; equal ends are a fixed duration.
func (c *semantics) drawnDurations(i int, e Event) {
	for _, name := range slices.Sorted(maps.Keys(e.Params)) {
		if r := e.Params[name].Range; e.Params[name].Type == registry.DurationOrRange && r.From > r.To {
			c.add(fmt.Sprintf("events[%d].params.%s", i, name), CodeWindowReversed,
				fmt.Sprintf("the duration is drawn from %s, which is after %s", registry.DurationText(r.From), registry.DurationText(r.To)))
		}
	}
}

// instants calls f on every instant in a parameter block, lists of blocks
// included, in name order.
func instants(base string, b registry.Block, f func(path, name string, t time.Time)) {
	for _, name := range slices.Sorted(maps.Keys(b)) {
		v, path := b[name], join(base, name)
		switch v.Type {
		case registry.Instant:
			f(path, name, v.Instant)
		case registry.Period:
			f(path+".from", name+".from", v.Period.From)
			f(path+".to", name+".to", v.Period.To)
		case registry.List:
			for i, item := range v.Items {
				if item.Type == registry.Instant {
					f(fmt.Sprintf("%s[%d]", path, i), name, item.Instant)
				}
			}
			for i, blk := range v.Blocks {
				instants(fmt.Sprintf("%s[%d]", path, i), blk, f)
			}
		}
	}
}

// parameters checks the relations between parameters: a segment's trait
// parameters, among them its market size against its initial customers, a
// box's base memory against its sizes, an event's recovery.
// @spec-link [[rule_validator_reference_checks]]
func (c *semantics) parameters() {
	c.baseMemory()
	c.recovery()
	c.pushes()
	for i, g := range c.s.Customers.Segments {
		for _, t := range g.Traits {
			base := fmt.Sprintf("customers.segments[%d].%s", i, t.Trait)
			p := t.Params
			if market, ok := p[paramMarketSize]; ok {
				if initial, ok := g.Params[paramInitialCust]; ok && market.Int < initial.Int {
					c.add(join(base, paramMarketSize), CodeMarketSize, fmt.Sprintf("market_size %d is below the segment's initial_customers %d: the market holds at least the customers there already are", market.Int, initial.Int))
				}
			}
			for _, name := range []string{paramTicketDelay, paramSocialDelay} {
				if d, ok := p[name]; ok && d.Type == registry.Duration && d.Duration%time.Minute != 0 {
					c.add(join(base, name), CodeNotWholeMin, fmt.Sprintf("%s %s is not a whole number of minutes: a signal's delay line has one slot per minute", name, registry.DurationText(d.Duration)))
				}
			}
			if share, ok := p[paramRefundShare]; ok && share.Type == registry.Decimal && share.Decimal > 0 && c.accountKind(g.Kind) {
				c.add(join(base, paramRefundShare), CodeRefundOnContract, fmt.Sprintf("refund_share %s on a %s segment: refunds are self_serve only, an account leaves at its renewal", registry.DecimalText(share.Decimal), g.Kind))
			}
			if rise, ok := p[paramRiseTime]; ok {
				if fall, ok := p[paramFallTime]; ok && rise.Duration < fall.Duration {
					c.add(join(base, paramRiseTime), CodeRiseBelowFall, fmt.Sprintf("rise_time %s is below fall_time %s: satisfaction rises at least as slowly as it falls", registry.DurationText(rise.Duration), registry.DurationText(fall.Duration)))
				}
			}
		}
		for _, jn := range segmentJourneys(i, g) {
			p := jn.block
			if to, ok := p[paramTimeout]; ok {
				if apdex, ok := p[paramApdexT]; ok && to.Duration < 4*apdex.Duration {
					c.add(join(jn.path, paramTimeout), CodeTimeoutTooShort, fmt.Sprintf("timeout %s is below 4 × apdex_t (%s)", registry.DurationText(to.Duration), registry.DurationText(4*apdex.Duration)))
				}
			}
		}
	}
}

// journeyBlock is one journey's parameter block and its path: a
// request_response trait's own block, or one of journey_mix's journeys.
type journeyBlock struct {
	path  string
	block registry.Block
}

// segmentJourneys lists segment i's journeys in file order, keyed on the
// parameter names: a trait block with steps is one journey, one with
// journeys lists them.
func segmentJourneys(i int, g Segment) []journeyBlock {
	var out []journeyBlock
	for _, t := range g.Traits {
		base := fmt.Sprintf("customers.segments[%d].%s", i, t.Trait)
		if _, ok := t.Params[paramSteps]; ok {
			out = append(out, journeyBlock{path: base, block: t.Params})
		}
		for j, b := range t.Params[paramJourneys].Blocks {
			out = append(out, journeyBlock{path: fmt.Sprintf("%s.%s[%d]", base, paramJourneys, j), block: b})
		}
	}
	return out
}

// TreeSource is where a call tree's traffic comes from: a segment's journey
// or a workload.
type TreeSource struct {
	// Segment is the journey's segment, and Journey its id, empty for a
	// request_response segment's one journey; both empty for a workload.
	Segment, Journey string
	// Workload is the workload's id, empty for a journey.
	Workload string
}

// Name is the source as the observables name it: the segment, the
// segment's journey (bakeries.browse) or the workload (workload.<id>).
func (t TreeSource) Name() string {
	switch {
	case t.Workload != "":
		return "workload." + t.Workload
	case t.Journey != "":
		return t.Segment + "." + t.Journey
	}
	return t.Segment
}

// TreeSources lists each call tree's source, in the order of CallTrees.
func (s *Scenario) TreeSources() []TreeSource {
	var out []TreeSource
	for i, g := range s.Customers.Segments {
		for _, jn := range segmentJourneys(i, g) {
			out = append(out, TreeSource{Segment: g.ID, Journey: jn.block[paramJourneyID].Text})
		}
	}
	for _, w := range s.Architecture.Workloads {
		out = append(out, TreeSource{Workload: w.ID})
	}
	return out
}

// limits refuses more events or objectives than a scenario may have (MS
// v0.3 §15.2), and a map above one of its caps (MS v0.5 §6).
func (c *semantics) limits() {
	for _, l := range []struct {
		path, what string
		n, max     int
	}{
		{"events", "events", len(c.s.Events), MaxEvents},
		{"objectives", "objectives, those offers may add included,", len(c.s.Objectives) + c.addedObjectives(), MaxObjectives},
	} {
		if l.n > l.max {
			c.add(l.path, CodeLimitExceeded, fmt.Sprintf("%d %s; a scenario has at most %d", l.n, l.what, l.max))
		}
	}
	if n := c.backgroundOccurrences(); n > MaxBackgroundOccurrences {
		c.add("events", CodeLimitExceeded, fmt.Sprintf("the background events draw %d occurrences; a scenario draws at most %d in all", n, MaxBackgroundOccurrences))
	}
	c.caps()
}

// backgroundOccurrences draws every background event's occurrences, as the
// game does at load, and counts them: the limit is on occurrences drawn, not
// on the events' max. An event whose timing stage 2 refused counts none.
func (c *semantics) backgroundOccurrences() int {
	n := 0
	for _, e := range c.s.Events {
		if e.Timing.Kind != TimingBackground || e.Timing.Params == nil {
			continue
		}
		t, err := c.reg.EventTimings.Lookup(TimingBackground)
		if err != nil || t.Impl == nil {
			continue
		}
		n += len(t.Impl.Ticks(TimingInputOf(c.s, e)))
	}
	return n
}

// activeSegments refuses a scenario whose segments are all declared active:
// false: one at least is active at the start (MS v0.3 §6.4).
func (c *semantics) activeSegments() {
	segs := c.s.Customers.Segments
	if slices.ContainsFunc(segs, func(g Segment) bool { return g.Active }) {
		return
	}
	if len(segs) == 0 {
		c.add("customers.segments", CodeNoActiveSegment, "no segment; at least one is active at the start")
		return
	}
	c.add("customers.segments", CodeNoActiveSegment, "every segment is declared active: false; at least one is active at the start")
}

// baseMemory refuses a box whose base_mem_mb, after defaults, is above the
// ram_mb of its size or of a size in its availability list (MS §11.1).
// Sizes that do not resolve are left to the reference checks.
func (c *semantics) baseMemory() {
	sizes := c.sizes()
	for i, b := range c.s.Architecture.Boxes {
		mem, ok := b.Params[paramBaseMemMB]
		if !ok {
			continue
		}
		ids := []string{b.Size}
		for _, bs := range c.s.Availability.Sizes {
			if bs.Box == b.ID {
				ids = append(ids, bs.Sizes...)
			}
		}
		c.s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
			if ev.Kind == effectUnlockSizes && ev.Params[fieldBox].Text == b.ID {
				for _, z := range ev.Params[fieldSizes].Items {
					ids = append(ids, z.Text)
				}
			}
		})
		var above []string
		seen := map[string]bool{}
		for _, id := range ids {
			if z, ok := sizes[id]; ok && mem.Int > z.RAMMB && !seen[id] {
				seen[id] = true
				above = append(above, fmt.Sprintf("%s (%d MB)", id, z.RAMMB))
			}
		}
		if above != nil {
			c.add(fmt.Sprintf("architecture.boxes[%d].params.%s", i, paramBaseMemMB), CodeBaseMemAboveRAM,
				fmt.Sprintf("base_mem_mb %d is above the RAM of the box's size or of a size it may be resized to: %s", mem.Int, strings.Join(above, ", ")))
		}
	}
}

// recovery refuses an event whose recovery is auto without recover_after,
// or which gives recover_after with another recovery (MS §11.4).
func (c *semantics) recovery() {
	for i, e := range c.s.Events {
		r, ok := e.Params[paramRecovery]
		if !ok {
			continue
		}
		path := fmt.Sprintf("events[%d].params.%s", i, paramRecoverAfter)
		_, after := e.Params[paramRecoverAfter]
		switch {
		case r.Text == recoveryAuto && !after:
			c.add(path, CodeRecoverAfter, "recovery auto requires recover_after: when the box is back up")
		case r.Text != recoveryAuto && after:
			c.add(path, CodeRecoverAfter, fmt.Sprintf("recover_after goes with recovery auto only, and this event's recovery is %s", r.Text))
		}
	}
}

// pushes checks each marketing push (MS v0.3 §8.2): its target a self_serve
// segment active at the start, ahead given with announce ahead and only
// then, never ahead with a when timing, and min_apdex below its target's
// adequacy. A target that does not resolve is left to the reference checks.
func (c *semantics) pushes() {
	for i, e := range c.s.Events {
		k, err := c.reg.EventKinds.Lookup(e.Kind)
		if err != nil {
			continue
		}
		if _, ok := k.Impl.(registry.PushKind); !ok {
			continue
		}
		base := fmt.Sprintf("events[%d]", i)
		announce := e.Params[paramAnnounce]
		_, ahead := e.Params[paramAhead]
		switch {
		case announce.Text == announceAhead && !ahead:
			c.add(join(base+".params", paramAhead), CodeAheadOnly, "announce ahead requires ahead: how long before the start the push is announced")
		case announce.Text != announceAhead && ahead:
			c.add(join(base+".params", paramAhead), CodeAheadOnly, fmt.Sprintf("ahead goes with announce ahead only, and this push's announce is %s", announce.Text))
		}
		if announce.Text == announceAhead && e.Timing.Kind == TimingWhen {
			c.add(join(base+".params", paramAnnounce), CodeAheadWithWhen, "a push whose timing is when starts at a tick decided during the game, so it cannot be announced ahead; announce it at_start or none")
		}
		j := slices.IndexFunc(c.s.Customers.Segments, func(g Segment) bool { return g.ID == e.Target })
		if j < 0 {
			continue
		}
		g := c.s.Customers.Segments[j]
		switch {
		case g.Kind != kindSelfServe:
			c.add(base+".target", CodePushTargetKind, fmt.Sprintf("a marketing push brings prospects to a self_serve segment, and %s is a %s segment", g.ID, g.Kind))
			continue
		case !g.Active:
			c.add(base+".target", CodePushInactive, fmt.Sprintf("the segment %s is declared active: false; a push targets a segment active from the start", g.ID))
		}
		minApdex, ok := e.Params[paramMinApdex]
		if !ok {
			continue
		}
		for _, t := range g.Traits {
			if t.Trait != registry.TraitSatisfaction {
				continue
			}
			if adequacy, ok := t.Params[paramAdequacy]; ok && minApdex.Decimal >= adequacy.Decimal {
				c.add(join(base+".params", paramMinApdex), CodeMinApdex, fmt.Sprintf("min_apdex %s is not below the segment %s's adequacy %s: nobody could ever sign up", registry.DecimalText(minApdex.Decimal), g.ID, registry.DecimalText(adequacy.Decimal)))
			}
		}
	}
}

// The event kind that changes the shop, and the fields it may set (MS v0.4
// §11).
const (
	kindCatalogueChange = "catalogue_change"
	paramModel          = "model"
)

var catalogueChangeFields = []string{"price", "lead_time", "shop", "reason"}

// modelIDs are the hardware block's models, by id; none without one.
func (c *semantics) modelIDs() map[string]PartModel {
	m := map[string]PartModel{}
	if c.s.Hardware != nil {
		for _, pm := range c.s.Hardware.Models {
			if _, dup := m[pm.ID]; !dup && pm.ID != "" {
				m[pm.ID] = pm
			}
		}
	}
	return m
}

// catalogueChanges checks each catalogue_change: its model listed in the
// hardware block, and at least one field it sets.
//
// @spec-link [[rule_catalogue_change_event]]
func (c *semantics) catalogueChanges() {
	models := c.modelIDs()
	for i, e := range c.s.Events {
		if e.Kind != kindCatalogueChange {
			continue
		}
		base := fmt.Sprintf("events[%d].params", i)
		if m, ok := e.Params[paramModel]; ok {
			resolve(c, join(base, paramModel), "model", m.Text, models)
		}
		if !slices.ContainsFunc(catalogueChangeFields, func(f string) bool { _, ok := e.Params[f]; return ok }) {
			c.add(base, CodeMissingField, "a catalogue_change sets at least one of "+strings.Join(catalogueChangeFields, ", ")+" on its model")
		}
	}
}

// availability checks, in a scenario with an event opening an offer, that
// availability.actions lists every action answering one; and, when resize
// is available, that each box's own size is among the sizes it may have.
//
// @spec-link [[rule_offer_answer_actions]]
func (c *semantics) availability() {
	if slices.ContainsFunc(c.s.Events, c.opensOffer) {
		for _, e := range c.reg.Actions.Entries() {
			if registry.RouteOf(e.Impl) == registry.RouteOffer && !slices.Contains(c.s.Availability.Actions, e.Name) {
				c.add("availability.actions", CodeOfferAnswers,
					fmt.Sprintf("the scenario has an opportunity event, so availability.actions lists %s", e.Name))
			}
		}
	}
	if !slices.Contains(c.s.Availability.Actions, "resize") {
		return
	}
	for i, b := range c.s.Architecture.Boxes {
		j := slices.IndexFunc(c.s.Availability.Sizes, func(bs BoxSizes) bool { return bs.Box == b.ID })
		if j < 0 || !slices.Contains(c.s.Availability.Sizes[j].Sizes, b.Size) {
			c.add(fmt.Sprintf("architecture.boxes[%d].size", i), CodeSizeNotAvailable,
				fmt.Sprintf("resize is available, and the box %q's size %q is not among availability.sizes.%s", b.ID, b.Size, b.ID))
		}
	}
}

// tree is one call tree of the scenario: a journey's or a workload's
// steps, at their path, with where its traffic comes from.
type tree struct {
	path  string // the steps' path
	steps []registry.Block
	// entry is the node outside the service the tree's traffic comes from,
	// a segment or a third party; empty for an internal workload, which
	// starts at any box with no line.
	entry string
	// start says which boxes the tree may start at, and what, for the
	// refusal.
	start func(registry.Profile) bool
	what  string
}

// trees lists the scenario's call trees: each segment's journeys, then the
// workloads, in file order.
func (c *semantics) trees() []tree {
	var out []tree
	for i, g := range c.s.Customers.Segments {
		for _, jn := range segmentJourneys(i, g) {
			out = append(out, tree{path: join(jn.path, paramSteps), steps: jn.block[paramSteps].Blocks, entry: g.ID,
				start: func(p registry.Profile) bool { return p.Entry }, what: "a customer journey starts at a server or at object storage"})
		}
	}
	for i, w := range c.s.Architecture.Workloads {
		t := tree{path: fmt.Sprintf("architecture.workloads[%d].steps", i), steps: w.Steps, entry: w.Source,
			start: func(registry.Profile) bool { return true }}
		if w.Source != "" {
			t.start, t.what = func(p registry.Profile) bool { return p.Caller }, "a third party's traffic starts at a server"
		}
		out = append(out, t)
	}
	return out
}

// workloadReferences resolves each workload's source among the third
// parties and its driver's segments among the segments.
func (c *semantics) workloadReferences(thirdParties, segments map[string]bool) {
	for i, w := range c.s.Architecture.Workloads {
		base := fmt.Sprintf("architecture.workloads[%d]", i)
		if w.Source != "" {
			resolve(c, join(base, "source"), "third party", w.Source, thirdParties)
		}
		p := w.Driver.Params
		for k, seg := range p["segments"].Items {
			resolve(c, fmt.Sprintf("%s.driver.segments[%d]", base, k), "segment", seg.Text, segments)
		}
		if f, ok := p["follows"]; ok {
			resolve(c, join(base, "driver.follows"), "segment", f.Text, segments)
		}
	}
}

// requiresReferences resolves each journey's requires among its own
// segment's journeys, telling one of another segment apart, and refuses a
// requires that closes a cycle through the chain (MS v0.5 §9.1).
// @spec-link [[rule_journey_requires_another]]
// @spec-link [[specification_scenario_journey_requires]]
func (c *semantics) requiresReferences() {
	elsewhere := map[string]string{} // a journey id to its first segment
	for _, g := range c.s.Customers.Segments {
		for _, jn := range segmentJourneys(0, g) {
			if id, ok := jn.block[paramJourneyID]; ok {
				if _, seen := elsewhere[id.Text]; !seen {
					elsewhere[id.Text] = g.ID
				}
			}
		}
	}
	for i, g := range c.s.Customers.Segments {
		journeys := segmentJourneys(i, g)
		own := map[string]int{}
		for k, jn := range journeys {
			if id, ok := jn.block[paramJourneyID]; ok {
				own[id.Text] = k
			}
		}
		next := make([]int, len(journeys))
		for k, jn := range journeys {
			next[k] = -1
			r, ok := jn.block[paramRequires]
			if !ok {
				continue
			}
			path := join(jn.path, paramRequires)
			switch to, mine := own[r.Text]; {
			case mine:
				next[k] = to
			case elsewhere[r.Text] != "":
				c.add(path, CodeRequiresAcross, fmt.Sprintf("the journey %q is the segment %s's: a journey requires one of its own segment", r.Text, elsewhere[r.Text]))
			default:
				resolve(c, path, "journey of the segment", r.Text, own)
			}
		}
		for k, jn := range journeys {
			if cycle := requiresCycle(next, k); cycle {
				c.add(join(jn.path, paramRequires), CodeRequiresCycle, fmt.Sprintf("the journey %q requires itself through the chain of requires", jn.block[paramJourneyID].Text))
			}
		}
	}
}

// requiresCycle reports whether following requires from journey k comes
// back to k.
// @spec-link [[rule_journey_requires_another]]
// @spec-link [[specification_scenario_journey_requires]]
func requiresCycle(next []int, k int) bool {
	for at, n := next[k], 0; at >= 0 && n < len(next); at, n = next[at], n+1 {
		if at == k {
			return true
		}
	}
	return false
}

// caps refuses a map above one of its caps (MS v0.5 §6), naming the cap,
// at the first item past it.
// @spec-link [[rule_topology_several_segments]]
// @spec-link [[rule_topology_caps_are_performance_limits]]
// @spec-link [[specification_scenario_caps]]
func (c *semantics) caps() {
	a := c.s.Architecture
	over := func(path, what string, n, max int) {
		if n > max {
			c.add(fmt.Sprintf("%s[%d]", path, max), CodeLimitExceeded, fmt.Sprintf("%d %s; the cap is %d", n, what, max))
		}
	}
	over("architecture.boxes", "boxes", len(a.Boxes), MaxBoxes)
	over("customers.segments", "segments", len(c.s.Customers.Segments), MaxSegments)
	over("architecture.workloads", "workloads", len(a.Workloads), MaxWorkloads)
	over("architecture.third_parties", "third parties", len(a.ThirdParties), MaxThirdParties)
	over("policies", "backup policies", len(c.s.Policies), MaxPolicies)
	for i, g := range c.s.Customers.Segments {
		for _, t := range g.Traits {
			if js, ok := t.Params[paramJourneys]; ok {
				over(fmt.Sprintf("customers.segments[%d].%s.%s", i, t.Trait, paramJourneys), "journeys in the segment", len(js.Blocks), MaxJourneysPerSegment)
			}
		}
	}
	for _, t := range c.trees() {
		over(t.path, "steps in the call tree", len(t.steps), MaxStepsPerTree)
	}
}

// topology checks every call tree against the map (MS v0.5 §7.1): step
// ids unique, each from naming an earlier step, the first step at a box
// that may start the tree with a line from where its traffic comes, and
// each call made by a box that makes calls, to another box, along a line;
// and each step's costs against its box's resource profile (§11.2). Any map
// of boxes and lines under the caps is played.
// @spec-link [[rule_topology_several_segments]]
// @spec-link [[rule_supported_topology]]
func (c *semantics) topology() {
	m := treeMap{profiles: map[string]registry.Profile{}, data: map[string]bool{}, lines: map[[2]string]bool{}}
	for _, b := range c.s.Architecture.Boxes {
		if k, err := c.reg.Components.Lookup(b.Kind); err == nil {
			m.profiles[b.ID] = k.Impl.Profile()
		}
		m.data[b.ID] = b.Data != nil
	}
	for _, l := range c.s.Architecture.Lines {
		m.lines[[2]string{l.From, l.To}], m.lines[[2]string{l.To, l.From}] = true, true
	}
	for _, t := range c.trees() {
		c.tree(t, m)
	}
}

// treeMap is what the call tree checks read of the map: each box's resource
// profile and whether it declares data, and the lines both ways.
type treeMap struct {
	profiles map[string]registry.Profile
	data     map[string]bool
	lines    map[[2]string]bool
}

// tree checks one call tree.
// @spec-link [[rule_journey_call_tree]]
// @spec-link [[specification_scenario_call_tree_types]]
func (c *semantics) tree(t tree, m treeMap) {
	profiles, lines := m.profiles, m.lines
	ids := map[string]int{}
	boxes := make([]string, len(t.steps))
	for k, st := range t.steps {
		at := fmt.Sprintf("%s[%d]", t.path, k)
		box := st[paramStepBox].Text
		boxes[k] = box
		id, idPath := box, join(at, paramStepBox)
		if v, ok := st[registry.StepID]; ok {
			id, idPath = v.Text, join(at, registry.StepID)
		}
		if first, dup := ids[id]; dup {
			c.add(idPath, CodeDuplicateStepID, fmt.Sprintf("the step id %q is already the id of %s[%d]: a box appearing twice in a tree needs an id on one of its steps", id, t.path, first))
		} else {
			ids[id] = k
		}
		c.stepCosts(at, st, box, profiles[box], m.data[box])
		caller := k - 1
		if v, ok := st[registry.StepFrom]; ok {
			from := join(at, registry.StepFrom)
			switch i, known := ids[v.Text]; {
			case known && i < k:
				caller = i
			case known || slices.ContainsFunc(t.steps[k:], func(b registry.Block) bool { return stepID(b) == v.Text }):
				c.add(from, CodeFromNotEarlier, fmt.Sprintf("from %q names a step that is not earlier: a step is called by one before it", v.Text))
				continue
			default:
				c.add(from, CodeFromUnknown, fmt.Sprintf("from %q names no step of this tree", v.Text))
				continue
			}
		}
		if caller < 0 {
			c.treeStart(t, at, box, profiles[box], lines)
			continue
		}
		c.call(at, boxes[caller], box, profiles[boxes[caller]], lines)
	}
}

// stepID is a step's id: its own, else its box's.
func stepID(b registry.Block) string {
	if v, ok := b[registry.StepID]; ok {
		return v.Text
	}
	return b[paramStepBox].Text
}

// treeStart checks a tree's first step: at a box that may start it, with a
// line from where its traffic comes.
// @spec-link [[rule_map_nodes_and_lines]]
// @spec-link [[rule_call_tree_start_points]]
func (c *semantics) treeStart(t tree, at, box string, p registry.Profile, lines map[[2]string]bool) {
	if !t.start(p) {
		c.add(join(at, paramStepBox), CodeTreeStart, fmt.Sprintf("the tree starts at %s, which cannot start it: %s", box, t.what))
	}
	if t.entry != "" && !lines[[2]string{t.entry, box}] {
		c.add(join(at, paramStepBox), CodeCallNoLine, fmt.Sprintf("no line between %s and %s, where its traffic enters", t.entry, box))
	}
}

// call checks one call from the caller's box to the callee's.
// @spec-link [[rule_call_tree_start_points]]
func (c *semantics) call(at, from, to string, p registry.Profile, lines map[[2]string]bool) {
	path := join(at, paramStepBox)
	switch {
	case !p.Caller:
		c.add(path, CodeCallFromLeaf, fmt.Sprintf("%s would call %s, and makes no calls: a database or object storage only answers", from, to))
	case from == to:
		c.add(path, CodeSelfCall, fmt.Sprintf("%s would call itself: a box never calls itself directly", to))
	case !lines[[2]string{from, to}]:
		c.add(path, CodeCallNoLine, fmt.Sprintf("no line between %s and %s: each call follows a line", from, to))
	}
}

// stepCosts checks a step's costs against its box's resource profile: a
// cost on a resource the kind lacks is refused, cpu_ms is required where
// it has a processor, io_ops where a call meets only the I/O queue; data is
// added only at a box that declares the data it holds. A cost written at
// its default reads as absent.
// @spec-link [[rule_kind_gives_resources_step_gives_costs]]
// @spec-link [[specification_scenario_step_costs]]
func (c *semantics) stepCosts(at string, st registry.Block, box string, p registry.Profile, declares bool) {
	if _, ok := st[registry.StepCPUms]; p.CPU && !ok {
		c.add(join(at, registry.StepCPUms), CodeCostRequired, fmt.Sprintf("the box %s has a processor: its step gives cpu_ms", box))
	}
	if v, ok := st[registry.StepIOOps]; p.IO && !p.CPU && (!ok || atDefault(registry.StepIOOps, v)) {
		c.add(join(at, registry.StepIOOps), CodeCostRequired, fmt.Sprintf("a call to %s meets only its disk I/O queue: its step gives io_ops above 0", box))
	}
	if v, ok := st[registry.StepWritesKB]; ok && p.Data && !declares && !atDefault(registry.StepWritesKB, v) {
		c.add(join(at, registry.StepWritesKB), CodeWritesWithout, fmt.Sprintf("the box %s declares no data: its step adds none, writes_kb", box))
	}
	for _, r := range []struct {
		name string
		has  bool
		what string
	}{
		{registry.StepCPUms, p.CPU, "processor"},
		{registry.StepMemMB, p.Memory, "memory model"},
		{registry.StepIOOps, p.IO, "disk I/O queue"},
		{registry.StepIOKB, p.IO, "disk I/O queue"},
		{registry.StepWritesKB, p.Data, "data of its own"},
	} {
		if v, ok := st[r.name]; ok && !r.has && !atDefault(r.name, v) {
			c.add(join(at, r.name), CodeCostNotForKind, fmt.Sprintf("the box %s has no %s: its step takes no %s", box, r.what, r.name))
		}
	}
}

// atDefault reports whether a step field holds the default it is left out
// at.
// @spec-link [[specification_scenario_step_costs]]
func atDefault(name string, v registry.Value) bool {
	for _, p := range registry.StepFields() {
		if p.Name == name {
			d, ok := p.DefaultValue()
			return ok && p.OmitDefault && d.Decimal == v.Decimal
		}
	}
	return false
}

// accountTerms refuses a file account that is not in its current term at
// the start: its started after start, or its renewal (started plus
// term_months calendar months) at or before start (MS v0.3 §7.3), so no
// renewal falls at the start itself.
// accountKind tells whether a segment kind's customers are accounts under
// contract.
func (c *semantics) accountKind(kind string) bool {
	k, err := c.reg.SegmentKinds.Lookup(kind)
	if err != nil {
		return false
	}
	_, ok := k.Impl.(registry.AccountKind)
	return ok
}

func (c *semantics) accountTerms(base string, g Segment) {
	for k, a := range g.Params[paramAccounts].Blocks {
		started, ok := a[paramStarted]
		months, ok2 := a[paramTermMonths]
		if !ok || !ok2 {
			continue
		}
		path := fmt.Sprintf("%s.%s[%d].%s", base, paramAccounts, k, paramStarted)
		if started.Instant.After(c.s.Start) {
			c.add(path, CodeAccountNotInTerm, fmt.Sprintf("the account's term started at %s, after start %s: a file account is in its term at the start",
				registry.InstantText(started.Instant), registry.InstantText(c.s.Start)))
			continue
		}
		if r := customers.RenewalInstant(started.Instant, months.Int); !r.After(c.s.Start) {
			c.add(path, CodeAccountNotInTerm, fmt.Sprintf("the account's term started at %s renews at %s, not after start %s: a file account renews after the start",
				registry.InstantText(started.Instant), registry.InstantText(r), registry.InstantText(c.s.Start)))
		}
	}
}

// opensOffer reports whether an event's kind opens an offer.
func (c *semantics) opensOffer(e Event) bool {
	k, err := c.reg.EventKinds.Lookup(e.Kind)
	if err != nil {
		return false
	}
	_, ok := k.Impl.(registry.OfferKind)
	return ok
}

// dataTarget checks a data-loss event's target: data.<id>, one of the
// scenario's data; with image, also image.<box>, a server or a database box
// (MS v0.5 §17).
func (c *semantics) dataTarget(path, target string, image bool) {
	prefixes := []string{registry.WhatData}
	if image {
		prefixes = append(prefixes, registry.WhatImage)
	}
	prefix, id, ok := registry.SplitRef(target, prefixes...)
	if !ok {
		c.add(path, CodeUnknownReference, fmt.Sprintf("%q is not %s", target, strings.Join(prefixes, "<id> or ")+"<id>"))
		return
	}
	for _, b := range c.s.Architecture.Boxes {
		switch {
		case prefix == registry.WhatData && b.Data != nil && b.Data.ID == id:
			return
		case prefix == registry.WhatImage && b.ID == id:
			if _, has := b.Params[registry.ImageGB]; has {
				return
			}
		}
	}
	c.add(path, CodeUnknownReference, fmt.Sprintf("no %s%s", prefix, id))
}
