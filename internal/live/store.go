package live

// @spec-link [[specification_snapshot_validity]]

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
)

// The files of a game in <data>/games, named by its id: the save, its
// snapshot beside it (save.SnapshotPath) and the live log.
const (
	saveSuffix = ".save.json"
	logSuffix  = ".live.ndjson"
)

// GamesDir is where a data directory keeps its games.
// @spec-link [[specification_server_data_directory]]
func GamesDir(data string) string { return filepath.Join(data, "games") }

// SavePath is game id's save in data directory data.
func SavePath(data, id string) string { return filepath.Join(GamesDir(data), id+saveSuffix) }

// LogPath is game id's live log in data directory data.
// @spec-link [[specification_server_data_directory]]
func LogPath(data, id string) string { return filepath.Join(GamesDir(data), id+logSuffix) }

// persist writes the game's save, atomically, and with snapshot the
// snapshot of the daily checkpoint the game is at beside it, after the
// save, so that the snapshot on disk always names one of the save's
// checkpoints. Without a data directory it does nothing. A failure is
// logged: the game goes on, and its next save is written all the same. A
// snapshot over the size limit is written, and logged as a warning.
// @spec-link [[rule_server_writes_saves]]
func (g *Game) persist(snapshot bool) {
	if g.d.opt.Data == "" {
		return
	}
	path := SavePath(g.d.opt.Data, g.id)
	if err := save.WriteFile(path, g.s.Save()); err != nil {
		g.d.opt.Logf("live: game %s: writing its save: %v", g.id, err)
		return
	}
	if !snapshot {
		return
	}
	snap, err := g.s.Snapshot()
	if err == nil {
		err = save.WriteSnapshot(save.SnapshotPath(path), snap)
	}
	switch {
	case errors.Is(err, save.ErrTooLarge):
		g.d.opt.Logf("live: game %s: warning: %v", g.id, err)
	case err != nil:
		g.d.opt.Logf("live: game %s: writing its snapshot: %v", g.id, err)
	}
}

// gameFile is a save in the data directory, by its game's id.
type gameFile struct {
	id       string
	scenario string
	n        int
}

// parseGameFile reads a save's file name, <scenario-id>-<n>.save.json.
func parseGameFile(name string) (gameFile, bool) {
	id, isSave := strings.CutSuffix(name, saveSuffix)
	at := strings.LastIndexByte(id, '-')
	if !isSave || at < 0 {
		return gameFile{}, false
	}
	n, err := strconv.Atoi(id[at+1:])
	if err != nil || n < 1 || strconv.Itoa(n) != id[at+1:] || !scenarioID.MatchString(id[:at]) {
		return gameFile{}, false
	}
	return gameFile{id: id, scenario: id[:at], n: n}, true
}

// reload makes the data directory's games directory, counts the ids its
// saves use, and holds every unfinished save there, loaded with the
// snapshot beside it when it is valid, each game stopped until its player
// joins. A save that cannot be read or loaded is logged and left as it is.
// @spec-link [[rule_server_reloads_unfinished_games]]
func (d *Driver) reload() error {
	if d.opt.Data == "" {
		return nil
	}
	dir := GamesDir(d.opt.Data)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var files []gameFile
	for _, e := range entries {
		if f, ok := parseGameFile(e.Name()); ok && e.Type().IsRegular() {
			files = append(files, f)
			d.last[f.scenario] = max(d.last[f.scenario], f.n)
		}
	}
	slices.SortFunc(files, func(a, b gameFile) int {
		return cmp.Or(cmp.Compare(a.scenario, b.scenario), cmp.Compare(a.n, b.n))
	})
	for _, f := range files {
		path := filepath.Join(dir, f.id+saveSuffix)
		doc, err := save.ReadFile(path)
		if err != nil {
			d.opt.Logf("live: reloading %s: %v", path, err)
			continue
		}
		if doc.Status != save.StatusInProgress {
			continue
		}
		// A snapshot that cannot be read is no snapshot: the save replays
		// in full.
		snap, err := save.ReadSnapshot(save.SnapshotPath(path))
		if err != nil {
			snap = nil
		}
		s, err := session.Load(d.opt.Set, doc, session.LoadOptions{Snapshot: snap})
		if err != nil {
			d.opt.Logf("live: reloading %s: %v", path, err)
			continue
		}
		g := newGame(d, f.id, s)
		d.games = append(d.games, g)
		d.byID[f.id] = g
		go g.loop()
	}
	return nil
}
