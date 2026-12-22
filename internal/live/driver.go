// Package live is the live driver (MS §14.2): the server's games, held in
// memory, each driven by one goroutine that owns its session and runs its
// ticks in batches at the speed its player sets, serving every request on
// it between two batches. It is the only package that reads the wall
// clock, through an injected Clock, and it never computes a game
// quantity: a game moves only through session.Step. It sits above session
// and below the transports, and never imports stream or httpapi.
package live

// @spec-link [[req_live_play]]
// @spec-link [[specification_package_dependencies]]

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// Options are a driver's settings.
type Options struct {
	// Set is the registry set every scenario and save is read against.
	Set *registry.Set
	// Scenarios is the scenarios root: Create reads
	// <Scenarios>/<id>/scenario.yaml.
	Scenarios string
	// Hardware is the hardware catalogue directory, read again at every
	// scenario load so that a model added there is usable without a
	// restart; empty, or a directory that does not exist, is no catalogue.
	Hardware string
	// Data is the server data directory (its games in <Data>/games); empty
	// keeps nothing on disk.
	Data string
	// Clock is the real clock when nil.
	Clock Clock
	// Logf reports what the driver cannot hand back to a caller (a save it
	// could not write, a save it could not reload); nil discards it.
	Logf func(format string, args ...any)
}

// Driver holds the server's games.
type Driver struct {
	opt Options

	mu     sync.Mutex
	games  []*Game // in creation order
	byID   map[string]*Game
	last   map[string]int // per scenario id, the highest n given
	closed bool
}

// ErrNoScenario is Create's error for a scenario id the scenarios root
// does not hold.
var ErrNoScenario = errors.New("live: no such scenario")

// ErrShutdown is the error of a request on a game, or a creation, once
// the driver has shut down.
var ErrShutdown = errors.New("live: the server is shutting down")

// ErrFailed is the error of a request on a game that stopped on a panic:
// the game is held as failed, not as a status, and answers every request
// with it until it is deleted.
var ErrFailed = errors.New("live: the game failed")

// ErrNoGame is the error of a request on a game the driver does not hold:
// Delete's for an id it does not hold, and any request on a game once it
// is deleted.
var ErrNoGame = errors.New("live: no such game")

// scenarioID is a scenario id's syntax, an identifier (MS §10.3): never a
// path.
var scenarioID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// Open starts a driver: with a data directory, it reloads every
// unfinished save there, each game stopped until its player joins.
// @spec-link [[module_live_driver]]
func Open(opt Options) (*Driver, error) {
	if opt.Set == nil {
		return nil, errors.New("live: no registry set")
	}
	if opt.Clock == nil {
		opt.Clock = RealClock()
	}
	if opt.Logf == nil {
		opt.Logf = func(string, ...any) {}
	}
	d := &Driver{opt: opt, byID: map[string]*Game{}, last: map[string]int{}}
	if err := d.reload(); err != nil {
		return nil, err
	}
	return d, nil
}

// catalogue reads the hardware catalogue for a scenario load; an invalid
// model file is reported and left out.
// @spec-link [[specification_hardware_directory]]
func (d *Driver) catalogue() (*hardware.Catalogue, error) {
	cat, faults, err := scenario.ReadCatalogue(d.opt.Set, d.opt.Hardware)
	for _, f := range faults {
		d.opt.Logf("live: hardware catalogue: %s", f)
	}
	return cat, err
}

// Create creates a game of the scenario id names, read from the scenarios
// root: stopped at tick 0, waiting for its player.
// @spec-link [[rule_new_game_waits_for_its_player]]
// @spec-link [[specification_hardware_directory]]
func (d *Driver) Create(id string) (*Game, error) {
	if !scenarioID.MatchString(id) {
		return nil, fmt.Errorf("%w: %q is not a scenario id", ErrNoScenario, id)
	}
	path := filepath.Join(d.opt.Scenarios, id, "scenario.yaml")
	cat, err := d.catalogue()
	if err != nil {
		return nil, err
	}
	sc, err := scenario.LoadFile(d.opt.Set, cat, path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrNoScenario, id)
		}
		return nil, err
	}
	return d.CreateScenario(sc)
}

// BrokenScenario is a scenario under the scenarios root that does not
// load, with why.
type BrokenScenario struct {
	ID  string
	Err error
}

