//go:build windows

package scanner

import (
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// toExtendedPath ensures paths longer than 240 characters receive the \\?\ prefix
// so Win32 APIs do not fail with MAX_PATH limitations.
func toExtendedPath(path string) string {
	if len(path) < 240 || strings.HasPrefix(path, `\\?\`) {
		return path
	}
	full, err := syscall.FullPath(path)
	if err != nil {
		full = filepath.Clean(path)
	}
	if strings.HasPrefix(full, `\\?\`) {
		return full
	}
	if strings.HasPrefix(full, `\\`) {
		return `\\?\UNC\` + full[2:]
	}
	return `\\?\` + full
}

// ReadDirEntriesFast reads entries in dirPath using Win32 FindFirstFileW and FindNextFileW.
// It skips intermediate sorting and stat syscalls, reading size, attributes and timestamps directly.
func ReadDirEntriesFast(dirPath string) ([]DirEntryInfo, error) {
	pattern := dirPath
	if strings.HasSuffix(pattern, `\`) || strings.HasSuffix(pattern, `/`) {
		pattern += `*`
	} else {
		pattern += `\*`
	}

	pattern = toExtendedPath(pattern)

	utf16Ptr, err := syscall.UTF16PtrFromString(pattern)
	if err != nil {
		return nil, err
	}

	var data syscall.Win32finddata
	handle, err := syscall.FindFirstFile(utf16Ptr, &data)
	if err != nil {
		if err == syscall.ERROR_FILE_NOT_FOUND || err == syscall.ERROR_NO_MORE_FILES {
			return nil, nil
		}
		return nil, err
	}
	defer syscall.FindClose(handle)

	entries := make([]DirEntryInfo, 0, 32)
	for {
		// Skip "." and ".."
		isDot := data.FileName[0] == '.' && (data.FileName[1] == 0 || (data.FileName[1] == '.' && data.FileName[2] == 0))
		if !isDot {
			name := syscall.UTF16ToString(data.FileName[:])
			isDir := (data.FileAttributes & syscall.FILE_ATTRIBUTE_DIRECTORY) != 0
			isSymlink := (data.FileAttributes & syscall.FILE_ATTRIBUTE_REPARSE_POINT) != 0

			var size int64
			if !isDir {
				size = int64(data.FileSizeHigh)<<32 | int64(data.FileSizeLow)
			}

			modTime := time.Unix(0, data.LastWriteTime.Nanoseconds())

			entries = append(entries, DirEntryInfo{
				Name:      name,
				IsDir:     isDir,
				IsSymlink: isSymlink,
				Size:      size,
				ModTime:   modTime,
			})
		}

		err = syscall.FindNextFile(handle, &data)
		if err != nil {
			if err == syscall.ERROR_NO_MORE_FILES {
				break
			}
			return entries, err
		}
	}

	return entries, nil
}
