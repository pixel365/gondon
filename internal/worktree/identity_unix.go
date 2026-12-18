//go:build darwin || linux

package worktree

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func directoryID(path string) (string, error) {
	var stat unix.Stat_t
	if err := unix.Lstat(path, &stat); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x:%x", stat.Dev, stat.Ino), nil
}
