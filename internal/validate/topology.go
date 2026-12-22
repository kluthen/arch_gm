package validate

// The map's warnings (MS v0.5 §8, §11.6, §23): its circular dependencies,
// the boxes and lines nothing uses, and its heavy hitters; and the figures
// of the map the report carries for the author (MS v0.5 §21.5).
//

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The map's warning codes (MS v0.5 §23).
const (
	WarnCircular    = "circular_dependency" // boxes calling one another round a cycle
	WarnUnusedBox   = "unused_box"          // a box no call tree reaches
	WarnUnusedLine  = "unused_line"         // a line no call and no entering traffic follows
	WarnHeavyHitter = "heavy_hitter"        // a source small in a box's calls and large in its load
)

// The heavy hitter's thresholds (MS v0.5 §11.6): under a tenth of a box's
// calls, over half of one resource's use at its peak.
const (
	heavyCallsShare = 0.1
	heavyUseShare   = 0.5
)

// The resources a source's load is shared out on, in the report's order.
const (
	resCPU = iota
	resIO
	resMem
	resources
)

// resourceNames are the resources as the warnings name them.
var resourceNames = [resources]string{"processor", "disk I/O", "memory"}

// topologyWarnings adds the map's circular dependencies, then its unused
// boxes, then its unused lines, each in the scenario's order.
// @spec-link [[rule_validator_more_boxes_warnings]]
func topologyWarnings(s *scenario.Scenario, add func(code, format string, args ...any)) {
	trees, sources := s.CallTrees(), s.TreeSources()
	boxes := s.Architecture.Boxes
	index := make(map[string]int, len(boxes))
	for i, b := range boxes {
		index[b.ID] = i
	}
	calls := make([][]bool, len(boxes)) // calls[a][b]: a box a calls b
	for i := range calls {
		calls[i] = make([]bool, len(boxes))
	}
	used := make([]bool, len(boxes))
	lines := map[[2]string]bool{} // the lines followed, both ways
	follow := func(a, b string) { lines[[2]string{a, b}], lines[[2]string{b, a}] = true, true }
	for t, tree := range trees {
		for _, st := range tree {
			used[index[st.Box]] = true
			if st.Caller >= 0 {
				from := tree[st.Caller].Box
				calls[index[from]][index[st.Box]] = true
				follow(from, st.Box)
			}
		}
		if len(tree) > 0 {
			follow(entry(s, sources[t]), tree[0].Box)
		}
	}
	policyUses(s, index, used, follow)
	for _, cycle := range cycles(calls) {
		var ids, names []string
		for _, b := range cycle {
			ids = append(ids, boxes[b].ID)
		}
		for t, tree := range trees {
			if treeInCycle(tree, cycle, index) {
				names = append(names, sources[t].Name())
			}
		}
		add(WarnCircular, "the boxes %s call one another round a cycle, through %s: a failure there feeds back on itself",
			strings.Join(ids, ", "), strings.Join(names, ", "))
	}
	for i, b := range boxes {
		if !used[i] {
			add(WarnUnusedBox, "the box %s is in no call tree: no journey and no workload uses it", b.ID)
		}
	}
	for _, l := range s.Architecture.Lines {
		if !lines[[2]string{l.From, l.To}] {
			add(WarnUnusedLine, "the line between %s and %s carries nothing: no call and no entering traffic follows it", l.From, l.To)
		}
	}
}

// policyUses counts a policy's source and its targets as used, and the
// line between its source and each target (MS v0.5 §23).
func policyUses(s *scenario.Scenario, index map[string]int, used []bool, follow func(a, b string)) {
	boxes := s.Architecture.Boxes
	for _, p := range s.Policies {
		set := p.Settings()
		src := policySource(s, set.What)
		if src < 0 {
			continue
		}
		used[src] = true
		for _, w := range set.Where {
			if _, id, ok := registry.SplitRef(w, registry.WhereRemovable); ok {
				w = id
			}
			if t, ok := index[w]; ok {
				used[t] = true
				follow(boxes[src].ID, boxes[t].ID)
			}
		}
	}
}

// policySource is the index of the box a policy reads from: a data's box or
// an image's box; −1 for none.
func policySource(s *scenario.Scenario, what string) int {
	prefix, id, _ := registry.SplitRef(what, registry.WhatData, registry.WhatImage)
	for i, b := range s.Architecture.Boxes {
		switch {
		case prefix == registry.WhatData && b.Data != nil && b.Data.ID == id, prefix == registry.WhatImage && b.ID == id:
			return i
		}
	}
	return -1
}

