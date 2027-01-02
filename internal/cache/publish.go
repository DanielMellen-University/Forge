package cache

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const repairPrefix = ".repair-"

// publishEntry is called with the key locked and the replacement complete.
// A move of a nonempty directory over an existing directory is not
// portable. Move only the entry already confirmed damaged out of the
// key first, keeping both moves on the cache filesystem.
func publishEntry(root, entry, staged string, paths []string, status entryStatus, rename func(string, string) error) (stored bool, err error) {
	if status == entryDamaged {
		if !entryLocksSupported {
			return false, errors.New("replacing damaged cache entries is unsupported on this platform")
		}
		holding, holdErr := os.MkdirTemp(root, repairPrefix)
		if holdErr != nil {
			return false, fmt.Errorf("prepare damaged cache quarantine: %w", holdErr)
		}
		defer func() {
			if cleanupErr := os.RemoveAll(holding); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("remove damaged cache entry: %w", cleanupErr))
			}
		}()
		if err := rename(entry, filepath.Join(holding, "damaged")); err != nil {
			return false, fmt.Errorf("move damaged cache entry aside: %w", err)
		}
	}

	if err := rename(staged, entry); err != nil {
		// An older Forge process can still win a first publication without
		// locking. Keep its complete entry, but never mistake manifest
		// existence for a successful competing publication.
		_, observed, inspectErr := inspectEntry(entry, paths)
		if inspectErr == nil && observed == entryHealthy {
			return false, nil
		}
		return false, errors.Join(fmt.Errorf("publish cache entry: %w", err), inspectErr)
	}
	return true, nil
}
