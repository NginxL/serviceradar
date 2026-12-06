package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanupStaleManagedPolicyTemps(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	stale := filepath.Join(dir, ".policy-stale")
	fresh := filepath.Join(dir, ".policy-fresh")
	active := filepath.Join(dir, "policy.json")
	lock := filepath.Join(dir, ".policy.lock")
	other := filepath.Join(dir, "other")

	for _, path := range []string{stale, fresh, active, lock, other} {
		if err := os.WriteFile(path, []byte("synthetic"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := now.Add(-2 * staleManagedPolicyTempAge)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(active, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(other, old, old); err != nil {
		t.Fatal(err)
	}

	if err := cleanupStaleManagedPolicyTemps(dir, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale temp file was not removed: %v", err)
	}
	for _, path := range []string{fresh, active, lock, other} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("unrelated or fresh file was removed: %s: %v", path, err)
		}
	}
}
