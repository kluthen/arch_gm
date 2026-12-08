package cli

// @spec-link [[api_author_commands]]

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kluthen/arch_gm/internal/session"
)

var authorActCommand = command{
	group:   "author",
	name:    "act",
	usage:   "<game.json> <kind> [<target>] [--param k=v]... [--json]",
	summary: "submit an action for the tick the game is at",
	run:     runAuthorAct,
}

// params is the repeated --param k=v flag. A value that reads as JSON is
// that JSON value; any other value is a string, so --param size=vm-2 and
// --param 'size="vm-2"' are the same.
type params map[string]json.RawMessage

func (p params) String() string { return "" }

func (p params) Set(text string) error {
	k, v, ok := strings.Cut(text, "=")
	if !ok || k == "" {
		return fmt.Errorf("%q is not k=v", text)
	}
	if _, dup := p[k]; dup {
		return fmt.Errorf("parameter %s given twice", k)
	}
	if json.Valid([]byte(v)) {
		p[k] = json.RawMessage(v)
	} else {
		p[k] = jsonText(v)
	}
	return nil
}

// jsonText is text as a JSON string.
func jsonText(text string) json.RawMessage {
	data, err := json.Marshal(text)
	if err != nil {
		panic(fmt.Sprintf("cli: %v", err))
	}
	return data
}

// acceptedReport is an accepted submission: the tick it is stamped with.
type acceptedReport struct {
	API  int   `json:"api"`
	Tick int64 `json:"tick"`
}

func runAuthorAct(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	ps := params{}
	fs.Var(ps, "param", "a parameter, k=v; repeat for each")
	asJSON := fs.Bool("json", false, "print the documents instead of short text")
	pos, status, ok := authorArgs(fs, args, 2, 3)
	if !ok {
		return status
	}
	target := ""
	if len(pos) == 3 {
		target = pos[2]
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		n, err := a.s.Act(pos[1], target, ps)
		if err != nil {
			return a.refusal(c, e, *asJSON, err)
		}
		return accepted(c, e, *asJSON, n)
	})
}

// accepted prints an accepted submission.
func accepted(c command, e *env, asJSON bool, n int64) int {
	if asJSON {
		return printJSON(c, e, acceptedReport{API: session.API, Tick: n})
	}
	fmt.Fprintf(e.stdout, "accepted, stamped tick %d\n", n)
	return exitOK
}
