package scenario

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

const invalidDir = "../../testdata/scenarios/invalid"

// read refuses, and returns the refusals; the test fails if it accepts.
func refusals(t *testing.T, data []byte) Refusals {
	t.Helper()
	tree, err := Read(data)
	if err == nil {
		t.Fatalf("Read accepted the input; want a refusal")
	}
	if tree != nil {
		t.Errorf("Read returned a tree along with its refusals")
	}
	var r Refusals
	if !errors.As(err, &r) {
		t.Fatalf("Read's error is a %T, not Refusals: %v", err, err)
	}
	if len(r) == 0 {
		t.Fatalf("Read refused with no refusal")
	}
	return r
}

func accept(t *testing.T, data []byte) *Node {
	t.Helper()
	tree, err := Read(data)
	if err != nil {
		t.Fatalf("Read refused: %v", err)
	}
	if tree == nil {
		t.Fatalf("Read accepted with no tree")
	}
	return tree
}

type want struct {
	code string
	line int
	path string
}

func checkRefusals(t *testing.T, got Refusals, wants []want) {
	t.Helper()
	if len(got) != len(wants) {
		t.Fatalf("got %d refusals, want %d:\n%v", len(got), len(wants), got)
	}
	for i, w := range wants {
		g := got[i]
		if g.Code != w.code || g.Line != w.line || g.Path != w.path {
			t.Errorf("refusal %d: got %s at line %d, path %q (%s); want %s at line %d, path %q",
				i, g.Code, g.Line, g.Path, g.Message, w.code, w.line, w.path)
		}
		if g.Message == "" {
			t.Errorf("refusal %d (%s) has no message", i, g.Code)
		}
	}
}

// Each refused construct has a fixture whose refusal names its line and
// path; every yaml-*.yaml fixture is listed here, and every listed one
// exists.
//
// @test-link [[api_strict_yaml_reader]]
// @test-link [[rule_scenario_yaml_strict_subset]]
// @test-link [[rule_scenario_input_bounded]]
func TestReadInvalidFixtures(t *testing.T) {
	deep := func(prefix string, n int) string { return prefix + strings.Repeat("[0]", n) }
	keys := func(n int) []string {
		var k []string
		for i := 1; i <= n; i++ {
			k = append(k, "a"+strconv.Itoa(i))
		}
		return k
	}
	fixtures := map[string][]want{
		"yaml-anchor.yaml": {{CodeAnchor, 7, "events[0].timing"}},
		"yaml-alias.yaml": {
			{CodeAnchor, 7, "events[0].timing"},
			{CodeAlias, 10, "events[1].timing"},
		},
		"yaml-merge-key.yaml":          {{CodeMergeKey, 9, `events[0].timing.window["<<"]`}},
		"yaml-explicit-tag.yaml":       {{CodeExplicitTag, 13, "events[1].timing.window.to"}},
		"yaml-duplicate-key.yaml":      {{CodeDuplicateKey, 9, "events[0].target"}},
		"yaml-multiple-documents.yaml": {{CodeMultipleDocuments, 4, ""}},
		"yaml-too-deep-block.yaml":     {{CodeTooDeep, 34, strings.Join(keys(32), ".")}},
		"yaml-too-deep-flow.yaml":      {{CodeTooDeep, 2, deep("deep", 31)}},
		"yaml-too-deep-mixed.yaml":     {{CodeTooDeep, 18, deep(strings.Join(keys(16), ".")+".flow", 15)}},
	}
	files, err := filepath.Glob(filepath.Join(invalidDir, "yaml-*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, filepath.Base(f))
	}
	for name := range fixtures {
		if !slices.Contains(names, name) {
			t.Errorf("%s: listed here but missing from %s", name, invalidDir)
		}
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			wants, ok := fixtures[name]
			if !ok {
				t.Fatalf("fixture %s has no expected refusal in this test", name)
			}
			data, err := os.ReadFile(filepath.Join(invalidDir, name))
			if err != nil {
				t.Fatal(err)
			}
			checkRefusals(t, refusals(t, data), wants)
		})
	}
}

