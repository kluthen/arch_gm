// Package scenario is the scenario format (MS §10): its strict YAML reader,
// and from later chunks its types, decoding, canonical JSON and schema.
package scenario

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

// The reader's limits (MS §10.1, §14.6).
const (
	// MaxFileSize is the largest scenario file read, in bytes: 1 MiB.
	MaxFileSize = 1 << 20
	// MaxDepth is the deepest nesting read: the document's top collection
	// is at depth 1, and a collection at depth 33 is refused. A v0.1
	// scenario nests about six deep.
	MaxDepth = 32

	// parserDepthBound stops the parser, through the loaderlimits plugin,
	// once a single style (flow or block) nests past it. The plugin counts
	// each style on its own, so it cannot enforce MaxDepth on a file that
	// mixes them; the reader does, while it walks the tree (MS §10.1's
	// fallback). The bound sits above MaxDepth so that ordinary refusals
	// come from the walk, with their path, and only a pathological file
	// meets the parser's, with its line alone.
	parserDepthBound = 2 * MaxDepth

	// maxRefusals is the most refusals one reading reports; a file that
	// earns more ends with a CodeTooMany refusal.
	maxRefusals = 100

	// maxPathKey is the longest key a path shows in full, in bytes.
	maxPathKey = 64
)

// The refusal codes.
const (
	CodeTooLarge          = "too_large"               // the file is over MaxFileSize
	CodeTooDeep           = "too_deep"                // nesting past MaxDepth
	CodeSyntax            = "yaml_syntax"             // not YAML
	CodeEmpty             = "yaml_empty"              // no document
	CodeMultipleDocuments = "yaml_multiple_documents" // a second document
	CodeAnchor            = "yaml_anchor"             // &name
	CodeAlias             = "yaml_alias"              // *name
	CodeMergeKey          = "yaml_merge_key"          // <<
	CodeExplicitTag       = "yaml_explicit_tag"       // !!type, !name, !
	CodeDuplicateKey      = "yaml_duplicate_key"      // a key given twice in a mapping
	CodeTooMany           = "yaml_too_many_refusals"  // more than maxRefusals
)

// Refusal is one reason a file is not read.
type Refusal struct {
	Code string
	// Line and Column locate the offending node, from 1; Line is 0 when the
	// refusal is about the whole file (CodeTooLarge).
	Line, Column int
	// Path names the offending node (events[1].timing.window.to); it is
	// empty for the document itself, and for the parser's refusals, which
	// come before there is a tree.
	Path    string
	Message string
}

func (r Refusal) String() string {
	var b strings.Builder
	if r.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", r.Line)
	}
	if r.Path != "" {
		b.WriteString(r.Path + ": ")
	}
	b.WriteString(r.Message)
	return b.String()
}

// Refusals is the error Read returns: every refusal, in document order.
type Refusals []Refusal

func (rs Refusals) Error() string {
	lines := make([]string, len(rs))
	for i, r := range rs {
		lines[i] = r.String()
	}
	return strings.Join(lines, "\n")
}

// Kind is a node's kind.
type Kind int

const (
	ScalarNode Kind = iota + 1
	SequenceNode
	MappingNode
)

func (k Kind) String() string {
	switch k {
	case ScalarNode:
		return "scalar"
	case SequenceNode:
		return "sequence"
	case MappingNode:
		return "mapping"
	}
	return "Kind(" + strconv.Itoa(int(k)) + ")"
}

// Node is one node of a scenario read within the subset: no anchor, alias,
// merge key or explicit tag, no duplicate key, at most MaxDepth deep.
type Node struct {
	Kind Kind
	// Tag is the tag YAML resolved from the plain text (!!str, !!int,
	// !!float, !!bool, !!null, !!timestamp, !!seq, !!map): never one the
	// file wrote.
	Tag string
	// Value is a scalar's text, as YAML read it (quotes removed, a block
	// scalar's lines joined).
	Value        string
	Line, Column int
	// Content holds a sequence's items, or a mapping's keys and values
	// alternately: key, value, key, value.
	Content []*Node
	// YAML is the parser's node, for decoding through the YAML library.
	YAML *yaml.Node

	parent *Node // nil at the top
	// The step from the parent: a key's text for a mapping's key and value
	// (keyed false for a non-scalar key), or an index in a sequence.
	key   string
	keyed bool
	index int
}

