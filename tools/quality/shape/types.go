package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// The two limits a type can pass.
const (
	kindMethods = "methods"
	kindFields  = "fields"
)

// Statuses of a finding: Within is a listed type at or under its ceiling;
// Unlisted, Over and Stale are the failures.
const (
	statusWithin   = "within"
	statusUnlisted = "unlisted"
	statusOver     = "over"
	statusStale    = "stale"
)

// TypeFinding is one type over a per-type limit, or one exception line.
type TypeFinding struct {
	Dir     string `json:"dir"`
	Name    string `json:"name"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Kind    string `json:"kind"`
	Value   int    `json:"value"`
	Limit   int    `json:"limit"`
	Ceiling int    `json:"ceiling,omitempty"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
}

func (f TypeFinding) key() string { return f.Dir + " " + f.Name + " " + f.Kind }

// typeFindings lists every type over a limit, unlisted until an exceptions
// file is applied.
func typeFindings(methods, fields map[string]*Offender) []TypeFinding {
	out := []TypeFinding{}
	add := func(set map[string]*Offender, kind string, limit int) {
		for _, o := range set {
			if o.Value > limit {
				out = append(out, TypeFinding{Dir: filepath.ToSlash(filepath.Dir(o.File)), Name: o.Name, File: o.File, Line: o.Line, Kind: kind, Value: o.Value, Limit: limit, Status: statusUnlisted})
			}
		}
	}
	add(methods, kindMethods, maxMethods)
	add(fields, kindFields, maxFields)
	sortFindings(out)
	return out
}

func sortFindings(f []TypeFinding) {
	sort.Slice(f, func(i, j int) bool { return f[i].key() < f[j].key() })
}

// ReadExceptions reads the exceptions list: one line per type, "#" starts a
// comment, fields separated by blanks:
//
//	<package dir> <type> <methods|fields> <ceiling> <reason...>
func ReadExceptions(r io.Reader) ([]TypeFinding, error) {
	var out []TypeFinding
	seen := map[string]bool{}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 5 {
			return nil, fmt.Errorf("exceptions line %d: want <dir> <type> <methods|fields> <ceiling> <reason>", n)
		}
		ceiling, err := strconv.Atoi(f[3])
		if err != nil || ceiling < 1 {
			return nil, fmt.Errorf("exceptions line %d: ceiling %q is not a count", n, f[3])
		}
		limit := maxMethods
		switch f[2] {
		case kindMethods:
		case kindFields:
			limit = maxFields
		default:
			return nil, fmt.Errorf("exceptions line %d: limit %q is neither methods nor fields", n, f[2])
		}
		e := TypeFinding{Dir: f[0], Name: f[1], Kind: f[2], Limit: limit, Ceiling: ceiling, Reason: strings.Join(f[4:], " ")}
		if seen[e.key()] {
			return nil, fmt.Errorf("exceptions line %d: %s listed twice", n, e.key())
		}
		seen[e.key()] = true
		out = append(out, e)
	}
	return out, sc.Err()
}

// ApplyExceptions sets each finding's status against the list and adds the
// stale lines (a listed type at or under its limit, or gone). It returns the
// failures and the notices, one sentence each: a ceiling above its type's
// count is a notice, as it only falls.
func ApplyExceptions(found, exceptions []TypeFinding) (all []TypeFinding, failures, notices []string) {
	all = []TypeFinding{}
	listed := map[string]TypeFinding{}
	for _, e := range exceptions {
		listed[e.key()] = e
	}
	for _, f := range found {
		e, ok := listed[f.key()]
		delete(listed, f.key())
		switch {
		case !ok:
			failures = append(failures, fmt.Sprintf("%s %s: %d %s, over %d and not in the exceptions list", f.Dir, f.Name, f.Value, f.Kind, f.Limit))
		case f.Value > e.Ceiling:
			f.Status, f.Ceiling, f.Reason = statusOver, e.Ceiling, e.Reason
			failures = append(failures, fmt.Sprintf("%s %s: %d %s, over its ceiling %d", f.Dir, f.Name, f.Value, f.Kind, e.Ceiling))
		default:
			f.Status, f.Ceiling, f.Reason = statusWithin, e.Ceiling, e.Reason
			if f.Value < e.Ceiling {
				notices = append(notices, fmt.Sprintf("%s %s: %d %s, its ceiling %d can fall to %d", f.Dir, f.Name, f.Value, f.Kind, e.Ceiling, f.Value))
			}
		}
		all = append(all, f)
	}
	for _, e := range listed {
		e.Status = statusStale
		all = append(all, e)
		failures = append(failures, fmt.Sprintf("%s %s: listed for %s, but not over %d: remove its line", e.Dir, e.Name, e.Kind, e.Limit))
	}
	sortFindings(all)
	sort.Strings(failures)
	sort.Strings(notices)
	return all, failures, notices
}

// checkTypes applies the exceptions file to the report and prints the
// failures and notices on stderr; it tells whether the types pass.
func checkTypes(r *Report, path string) (bool, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	exceptions, err := ReadExceptions(strings.NewReader(string(src)))
	if err != nil {
		return false, err
	}
	var failures, notices []string
	r.Types, failures, notices = ApplyExceptions(r.Types, exceptions)
	for _, n := range notices {
		fmt.Fprintln(os.Stderr, "shape: ceiling can fall:", n)
	}
	for _, m := range failures {
		fmt.Fprintln(os.Stderr, "shape: per-type limit:", m)
	}
	return len(failures) == 0, nil
}
