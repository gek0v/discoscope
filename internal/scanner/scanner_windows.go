//go:build windows

package scanner

import (
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	// IO_REPARSE_TAG_MOUNT_POINT identifies NTFS junctions and volume mount points.
	IO_REPARSE_TAG_MOUNT_POINT uint32 = 0xA0000003

	// IO_REPARSE_TAG_SYMLINK identifies standard NTFS symbolic links.
	IO_REPARSE_TAG_SYMLINK uint32 = 0xA000000C

	// IO_REPARSE_TAG_FILE_PLACEHOLDER identifies cloud storage dehydrated files (OneDrive, iCloud, etc.).
	IO_REPARSE_TAG_FILE_PLACEHOLDER uint32 = 0x80000014

	// IO_REPARSE_TAG_CLOUD covers the Windows Cloud Filter API range (0x9000001A - 0x9000F01A).
	IO_REPARSE_TAG_CLOUD     uint32 = 0x9000001A
	IO_REPARSE_TAG_CLOUD_MIN uint32 = 0x9000001A
	IO_REPARSE_TAG_CLOUD_MAX uint32 = 0x9000F01A

	// IO_REPARSE_TAG_APPEXECLINK identifies UWP / MSIX app execution aliases (Windows Store).
	IO_REPARSE_TAG_APPEXECLINK uint32 = 0x8000001B

	// IO_REPARSE_TAG_WOF identifies Windows Overlay Filter (Compact OS transparent compression).
	IO_REPARSE_TAG_WOF uint32 = 0x80000017

	// FILE_ATTRIBUTE_OFFLINE indicates offline/cloud-stored files whose data is not locally present.
	FILE_ATTRIBUTE_OFFLINE uint32 = 0x00001000
)

// classifyReparsePoint categorizes Windows reparse points into symlinks, junctions, or cloud placeholders.
func classifyReparsePoint(reparseTag uint32, fileAttributes uint32) (isSymlink, isJunction, isCloud bool) {
	if (fileAttributes & FILE_ATTRIBUTE_OFFLINE) != 0 ||
		reparseTag == IO_REPARSE_TAG_FILE_PLACEHOLDER ||
		(reparseTag >= IO_REPARSE_TAG_CLOUD_MIN && reparseTag <= IO_REPARSE_TAG_CLOUD_MAX) {
		return false, false, true
	}

	switch reparseTag {
	case IO_REPARSE_TAG_MOUNT_POINT:
		return true, true, false
	case IO_REPARSE_TAG_SYMLINK, IO_REPARSE_TAG_APPEXECLINK:
		return true, false, false
	case IO_REPARSE_TAG_WOF:
		// Transparent filesystem compression, treated as regular file/directory
		return false, false, false
	default:
		// Any other unknown reparse point treated conservatively as symlink
		return true, false, false
	}
}

// getFileHardlinkInfo retrieves the NTFS volume serial number, 64-bit file index, and link count
// using GetFileInformationByHandle.
func getFileHardlinkInfo(fullPath string) (HardlinkKey, uint32, error) {
	path16, err := syscall.UTF16PtrFromString(toExtendedPath(fullPath))
	if err != nil {
		return HardlinkKey{}, 1, err
	}

	h, err := syscall.CreateFile(
		path16,
		0, // 0 specifies query attributes only, without requiring read/write data access
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return HardlinkKey{}, 1, err
	}
	defer syscall.CloseHandle(h)

	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &info); err != nil {
		return HardlinkKey{}, 1, err
	}

	key := HardlinkKey{
		Dev: uint64(info.VolumeSerialNumber),
		Ino: (uint64(info.FileIndexHigh) << 32) | uint64(info.FileIndexLow),
	}
	return key, info.NumberOfLinks, nil
}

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
			isReparse := (data.FileAttributes & syscall.FILE_ATTRIBUTE_REPARSE_POINT) != 0

			var isSymlink, isJunction, isCloud bool
			var reparseTag uint32
			if isReparse {
				reparseTag = data.Reserved0
				isSymlink, isJunction, isCloud = classifyReparsePoint(reparseTag, data.FileAttributes)
			}

			var logicalSize int64
			if !isDir {
				logicalSize = int64(data.FileSizeHigh)<<32 | int64(data.FileSizeLow)
			}

			size := logicalSize
			apparentSize := logicalSize

			if isCloud {
				// Dehydrated cloud placeholders allocate 0 physical bytes on local disk
				isDehydrated := (data.FileAttributes & FILE_ATTRIBUTE_OFFLINE) != 0 ||
					reparseTag == IO_REPARSE_TAG_FILE_PLACEHOLDER ||
					(reparseTag >= IO_REPARSE_TAG_CLOUD_MIN && reparseTag <= IO_REPARSE_TAG_CLOUD_MAX)
				if isDehydrated {
					size = 0
				}
			}

			modTime := time.Unix(0, data.LastWriteTime.Nanoseconds())

			var hardlinkKey HardlinkKey
			var nlink uint32 = 1

			// Check hardlinks for regular files (skip directories, symlinks, and cloud files)
			if !isDir && !isSymlink && !isCloud {
				entryPath := filepath.Join(dirPath, name)
				if key, count, err := getFileHardlinkInfo(entryPath); err == nil && count > 0 {
					hardlinkKey = key
					nlink = count
				}
			}

			entries = append(entries, DirEntryInfo{
				Name:         name,
				IsDir:        isDir,
				IsSymlink:    isSymlink,
				IsJunction:   isJunction,
				IsCloud:      isCloud,
				ReparseTag:   reparseTag,
				Size:         size,
				ApparentSize: apparentSize,
				ModTime:      modTime,
				HardlinkKey:  hardlinkKey,
				Nlink:        nlink,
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