// Path names the node from the document's top, in the form
// events[1].timing.window.to: a sequence item by its index from 0, a
// mapping's key and value by the key. A key other than letters, digits,
// '_' and '-' is quoted (["a.b"]), and cut at 64 bytes; a non-scalar key
// shows as [?]. The top node's path is empty.
// @spec-link [[api_strict_yaml_reader]]
func (n *Node) Path() string {
	var steps []*Node
	for s := n; s.parent != nil; s = s.parent {
		steps = append(steps, s)
	}
	var b strings.Builder
	for i := len(steps) - 1; i >= 0; i-- {
		s := steps[i]
		switch {
		case s.parent.Kind == SequenceNode:
			b.WriteString("[" + strconv.Itoa(s.index) + "]")
		case !s.keyed:
			b.WriteString("[?]")
		case plainKey.MatchString(s.key) && len(s.key) <= maxPathKey:
			if b.Len() > 0 {
				b.WriteByte('.')
			}
			b.WriteString(s.key)
		default:
			k := s.key
			if len(k) > maxPathKey {
				cut := maxPathKey
				for cut > 0 && !utf8.RuneStart(k[cut]) {
					cut--
				}
				k = k[:cut] + "…"
			}
			b.WriteString("[" + strconv.Quote(k) + "]")
		}
	}
	return b.String()
}

var plainKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Read reads a scenario file's bytes into its node tree, or refuses it. A
// file over MaxFileSize is refused before it is parsed; then the parser
// stops past parserDepthBound in one style, and the walk refuses nesting
// past MaxDepth, anchors, aliases, merge keys, explicit tags, duplicate
// keys and a second document, each with its line and path. The error,
// when there is one, is Refusals. Read knows no field: typed decoding and
// unknown fields are the decoder's.
// @spec-link [[rule_scenario_input_bounded]]
func Read(data []byte) (*Node, error) {
	if len(data) > MaxFileSize {
		return nil, Refusals{{
			Code:    CodeTooLarge,
			Message: fmt.Sprintf("the file is %d bytes, over the %d-byte (1 MiB) limit", len(data), MaxFileSize),
		}}
	}
	return read(data)
}

// ReadFrom reads a scenario from r, reading at most one byte past
// MaxFileSize, and refuses it as Read does.
// @spec-link [[rule_scenario_input_bounded]]
func ReadFrom(r io.Reader) (*Node, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileSize {
		return nil, Refusals{{
			Code:    CodeTooLarge,
			Message: fmt.Sprintf("the file is over the %d-byte (1 MiB) limit", MaxFileSize),
		}}
	}
	return read(data)
}

// @spec-link [[api_strict_yaml_reader]]
// @spec-link [[rule_scenario_yaml_strict_subset]]
func read(data []byte) (*Node, error) {
	tooDeep := false
	limits := loaderlimits.New(loaderlimits.DepthFunc(func(depth int, _ *loaderlimits.DepthContext) error {
		if depth > parserDepthBound {
			tooDeep = true
			return fmt.Errorf("nesting deeper than %d", MaxDepth)
		}
		return nil
	}))
	loader, err := yaml.NewLoader(bytes.NewReader(data), yaml.WithPlugin(limits))
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := loader.Load(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, Refusals{{Code: CodeEmpty, Line: 1, Column: 1, Message: "the file holds no YAML document"}}
		}
		return nil, Refusals{parserRefusal(err, tooDeep)}
	}
	w := walker{}
	var root *Node
	if len(doc.Content) == 1 {
		root = w.walk(doc.Content[0], nil, 0)
	}
	if !w.full() {
		var next yaml.Node
		switch err := loader.Load(&next); {
		case errors.Is(err, io.EOF):
		case err != nil:
			w.refuse(parserRefusal(err, tooDeep))
		default:
			w.refuse(Refusal{
				Code: CodeMultipleDocuments, Line: next.Line, Column: next.Column,
				Message: `a second document starts here: a scenario is one document, with no "---" after its start`,
			})
		}
	}
	if len(w.refusals) > 0 {
		return nil, w.refusals
	}
	if root == nil {
		return nil, Refusals{{Code: CodeEmpty, Line: doc.Line, Column: doc.Column, Message: "the document is empty"}}
	}
	return root, nil
}

// parserRefusal turns the parser's error into a refusal at its line.
func parserRefusal(err error, tooDeep bool) Refusal {
	r := Refusal{Code: CodeSyntax, Line: 1, Message: err.Error()}
	var le *yaml.LoadError
	if errors.As(err, &le) {
		mark := le.Mark
		if mark.Line == 0 {
			mark = le.ContextMark
		}
		if mark.Line > 0 {
			r.Line, r.Column = mark.Line, mark.Column
		}
		r.Message = le.Message
		if le.ContextMsg != "" {
			r.Message += " (" + le.ContextMsg + ")"
		}
	}
	if tooDeep {
		r.Code = CodeTooDeep
		r.Message = fmt.Sprintf("nesting deeper than %d levels", MaxDepth)
	}
	return r
}