// The variants of each construct a fixture does not show.
//
// @test-link [[rule_scenario_yaml_strict_subset]]
func TestReadRefusesEveryForm(t *testing.T) {
	cases := []struct {
		name  string
		input string
		wants []want
	}{
		{"anchor on a scalar", "a: &x 1\n", []want{{CodeAnchor, 1, "a"}}},
		{"anchor on a key", "&k a: 1\n", []want{{CodeAnchor, 1, "a"}}},
		{"anchor on a block sequence item", "a:\n  - &x {b: 1}\n", []want{{CodeAnchor, 2, "a[0]"}}},
		{"anchor on the document", "&top\na: 1\n", []want{{CodeAnchor, 1, ""}}},
		{"alias as a key", "a: &k b\n*k : 1\n", []want{{CodeAnchor, 1, "a"}, {CodeAlias, 2, "[?]"}}},
		{"merge key from an alias", "a: &x {k: 1}\nb:\n  <<: *x\n", []want{
			{CodeAnchor, 1, "a"}, {CodeMergeKey, 3, `b["<<"]`}, {CodeAlias, 3, `b["<<"]`},
		}},
		{"merge key with a list", "b:\n  <<: [{k: 1}, {j: 2}]\n", []want{{CodeMergeKey, 2, `b["<<"]`}}},
		{"standard tag", "a: !!str 1\n", []want{{CodeExplicitTag, 1, "a"}}},
		{"local tag", "a: !money 1\n", []want{{CodeExplicitTag, 1, "a"}}},
		{"non-specific tag", "a: ! 1\n", []want{{CodeExplicitTag, 1, "a"}}},
		{"verbatim tag", "a: !<tag:yaml.org,2002:str> 1\n", []want{{CodeExplicitTag, 1, "a"}}},
		{"tag on a collection", "a: !!map {b: 1}\n", []want{{CodeExplicitTag, 1, "a"}}},
		{"tag on a key", "!!str a: 1\n", []want{{CodeExplicitTag, 1, "a"}}},
		{"tag through a %TAG directive", "%TAG !e! tag:example.com,2026:\n---\na: !e!x 1\n", []want{{CodeExplicitTag, 3, "a"}}},
		{"explicit merge tag", "b:\n  !!merge <<: {k: 1}\n", []want{
			{CodeMergeKey, 2, `b["<<"]`}, {CodeExplicitTag, 2, `b["<<"]`},
		}},
		{"duplicate key in flow", "a: {b: 1, c: 2, b: 3}\n", []want{{CodeDuplicateKey, 1, "a.b"}}},
		{"duplicate key, quoted and plain", "a: 1\n\"a\": 2\n", []want{{CodeDuplicateKey, 2, "a"}}},
		{"key given three times", "a: 1\na: 2\na: 3\n", []want{
			{CodeDuplicateKey, 2, "a"}, {CodeDuplicateKey, 3, "a"},
		}},
		{"empty second document", "a: 1\n---\n", []want{{CodeMultipleDocuments, 2, ""}}},
		{"two explicit documents", "---\na: 1\n---\nb: 2\n", []want{{CodeMultipleDocuments, 3, ""}}},
		{"several constructs, in document order", "a: &x 1\nb: !!str 2\nc: 3\nc: 4\n", []want{
			{CodeAnchor, 1, "a"}, {CodeExplicitTag, 2, "b"}, {CodeDuplicateKey, 4, "c"},
		}},
		{"malformed YAML", "a: [1, 2\nb: 3\n", []want{{CodeSyntax, 2, ""}}},
		{"a tab for indentation", "a:\n\tb: 1\n", []want{{CodeSyntax, 2, ""}}},
		{"an alias to no anchor", "a: *nowhere\n", []want{{CodeSyntax, 1, ""}}},
		{"empty file", "", []want{{CodeEmpty, 1, ""}}},
		{"only a comment", "# nothing here\n", []want{{CodeEmpty, 1, ""}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checkRefusals(t, refusals(t, []byte(c.input)), c.wants)
		})
	}
}