// backupCanRun reports whether a backup can run in the scenario: it has a
// policy, or the player may press backup or set a policy.
func backupCanRun(s *scenario.Scenario) bool {
	return len(s.Policies) > 0 || slices.Contains(s.Availability.Actions, "backup") || slices.Contains(s.Availability.Actions, "set_policy")
}

// entry is the node a source's traffic enters from: its segment, its
// workload's third party, or none for internal traffic.
// @spec-link [[rule_map_nodes_and_lines]]
func entry(s *scenario.Scenario, src scenario.TreeSource) string {
	if src.Workload == "" {
		return src.Segment
	}
	for _, w := range s.Architecture.Workloads {
		if w.ID == src.Workload {
			return w.Source
		}
	}
	return ""
}

// treeInCycle reports whether a tree makes a call between two boxes of the
// cycle.
func treeInCycle(tree []registry.JourneyStep, cycle []int, index map[string]int) bool {
	for _, st := range tree {
		if st.Caller >= 0 && slices.Contains(cycle, index[st.Box]) && slices.Contains(cycle, index[tree[st.Caller].Box]) {
			return true
		}
	}
	return false
}

// cycles are the calls graph's cycles, each the boxes that reach one
// another through calls (a strongly connected component of more than one
// box: a box never calls itself), in the order of their first box, each
// in the boxes' order.
// @spec-link [[rule_circular_dependencies]]
func cycles(calls [][]bool) [][]int {
	n := len(calls)
	reach := make([][]bool, n) // reach[a][b]: a reaches b by one call or more
	for a := range n {
		reach[a] = slices.Clone(calls[a])
	}
	for k := range n {
		for a := range n {
			if !reach[a][k] {
				continue
			}
			for b := range n {
				reach[a][b] = reach[a][b] || reach[k][b]
			}
		}
	}
	var out [][]int
	placed := make([]bool, n)
	for a := range n {
		if placed[a] || !reach[a][a] {
			continue
		}
		var cycle []int
		for b := a; b < n; b++ {
			if b == a || (reach[a][b] && reach[b][a]) {
				cycle = append(cycle, b)
				placed[b] = true
			}
		}
		out = append(out, cycle)
	}
	return out
}

// loadWatch follows each source's load on each box through a run, tick by
// tick: its calls over the run, each resource's use at the box's peak of
// it, and its own peak (MS v0.5 §11.6). Boxes and sources are in the
// scenario's order and the order of scenario.CallTrees.
type loadWatch struct {
	boxes, sources int
	calls          []float64 // [box·sources + source], summed over the run
	peak           []float64 // [box·resources + r], the box's highest use
	atPeak         []float64 // [(box·resources + r)·sources + source], at that peak
	own            []float64 // [(box·resources + r)·sources + source], the source's own highest
	capacity       []float64 // [box·resources + r], 0 without the resource
	use            []float64 // this tick's, as atPeak
	classes        []sim.ClassLoad
	loads          []sim.BoxLoad
}

func newLoadWatch(boxes, sources int) *loadWatch {
	n := boxes * resources
	return &loadWatch{boxes: boxes, sources: sources, calls: make([]float64, boxes*sources),
		peak: make([]float64, n), atPeak: make([]float64, n*sources), own: make([]float64, n*sources),
		capacity: make([]float64, n), use: make([]float64, n*sources)}
}

// tick reads the run's last tick.
func (w *loadWatch) tick(g game) {
	w.classes, w.loads = g.ClassLoads(w.classes[:0]), g.BoxLoads(w.loads[:0])
	clear(w.use)
	for _, c := range w.classes {
		w.calls[c.Box*w.sources+c.Tree] += c.Calls
		at := c.Box * resources
		w.use[(at+resCPU)*w.sources+c.Tree] += c.CPU
		w.use[(at+resIO)*w.sources+c.Tree] += c.IO
		w.use[(at+resMem)*w.sources+c.Tree] += c.Mem
	}
	for b, l := range w.loads {
		if l.Reached {
			at := b * resources
			w.capacity[at+resCPU], w.capacity[at+resIO], w.capacity[at+resMem] = l.VCPUs, 1, l.RAM
		}
	}
	for k := range w.peak {
		use := w.use[k*w.sources : (k+1)*w.sources]
		var total float64
		for t, u := range use {
			total += u
			w.own[k*w.sources+t] = max(w.own[k*w.sources+t], u)
		}
		if total > w.peak[k] {
			w.peak[k] = total
			copy(w.atPeak[k*w.sources:], use)
		}
	}
}

