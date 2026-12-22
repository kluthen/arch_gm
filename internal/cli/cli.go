// Package cli holds archgm's commands: the player commands under game, the
// author commands under author, and the headless tools at the top level.
// Each command lives in a file of its own and is registered in the command
// table (commands.go).
package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// Exit statuses.
// @spec-link [[module_cli_commands]]
const (
	exitOK       = 0 // success
	exitRejected = 1 // rejected or invalid
	exitUsage    = 2 // usage, I/O or connection error
)

// env is what a command writes to.
type env struct {
	stdout io.Writer
	stderr io.Writer
	// commands is the command table, for a command that documents the
	// others (catalog); through env, not the variable, which refers to it.
	commands []command
}

// command is one entry of the command table.
type command struct {
	group   string // "", "game" or "author"
	name    string
	usage   string // arguments after the command's name
	summary string
	run     func(c command, args []string, e *env) int
	class   class // set where the command is registered (commands.go)
}

// as is the command registered with class k.
func (c command) as(k class) command {
	c.class = k
	return c
}

func (c command) fullName() string {
	return strings.TrimSpace(c.group + " " + c.name)
}

// Run runs the command named by args (the arguments after the program
// name) and returns the process's exit status.
// @spec-link [[module_cli_commands]]
func Run(args []string, stdout, stderr io.Writer) int {
	e := &env{stdout: stdout, stderr: stderr, commands: commands}
	if len(args) == 0 {
		usage(e.stderr)
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage(e.stdout)
		return exitOK
	}

	group, rest := "", args
	if isGroup(args[0]) {
		group, rest = args[0], args[1:]
		if len(rest) == 0 {
			fmt.Fprintf(e.stderr, "archgm: %s needs a command\n", group)
			usage(e.stderr)
			return exitUsage
		}
	}
	for _, c := range commands {
		if c.group == group && c.name == rest[0] {
			if refusePlayerOnly(c, e) {
				return exitRejected
			}
			return c.run(c, rest[1:], e)
		}
	}
	fmt.Fprintf(e.stderr, "archgm: unknown command %q\n", strings.Join(args[:len(args)-len(rest)+1], " "))
	usage(e.stderr)
	return exitUsage
}

func isGroup(name string) bool {
	for _, c := range commands {
		if c.group != "" && c.group == name {
			return true
		}
	}
	return false
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: archgm <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-20s %s\n", c.fullName(), c.summary)
	}
}

// newFlags returns the flag set of command c, printing its errors and its
// usage on stderr.
func newFlags(c command, e *env) *flag.FlagSet {
	fs := flag.NewFlagSet(c.fullName(), flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	fs.Usage = func() {
		fmt.Fprintf(e.stderr, "usage: archgm %s\n", strings.TrimSpace(c.fullName()+" "+c.usage))
		fs.PrintDefaults()
	}
	return fs
}
