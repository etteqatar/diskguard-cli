package main

import (
	"errors"
	"fmt"
	"syscall"
)

// ErrEmptyPath is returned when ReadUsage gets a blank path.
var ErrEmptyPath = errors.New("path must not be empty")

// Usage is one filesystem reading for a path.
type Usage struct {
	Path        string
	TotalBytes  uint64
	FreeBytes   uint64
	UsedBytes   uint64
	UsedPercent float64
}

// ReadUsage stats the filesystem that holds path.
func ReadUsage(path string) (Usage, error) {
	if path == "" {
		return Usage{}, ErrEmptyPath
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return Usage{}, fmt.Errorf("statfs %q: %w", path, err)
	}
	blockSize := uint64(st.Bsize)
	total := st.Blocks * blockSize
	free := st.Bavail * blockSize
	if free > total {
		free = total
	}
	used := total - free
	usage := Usage{Path: path, TotalBytes: total, FreeBytes: free, UsedBytes: used}
	if total > 0 {
		usage.UsedPercent = float64(used) / float64(total) * 100
	}
	return usage, nil
}

// HumanBytes renders a byte count with binary units.
func HumanBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	for _, suffix := range []string{"KiB", "MiB", "GiB", "TiB", "PiB"} {
		value /= unit
		if value < unit {
			return fmt.Sprintf("%.1f %s", value, suffix)
		}
	}
	return fmt.Sprintf("%.1f EiB", value/unit)
}
