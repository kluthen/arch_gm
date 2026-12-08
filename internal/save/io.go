package save

// @spec-link [[module_save]]
// @spec-link [[rule_save_input_bounded]]

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// MaxSize is the largest save read, in bytes: 16 MiB (MS §14.6).
const MaxSize = 16 << 20

// The sentinels every reading error wraps; a caller maps them to its own
// codes (too_large, invalid_request). An I/O error wraps neither.
var (
	ErrTooLarge = errors.New("save: too large")
	ErrInvalid  = errors.New("save: invalid")
)

// InvalidError is why a save is refused: where, as a JSON path
// (actions[2].tick, empty for the document as a whole), and why, for
// people. It wraps ErrInvalid.
type InvalidError struct {
	Path    string
	Message string
}

func (e *InvalidError) Error() string {
	if e.Path == "" {
		return "invalid save: " + e.Message
	}
	return "invalid save: " + e.Path + ": " + e.Message
}

func (e *InvalidError) Unwrap() error { return ErrInvalid }

func invalid(path, format string, args ...any) error {
	return &InvalidError{Path: path, Message: fmt.Sprintf(format, args...)}
}

// ReadFile reads the save at path: its size is checked before it is read.
func ReadFile(path string) (*Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	if fi.Mode().IsRegular() && fi.Size() > MaxSize {
		return nil, fmt.Errorf("%w: the file is %d bytes, over the %d-byte (16 MiB) limit", ErrTooLarge, fi.Size(), MaxSize)
	}
	return Read(f)
}

// Read reads a save from r, through a limit one byte above MaxSize, so an
// input of unknown size is bounded too. It refuses, before using any of
// it, an input over MaxSize, anything that is not JSON, a field the
// document does not have (names match exactly), a key given twice, a
// required field missing or null, a value of the wrong type, and anything
// after the document other than white space; then it checks the
// document's shape (Document.Check).
func Read(r io.Reader) (*Document, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, fmt.Errorf("save: reading: %w", err)
	}
	if len(data) > MaxSize {
		return nil, fmt.Errorf("%w: the save is over the %d-byte (16 MiB) limit", ErrTooLarge, MaxSize)
	}
	w := &walker{dec: json.NewDecoder(bytes.NewReader(data))}
	w.dec.UseNumber()
	if err := w.value(reflect.TypeFor[Document](), ""); err != nil {
		return nil, err
	}
	if _, err := w.dec.Token(); !errors.Is(err, io.EOF) {
		return nil, invalid("", "something follows the save document")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var d Document
	if err := dec.Decode(&d); err != nil {
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) {
			return nil, invalid(typePath(te.Field), "a JSON %s where %s is expected", te.Value, expected(te.Type))
		}
		return nil, invalid("", "not JSON: %v", err)
	}
	if err := d.Check(); err != nil {
		return nil, err
	}
	return &d, nil
}

var rawType = reflect.TypeFor[json.RawMessage]()

// walker reads a save's tokens against the document's types, for what
// encoding/json lets through: field names matched without regard to case,
// a key given twice, a required field missing or null.
type walker struct {
	dec *json.Decoder
}