type walker struct {
	refusals Refusals
}

func (w *walker) full() bool { return len(w.refusals) > maxRefusals }

func (w *walker) refuse(r Refusal) {
	switch {
	case len(w.refusals) < maxRefusals:
		w.refusals = append(w.refusals, r)
	case len(w.refusals) == maxRefusals:
		w.refusals = append(w.refusals, Refusal{
			Code: CodeTooMany, Line: r.Line, Column: r.Column, Path: r.Path,
			Message: fmt.Sprintf("more than %d refusals: the reading stops here", maxRefusals),
		})
	}
}

func (w *walker) refuseAt(code string, y *yaml.Node, n *Node, msg string) {
	w.refuse(Refusal{Code: code, Line: y.Line, Column: y.Column, Path: n.Path(), Message: msg})
}

// walk builds y's node, at depth the number of collections above it, and
// refuses what the subset excludes. It neither follows an alias nor goes
// below a collection past MaxDepth, so it recurses at most MaxDepth+1 deep.
// @spec-link [[api_strict_yaml_reader]]
// @spec-link [[rule_scenario_yaml_strict_subset]]
// @spec-link [[rule_scenario_input_bounded]]
func (w *walker) walk(y *yaml.Node, n *Node, depth int) *Node {
	if n == nil {
		n = &Node{}
	}
	n.Tag, n.Value, n.Line, n.Column, n.YAML = y.Tag, y.Value, y.Line, y.Column, y
	if w.full() {
		return n
	}
	if y.Anchor != "" {
		w.refuseAt(CodeAnchor, y, n, fmt.Sprintf("anchors (&%s) are not allowed: write the value out in full", y.Anchor))
	}
	if y.Style&yaml.TaggedStyle != 0 || y.Tag == "!" {
		w.refuseAt(CodeExplicitTag, y, n, fmt.Sprintf("explicit tags (%s) are not allowed: write the plain value", explicitTag(y)))
	}
	switch y.Kind {
	case yaml.ScalarNode:
		n.Kind = ScalarNode
		return n
	case yaml.SequenceNode:
		n.Kind = SequenceNode
	case yaml.MappingNode:
		n.Kind = MappingNode
	case yaml.AliasNode:
		w.refuseAt(CodeAlias, y, n, fmt.Sprintf("aliases (*%s) are not allowed: write the value out in full", y.Value))
		return n
	default:
		w.refuseAt(CodeSyntax, y, n, fmt.Sprintf("unexpected YAML node kind %v", y.Kind))
		return n
	}
	depth++
	if depth > MaxDepth {
		w.refuseAt(CodeTooDeep, y, n, fmt.Sprintf("nesting deeper than %d levels", MaxDepth))
		return n
	}
	n.Content = make([]*Node, len(y.Content))
	if n.Kind == SequenceNode {
		for i, c := range y.Content {
			n.Content[i] = w.walk(c, &Node{parent: n, index: i}, depth)
		}
		return n
	}
	seen := make(map[string]int) // a scalar key's text -> its first line
	for i := 0; i+1 < len(y.Content); i += 2 {
		k, v := y.Content[i], y.Content[i+1]
		step := Node{parent: n, key: k.Value, keyed: k.Kind == yaml.ScalarNode}
		key, value := step, step
		if !w.full() && step.keyed {
			if k.Tag == "!!merge" {
				w.refuseAt(CodeMergeKey, k, &key, "merge keys (<<) are not allowed: write the fields out in full")
			}
			if first, ok := seen[k.Value]; ok {
				w.refuseAt(CodeDuplicateKey, k, &key, fmt.Sprintf("the key %q is given twice in this mapping (first on line %d)", k.Value, first))
			} else {
				seen[k.Value] = k.Line
			}
		}
		n.Content[i] = w.walk(k, &key, depth)
		n.Content[i+1] = w.walk(v, &value, depth)
	}
	return n
}

// explicitTag is the tag as the file wrote it, near enough: the short form
// of a standard tag, the non-specific "!", or the tag itself.
func explicitTag(y *yaml.Node) string {
	if t, ok := strings.CutPrefix(y.Tag, "tag:yaml.org,2002:"); ok {
		return "!!" + t
	}
	return y.Tag
}
