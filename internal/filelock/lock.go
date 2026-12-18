package filelock

import (
	"fmt"
	"os"
)

func Acquire(path string, wait bool) (*os.File, error) {
	// #nosec G304 -- Callers derive the lock path from their private state directory.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lock(file, wait); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("lock %q: %w", path, err)
	}
	return file, nil
}