// value reads the next value, of type t, at path.
func (w *walker) value(t reflect.Type, path string) error {
	tok, err := w.token()
	if err != nil {
		return err
	}
	if t == rawType {
		return w.skip(tok)
	}
	if tok == nil {
		return invalid(path, "null where %s is expected", expected(t))
	}
	switch {
	case t.Kind() == reflect.Struct && tok == json.Delim('{'):
		fields := jsonFields(t)
		seen := make([]bool, len(fields))
		for w.dec.More() {
			key, err := w.key()
			if err != nil {
				return err
			}
			at := join(path, key)
			i := fieldIndex(fields, key)
			switch {
			case i < 0:
				return invalid(at, "unknown field %q; %s has: %s", key, describeType(t), fieldNames(fields))
			case seen[i]:
				return invalid(at, "the key %q is given twice in this object", key)
			}
			seen[i] = true
			if err := w.value(fields[i].typ, at); err != nil {
				return err
			}
		}
		if _, err := w.token(); err != nil {
			return err
		}
		for i, f := range fields {
			if !seen[i] && !f.omitEmpty {
				return invalid(join(path, f.name), "missing: %s requires it", describeType(t))
			}
		}
		return nil
	case t.Kind() == reflect.Slice && tok == json.Delim('['):
		for i := 0; w.dec.More(); i++ {
			if err := w.value(t.Elem(), fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
		_, err := w.token()
		return err
	case t.Kind() == reflect.Map && tok == json.Delim('{'):
		seen := map[string]bool{}
		for w.dec.More() {
			key, err := w.key()
			if err != nil {
				return err
			}
			if seen[key] {
				return invalid(join(path, key), "the key %q is given twice in this object", key)
			}
			seen[key] = true
			if err := w.value(t.Elem(), join(path, key)); err != nil {
				return err
			}
		}
		_, err := w.token()
		return err
	}
	// A value of another type: decoding reports it, with its path.
	return w.skip(tok)
}

func (w *walker) token() (json.Token, error) {
	tok, err := w.dec.Token()
	switch {
	case err == nil:
		return tok, nil
	case errors.Is(err, io.EOF) && w.dec.InputOffset() == 0:
		return nil, invalid("", "the input holds no JSON document")
	case errors.Is(err, io.EOF):
		return nil, invalid("", "not JSON: unexpected end of input")
	}
	return nil, invalid("", "not JSON: %v (at byte %d)", err, w.dec.InputOffset())
}

func (w *walker) key() (string, error) {
	tok, err := w.token()
	if err != nil {
		return "", err
	}
	return tok.(string), nil
}

// skip reads the rest of the value tok begins.
func (w *walker) skip(tok json.Token) error {
	depth := 0
	for {
		switch tok {
		case json.Delim('{'), json.Delim('['):
			depth++
		case json.Delim('}'), json.Delim(']'):
			depth--
		}
		if depth == 0 {
			return nil
		}
		var err error
		if tok, err = w.token(); err != nil {
			return err
		}
	}
}

func fieldIndex(fields []field, name string) int {
	for i, f := range fields {
		if f.name == name {
			return i
		}
	}
	return -1
}

func fieldNames(fields []field) string {
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.name
	}
	return strings.Join(names, ", ")
}

// describeType names a document's object, for people.
func describeType(t reflect.Type) string {
	switch t {
	case reflect.TypeFor[Document]():
		return "a save"
	case reflect.TypeFor[Scenario]():
		return "a save's scenario"
	case reflect.TypeFor[Action]():
		return "an action"
	case reflect.TypeFor[Checkpoint]():
		return "a checkpoint"
	}
	return "a " + t.Name()
}

// expected names what a value of type t is in JSON.
func expected(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Int, reflect.Int64:
		return "an integer"
	case reflect.String:
		return "a string"
	case reflect.Struct, reflect.Map:
		return "an object"
	case reflect.Slice:
		return "a list"
	}
	return "a " + t.String()
}

// typePath turns encoding/json's field path (actions.2.tick) into the
// save's (actions[2].tick).
func typePath(field string) string {
	if field == "" {
		return ""
	}
	var b strings.Builder
	for i, part := range strings.Split(field, ".") {
		switch {
		case part != "" && strings.Trim(part, "0123456789") == "":
			b.WriteString("[" + part + "]")
		case i > 0:
			b.WriteString("." + part)
		default:
			b.WriteString(part)
		}
	}
	return b.String()
}

func join(base, name string) string {
	if base == "" {
		return name
	}
	return base + "." + name
}

// writeTemp writes a save's bytes to its temporary file; a test interrupts
// it.
var writeTemp = func(f *os.File, data []byte) error {
	_, err := f.Write(data)
	return err
}

// WriteFile writes d to path atomically: encoded in full first, then
// written to a new temporary file in path's directory, synced, closed and
// renamed over path. On any failure the temporary file is removed and the
// previous save at path is left as it was.
func WriteFile(path string, d *Document) (err error) {
	data, err := Encode(d)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}
	tmp := f.Name()
	closed := false
	defer func() {
		if err != nil {
			if !closed {
				f.Close()
			}
			os.Remove(tmp)
		}
	}()
	if err := writeTemp(f, data); err != nil {
		return fmt.Errorf("save: writing %s: %w", tmp, err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	closed = true
	if err := f.Close(); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	return nil
}
