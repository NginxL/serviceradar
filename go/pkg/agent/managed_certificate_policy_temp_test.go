package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanupStaleManagedCertificatePolicyTemps(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	stale := filepath.Join(dir, ".policy-stale")
	fresh := filepath.Join(dir, ".policy-fresh")
	other := filepath.Join(dir, "policy.json")
	staleDir := filepath.Join(dir, ".policy-directory")

	for _, path := range []string{stale, fresh, other} {
		if err := os.WriteFile(path, []byte("policy"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(staleDir, 0o700); err != nil {
		t.Fatal(err)
	}
	old := now.Add(-2 * managedCertificatePolicyTempMaxAge)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}

	if err := cleanupStaleManagedCertificatePolicyTemps(dir, now); err != nil {
		t.Fatalf("cleanup returned an error: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale temporary policy still exists; stat error = %v", err)
	}
	for _, path := range []string{fresh, other, staleDir} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %s to remain: %v", filepath.Base(path), err)
		}
	}
}

func TestCleanupStaleManagedCertificatePolicyTempsMissingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	if err := cleanupStaleManagedCertificatePolicyTemps(dir, time.Now()); err != nil {
		t.Fatalf("missing policy directory should be ignored: %v", err)
	}
}
