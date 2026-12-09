package cli

// @spec-link [[api_author_commands]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/view"
)

var authorAlertCommand = command{
	group:   "author",
	name:    "alert",
	usage:   "<game.json> set <rule> <condition> | delete <rule> | ack <rule> | list [--json]",
	summary: "set, delete or acknowledge an alert rule, or list the rules",
	run:     runAuthorAlert,
}

func runAuthorAlert(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	asJSON := fs.Bool("json", false, "print the documents instead of short text")
	pos, status, ok := authorArgs(fs, args, 2, 4)
	if !ok {
		return status
	}
	want := map[string]int{"set": 4, "delete": 3, "ack": 3, "list": 2}
	if n, known := want[pos[1]]; !known || n != len(pos) {
		fs.Usage()
		return exitUsage
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		var n int64
		var err error
		switch pos[1] {
		case "list":
			d := httpapi.Alerts(a.s, view.Player)
			if *asJSON {
				return printJSON(c, e, d)
			}
			for _, r := range d.Alerts {
				fmt.Fprintf(e.stdout, "alert %s: %s, %s\n", r.Rule, r.Condition, r.State)
			}
			return exitOK
		case "set":
			n, err = a.s.AlertSet(pos[2], pos[3])
		case "delete":
			n, err = a.s.AlertDelete(pos[2])
		case "ack":
			n, err = a.s.AlertAck(pos[2])
		}
		if err != nil {
			return a.refusal(c, e, *asJSON, err)
		}
		return accepted(c, e, *asJSON, n)
	})
}
