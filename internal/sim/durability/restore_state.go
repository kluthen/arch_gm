package durability

// A restore's record and the state split off it (MS v0.5.2 §8, §13.1): one
// record per box, restoreState, holding its phase state (restoreStage), its
// leg state (restoreLegs) and its way state (restoreWay), each type with its
// own logic on its own receiver. None holds a pointer to what lies outside
// durability's types: the restores, which run the phases, read those and hand
// each type the values it needs.
//

// restoreState is one restore or test, kept per box: the box it restores
// into and the box whose data it is (the same, unless a test); its data, mode
// and copy (its policy, target and point) and, for a point in time, the
// chosen time; the share it covers; whether the copy was proved and is usable
// (hidden); the tick it started and the loss it answers (the same, with no
// loss told); the data's size then; and its phase, legs and way.
// @spec-link [[specification_sim_restore]]
// @spec-link [[specification_sim_restore_state]]
type restoreState struct {
	box, src int
	test     bool
	image    bool
	data     int
	mode     restoreMode
	policy   string
	from     string
	point    int64
	at       int64
	share    float64
	proved   bool
	usable   bool
	started  int64
	lossAt   int64
	sizeGB   float64
	stage    restoreStage
	legs     restoreLegs
	way      restoreWay
}

// restoreStage is a restore's phase state: its phase, the tick its start
// ends, and whether its copy is paused.
// @spec-link [[specification_sim_restore_state]]
type restoreStage struct {
	phase  restorePhase
	end    int64
	paused bool
}

// restoreLegs is a restore's leg state: the GB its copy leg and its log leg
// move (the log replayed as much as it moved).
// @spec-link [[specification_sim_restore_state]]
type restoreLegs struct {
	copyGB float64
	logGB  float64
}

// restoreWay is how a restore's copy reaches its box: the log's target for a
// point in time ("" for none), whether the copy is a dump's, and the
// removable disk it reads (the part's index, −1 for none).
// @spec-link [[specification_sim_restore_state]]
type restoreWay struct {
	logFrom string
	dump    bool
	disk    int
}

// imageFits tells whether restore r names what it can: data its box holds,
// or an image restore that is a full, whole restore of the box's own image.
func (r *restoreState) imageFits() bool {
	if !r.image {
		return r.data >= 0
	}
	return !r.test && r.mode == restoreFull && r.share == 1 && r.legs.logGB == 0 && r.box == r.src
}

// restoring tells whether box i is restoring: a full or a point-in-time
// restore into it, not a test.
// @spec-link [[specification_sim_restore]]
func (r *restoreState) restoring() bool { return !r.test && r.mode != restorePartial }

// lossCover is restore r as the losses read it: its data, its copy's point,
// whether it is partial, and none for a test or an image restore.
func (r *restoreState) lossCover() lossCover {
	return lossCover{Data: r.data, At: r.at, Partial: r.mode == restorePartial, None: r.test || r.image}
}

// describe is restore r as planning reads it (restorePlan), its current
// phase's transfer left out.
func (r *restoreState) describe() restorePlan {
	return restorePlan{Box: r.box, Phase: r.stage.phase, End: r.stage.end, Disk: r.way.disk, Proved: r.proved, Dump: r.way.dump, Mode: r.mode,
		From: r.from, LogFrom: r.way.logFrom, CopyGB: r.legs.copyGB, LogGB: r.legs.logGB}
}

// source is the target restore r reads in its phase: the log's while it
// moves the log, the copy's otherwise.
func (r *restoreState) source() string { return r.way.source(r.from, r.stage.logging()) }

// leg is the GB restore r's phase p moves, 0 for a phase it skips.
func (r *restoreState) leg(p restorePhase) float64 { return r.legs.of(p, r.mode == restorePointInTime) }

// startEnded tells whether the start ends by tick t.
func (s *restoreStage) startEnded(t int64) bool { return s.phase == restoreStarting && t >= s.end }

// logging tells whether the restore moves its log.
func (s *restoreStage) logging() bool { return s.phase == restoreLogging }

// toFetch moves the restore from its start to the fetch of its carried disk.
func (s *restoreStage) toFetch() { s.phase = restoreFetching }

// beforeCopy puts the restore just before its copy, which its next phase
// enters.
func (s *restoreStage) beforeCopy() { s.phase = restoreCopying - 1 }

// next moves the restore on to its next phase, and says it.
func (s *restoreStage) next() restorePhase {
	s.phase++
	return s.phase
}

// pause sets whether the copy is paused, and tells whether that changed.
func (s *restoreStage) pause(on bool) bool {
	if s.paused == on {
		return false
	}
	s.paused = on
	return true
}

// fits tells whether a restore in this phase, whose box is dest, is in the
// phase transfer x, read from box from, belongs to.
func (s *restoreStage) fits(x transfer, from, dest int) bool {
	if x.Phase() == transferReplaying {
		return s.phase == restoreReplaying && from == dest
	}
	return s.phase == restoreCopying || s.phase == restoreLogging
}

// total is the GB both legs move.
func (l *restoreLegs) total() float64 { return l.copyGB + l.logGB }

// cover keeps of the copy leg only the share a partial restore moves.
func (l *restoreLegs) cover(share float64) { l.copyGB *= share }

// of is the GB phase p moves: the copy in the copy phase, the log in a point
// in time's log and replay phases, 0 in any other.
func (l *restoreLegs) of(p restorePhase, pointInTime bool) float64 {
	switch {
	case p == restoreCopying:
		return l.copyGB
	case (p == restoreLogging || p == restoreReplaying) && pointInTime:
		return l.logGB
	}
	return 0
}

// carried tells whether the copy is on a removable disk a courier carries.
func (w *restoreWay) carried() bool { return w.disk >= 0 }

// source is the target the restore reads: the log's while logging, the
// copy's from otherwise.
func (w *restoreWay) source(from string, logging bool) string {
	if logging {
		return w.logFrom
	}
	return from
}