// What the subset keeps reads as written, every node with its line and path.
//
// @test-link [[api_strict_yaml_reader]]
func TestReadTree(t *testing.T) {
	input := `# a comment
format: archgm/scenario
version: 1
"<<": a quoted key is an ordinary key
briefing: |
  Two lines
  of text.
events:
  - id: night-crash
    timing: {at: "2027-01-12T02:00:00Z"}
  - id: day-crash
    timing:
      window: {from: "2027-01-20T09:00:00Z", to: "2027-01-20T14:00:00Z"}
...
`
	root := accept(t, []byte(input))
	if root.Kind != MappingNode || root.Line != 2 || root.Path() != "" {
		t.Fatalf("root: kind %v, line %d, path %q", root.Kind, root.Line, root.Path())
	}
	if root.YAML == nil {
		t.Fatalf("root carries no YAML node")
	}
	got := map[string][2]any{} // path -> {line, value}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.Kind == ScalarNode {
			got[n.Path()] = [2]any{n.Line, n.Value}
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(root)
	// A key and its value share a path; the value, walked second, is kept.
	for path, w := range map[string][2]any{
		"format":                     {2, "archgm/scenario"},
		"version":                    {3, "1"},
		`["<<"]`:                     {4, "a quoted key is an ordinary key"},
		"briefing":                   {5, "Two lines\nof text.\n"},
		"events[0].id":               {9, "night-crash"},
		"events[0].timing.at":        {10, "2027-01-12T02:00:00Z"},
		"events[1].timing.window.to": {13, "2027-01-20T14:00:00Z"},
	} {
		if g, ok := got[path]; !ok || g != w {
			t.Errorf("%s: got %v (present %v), want %v", path, g, ok, w)
		}
	}
	// A mapping's content alternates key and value; both carry the value's path.
	events := root.Content[len(root.Content)-1]
	key := root.Content[len(root.Content)-2]
	if key.Value != "events" || key.Path() != "events" || events.Kind != SequenceNode || events.Path() != "events" {
		t.Errorf("events: key %q at %q, value kind %v at %q", key.Value, key.Path(), events.Kind, events.Path())
	}
	if n := events.Content[1].Content[3]; n.Tag != "!!map" || n.Line != 13 || n.Path() != "events[1].timing" {
		t.Errorf("events[1].timing: tag %q, line %d, path %q", n.Tag, n.Line, n.Path())
	}
	if v := root.Content[3]; v.Tag != "!!int" || v.Column != 10 {
		t.Errorf("version: tag %q, column %d", v.Tag, v.Column)
	}
}

// @test-link [[api_strict_yaml_reader]]
func TestPathSegments(t *testing.T) {
	long := strings.Repeat("k", 100)
	root := accept(t, []byte("\"a.b\": {\"\": 1, \"x[0]\": 2, "+long+": 3, é: 4, snake_case-and-dash: 5}\n"))
	inner := root.Content[1]
	var paths []string
	for i := 1; i < len(inner.Content); i += 2 {
		paths = append(paths, inner.Content[i].Path())
	}
	wantPaths := []string{
		`["a.b"][""]`,
		`["a.b"]["x[0]"]`,
		`["a.b"]["` + strings.Repeat("k", maxPathKey) + `…"]`,
		`["a.b"]["é"]`,
		`["a.b"].snake_case-and-dash`,
	}
	if !slices.Equal(paths, wantPaths) {
		t.Errorf("paths:\n got %q\nwant %q", paths, wantPaths)
	}
	// A sequence at the top, and a non-scalar key.
	root = accept(t, []byte("- {? [a, b] : c}\n"))
	if p := root.Content[0].Content[1].Path(); p != "[0][?]" {
		t.Errorf("value under a non-scalar key: path %q", p)
	}
}

