package save

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// SnapshotVersion is the snapshot file's format version.
const SnapshotVersion = 1

// MaxSnapshotSize is the largest snapshot read, in bytes: 64 MiB. A
// year-long game's snapshot is a few MiB, most of it the 14-day minute
// histories. Only tests change it, to go over it with a small game.
// @spec-link [[entity_snapshot_file]]
var MaxSnapshotSize int64 = 64 << 20

// snapshotMagic opens every snapshot file.
const snapshotMagic = "archgm-snapshot"

// Snapshot is a save's load cache (MS §15.4): the session state at one of
// the save's daily checkpoints and what it must match to be used. save
// knows the recorded fields; the payload is the session's, opaque here.
// @spec-link [[entity_snapshot_file]]
type Snapshot struct {
	Engine      string // the engine version that wrote it
	Scenario    string // the scenario's sha256, as the save writes it
	Tick        int64  // the daily checkpoint's tick
	Actions     int64  // the number of the save's actions stamped before Tick
	ActionsHash string // ActionsHash of those actions
	Payload     []byte // the session state
}

// SnapshotPath is the path of the snapshot beside the save at savePath:
// the same name plus .snap.
func SnapshotPath(savePath string) string { return savePath + ".snap" }

// ActionsHash is sha256: then the SHA-256, in 64 lowercase hexadecimal
// digits, of actions written as one compact JSON array, each action as the
// save writes it: its keys in the save's order, its params' keys in byte
// order, {} when it has none.
func ActionsHash(actions []Action) string {
	list := make([]Action, len(actions))
	for i, a := range actions {
		if a.Params == nil {
			a.Params = map[string]json.RawMessage{}
		}
		list[i] = a
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(list); err != nil {
		// Only a params value that is not JSON fails, which no checked
		// save holds; its hash then matches no snapshot.
		return "sha256:invalid"
	}
	sum := sha256.Sum256(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// encodeSnapshot is the snapshot file's bytes: the magic, the format
// version, the recorded fields, the payload, then the SHA-256 of all of
// them; integers and lengths as int64, little-endian.
// @spec-link [[entity_snapshot_file]]
func encodeSnapshot(s *Snapshot) []byte {
	buf := make([]byte, 0, len(snapshotMagic)+8*7+len(s.Engine)+len(s.Scenario)+len(s.ActionsHash)+len(s.Payload)+sha256.Size)
	putInt := func(v int64) { buf = binary.LittleEndian.AppendUint64(buf, uint64(v)) }
	putBytes := func(b []byte) { putInt(int64(len(b))); buf = append(buf, b...) }
	buf = append(buf, snapshotMagic...)
	putInt(SnapshotVersion)
	putBytes([]byte(s.Engine))
	putBytes([]byte(s.Scenario))
	putBytes([]byte(s.ActionsHash))
	putInt(s.Tick)
	putInt(s.Actions)
	putBytes(s.Payload)
	sum := sha256.Sum256(buf)
	return append(buf, sum[:]...)
}

// decodeSnapshot reads a snapshot file's bytes, refusing, wrapped in
// ErrInvalid, a wrong header, another format version, a length running
// past the end, a checksum that differs and anything after the checksum.
// @spec-link [[entity_snapshot_file]]
func decodeSnapshot(data []byte) (*Snapshot, error) {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: snapshot: %s", ErrInvalid, fmt.Sprintf(format, args...))
	}
	if len(data) < len(snapshotMagic)+sha256.Size || string(data[:len(snapshotMagic)]) != snapshotMagic {
		return nil, bad("not a snapshot file")
	}
	body, sum := data[:len(data)-sha256.Size], data[len(data)-sha256.Size:]
	if want := sha256.Sum256(body); !bytes.Equal(sum, want[:]) {
		return nil, bad("its checksum differs: corrupted, truncated or followed by other data")
	}
	rest := body[len(snapshotMagic):]
	var err error
	getInt := func() int64 {
		if err != nil {
			return 0
		}
		if len(rest) < 8 {
			err = bad("it ends early")
			return 0
		}
		v := int64(binary.LittleEndian.Uint64(rest))
		rest = rest[8:]
		return v
	}
	getBytes := func() []byte {
		n := getInt()
		if err != nil {
			return nil
		}
		if n < 0 || n > int64(len(rest)) {
			err = bad("a length of %d runs past the end", n)
			return nil
		}
		b := rest[:n:n]
		rest = rest[n:]
		return b
	}
	if v := getInt(); err == nil && v != SnapshotVersion {
		return nil, bad("format version %d, not %d", v, SnapshotVersion)
	}
	s := &Snapshot{}
	s.Engine = string(getBytes())
	s.Scenario = string(getBytes())
	s.ActionsHash = string(getBytes())
	s.Tick = getInt()
	s.Actions = getInt()
	s.Payload = bytes.Clone(getBytes())
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, bad("%d bytes follow the payload", len(rest))
	}
	return s, nil
}

// ReadSnapshot reads the snapshot at path, its size checked against
// MaxSnapshotSize before it is read, then read through a limit one byte
// above it. A refused snapshot wraps ErrInvalid or ErrTooLarge; an I/O
// error wraps neither. Its caller treats any error as a cache miss.
// @spec-link [[rule_snapshot_is_a_load_cache]]
func ReadSnapshot(path string) (*Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	if fi.Mode().IsRegular() && fi.Size() > MaxSnapshotSize {
		return nil, fmt.Errorf("%w: the snapshot is %d bytes, over the %d-byte (64 MiB) limit", ErrTooLarge, fi.Size(), MaxSnapshotSize)
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxSnapshotSize+1))
	if err != nil {
		return nil, fmt.Errorf("save: reading: %w", err)
	}
	if int64(len(data)) > MaxSnapshotSize {
		return nil, fmt.Errorf("%w: the snapshot is over the %d-byte (64 MiB) limit", ErrTooLarge, MaxSnapshotSize)
	}
	return decodeSnapshot(data)
}

// WriteSnapshot writes s to path atomically, as WriteFile writes a save:
// encoded in full first, then written to a new temporary file in path's
// directory, synced, closed and renamed over path. On any failure the
// temporary file is removed and the previous snapshot at path is left as
// it was. A snapshot over MaxSnapshotSize is written all the same: the
// error then wraps ErrTooLarge, a report for the caller to warn of, not a
// failed write.
// @spec-link [[rule_snapshot_is_a_load_cache]]
// @spec-link [[entity_snapshot_file]]
func WriteSnapshot(path string, s *Snapshot) error {
	data := encodeSnapshot(s)
	if err := writeAtomic(path, data); err != nil {
		return err
	}
	if n := int64(len(data)); n > MaxSnapshotSize {
		return fmt.Errorf("%w: the snapshot written is %d bytes, over the %d-byte limit: the next load ignores it and replays the save", ErrTooLarge, n, MaxSnapshotSize)
	}
	return nil
}

// writeAtomic writes data to path through a temporary file renamed over it.
func writeAtomic(path string, data []byte) (err error) {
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
