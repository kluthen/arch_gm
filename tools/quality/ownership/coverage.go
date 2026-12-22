package ownership

// The coverage check: the rules hold only the owners the table lists, so a
// package missing from it would skip them unseen. Every package is listed by
// an owner, with a type or a file, or by an "exempt" record. (A type or file
// the table names that is gone fails in Check, a file two owners claim in
// ParseTable.)

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Coverage fails on a package of dirs (relative to root) that the table neither
// has an owner for nor exempts, naming the records to add, and on an
// exemption of a package that is not in dirs or that an owner lists.
func Coverage(root string, t *Table, dirs []string) error {
	owned := t.ownedDirs()
	var bad []string
	for _, d := range dirs {
		if owned[d] || slices.Contains(t.Exempt, d) {
			continue
		}
		records, err := missingRecords(root, d)
		if err != nil {
			return err
		}
		bad = append(bad, records)
	}
	for _, d := range t.Exempt {
		switch {
		case !slices.Contains(dirs, d):
			bad = append(bad, fmt.Sprintf("exempt %s: no such package; remove the record", d))
		case owned[d]:
			bad = append(bad, fmt.Sprintf("exempt %s: an owner lists it; remove the record", d))
		}
	}
	if len(bad) == 0 {
		return nil
	}
	return errors.New("the table of owners (owners.txt) does not cover the packages:\n" + strings.Join(bad, "\n"))
}

// ownedDirs are the packages an owner lists a type or a file of.
func (t *Table) ownedDirs() map[string]bool {
	out := map[string]bool{}
	for _, o := range t.Owners {
		for _, k := range o.Types {
			dir, _, _ := strings.Cut(k, " ")
			out[dir] = true
		}
		for _, f := range o.Files {
			out[path.Dir(f)] = true
		}
	}
	return out
}

// missingRecords says what to add for the unlisted package in dir.
func missingRecords(root, dir string) (string, error) {
	names, err := filepath.Glob(filepath.Join(root, dir, "*.go"))
	if err != nil {
		return "", err
	}
	var files []string
	for _, n := range names {
		if codeFile(n) {
			files = append(files, dir+"/"+filepath.Base(n))
		}
	}
	name := path.Base(dir)
	return fmt.Sprintf("%s: no owner lists it; add\n  owner %s\n  type  %s %s <its state types>\n  files %s %s\n  done  %s\nor, if it holds no state of the game:\n  exempt %s",
		dir, name, name, dir, name, strings.Join(files, " "), name, dir), nil
}
