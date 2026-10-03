package scanner

import "time"

// DirEntryInfo holds unmarshalled metadata for a directory entry.
// It is returned by the platform-specific ReadDirEntriesFast implementations.
type DirEntryInfo struct {
	Name      string
	IsDir     bool
	IsSymlink bool
	Size      int64
	ModTime   time.Time
}
