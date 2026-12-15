package save

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/version"
)

var (
	hashA = strings.Repeat("a", 64)
	hashB = strings.Repeat("b", 64)
	hashC = strings.Repeat("c", 64)
)

// base is a save written by hand, compact, keys in another order than the
// type's where an object allows it: reading it and writing it again gives
// pretty, the one way a save is written.
var base = `{"format":"archgm/save","version":1,"engine":"0.1.0",` +
	`"scenario":{"id":"first-server","sha256":"` + hashA + `","document":{"format":"archgm/scenario","version":1,"title":"<Tom & Jerry> \u00e9t\u00e9","rate":1.50,"list":[],"obj":{}}},` +
	`"tick":172800,"status":"in_progress",` +
	`"actions":[{"tick":0,"kind":"alert_set","params":{"rule":"app-down","condition":"app.cpu=nodata"}},` +
	`{"tick":1336,"kind":"resize","target":"app","params":{"size":"m"}},` +
	`{"tick":1336,"kind":"restart","target":"app","params":{}}],` +
	`"checkpoints":[{"tick":86400,"state":"sha256:` + hashB + `"},{"tick":172800,"state":"sha256:` + hashC + `"}]}`

// eAcute is é escaped in JSON: a raw value keeps it as written.
const eAcute = `\` + `u00e9`

var pretty = `{
  "format": "archgm/save",
  "version": 1,
  "engine": "0.1.0",
  "scenario": {
    "id": "first-server",
    "sha256": "` + hashA + `",
    "document": {
      "format": "archgm/scenario",
      "version": 1,
      "title": "<Tom & Jerry> ` + eAcute + `t` + eAcute + `",
      "rate": 1.50,
      "list": [],
      "obj": {}
    }
  },
  "tick": 172800,
  "status": "in_progress",
  "actions": [
    {
      "tick": 0,
      "kind": "alert_set",
      "params": {
        "condition": "app.cpu=nodata",
        "rule": "app-down"
      }
    },
    {
      "tick": 1336,
      "kind": "resize",
      "target": "app",
      "params": {
        "size": "m"
      }
    },
    {
      "tick": 1336,
      "kind": "restart",
      "target": "app",
      "params": {}
    }
  ],
  "checkpoints": [
    {
      "tick": 86400,
      "state": "sha256:` + hashB + `"
    },
    {
      "tick": 172800,
      "state": "sha256:` + hashC + `"
    }
  ]
}
`

// variant is base with old replaced by new, once.
func variant(t *testing.T, old, new string) string {
	t.Helper()
	if strings.Count(base, old) != 1 {
		t.Fatalf("%q is not in the base save exactly once", old)
	}
	return strings.Replace(base, old, new, 1)
}

func mustRead(t *testing.T, s string) *Document {
	t.Helper()
	d, err := Read(strings.NewReader(s))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return d
}

func mustEncode(t *testing.T, d *Document) []byte {
	t.Helper()
	b, err := Encode(d)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return b
}

// A save is written one way: keys in the type's order, two-space indent,
// no HTML escaping, params' keys in byte order, a final newline; and a
// written save read and written again gives the same bytes.
//
// @test-link [[entity_save_document]]
// @test-link [[rule_save_document_contents]]
func TestRoundTripByteForByte(t *testing.T) {
	got := mustEncode(t, mustRead(t, base))
	if string(got) != pretty {
		t.Fatalf("written save:\n%s\nwant:\n%s", got, pretty)
	}
	again := mustEncode(t, mustRead(t, string(got)))
	if !bytes.Equal(again, got) {
		t.Fatalf("a written save read and written again differs:\n%s\nwas:\n%s", again, got)
	}
}

// A new save records this engine's version, starts in progress and writes
// its empty lists and empty params as [] and {}, never null.
//
// @test-link [[entity_save_document]]
func TestNewSaveAndEmptyLists(t *testing.T) {
	d := New("first-server", hashA, json.RawMessage(`{"format": "archgm/scenario"}`))
	if d.Engine != version.EngineVersion || d.Status != StatusInProgress || d.Format != Format || d.Version != Version {
		t.Fatalf("New: %+v", d)
	}
	b := mustEncode(t, d)
	for _, want := range []string{`"actions": [],`, `"checkpoints": []` + "\n}\n"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("new save lacks %q:\n%s", want, b)
		}
	}
	d.Actions = append(d.Actions, Action{Tick: 5, Kind: "alert_ack"})
	d.Tick = 5
	b = mustEncode(t, d)
	if !strings.Contains(string(b), `"kind": "alert_ack",`+"\n      \"params\": {}\n") {
		t.Errorf("an alert action without params is not written with params {} and no target:\n%s", b)
	}
	if !bytes.Equal(mustEncode(t, mustRead(t, string(b))), b) {
		t.Errorf("a new save does not round-trip")
	}
}

// A save over 16 MiB is refused before it is parsed, from a file by its
// size and from a reader of unknown length by reading at most one byte past
// the limit.
//
// @test-link [[module_save]]
// @test-link [[rule_save_input_bounded]]
func TestOversizedSaveRefused(t *testing.T) {
	if MaxSize != 16*1024*1024 {
		t.Fatalf("MaxSize = %d, want 16 MiB", MaxSize)
	}
	// A reader that never ends: bounded only by the limit.
	counter := &countingReader{}
	_, err := Read(counter)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("endless reader: err = %v, want ErrTooLarge", err)
	}
	if counter.n > MaxSize+1+64*1024 {
		t.Fatalf("read %d bytes from an endless reader, want about %d", counter.n, MaxSize+1)
	}

	// A file one byte over: refused by its size, before it is read.
	path := filepath.Join(t.TempDir(), "big.json")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(MaxSize + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err := ReadFile(path); !errors.Is(err, ErrTooLarge) || errors.Is(err, ErrInvalid) {
		t.Fatalf("oversized file: err = %v, want ErrTooLarge", err)
	}

	// A save padded with white space to exactly the limit is read.
	exact := base + strings.Repeat(" ", MaxSize-len(base))
	if _, err := Read(strings.NewReader(exact)); err != nil {
		t.Fatalf("a save of exactly 16 MiB: %v", err)
	}
	if _, err := Read(strings.NewReader(exact + " ")); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("a save one byte over 16 MiB: err = %v, want ErrTooLarge", err)
	}
}

type countingReader struct{ n int }

func (r *countingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	r.n += len(p)
	return len(p), nil
}

// Unknown fields, a key in another case than the type's, a key given twice
// and data after the document are refused, with the JSON path.
//
// @test-link [[module_save]]
// @test-link [[rule_save_input_bounded]]
func TestStrictReading(t *testing.T) {
	cases := []struct {
		name, input, path, msg string
	}{
		{"unknown top field", variant(t, `"tick":172800,"status"`, `"tick":172800,"speed":100,"status"`), "speed", "unknown field"},
		{"unknown action field", variant(t, `"kind":"restart",`, `"kind":"restart","by":"me",`), "actions[2].by", "unknown field"},
		{"unknown checkpoint field", variant(t, `{"tick":86400,`, `{"tick":86400,"day":1,`), "checkpoints[0].day", "unknown field"},
		{"unknown scenario field", variant(t, `"id":"first-server",`, `"id":"first-server","file":"x",`), "scenario.file", "unknown field"},
		{"key in another case", variant(t, `"tick":172800,"status"`, `"Tick":172800,"status"`), "Tick", "unknown field"},
		{"key given twice", variant(t, `"tick":172800,"status"`, `"tick":172800,"tick":1,"status"`), "tick", "given twice"},
		{"params key given twice", variant(t, `{"size":"m"}`, `{"size":"m","size":"l"}`), "actions[1].params.size", "given twice"},
		{"trailing document", base + "{}", "", "follows the save document"},
		{"trailing garbage", base + " x", "", "follows the save document"},
		{"not JSON", `{"format":`, "", "not JSON"},
		{"empty", ``, "", "no JSON document"},
		{"top not an object", `[]`, "", "object"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(strings.NewReader(c.input))
			assertInvalid(t, err, c.path, c.msg)
		})
	}
	if _, err := Read(strings.NewReader(base + "\n \t\r\n")); err != nil {
		t.Fatalf("white space after the document: %v", err)
	}
}

func assertInvalid(t *testing.T, err error, path, msg string) {
	t.Helper()
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	var ie *InvalidError
	if !errors.As(err, &ie) {
		t.Fatalf("err = %v, not an *InvalidError", err)
	}
	if ie.Path != path || !strings.Contains(ie.Message, msg) {
		t.Fatalf("err = %q (path %q), want path %q and a message with %q", err, ie.Path, path, msg)
	}
}

// The document's own shape is checked on reading and before writing.
//
// @test-link [[entity_save_document]]
// @test-link [[rule_save_document_contents]]
func TestShapeRefused(t *testing.T) {
	cases := []struct {
		name, old, new, path, msg string
	}{
		{"status", `"in_progress"`, `"paused"`, "status", "neither in_progress nor ended"},
		{"format", `"archgm/save"`, `"archgm/scenario"`, "format", "archgm/save"},
		{"version", `"version":1,"engine"`, `"version":2,"engine"`, "version", "version 2"},
		{"engine", `"engine":"0.1.0"`, `"engine":""`, "engine", "empty"},
		{"scenario id", `"id":"first-server"`, `"id":""`, "scenario.id", "empty"},
		{"scenario hash", `"sha256":"` + hashA, `"sha256":"` + strings.ToUpper(hashA), "scenario.sha256", "64 lowercase"},
		{"scenario document", `"document":{"format":"archgm/scenario","version":1,"title":"<Tom & Jerry> \u00e9t\u00e9","rate":1.50,"list":[],"obj":{}}`, `"document":[1]`, "scenario.document", "object"},
		{"scenario document null", `"document":{"format":"archgm/scenario","version":1,"title":"<Tom & Jerry> \u00e9t\u00e9","rate":1.50,"list":[],"obj":{}}`, `"document":null`, "scenario.document", "object"},
		{"negative tick", `"tick":172800,"status"`, `"tick":-1,"status"`, "tick", "negative"},
		{"fractional tick", `"tick":172800,"status"`, `"tick":1.5,"status"`, "tick", "integer"},
		{"tick as text", `"tick":172800,"status"`, `"tick":"1","status"`, "tick", "integer"},
		{"tick missing", `"tick":172800,"status"`, `"status"`, "tick", "missing"},
		{"tick null", `"tick":172800,"status"`, `"tick":null,"status"`, "tick", "null"},
		{"actions null", `"actions":[{"tick":0,`, `"actions":null,"x":[{"tick":0,`, "actions", "null"},
		{"action ticks out of order", `{"tick":1336,"kind":"restart"`, `{"tick":1335,"kind":"restart"`, "actions[2].tick", "before"},
		{"action kind empty", `"kind":"restart"`, `"kind":""`, "actions[2].kind", "empty"},
		{"action params missing", `,"params":{}}`, `}`, "actions[2].params", "missing"},
		{"action params null", `"params":{}}`, `"params":null}`, "actions[2].params", "null"},
		{"action params a list", `"params":{}}`, `"params":[]}`, "actions[2].params", "object"},
		{"checkpoints out of order", `{"tick":172800,"state"`, `{"tick":86400,"state"`, "checkpoints[1].tick", "increase"},
		{"checkpoint after tick", `"tick":172800,"status"`, `"tick":100000,"status"`, "checkpoints[1].tick", "after the save's tick"},
		{"checkpoint state", `"state":"sha256:` + hashB, `"state":"` + hashB, "checkpoints[0].state", "sha256:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(strings.NewReader(variant(t, c.old, c.new)))
			assertInvalid(t, err, c.path, c.msg)
		})
	}

	d := mustRead(t, base)
	d.Status = "paused"
	if _, err := Encode(d); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Encode of a save in no known status: err = %v, want ErrInvalid", err)
	}
}

// An interrupted write leaves the previous save as it was, with no partial
// file beside it; a completed one replaces it.
//
// @test-link [[module_save]]
func TestWriteFileIsAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.json")
	first := mustRead(t, base)
	if err := WriteFile(path, first); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != pretty {
		t.Fatalf("written file:\n%s\nwant:\n%s", before, pretty)
	}

	next := mustRead(t, base)
	next.Status = StatusEnded
	interrupted := errors.New("interrupted")
	saved := writeTemp
	t.Cleanup(func() { writeTemp = saved })
	writeTemp = func(f *os.File, data []byte) error {
		if _, err := f.Write(data[:len(data)/2]); err != nil {
			return err
		}
		return interrupted
	}
	if err := WriteFile(path, next); !errors.Is(err, interrupted) {
		t.Fatalf("interrupted write: err = %v, want the interruption", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("the previous save changed:\n%s", after)
	}
	assertOnlyFile(t, dir, "game.json")

	// A save that would not be read back is not written at all.
	writeTemp = saved
	next.Checkpoints[0].State = "nope"
	if err := WriteFile(path, next); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid save written: err = %v", err)
	}
	assertOnlyFile(t, dir, "game.json")

	next.Checkpoints[0].State = "sha256:" + hashB
	if err := WriteFile(path, next); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusEnded {
		t.Fatalf("status after the second write = %q, want ended", got.Status)
	}
	assertOnlyFile(t, dir, "game.json")
}

func assertOnlyFile(t *testing.T, dir, name string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{name}) {
		t.Fatalf("directory holds %v, want only %s", names, name)
	}
}

// A missing file is an I/O error, neither too large nor invalid.
//
// @test-link [[module_save]]
func TestReadFileMissing(t *testing.T) {
	_, err := ReadFile(filepath.Join(t.TempDir(), "none.json"))
	if !errors.Is(err, os.ErrNotExist) || errors.Is(err, ErrInvalid) || errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want a not-exist error", err)
	}
}

// The schema's properties follow the type's fields, in order, and admit a
// written save; the shape errors it can express it refuses.
//
// @test-link [[entity_save_document]]
// @test-link [[rule_save_document_contents]]
func TestSchemaAdmitsWrittenSaves(t *testing.T) {
	raw, err := Schema()
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(raw, &sch); err != nil {
		t.Fatal(err)
	}
	if sch["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Fatalf("$schema = %v", sch["$schema"])
	}
	keys := objectKeys(t, raw, "properties")
	if want := []string{"format", "version", "engine", "scenario", "tick", "status", "actions", "checkpoints"}; !slices.Equal(keys, want) {
		t.Fatalf("properties %v, want %v", keys, want)
	}
	doc := sch["properties"].(map[string]any)["scenario"].(map[string]any)["properties"].(map[string]any)["document"].(map[string]any)
	if doc["$ref"] != "scenario-v1.schema.json" {
		t.Fatalf("scenario.document = %v, want a $ref to scenario-v1.schema.json", doc)
	}

	if errs := validate(sch, decodeAny(t, pretty)); errs != nil {
		t.Fatalf("a written save is refused by the schema: %v", errs)
	}
	for _, c := range []struct{ old, new, path string }{
		{`"in_progress"`, `"paused"`, "status"},
		{`"tick":172800,"status"`, `"tick":-1,"status"`, "tick"},
		{`"sha256":"` + hashA, `"sha256":"x`, "scenario.sha256"},
		{`"state":"sha256:` + hashB, `"state":"` + hashB, "checkpoints[0].state"},
		{`,"params":{}}`, `}`, "actions[2]"},
		{`"kind":"restart",`, `"kind":"restart","by":"me",`, "actions[2].by"},
		{`"tick":172800,"status"`, `"tick":172800,"speed":1,"status"`, "speed"},
		{`"format":"archgm/save"`, `"format":"archgm/scenario"`, "format"},
	} {
		errs := validate(sch, decodeAny(t, variant(t, c.old, c.new)))
		if !slices.ContainsFunc(errs, func(e string) bool { return strings.HasPrefix(e, c.path+":") }) {
			t.Errorf("%s -> %s: schema errors %v, want one at %s", c.old, c.new, errs, c.path)
		}
	}
}

// objectKeys is the keys, in order, of the object at the top level's key.
func objectKeys(t *testing.T, raw []byte, key string) []string {
	t.Helper()
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(top[key]))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k.(string))
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

func decodeAny(t *testing.T, s string) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// validate checks v against the JSON Schema keywords the save schema uses;
// an external $ref is taken as satisfied.
func validate(s map[string]any, v any) []string { return check(s, v, "") }

func check(s map[string]any, v any, path string) (errs []string) {
	fail := func(format string, args ...any) { errs = append(errs, path+": "+fmt.Sprintf(format, args...)) }
	if _, ok := s["$ref"]; ok {
		return nil
	}
	if typ, ok := s["type"].(string); ok && !isType(typ, v) {
		fail("not of type %s", typ)
		return errs
	}
	if c, ok := s["const"]; ok && fmt.Sprint(c) != fmt.Sprint(v) {
		fail("not %v", c)
	}
	if e, ok := s["enum"].([]any); ok && !slices.ContainsFunc(e, func(x any) bool { return fmt.Sprint(x) == fmt.Sprint(v) }) {
		fail("%v not in %v", v, e)
	}
	if str, ok := v.(string); ok {
		if p, ok := s["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(str) {
			fail("%q does not match %s", str, p)
		}
		if n, ok := s["minLength"].(float64); ok && len(str) < int(n) {
			fail("too short")
		}
	}
	if n, ok := v.(json.Number); ok {
		if lo, ok := s["minimum"].(float64); ok {
			if f, _ := n.Float64(); f < lo {
				fail("%v below %v", n, lo)
			}
		}
	}
	if list, ok := v.([]any); ok {
		if items, ok := s["items"].(map[string]any); ok {
			for i, x := range list {
				errs = append(errs, check(items, x, fmt.Sprintf("%s[%d]", path, i))...)
			}
		}
	}
	if m, ok := v.(map[string]any); ok {
		props, _ := s["properties"].(map[string]any)
		for _, k := range slices.Sorted(mapKeys(m)) {
			if ps, ok := props[k].(map[string]any); ok {
				errs = append(errs, check(ps, m[k], join(path, k))...)
			} else if ap, ok := s["additionalProperties"].(bool); ok && !ap {
				errs = append(errs, join(path, k)+": not allowed")
			}
		}
		required, _ := s["required"].([]any)
		for _, r := range required {
			if _, ok := m[r.(string)]; !ok {
				fail("missing %s", r)
			}
		}
	}
	return errs
}

func mapKeys(m map[string]any) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func isType(name string, v any) bool {
	switch name {
	case "string":
		_, ok := v.(string)
		return ok
	case "integer":
		n, ok := v.(json.Number)
		if !ok {
			return false
		}
		_, err := strconv.ParseInt(n.String(), 10, 64)
		return err == nil
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	}
	return false
}

// internal/save imports internal/version, internal/jsonschema (a leaf) and
// the standard library only (MS §5.1, D566): never session, sim, scenario, registry or anything above.
//
// @test-link [[module_save]]
func TestImportsOnlyVersionAndStandardLibrary(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if p != "github.com/kluthen/arch_gm/internal/version" && p != "github.com/kluthen/arch_gm/internal/jsonschema" && strings.Contains(strings.SplitN(p, "/", 2)[0], ".") {
				t.Errorf("%s imports %s; internal/save imports internal/version, internal/jsonschema and the standard library only", name, p)
			}
		}
	}
}
