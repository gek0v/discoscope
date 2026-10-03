//go:build windows

package scanner

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWindows_ClassifyReparsePoint(t *testing.T) {
	tests := []struct {
		name           string
		reparseTag     uint32
		fileAttributes uint32
		wantSymlink    bool
		wantJunction   bool
		wantCloud      bool
	}{
		{
			name:           "Standard NTFS Symlink",
			reparseTag:     IO_REPARSE_TAG_SYMLINK,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    true,
			wantJunction:   false,
			wantCloud:      false,
		},
		{
			name:           "NTFS Junction / Mount Point",
			reparseTag:     IO_REPARSE_TAG_MOUNT_POINT,
			fileAttributes: syscall.FILE_ATTRIBUTE_DIRECTORY | syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    true,
			wantJunction:   true,
			wantCloud:      false,
		},
		{
			name:           "Cloud Storage Placeholder (OneDrive / iCloud)",
			reparseTag:     IO_REPARSE_TAG_FILE_PLACEHOLDER,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    false,
			wantJunction:   false,
			wantCloud:      true,
		},
		{
			name:           "Windows Cloud Filter API Tag",
			reparseTag:     IO_REPARSE_TAG_CLOUD,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    false,
			wantJunction:   false,
			wantCloud:      true,
		},
		{
			name:           "Cloud Filter API Upper Range",
			reparseTag:     0x9000F01A,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    false,
			wantJunction:   false,
			wantCloud:      true,
		},
		{
			name:           "File with OFFLINE attribute",
			reparseTag:     0,
			fileAttributes: FILE_ATTRIBUTE_OFFLINE,
			wantSymlink:    false,
			wantJunction:   false,
			wantCloud:      true,
		},
		{
			name:           "Windows Overlay Filter (Compact OS compression)",
			reparseTag:     IO_REPARSE_TAG_WOF,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    false,
			wantJunction:   false,
			wantCloud:      false,
		},
		{
			name:           "Windows Store App Execution Alias",
			reparseTag:     IO_REPARSE_TAG_APPEXECLINK,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    true,
			wantJunction:   false,
			wantCloud:      false,
		},
		{
			name:           "Unknown Reparse Point",
			reparseTag:     0x12345678,
			fileAttributes: syscall.FILE_ATTRIBUTE_REPARSE_POINT,
			wantSymlink:    true,
			wantJunction:   false,
			wantCloud:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSymlink, gotJunction, gotCloud := classifyReparsePoint(tt.reparseTag, tt.fileAttributes)
			if gotSymlink != tt.wantSymlink {
				t.Errorf("classifyReparsePoint() gotSymlink = %v, want %v", gotSymlink, tt.wantSymlink)
			}
			if gotJunction != tt.wantJunction {
				t.Errorf("classifyReparsePoint() gotJunction = %v, want %v", gotJunction, tt.wantJunction)
			}
			if gotCloud != tt.wantCloud {
				t.Errorf("classifyReparsePoint() gotCloud = %v, want %v", gotCloud, tt.wantCloud)
			}
		})
	}
}

func TestWindows_GetFileHardlinkInfo(t *testing.T) {
	tempDir := t.TempDir()

	file1 := filepath.Join(tempDir, "file1.dat")
	if err := os.WriteFile(file1, []byte("test hardlink content"), 0o644); err != nil {
		t.Fatalf("failed to write file1: %v", err)
	}

	key1, nlink1, err := getFileHardlinkInfo(file1)
	if err != nil {
		t.Fatalf("getFileHardlinkInfo(file1) error: %v", err)
	}
	if nlink1 != 1 {
		t.Errorf("expected nlink=1 for single file, got %d", nlink1)
	}
	if key1.Dev == 0 || key1.Ino == 0 {
		t.Errorf("expected non-zero HardlinkKey for NTFS file, got Dev=%d Ino=%d", key1.Dev, key1.Ino)
	}

	file2 := filepath.Join(tempDir, "file2_link.dat")
	if err := os.Link(file1, file2); err != nil {
		t.Skipf("os.Link not supported on this volume: %v", err)
		return
	}

	// Query both links
	k1After, n1After, err1 := getFileHardlinkInfo(file1)
	k2After, n2After, err2 := getFileHardlinkInfo(file2)

	if err1 != nil || err2 != nil {
		t.Fatalf("failed to query after linking: err1=%v, err2=%v", err1, err2)
	}

	if n1After != 2 || n2After != 2 {
		t.Errorf("expected nlink=2 for both links, got n1=%d, n2=%d", n1After, n2After)
	}

	if k1After != k2After {
		t.Errorf("expected matching HardlinkKey for both links: k1=%+v, k2=%+v", k1After, k2After)
	}

	if k1After.Dev != key1.Dev || k1After.Ino != key1.Ino {
		t.Errorf("expected inode to remain unchanged after linking: before=%+v, after=%+v", key1, k1After)
	}
}