// LoadShare is a source's share of a box's calls over the healthy run and
// of each resource's use at the box's peak of it (MS v0.5 §11.6).
type LoadShare struct {
	Source     string  `json:"source"`
	CallsShare float64 `json:"calls_share"`
	// CPUShare, IOShare and MemoryShare are absent for a resource the box
	// lacks or no call uses.
	CPUShare    *float64 `json:"cpu_share,omitempty"`
	IOShare     *float64 `json:"io_share,omitempty"`
	MemoryShare *float64 `json:"memory_share,omitempty"`
}

// ReportLoad is a box several sources call, and each one's shares.
type ReportLoad struct {
	Box     string      `json:"box"`
	Sources []LoadShare `json:"sources"`
}

// shares are the per-source shares of each box several sources call, in
// the scenario's order of the boxes, each source in the order of the call
// trees; nil without such a box.
// @spec-link [[rule_heavy_hitter_warning]]
func (w *loadWatch) shares(s *scenario.Scenario) []ReportLoad {
	names := s.TreeSources()
	var out []ReportLoad
	for b := range w.boxes {
		calls := w.calls[b*w.sources : (b+1)*w.sources]
		total, n := 0.0, 0
		for _, c := range calls {
			total += c
			if c > 0 {
				n++
			}
		}
		if n < 2 {
			continue
		}
		rl := ReportLoad{Box: s.Architecture.Boxes[b].ID}
		for t, c := range calls {
			if c == 0 {
				continue
			}
			ls := LoadShare{Source: names[t].Name(), CallsShare: c / total}
			for r, p := range []**float64{&ls.CPUShare, &ls.IOShare, &ls.MemoryShare} {
				k := b*resources + r
				if w.peak[k] > 0 && w.capacity[k] > 0 {
					share := w.atPeak[k*w.sources+t] / w.peak[k]
					*p = &share
				}
			}
			rl.Sources = append(rl.Sources, ls)
		}
		out = append(out, rl)
	}
	return out
}

// heavyHitterWarnings warns, at each box several sources call, of each
// source under a tenth of its calls and over half of one resource's use at
// its peak, or whose own peak alone exceeds the box's capacity of one.
// @spec-link [[rule_heavy_hitter_warning]]
func heavyHitterWarnings(loads []ReportLoad, w *loadWatch, s *scenario.Scenario, add func(code, format string, args ...any)) {
	if w == nil {
		return
	}
	trees := map[string]int{}
	for t, src := range s.TreeSources() {
		trees[src.Name()] = t
	}
	boxes := map[string]int{}
	for i, b := range s.Architecture.Boxes {
		boxes[b.ID] = i
	}
	for _, rl := range loads {
		b := boxes[rl.Box]
		for _, ls := range rl.Sources {
			t := trees[ls.Source]
			for r, share := range []*float64{ls.CPUShare, ls.IOShare, ls.MemoryShare} {
				k := b*resources + r
				own := w.own[k*w.sources+t]
				switch {
				case share != nil && ls.CallsShare < heavyCallsShare && *share > heavyUseShare:
					add(WarnHeavyHitter, "%s is %s of %s's calls and %s of its %s use at its peak: a heavy hitter",
						ls.Source, percent(ls.CallsShare), rl.Box, percent(*share), resourceNames[r])
				case w.capacity[k] > 0 && own > w.capacity[k]:
					add(WarnHeavyHitter, "%s alone asks %s of %s's %s at its peak, above its capacity, %s: a heavy hitter",
						ls.Source, measure(own, fractionOfOne), rl.Box, resourceNames[r], measure(w.capacity[k], fractionOfOne))
				default:
					continue
				}
				break // one warning per source and box
			}
		}
	}
}

// inCalls: events lost, a backlog in calls.
const inCalls decimals = 1

// percent writes a share of one as a percentage, one decimal.
func percent(x float64) string { return measure(100*x, inMonths) + "%" }

// mapWatch follows, at each minute's end of a run, the figures of the map
// the report carries (MS v0.5 §21.5): each journey's blocked share, each
// workload's success, each third party's lost events, each I/O box's busy
// share and backlog.
type mapWatch struct {
	journeys     []int // the .blocked observables
	workloads    []int // the .success observables
	thirdParties []int // the .lost observables
	ioBoxes      []int // the boxes' scenario indexes
	m            *ReportMap
	loads        []sim.BoxLoad
}

// ReportMap is a run's figures of the map: absent for a map without a
// journey that requires another, a workload, a third party or a box whose
// calls meet an I/O queue.
// @spec-link [[rule_validator_report_contents]]
type ReportMap struct {
	Journeys     []MapJourney    `json:"journeys,omitempty"`
	Workloads    []MapWorkload   `json:"workloads,omitempty"`
	ThirdParties []MapThirdParty `json:"third_parties,omitempty"`
	IOBoxes      []MapIOBox      `json:"io_boxes,omitempty"`
}

