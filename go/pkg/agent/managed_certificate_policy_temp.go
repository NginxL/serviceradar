package agent

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	managedCertificatePolicyTempPrefix = ".policy-"
	managedCertificatePolicyTempMaxAge = time.Minute
)

// cleanupStaleManagedCertificatePolicyTemps removes temporary policy files
// left behind when the privileged updater is killed before its deferred cleanup
// runs. The policy lock serializes updaters; the age threshold avoids touching
// a fresh file belonging to another invocation.
func cleanupStaleManagedCertificatePolicyTemps(dir string, now time.Time) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, managedCertificatePolicyTempPrefix) || entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || now.Sub(info.ModTime()) < managedCertificatePolicyTempMaxAge {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
