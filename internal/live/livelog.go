package live

// @spec-link [[specification_offer_speed_wait_and_strides]]

import (
	"encoding/json"
	"os"
)

// The live log's events.
const (
	LogJoin  = "join"
	LogLeave = "leave"
	LogSpeed = "speed"
	LogEnd   = "end"
)

// LogTimeLayout is the live log's real time: RFC 3339, UTC, to the
// millisecond.
const LogTimeLayout = "2006-01-02T15:04:05.000Z"

// LogLine is one line of a game's live log (<data>/games/<id>.live.ndjson),
// appended at every join, leave and speed change and at the game's end:
// one JSON object per line, its keys in this order. It is not game state
// and never part of the save; the playtest launcher reads it.
// @spec-link [[specification_server_data_directory]]
type LogLine struct {
	// Event is join, leave, speed or end.
	Event string `json:"event"`
	// Tick is the game's tick then.
	Tick int64 `json:"tick"`
	// RealTime is the driver's clock then, in LogTimeLayout.
	RealTime string `json:"real_time"`
	// Status is the game's status after it: running after a join or a
	// speed change, stopped after a leave, ended at the end.
	Status string `json:"status"`
	// Target is the target speed after it: 1, 10, 100, 1000, 10000 or
	// max; 1 after a leave or the end.
	Target string `json:"target"`
	// Reason is why: join for a join; leave, shutdown or lease_expired (no
	// stream held the join's lease for 30 seconds) for a leave; for a
	// speed change player (the player's change), alert (the drop to x1),
	// offer (an offer opened: the drop to x1, held by nothing),
	// until_reached (a run-until bound, back to x1) or alert_released
	// (the last alert holding the speed released, the speed unchanged);
	// ended for the end.
	Reason string `json:"reason"`
}

// logChange appends change c to the game's live log, when the driver has
// a data directory. A failure is logged: the live log is not game state.
// @spec-link [[rule_live_log_beside_save]]
// @spec-link [[specification_server_data_directory]]
func (g *Game) logChange(c Change) {
	if g.d.opt.Data == "" {
		return
	}
	line := LogLine{Tick: g.s.Tick(), RealTime: c.Real.UTC().Format(LogTimeLayout),
		Status: string(c.Status), Target: c.Target, Reason: string(c.Reason)}
	switch c.Reason {
	case ReasonJoin:
		line.Event = LogJoin
	case ReasonLeave, ReasonShutdown, ReasonLeaseExpired:
		line.Event = LogLeave
	case ReasonPlayer, ReasonAlert, ReasonOffer, ReasonUntil, ReasonAlertReleased:
		line.Event = LogSpeed
	case ReasonEnded:
		line.Event = LogEnd
	default:
		return
	}
	data, err := json.Marshal(line)
	if err == nil {
		err = appendLine(LogPath(g.d.opt.Data, g.id), append(data, '\n'))
	}
	if err != nil {
		g.d.opt.Logf("live: game %s: appending to its live log: %v", g.id, err)
	}
}

// appendLine appends data to the file at path, made if it is missing.
func appendLine(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