// Nesting up to 32 is read; 33 is refused, in block, in flow and in both,
// with the refused collection's line and path.
//
// @test-link [[rule_scenario_input_bounded]]
// @test-link [[api_strict_yaml_reader]]
func TestReadDepth(t *testing.T) {
	block := func(n int) string { // n nested block mappings
		var b strings.Builder
		for i := 1; i <= n; i++ {
			b.WriteString(strings.Repeat("  ", i-1) + "k:")
			if i == n {
				b.WriteString(" x")
			}
			b.WriteString("\n")
		}
		return b.String()
	}
	flow := func(n int) string { return strings.Repeat("[", n) + "x" + strings.Repeat("]", n) + "\n" }
	compact := func(n int) string { return strings.Repeat("- ", n) + "x\n" } // n block sequences on one line
	mixed := func(n int) string { return strings.Repeat("- ", n/2) + flow(n-n/2) }
	for _, shape := range []struct {
		name string
		gen  func(int) string
		line int
	}{
		{"block mappings", block, 33},
		{"flow sequences", flow, 1},
		{"compact block sequences", compact, 1},
		{"block then flow", mixed, 1},
	} {
		t.Run(shape.name, func(t *testing.T) {
			accept(t, []byte(shape.gen(MaxDepth)))
			r := refusals(t, []byte(shape.gen(MaxDepth+1)))
			if len(r) != 1 || r[0].Code != CodeTooDeep || r[0].Line != shape.line {
				t.Fatalf("got %v; want one %s at line %d", r, CodeTooDeep, shape.line)
			}
			if strings.Count(r[0].Path, "k")+strings.Count(r[0].Path, "[") != MaxDepth {
				t.Errorf("path %q does not lead 32 levels down", r[0].Path)
			}
		})
	}
	// Flow mappings, which nest through their values.
	fm := strings.Repeat("{k: ", MaxDepth+1) + "x" + strings.Repeat("}", MaxDepth+1) + "\n"
	r := refusals(t, []byte(fm))
	if len(r) != 1 || r[0].Code != CodeTooDeep || r[0].Path != strings.TrimSuffix(strings.Repeat("k.", MaxDepth), ".") {
		t.Errorf("flow mappings: got %v", r)
	}
}

// A file just under 1 MiB, nested as deep as it can be, is refused without
// a crash or a stack overflow. The parser's bound refuses these, past 64 in
// one style, before the walk.
//
// @test-link [[rule_scenario_input_bounded]]
func TestReadDeepestFiles(t *testing.T) {
	size := MaxFileSize - 1
	pairs := size / 2
	var indented strings.Builder // block mappings, each line indented one more
	for i := 0; indented.Len()+i+3 <= size; i++ {
		indented.WriteString(strings.Repeat(" ", i) + "k:\n")
	}
	for _, c := range []struct{ name, input string }{
		{"flow sequences, balanced", strings.Repeat("[", pairs) + strings.Repeat("]", pairs)},
		{"flow sequences, unclosed", strings.Repeat("[", size)},
		{"flow mappings", strings.Repeat("{k: ", (size-1)/5) + "x" + strings.Repeat("}", (size-1)/5)},
		{"compact block sequences", strings.Repeat("- ", pairs)},
		{"block mappings", indented.String()},
		{"block then flow", strings.Repeat("- ", pairs/2) + strings.Repeat("[", pairs/2) + strings.Repeat("]", pairs/2)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if len(c.input) >= MaxFileSize || len(c.input) < MaxFileSize-1024*16 {
				t.Fatalf("input is %d bytes; want just under %d", len(c.input), MaxFileSize)
			}
			r := refusals(t, []byte(c.input))
			if len(r) != 1 || r[0].Code != CodeTooDeep || r[0].Line < 1 || r[0].Path != "" {
				t.Errorf("got %+v; want one %s from the parser", r, CodeTooDeep)
			}
		})
	}
}

// A file over 1 MiB is refused before the parser sees it: this one is not
// YAML at all, and the only refusal is its size.
//
// @test-link [[rule_scenario_input_bounded]]
// @test-link [[api_strict_yaml_reader]]
func TestReadSize(t *testing.T) {
	over := append([]byte("a: [\t"), bytes.Repeat([]byte{'x'}, MaxFileSize+1-5)...)
	if len(over) != MaxFileSize+1 {
		t.Fatalf("input is %d bytes", len(over))
	}
	checkRefusals(t, refusals(t, over), []want{{CodeTooLarge, 0, ""}})

	exact := append([]byte("a: "), bytes.Repeat([]byte{'x'}, MaxFileSize-4)...)
	exact = append(exact, '\n')
	if len(exact) != MaxFileSize {
		t.Fatalf("input is %d bytes", len(exact))
	}
	accept(t, exact)

	// From a reader, at most one byte past the cap is read.
	src := &countingReader{r: bytes.NewReader(bytes.Repeat(over, 4))}
	_, err := ReadFrom(src)
	var r Refusals
	if !errors.As(err, &r) || len(r) != 1 || r[0].Code != CodeTooLarge {
		t.Errorf("ReadFrom: got %v; want %s", err, CodeTooLarge)
	}
	if src.n > MaxFileSize+1 {
		t.Errorf("ReadFrom read %d bytes; want at most %d", src.n, MaxFileSize+1)
	}
	if tree, err := ReadFrom(strings.NewReader("a: 1\n")); err != nil || tree.Content[1].Value != "1" {
		t.Errorf("ReadFrom on a small file: %v", err)
	}
}

