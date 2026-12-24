package save

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"
)

func testSnapshot() *Snapshot {
	return &Snapshot{
		Engine: "0.1.0", Scenario: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		Tick: 86400, Actions: 2, ActionsHash: "sha256:" + string(bytes.Repeat([]byte("ab"), 32)),
		Payload: []byte("the session's state, opaque to save"),
	}
}

// resum replaces data's checksum with the one of what precedes it.
func resum(data []byte) []byte {
	body := data[:len(data)-sha256.Size]
	sum := sha256.Sum256(body)
	return append(bytes.Clone(body), sum[:]...)
}

// @test-link [[entity_snapshot_file]]
func TestSnapshotRoundTrip(t *testing.T) {
	path := SnapshotPath(filepath.Join(t.TempDir(), "game.json"))
	if filepath.Base(path) != "game.json.snap" {
		t.Errorf("SnapshotPath: %s", path)
	}
	want := testSnapshot()
	if err := WriteSnapshot(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read back %+v, want %+v", got, want)
	}
	empty := &Snapshot{Payload: []byte{}}
	if got, err := decodeSnapshot(encodeSnapshot(empty)); err != nil || !reflect.DeepEqual(got, empty) {
		t.Errorf("an empty snapshot: %+v, %v", got, err)
	}
}

// @test-link [[entity_snapshot_file]]
// @test-link [[rule_snapshot_is_a_load_cache]]
func TestSnapshotRefused(t *testing.T) {
	good := encodeSnapshot(testSnapshot())
	otherVersion := bytes.Clone(good)
	binary.LittleEndian.PutUint64(otherVersion[len(snapshotMagic):], SnapshotVersion+1)
	longLength := bytes.Clone(good)
	binary.LittleEndian.PutUint64(longLength[len(snapshotMagic)+8:], 1<<40)
	negLength := bytes.Clone(good)
	binary.LittleEndian.PutUint64(negLength[len(snapshotMagic)+8:], ^uint64(0))
	cases := map[string][]byte{
		"empty":             {},
		"another header":    append([]byte("archgm-snapshoT"), good[len(snapshotMagic):]...),
		"truncated":         good[:len(good)-1],
		"trailing data":     append(bytes.Clone(good), 0),
		"another version":   resum(otherVersion),
		"a length too long": resum(longLength),
		"a negative length": resum(negLength),
		"data after the payload": resum(append(append(bytes.Clone(good[:len(good)-sha256.Size]), 0),
			make([]byte, sha256.Size)...)),
	}
	for i := range good {
		flipped := bytes.Clone(good)
		flipped[i] ^= 0x10
		if _, err := decodeSnapshot(flipped); !errors.Is(err, ErrInvalid) {
			t.Errorf("byte %d changed: err = %v, want ErrInvalid", i, err)
		}
	}
	for name, data := range cases {
		if _, err := decodeSnapshot(data); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

// @test-link [[entity_snapshot_file]]
func TestSnapshotTooLarge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.json.snap")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(MaxSnapshotSize + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err := ReadSnapshot(path); !errors.Is(err, ErrTooLarge) {
		t.Errorf("err = %v, want ErrTooLarge", err)
	}
	if _, err := ReadSnapshot(filepath.Join(t.TempDir(), "none.snap")); err == nil || errors.Is(err, ErrInvalid) {
		t.Errorf("a missing snapshot: err = %v, want an I/O error", err)
	}
}

