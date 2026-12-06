package agent

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const staleManagedPolicyTempAge = time.Minute

func cleanupStaleManagedPolicyTemps(dir string, now time.Time) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	cutoff := now.Add(-staleManagedPolicyTempAge)
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".policy-") || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		if !info.ModTime().Before(cutoff) {
			continue
		}
		// A failed best-effort removal is retried by a later refresh and must
		// not prevent the current signed policy from being installed.
		_ = os.Remove(filepath.Join(dir, entry.Name()))
	}
	return nil
}
