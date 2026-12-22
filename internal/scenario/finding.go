package scenario

// @spec-link [[req_validator]]

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// The validator's file stages (MS §12.1).
const (
	StageParse     = 1 // the YAML subset; format and version known
	StageSchema    = 2 // every field known and typed, required present, in range, registered
	StageSemantics = 3 // references and semantics
)

// The finding codes of stage 1 beside the reader's (reader.go), whose codes
// are stage 1 codes unchanged. A code, once given, is never reused for
// another rule.
const (
	CodeUnknownFormat      = "unknown_format"      // format is not archgm/scenario
	CodeUnsupportedVersion = "unsupported_version" // version is not one this engine reads
	CodeJSONSyntax         = "json_syntax"         // a scenario given as JSON is not JSON
	CodeJSONTrailingData   = "json_trailing_data"  // something after the JSON document
	CodeJSONDuplicateKey   = "json_duplicate_key"  // a key given twice in a JSON object
)

// The finding codes of stage 2.
const (
	CodeUnknownField  = "unknown_field"    // a field this engine does not know
	CodeMissingField  = "missing_field"    // a required field absent
	CodeWrongType     = "wrong_type"       // a value of the wrong kind (a number for a duration)
	CodeBadValue      = "bad_value"        // a value outside its syntax
	CodeOutOfRange    = "out_of_range"     // a value outside its range, or a list of the wrong length
	CodeUnknownValue  = "unknown_value"    // a word outside its field's list (expect: maybe)
	CodeUnknownKind   = "unknown_kind"     // a kind (or a size's for) not in the registry
	CodeUnknownModel  = "unknown_model"    // a trait model the segment kind does not accept
	CodeUnknownTiming = "unknown_timing"   // an event timing not in the registry
	CodeUnknownAction = "unknown_action"   // an action not in the registry
	CodeNotWholeMin   = "not_whole_minute" // start or end not on a whole minute
)

// Finding is one reason a scenario file is refused before any run.
// @spec-link [[entity_scenario_finding]]
type Finding struct {
	Stage int
	Code  string
	// Path names the offending node (events[1].timing.window.to); it is
	// empty for the document as a whole.
	Path string
	// Line and Column locate the node, from 1; 0 when the finding is about
	// the whole file or no line is known.
	Line, Column int
	Message      string
}

func (f Finding) String() string {
	var b strings.Builder
	if f.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", f.Line)
	}
	if f.Path != "" {
		b.WriteString(f.Path + ": ")
	}
	b.WriteString(f.Message)
	return b.String()
}

// Findings is the error the loader returns: the findings of the first stage
// that has any, in document order.
type Findings []Finding

func (fs Findings) Error() string {
	lines := make([]string, len(fs))
	for i, f := range fs {
		lines[i] = f.String()
	}
	return strings.Join(lines, "\n")
}

// Stage is the stage the findings come from.
func (fs Findings) Stage() int {
	if len(fs) == 0 {
		return 0
	}
	return fs[0].Stage
}

// sortFindings puts a stage's findings in document order: by line, then
// column, a finding without a line first; findings at one place keep the
// order they were made in.
// @spec-link [[entity_scenario_finding]]
func sortFindings(fs Findings) {
	slices.SortStableFunc(fs, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
}

// fromRefusals makes the reader's refusals stage 1 findings, codes unchanged.
// @spec-link [[entity_scenario_finding]]
func fromRefusals(rs Refusals) Findings {
	fs := make(Findings, len(rs))
	for i, r := range rs {
		fs[i] = Finding{Stage: StageParse, Code: r.Code, Path: r.Path, Line: r.Line, Column: r.Column, Message: r.Message}
	}
	return fs
}
