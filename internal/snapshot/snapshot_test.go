package snapshot_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/local/todo-cli/internal/snapshot"
)

func TestAppendAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".todo-snapshot.json")

	s1 := snapshot.Snapshot{
		Commit:    "abc1234",
		Timestamp: time.Now(),
		Counts:    map[string]int{"TODO": 5, "FIXME": 2},
		OldestAge: 30,
		Total:     7,
	}
	if err := snapshot.Append(path, s1); err != nil {
		t.Fatal(err)
	}

	s2 := snapshot.Snapshot{
		Commit:    "def5678",
		Timestamp: time.Now(),
		Counts:    map[string]int{"TODO": 6},
		OldestAge: 31,
		Total:     6,
	}
	if err := snapshot.Append(path, s2); err != nil {
		t.Fatal(err)
	}

	snaps, err := snapshot.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(snaps) != 2 {
		t.Fatalf("expected 2 snapshots, got %d", len(snaps))
	}
	if snaps[0].Commit != "abc1234" {
		t.Errorf("unexpected first commit: %s", snaps[0].Commit)
	}
	if snaps[1].Commit != "def5678" {
		t.Errorf("unexpected second commit: %s", snaps[1].Commit)
	}
	if snaps[1].Total != 6 {
		t.Errorf("unexpected total: %d", snaps[1].Total)
	}
	if !snaps[0].Timestamp.Equal(s1.Timestamp.UTC()) {
		t.Errorf("timestamp round-trip failed")
	}
	if snaps[0].Counts["TODO"] != 5 {
		t.Errorf("counts round-trip failed")
	}
}

func TestLoad_MissingFile(t *testing.T) {
	snaps, err := snapshot.Load("/nonexistent/.todo-snapshot.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(snaps) != 0 {
		t.Fatalf("expected empty, got %d", len(snaps))
	}
}

func TestAppend_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".todo-snapshot.json")

	s := snapshot.Snapshot{
		Commit:    "xyz",
		Timestamp: time.Now(),
		Counts:    map[string]int{},
		Total:     0,
	}
	if err := snapshot.Append(path, s); err != nil {
		t.Fatal(err)
	}
	snaps, err := snapshot.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snaps))
	}
}