type countingReader struct {
	r interface{ Read([]byte) (int, error) }
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// A hostile file cannot make the refusals grow without bound.
//
// @test-link [[rule_scenario_input_bounded]]
func TestReadRefusalCap(t *testing.T) {
	var b strings.Builder
	for i := range maxRefusals + 50 {
		b.WriteString("k" + strconv.Itoa(i) + ": &a" + strconv.Itoa(i) + " 1\n")
	}
	r := refusals(t, []byte(b.String()))
	if len(r) != maxRefusals+1 {
		t.Fatalf("got %d refusals; want %d", len(r), maxRefusals+1)
	}
	if last := r[maxRefusals]; last.Code != CodeTooMany || last.Line != maxRefusals+1 {
		t.Errorf("last refusal: %+v", last)
	}
	if r[maxRefusals-1].Code != CodeAnchor {
		t.Errorf("refusal %d: %+v", maxRefusals-1, r[maxRefusals-1])
	}
}

// @test-link [[api_strict_yaml_reader]]
func TestRefusalsError(t *testing.T) {
	r := Refusals{
		{Code: CodeTooLarge, Message: "too big"},
		{Code: CodeExplicitTag, Line: 13, Path: "events[1].timing.window.to", Message: "no tags"},
		{Code: CodeSyntax, Line: 2, Message: "bad"},
	}
	want := "too big\nline 13: events[1].timing.window.to: no tags\nline 2: bad"
	if got := r.Error(); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// The fuzz target: whatever the input, Read neither panics nor accepts
// anything outside the subset, and every refusal is located. Its seed
// corpus is the invalid fixtures and the shapes below.
//
// @test-link [[api_strict_yaml_reader]]
// @test-link [[rule_scenario_yaml_strict_subset]]
// @test-link [[rule_scenario_input_bounded]]
func FuzzRead(f *testing.F) {
	files, err := filepath.Glob(filepath.Join(invalidDir, "yaml-*.yaml"))
	if err != nil {
		f.Fatal(err)
	}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	for _, s := range []string{
		"", "a: 1\n", "- 1\n- 2\n", "a: {b: [1, 2, {c: d}]}\n", "a: |\n  text\n",
		"a: &x 1\nb: *x\n", "<<: {a: 1}\n", "a: !!str 1\n", "a: 1\na: 2\n", "a: 1\n---\nb: 2\n",
		"? [a, b]\n: c\n", "%YAML 1.2\n---\na: 1\n", "a: [1, 2\n", "\ufeffa: 1\n",
		strings.Repeat("[", 40) + strings.Repeat("]", 40), strings.Repeat("- ", 40) + "x\n",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		tree, err := Read(data)
		if err != nil {
			var r Refusals
			if !errors.As(err, &r) || len(r) == 0 || tree != nil {
				t.Fatalf("error %v (%T) with tree %v", err, err, tree)
			}
			for _, x := range r {
				if x.Code == "" || x.Message == "" || (x.Line < 1) != (x.Code == CodeTooLarge) {
					t.Fatalf("refusal not located: %+v", x)
				}
			}
			return
		}
		if len(data) > MaxFileSize {
			t.Fatalf("accepted %d bytes", len(data))
		}
		var check func(n *Node, depth int)
		check = func(n *Node, depth int) {
			if n.Line < 1 {
				t.Fatalf("%s: line %d", n.Path(), n.Line)
			}
			if n.Kind != ScalarNode {
				depth++
			}
			if depth > MaxDepth {
				t.Fatalf("%s: depth %d accepted", n.Path(), depth)
			}
			y := n.YAML
			if y.Anchor != "" || y.Alias != nil || y.Tag == "!" || y.Style&yaml.TaggedStyle != 0 {
				t.Fatalf("%s: outside the subset: %+v", n.Path(), y)
			}
			seen := map[string]bool{}
			for i, c := range n.Content {
				if n.Kind == MappingNode && i%2 == 0 && c.Kind == ScalarNode {
					if seen[c.Value] || c.Tag == "!!merge" {
						t.Fatalf("%s: duplicate or merge key %q accepted", n.Path(), c.Value)
					}
					seen[c.Value] = true
				}
				check(c, depth)
			}
		}
		check(tree, 0)
	})
}