// MapJourney is a journey that requires another: its highest minute's
// share of requests blocked, null when no minute measured it.
type MapJourney struct {
	Journey     string   `json:"journey"`
	MostBlocked *float64 `json:"most_blocked"`
}

// MapWorkload is a workload: its lowest minute's success, null without
// traffic.
type MapWorkload struct {
	Workload      string   `json:"workload"`
	LowestSuccess *float64 `json:"lowest_success"`
}

// MapThirdParty is a third party: its events lost over the run.
type MapThirdParty struct {
	ThirdParty string  `json:"third_party"`
	Lost       float64 `json:"lost"`
}

// MapIOBox is a box whose calls meet an I/O queue: its highest busy share
// and backlog at a minute's end.
type MapIOBox struct {
	Box            string  `json:"box"`
	HighestBusy    float64 `json:"highest_busy"`
	HighestBacklog float64 `json:"highest_backlog"`
}

// newMapWatch resolves the map's figures in g; nil for a map without any.
func newMapWatch(set *registry.Set, s *scenario.Scenario, g game) (*mapWatch, error) {
	w := &mapWatch{m: &ReportMap{}}
	var missing []string
	look := func(name string) int {
		i, ok := g.Lookup(name)
		if !ok {
			missing = append(missing, name)
		}
		return i
	}
	for _, src := range s.TreeSources() {
		if i, ok := g.Lookup(src.Name() + ".blocked"); ok && src.Workload == "" {
			w.journeys = append(w.journeys, i)
			w.m.Journeys = append(w.m.Journeys, MapJourney{Journey: src.Name()})
		}
	}
	for _, wl := range s.Architecture.Workloads {
		w.workloads = append(w.workloads, look("workload."+wl.ID+".success"))
		w.m.Workloads = append(w.m.Workloads, MapWorkload{Workload: wl.ID})
	}
	for _, tp := range s.Architecture.ThirdParties {
		w.thirdParties = append(w.thirdParties, look("third_party."+tp.ID+".lost"))
		w.m.ThirdParties = append(w.m.ThirdParties, MapThirdParty{ThirdParty: tp.ID})
	}
	for i, b := range s.Architecture.Boxes {
		if ioBox(set, s, b) {
			w.ioBoxes = append(w.ioBoxes, i)
			w.m.IOBoxes = append(w.m.IOBoxes, MapIOBox{Box: b.ID})
		}
	}
	if missing != nil {
		return nil, fmt.Errorf("the game has no observable %v", missing)
	}
	if len(w.journeys)+len(w.workloads)+len(w.thirdParties)+len(w.ioBoxes) == 0 {
		return nil, nil
	}
	return w, nil
}

// ioBox reports a box whose calls meet an I/O queue: its kind has disk
// input/output and a step there gives io_ops, or a backup can run (MS v0.5
// §23, D511): every box of such a kind then.
func ioBox(set *registry.Set, s *scenario.Scenario, b scenario.Box) bool {
	k, err := set.Components.Lookup(b.Kind)
	if err != nil || !k.Impl.Profile().IO {
		return false
	}
	if backupCanRun(s) {
		return true
	}
	for _, tree := range s.CallTrees() {
		for _, st := range tree {
			if st.Box == b.ID && st.IOOps > 0 {
				return true
			}
		}
	}
	return false
}

// minute reads the figures at a minute's end.
// @spec-link [[rule_workloads_beyond_customers]]
// @spec-link [[rule_third_party_events_lost_when_rejected]]
func (w *mapWatch) minute(g game) {
	for k, i := range w.journeys {
		if v := g.OmniscientValue(i); v.Data {
			j := &w.m.Journeys[k]
			if j.MostBlocked == nil || v.Float > *j.MostBlocked {
				x := v.Float
				j.MostBlocked = &x
			}
		}
	}
	for k, i := range w.workloads {
		if v := g.OmniscientValue(i); v.Data {
			wl := &w.m.Workloads[k]
			if wl.LowestSuccess == nil || v.Float < *wl.LowestSuccess {
				x := v.Float
				wl.LowestSuccess = &x
			}
		}
	}
	for k, i := range w.thirdParties {
		if v := g.OmniscientValue(i); v.Data {
			w.m.ThirdParties[k].Lost += v.Float
		}
	}
	if len(w.ioBoxes) == 0 {
		return
	}
	w.loads = g.BoxLoads(w.loads[:0])
	for k, b := range w.ioBoxes {
		io := &w.m.IOBoxes[k]
		io.HighestBusy = max(io.HighestBusy, w.loads[b].IOBusy)
		io.HighestBacklog = max(io.HighestBacklog, w.loads[b].IOBacklog)
	}
}
