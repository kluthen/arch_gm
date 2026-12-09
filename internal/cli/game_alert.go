package cli

// @spec-link [[api_player_client]]
// @spec-link [[req_player_cli]]

import (
	"context"
	"io"

	"github.com/kluthen/arch_gm/internal/httpapi"
)

var gameAlertCommand = command{
	group:   "game",
	name:    "alert",
	usage:   "set <rule> <condition> | delete <rule> | ack <rule> | list [--server <url>] [--game <id>] [--json]",
	summary: "set, delete or acknowledge an alert rule, or list the rules",
	run:     runGameAlert,
}

func runGameAlert(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	pos, status, ok := g.parse(args, 1, 3)
	if !ok {
		return status
	}
	want := map[string]int{"set": 3, "delete": 2, "ack": 2, "list": 1}
	if n, known := want[pos[0]]; !known || n != len(pos) {
		g.fs.Usage()
		return exitUsage
	}
	ctx := context.Background()
	id, status, ok := g.gameID(ctx)
	if !ok {
		return status
	}
	var n httpapi.Accepted
	var err error
	switch pos[0] {
	case "list":
		d, err := g.cl.Alerts(ctx, id)
		if err != nil {
			return g.fail(err)
		}
		return g.print(d, func(w io.Writer) { writeAlerts(w, d.Rules()) })
	case "set":
		n, err = g.cl.AlertSet(ctx, id, pos[1], pos[2])
	case "delete":
		n, err = g.cl.AlertDelete(ctx, id, pos[1])
	case "ack":
		n, err = g.cl.AlertAck(ctx, id, pos[1])
	}
	if err != nil {
		return g.fail(err)
	}
	return accepted(c, e, g.json(), n.Tick)
}
