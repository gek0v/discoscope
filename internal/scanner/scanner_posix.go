//go:build !windows

package scanner

import (
	"os"
	"time"
)

// ReadDirEntriesFast reads entries in dirPath for non-Windows platforms (Linux, macOS)
// using os.ReadDir without redundant symlink evaluations.
func ReadDirEntriesFast(dirPath string) ([]DirEntryInfo, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	res := make([]DirEntryInfo, 0, len(entries))
	for _, entry := range entries {
		info, infoErr := entry.Info()
		var size int64
		var modTime time.Time
		if info != nil {
			size = info.Size()
			modTime = info.ModTime()
		}

		entryType := entry.Type()
		isDir := entryType.IsDir()
		isSymlink := entryType&os.ModeSymlink != 0

		res = append(res, DirEntryInfo{
			Name:      entry.Name(),
			IsDir:     isDir,
			IsSymlink: isSymlink,
			Size:      size,
			ModTime:   modTime,
		})
		_ = infoErr
	}

	return res, nil
}
