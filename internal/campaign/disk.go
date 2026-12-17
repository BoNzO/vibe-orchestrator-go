package campaign

import (
	"errors"
	"fmt"
)

// ErrInsufficientDiskSpace stops a campaign before an exhausted filesystem can
// turn a durable commit into a partial write.
var ErrInsufficientDiskSpace = errors.New("campaign: insufficient free disk space")

// FreeSpaceBytes reports the free bytes available to the user on the
// filesystem containing path.
func FreeSpaceBytes(path string) (uint64, error) {
	if path == "" {
		return 0, ErrInvalid
	}
	return freeBytes(path)
}

// CheckFreeSpace requires at least minBytes free on path's filesystem.
func CheckFreeSpace(path string, minBytes uint64) (uint64, error) {
	free, err := FreeSpaceBytes(path)
	if err != nil {
		return 0, fmt.Errorf("campaign: free disk space: %w", err)
	}
	if free < minBytes {
		return free, fmt.Errorf("%w: free=%d required=%d path=%s", ErrInsufficientDiskSpace, free, minBytes, path)
	}
	return free, nil
}