// Scenarios reads every scenario under the scenarios root, as Create
// would: each folder whose name is a scenario id and that holds a
// scenario.yaml. It gives those that load (validator stages 1 to 3) in id
// order, and those that do not with their error. ids, when not empty,
// limits the reading to those ids.
// @spec-link [[specification_hardware_directory]]
func (d *Driver) Scenarios(ids ...string) ([]*scenario.Scenario, []BrokenScenario, error) {
	if len(ids) == 0 {
		entries, err := os.ReadDir(d.opt.Scenarios)
		if err != nil {
			return nil, nil, err
		}
		for _, e := range entries { // in name order
			if e.IsDir() && scenarioID.MatchString(e.Name()) {
				ids = append(ids, e.Name())
			}
		}
	}
	cat, err := d.catalogue()
	if err != nil {
		return nil, nil, err
	}
	var loaded []*scenario.Scenario
	var broken []BrokenScenario
	for _, id := range ids {
		if !scenarioID.MatchString(id) {
			continue
		}
		sc, err := scenario.LoadFile(d.opt.Set, cat, filepath.Join(d.opt.Scenarios, id, scenario.FolderFile))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue // not a scenario folder
		case err != nil:
			broken = append(broken, BrokenScenario{ID: id, Err: err})
		default:
			loaded = append(loaded, sc)
		}
	}
	return loaded, broken, nil
}

// CreateScenario creates a game of a scenario already read and checked by
// scenario.Load or LoadFile: an author's scenario document.
func (d *Driver) CreateScenario(sc *scenario.Scenario) (*Game, error) {
	s, err := session.New(d.opt.Set, sc)
	if err != nil {
		return nil, err
	}
	return d.add(s)
}

// CreateSave creates a game from an author's save, loaded with a verified
// replay; the new game has its own id and files.
func (d *Driver) CreateSave(doc *save.Document) (*Game, error) {
	s, err := session.Load(d.opt.Set, doc, session.LoadOptions{})
	if err != nil {
		return nil, err
	}
	return d.add(s)
}

// add holds session s as a new game, stopped, with the next id of its
// scenario, its save written.
// @spec-link [[rule_new_game_waits_for_its_player]]
func (d *Driver) add(s *session.Session) (*Game, error) {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil, ErrShutdown
	}
	sid := s.State(view.Player).Scenario.ID
	d.last[sid]++
	id := fmt.Sprintf("%s-%d", sid, d.last[sid])
	g := newGame(d, id, s)
	d.games = append(d.games, g)
	d.byID[id] = g
	d.mu.Unlock()
	g.persist(false)
	go g.loop()
	return g, nil
}

// unlist takes a failed game out of the listing; it stays reachable by its
// id, to answer ErrFailed and to be deleted.
func (d *Driver) unlist(g *Game) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.games = slices.DeleteFunc(d.games, func(x *Game) bool { return x == g })
}

// Game is the game with id, or nil.
func (d *Driver) Game(id string) *Game {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.byID[id]
}

// Games lists the games, in creation order.
func (d *Driver) Games() []*Game {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]*Game(nil), d.games...)
}

// Delete removes game id from the driver, in any status: a running game
// stops at the end of its batch, its observers are closed without an end
// (those that are Closers), it leaves the listing, and its save, snapshot
// and live log are removed, nothing written first. Any later request on it
// is refused with ErrNoGame. Its id is not given again while the driver
// runs.
func (d *Driver) Delete(id string) error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return ErrShutdown
	}
	g := d.byID[id]
	if g == nil {
		d.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrNoGame, id)
	}
	delete(d.byID, id)
	d.games = slices.DeleteFunc(d.games, func(x *Game) bool { return x == g })
	d.mu.Unlock()
	g.remove()
	if d.opt.Data == "" {
		return nil
	}
	path := SavePath(d.opt.Data, id)
	for _, p := range []string{path, save.SnapshotPath(path), LogPath(d.opt.Data, id)} {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			d.opt.Logf("live: game %s: removing %s: %v", id, p, err)
		}
	}
	return nil
}

// Shutdown is the server's normal shutdown, on an interrupt or terminate
// signal: every running game is left, its save written and the leave
// logged with the reason shutdown; then every game's goroutine ends, and
// any later request on a game is refused with ErrShutdown.
// @spec-link [[module_live_driver]]
func (d *Driver) Shutdown() {
	d.mu.Lock()
	d.closed = true
	games := append([]*Game(nil), d.games...)
	d.mu.Unlock()
	for _, g := range games {
		g.shutdown()
	}
}
