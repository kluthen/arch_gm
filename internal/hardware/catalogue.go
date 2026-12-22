package hardware

// @spec-link [[req_hardware_catalogue]]

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The catalogue's limits (MS v0.4 §7.2).
const (
	// MaxFiles is the most model files a catalogue directory holds.
	MaxFiles = 1000
	// MaxFileSize is the largest model file read, in bytes: 64 KiB.
	MaxFileSize = 64 << 10
	// Ext is a model file's extension: hardware/<id>.yaml.
	Ext = ".yaml"
)

// Parse reads a model file's bytes into its fields under the scenario
// reader's strict YAML rules (scenario.ReadRaw), or refuses them. The
// reader is given rather than imported, as the scenario package reads its
// hardware block through this one.
type Parse func(data []byte) (registry.Raw, error)

// Catalogue is the part models read from a catalogue directory, by id.
type Catalogue struct {
	models map[string]Model
	ids    []string // in id order
}

// Lookup returns the model of that id.
func (c *Catalogue) Lookup(id string) (Model, bool) {
	m, ok := c.models[id]
	return m, ok
}

// Models lists the models in id order.
func (c *Catalogue) Models() []Model {
	out := make([]Model, 0, len(c.ids))
	for _, id := range c.ids {
		out = append(out, c.models[id])
	}
	return out
}

// Load reads the catalogue directory: every file named <id>.yaml in it,
// one model each, checked against its kind; any other entry is not a model
// and is skipped. A directory that cannot be read, or holds more than
// MaxFiles model files, is an error and no catalogue. Otherwise the
// catalogue holds every valid model, and the error, when some file is
// invalid, is Faults: every fault of every invalid file, in file order.
// @spec-link [[module_hardware_catalogue]]
// @spec-link [[specification_hardware_directory]]
func Load(dir string, kinds *registry.Registry[registry.PartKind], parse Parse) (*Catalogue, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries { // in name order
		if !e.IsDir() && strings.HasSuffix(e.Name(), Ext) {
			names = append(names, e.Name())
		}
	}
	if len(names) > MaxFiles {
		return nil, fmt.Errorf("%s: %d model files, over the limit of %d", dir, len(names), MaxFiles)
	}
	c := &Catalogue{models: map[string]Model{}}
	var faults Faults
	for _, name := range names {
		path := filepath.Join(dir, name)
		m, err := ReadFile(path, kinds, parse)
		var fs Faults
		switch {
		case errors.As(err, &fs):
			faults = append(faults, fs...)
		case err != nil:
			return nil, err
		default:
			c.models[m.ID] = m
			c.ids = append(c.ids, m.ID)
		}
	}
	if faults != nil {
		return c, faults
	}
	return c, nil
}

// ReadFile reads and checks one model file, whose id is its file name. A
// file that cannot be read is an error; a refused one, Faults.
// @spec-link [[module_hardware_catalogue]]
func ReadFile(path string, kinds *registry.Registry[registry.PartKind], parse Parse) (Model, error) {
	f, err := os.Open(path)
	if err != nil {
		return Model{}, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return Model{}, err
	}
	if len(data) > MaxFileSize {
		return Model{}, Faults{{File: path, Msg: fmt.Sprintf("the file is over the %d-byte (64 KiB) limit", MaxFileSize)}}
	}
	raw, err := parse(data)
	if err != nil {
		return Model{}, Faults{{File: path, Msg: err.Error()}}
	}
	m, faults := Check(kinds, raw)
	if want := strings.TrimSuffix(filepath.Base(path), Ext); faults == nil && m.ID != want {
		faults = Faults{{Line: lineOf(raw, "id"), Path: "id",
			Msg: fmt.Sprintf("%q is not the file's name: the file of model %s is %s%s", m.ID, m.ID, m.ID, Ext)}}
	}
	if faults != nil {
		for i := range faults {
			faults[i].File = path
		}
		return Model{}, faults
	}
	return m, nil
}
