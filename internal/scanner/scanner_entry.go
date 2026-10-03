package scanner

import "time"

// HardlinkKey uniquely identifies a physical file on a filesystem.
// On POSIX: Dev and Ino from syscall.Stat_t.
// On Windows: VolumeSerialNumber and (FileIndexHigh<<32 | FileIndexLow).
type HardlinkKey struct {
	Dev uint64
	Ino uint64
}

// DirEntryInfo holds unmarshalled metadata for a directory entry.
// It is returned by the platform-specific ReadDirEntriesFast implementations.
type DirEntryInfo struct {
	Name         string
	IsDir        bool
	IsSymlink    bool
	IsJunction   bool
	IsCloud      bool
	ReparseTag   uint32
	Size         int64
	ApparentSize int64
	ModTime      time.Time
	HardlinkKey  HardlinkKey
	Nlink        uint32
}