// A snapshot over the limit is written all the same and reported, never
// refused; the read side then ignores it. A write that fails is not
// reported as one over the limit.
//
// @test-link [[entity_snapshot_file]]
// @test-link [[rule_snapshot_is_a_load_cache]]
func TestSnapshotOverTheLimitIsWrittenAndReported(t *testing.T) {
	saved := MaxSnapshotSize
	t.Cleanup(func() { MaxSnapshotSize = saved })
	path := filepath.Join(t.TempDir(), "game.json.snap")
	s := testSnapshot()
	size := int64(len(encodeSnapshot(s)))
	MaxSnapshotSize = size
	if err := WriteSnapshot(path, s); err != nil {
		t.Fatalf("at the limit: %v", err)
	}
	MaxSnapshotSize = size - 1
	s.Tick++
	if err := WriteSnapshot(path, s); !errors.Is(err, ErrTooLarge) || errors.Is(err, ErrInvalid) {
		t.Fatalf("one byte over: err = %v, want ErrTooLarge", err)
	}
	if _, err := ReadSnapshot(path); !errors.Is(err, ErrTooLarge) {
		t.Errorf("reading it: err = %v, want ErrTooLarge", err)
	}
	MaxSnapshotSize = size
	if got, err := ReadSnapshot(path); err != nil || !reflect.DeepEqual(got, s) {
		t.Errorf("the file on disk: %+v, %v; want the snapshot written over the limit", got, err)
	}
	MaxSnapshotSize = 1
	if err := WriteSnapshot(filepath.Join(path, "under-a-file"), s); err == nil || errors.Is(err, ErrTooLarge) {
		t.Errorf("a failed write: err = %v, want an I/O error", err)
	}
}

// @test-link [[entity_snapshot_file]]
func TestSnapshotWriteInterrupted(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.json.snap")
	first := testSnapshot()
	if err := WriteSnapshot(path, first); err != nil {
		t.Fatal(err)
	}
	interrupted := errors.New("interrupted")
	saved := writeTemp
	t.Cleanup(func() { writeTemp = saved })
	writeTemp = func(f *os.File, data []byte) error {
		f.Write(data[:len(data)/2])
		return interrupted
	}
	next := testSnapshot()
	next.Tick = 2 * 86400
	if err := WriteSnapshot(path, next); !errors.Is(err, interrupted) {
		t.Fatalf("err = %v, want the interruption", err)
	}
	got, err := ReadSnapshot(path)
	if err != nil || !reflect.DeepEqual(got, first) {
		t.Errorf("after an interrupted write: %+v, %v; want the previous snapshot", got, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("%d files left, want only the snapshot", len(entries))
	}
}

// @test-link [[entity_snapshot_file]]
func TestActionsHash(t *testing.T) {
	actions := []Action{
		{Tick: 0, Kind: "alert_set", Params: map[string]json.RawMessage{"rule": json.RawMessage(`"a"`), "condition": json.RawMessage(`"customers<5"`)}},
		{Tick: 90000, Kind: "restart", Target: "db"},
	}
	h := ActionsHash(actions)
	if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(h) {
		t.Fatalf("ActionsHash = %q", h)
	}
	want := sha256.Sum256([]byte(`[{"tick":0,"kind":"alert_set","params":{"condition":"customers<5","rule":"a"}},` +
		`{"tick":90000,"kind":"restart","target":"db","params":{}}]`))
	if h != "sha256:"+hex.EncodeToString(want[:]) {
		t.Errorf("ActionsHash = %s, not the hash of the compact array", h)
	}
	spaced := []Action{actions[0], {Tick: 90000, Kind: "restart", Target: "db", Params: map[string]json.RawMessage{}}}
	spaced[0].Params = map[string]json.RawMessage{"rule": json.RawMessage(` "a" `), "condition": json.RawMessage(`"customers<5"`)}
	if ActionsHash(spaced) != h {
		t.Error("the same actions written with spaces or {} hash differently")
	}
	changed := append([]Action(nil), actions...)
	changed[1].Tick++
	if ActionsHash(changed) == h || ActionsHash(actions[:1]) == h {
		t.Error("different actions hash the same")
	}
	none := sha256.Sum256([]byte(`[]`))
	if ActionsHash(nil) != "sha256:"+hex.EncodeToString(none[:]) {
		t.Error("no action is not the hash of []")
	}
}
