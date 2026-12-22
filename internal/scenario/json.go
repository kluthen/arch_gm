package scenario

// @spec-link [[rule_scenario_canonical_json]]

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

// readJSON reads a scenario given as JSON into the node tree the decoder
// reads, so that JSON and YAML have the same value rules: a string is text,
// a number a number, its text kept as written. It refuses, as stage 1
// findings, a file over MaxFileSize, nesting past MaxDepth, a key given
// twice in an object, anything that is not JSON, and anything after the
// document.
// @spec-link [[rule_scenario_input_bounded]]
func readJSON(data []byte) (*Node, Findings) {
	if len(data) > MaxFileSize {
		return nil, Findings{{Stage: StageParse, Code: CodeTooLarge,
			Message: fmt.Sprintf("the file is %d bytes, over the %d-byte (1 MiB) limit", len(data), MaxFileSize)}}
	}
	r := &jsonReader{data: data, dec: json.NewDecoder(bytes.NewReader(data))}
	r.dec.UseNumber()
	for i, b := range data {
		if b == '\n' {
			r.lines = append(r.lines, i)
		}
	}
	root := r.value(&Node{}, 0)
	if !r.stop {
		off := r.dec.InputOffset()
		if _, err := r.dec.Token(); !errors.Is(err, io.EOF) {
			r.refuse(CodeJSONTrailingData, r.next(off), "", "something follows the JSON document")
			r.stop = true
		}
	}
	if r.fs != nil {
		sortFindings(r.fs)
		return nil, r.fs
	}
	return root, nil
}

type jsonReader struct {
	data  []byte
	dec   *json.Decoder
	lines []int // the offsets of the newlines
	fs    Findings
	stop  bool // reading cannot go on
}

func (r *jsonReader) refuse(code string, off int64, path, msg string) {
	line, col := r.position(off)
	r.fs = append(r.fs, Finding{Stage: StageParse, Code: code, Path: path, Line: line, Column: col, Message: msg})
}

// next is the offset of the next token from off: past whitespace and the
// separators the decoder consumes with a token.
func (r *jsonReader) next(off int64) int64 {
	for off < int64(len(r.data)) {
		switch r.data[off] {
		case ' ', '\t', '\r', '\n', ',', ':':
			off++
		default:
			return off
		}
	}
	return off
}

// position is the line and column, from 1, of the byte at off.
func (r *jsonReader) position(off int64) (int, int) {
	i := sort.Search(len(r.lines), func(i int) bool { return int64(r.lines[i]) >= off })
	start := int64(0)
	if i > 0 {
		start = int64(r.lines[i-1]) + 1
	}
	return i + 1, int(off-start) + 1
}

// value reads the next value into n, at depth the number of collections
// above it.
// @spec-link [[rule_scenario_input_bounded]]
func (r *jsonReader) value(n *Node, depth int) *Node {
	off := r.next(r.dec.InputOffset())
	n.Line, n.Column = r.position(off)
	tok, err := r.dec.Token()
	if err != nil {
		var se *json.SyntaxError
		switch {
		case errors.Is(err, io.EOF) && off == 0:
			r.refuse(CodeJSONSyntax, off, "", "the file holds no JSON document")
		case errors.As(err, &se):
			r.refuse(CodeJSONSyntax, se.Offset, "", "not JSON: "+se.Error())
		default:
			r.refuse(CodeJSONSyntax, off, "", "not JSON: "+err.Error())
		}
		r.stop = true
		return n
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '[' {
			n.Kind, n.Tag = SequenceNode, "!!seq"
		} else {
			n.Kind, n.Tag = MappingNode, "!!map"
		}
		if depth+1 > MaxDepth {
			r.refuse(CodeTooDeep, off, n.Path(), fmt.Sprintf("nesting deeper than %d levels", MaxDepth))
			r.stop = true
			return n
		}
		seen := map[string]bool{}
		for i := 0; !r.stop && r.dec.More(); i++ {
			if n.Kind == SequenceNode {
				n.Content = append(n.Content, r.value(&Node{parent: n, index: i}, depth+1))
				continue
			}
			koff := r.next(r.dec.InputOffset())
			k, err := r.dec.Token()
			if err != nil {
				r.refuse(CodeJSONSyntax, koff, "", "not JSON: "+err.Error())
				r.stop = true
				break
			}
			key, _ := k.(string)
			kn := &Node{Kind: ScalarNode, Tag: "!!str", Value: key, parent: n, key: key, keyed: true}
			kn.Line, kn.Column = r.position(koff)
			if seen[key] {
				r.refuse(CodeJSONDuplicateKey, koff, kn.Path(), fmt.Sprintf("the key %q is given twice in this object", key))
			}
			seen[key] = true
			n.Content = append(n.Content, kn, r.value(&Node{parent: n, key: key, keyed: true}, depth+1))
		}
		if !r.stop {
			if _, err := r.dec.Token(); err != nil {
				r.refuse(CodeJSONSyntax, r.dec.InputOffset(), "", "not JSON: "+err.Error())
				r.stop = true
			}
		}
	case string:
		n.Kind, n.Tag, n.Value = ScalarNode, "!!str", t
	case json.Number:
		n.Kind, n.Tag, n.Value = ScalarNode, "!!float", t.String()
		if integerText.MatchString(n.Value) {
			n.Tag = "!!int"
		}
	case bool:
		n.Kind, n.Tag, n.Value = ScalarNode, "!!bool", fmt.Sprint(t)
	case nil:
		n.Kind, n.Tag, n.Value = ScalarNode, "!!null", "null"
	}
	return n
}
