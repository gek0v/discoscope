package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// verifyMathematicalIntegrity checks that every directory node in the tree
// satisfies:
// 1. node.Size == sum of children sizes
// 2. node.FileCount == sum of children file counts
// 3. node.DirCount == sum of children dir counts + number of direct directory children
// 4. children are ordered descending by Size
func verifyMathematicalIntegrity(t *testing.T, n *Node) {
	t.Helper()

	if !n.IsDir {
		if n.FileCount != 1 {
			t.Errorf("file node %q must have FileCount=1, got %d", n.Path, n.FileCount)
		}
		if n.DirCount != 0 {
			t.Errorf("file node %q must have DirCount=0, got %d", n.Path, n.DirCount)
		}
		return
	}

	var sumSize int64
	var sumFiles int64
	var sumDirs int64

	var lastSize int64 = -1

	for idx, child := range n.Children {
		// Verify child ordering (descending by Size)
		if idx == 0 {
			lastSize = child.Size
		} else {
			if child.Size > lastSize {
				t.Errorf("node %q children not sorted descending: child[%d] size %d > child[%d] size %d",
					n.Path, idx, child.Size, idx-1, lastSize)
			}
			lastSize = child.Size
		}

		// Recurse first
		verifyMathematicalIntegrity(t, child)

		sumSize += child.Size
		sumFiles += child.FileCount
		if child.IsDir {
			sumDirs += 1 + child.DirCount
		}
	}

	if n.Size != sumSize {
		t.Errorf("mathematical discrepancy at node %q: Size = %d, expected sum = %d",
			n.Path, n.Size, sumSize)
	}
	if n.FileCount != sumFiles {
		t.Errorf("mathematical discrepancy at node %q: FileCount = %d, expected sum = %d",
			n.Path, n.FileCount, sumFiles)
	}
	if n.DirCount != sumDirs {
		t.Errorf("mathematical discrepancy at node %q: DirCount = %d, expected sum = %d",
			n.Path, n.DirCount, sumDirs)
	}
}

func TestScan_BasicTreeAndMathVerification(t *testing.T) {
	tempDir := t.TempDir()

	// Structure:
	// root/
	//   empty_dir/                (0 bytes, 0 files, 0 dirs)
	//   dir_a/
	//     file_a1.txt             (1024 bytes)
	//     file_a2.txt             (2048 bytes)
	//     dir_a_nested/
	//       nested_1.bin          (5120 bytes)
	//       empty.txt             (0 bytes)
	//   dir_b/
	//     file_b1.dat             (8192 bytes)
	//     file_b2.dat             (4096 bytes)
	//   root_file.txt             (3000 bytes)
	//   empty_root.txt            (0 bytes)

	// Create directories
	emptyDirPath := filepath.Join(tempDir, "empty_dir")
	dirAPath := filepath.Join(tempDir, "dir_a")
	dirANestedPath := filepath.Join(dirAPath, "dir_a_nested")
	dirBPath := filepath.Join(tempDir, "dir_b")

	for _, d := range []string{emptyDirPath, dirAPath, dirANestedPath, dirBPath} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("failed to create dir %s: %v", d, err)
		}
	}

	// Create test files
	files := []struct {
		path string
		size int
	}{
		{filepath.Join(dirAPath, "file_a1.txt"), 1024},
		{filepath.Join(dirAPath, "file_a2.txt"), 2048},
		{filepath.Join(dirANestedPath, "nested_1.bin"), 5120},
		{filepath.Join(dirANestedPath, "empty.txt"), 0},
		{filepath.Join(dirBPath, "file_b1.dat"), 8192},
		{filepath.Join(dirBPath, "file_b2.dat"), 4096},
		{filepath.Join(tempDir, "root_file.txt"), 3000},
		{filepath.Join(tempDir, "empty_root.txt"), 0},
	}

	var expectedTotalSize int64
	for _, f := range files {
		data := make([]byte, f.size)
		if err := os.WriteFile(f.path, data, 0o644); err != nil {
			t.Fatalf("failed to write test file %s: %v", f.path, err)
		}
		expectedTotalSize += int64(f.size)
	}

	expectedFiles := int64(len(files)) // 8 files
	expectedDirs := int64(4)           // empty_dir, dir_a, dir_a_nested, dir_b

	scanner := New(WithWorkers(16), WithSortChildren(true))
	ctx := context.Background()

	rootNode, err := scanner.Scan(ctx, tempDir)
	if err != nil {
		t.Fatalf("Scan returned unexpected error: %v", err)
	}

	if rootNode == nil {
		t.Fatal("Scan returned nil rootNode")
	}

	// 1. Exact mathematical checks on root
	if rootNode.Size != expectedTotalSize {
		t.Errorf("Root Size = %d, expected %d", rootNode.Size, expectedTotalSize)
	}
	if rootNode.FileCount != expectedFiles {
		t.Errorf("Root FileCount = %d, expected %d", rootNode.FileCount, expectedFiles)
	}
	if rootNode.DirCount != expectedDirs {
		t.Errorf("Root DirCount = %d, expected %d", rootNode.DirCount, expectedDirs)
	}

	// 2. Exact mathematical checks on subtrees
	dirANode := rootNode.Find(dirAPath)
	if dirANode == nil {
		t.Fatalf("Failed to find dir_a node at %s", dirAPath)
	}
	expectedDirASize := int64(1024 + 2048 + 5120 + 0) // 8192
	if dirANode.Size != expectedDirASize {
		t.Errorf("dir_a Size = %d, expected %d", dirANode.Size, expectedDirASize)
	}
	if dirANode.FileCount != 4 {
		t.Errorf("dir_a FileCount = %d, expected 4", dirANode.FileCount)
	}
	if dirANode.DirCount != 1 {
		t.Errorf("dir_a DirCount = %d, expected 1", dirANode.DirCount)
	}

	dirBNode := rootNode.Find(dirBPath)
	if dirBNode == nil {
		t.Fatalf("Failed to find dir_b node at %s", dirBPath)
	}
	expectedDirBSize := int64(8192 + 4096) // 12288
	if dirBNode.Size != expectedDirBSize {
		t.Errorf("dir_b Size = %d, expected %d", dirBNode.Size, expectedDirBSize)
	}
	if dirBNode.FileCount != 2 {
		t.Errorf("dir_b FileCount = %d, expected 2", dirBNode.FileCount)
	}
	if dirBNode.DirCount != 0 {
		t.Errorf("dir_b DirCount = %d, expected 0", dirBNode.DirCount)
	}

	emptyNode := rootNode.Find(emptyDirPath)
	if emptyNode == nil {
		t.Fatalf("Failed to find empty_dir node at %s", emptyDirPath)
	}
	if emptyNode.Size != 0 || emptyNode.FileCount != 0 || emptyNode.DirCount != 0 {
		t.Errorf("empty_dir expected 0/0/0, got size=%d, files=%d, dirs=%d",
			emptyNode.Size, emptyNode.FileCount, emptyNode.DirCount)
	}

	// 3. Recursive bottom-up mathematical invariant verification across all nodes
	verifyMathematicalIntegrity(t, rootNode)
}

func TestScan_SingleFile(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "single_file.txt")
	content := []byte("Hello DiscoScope Core Scanner")
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	scanner := New()
	node, err := scanner.Scan(context.Background(), filePath)
	if err != nil {
		t.Fatalf("Scan returned unexpected error for single file: %v", err)
	}

	if node.IsDir {
		t.Errorf("expected IsDir=false for file, got true")
	}
	if node.Size != int64(len(content)) {
		t.Errorf("expected Size=%d, got %d", len(content), node.Size)
	}
	if node.FileCount != 1 {
		t.Errorf("expected FileCount=1, got %d", node.FileCount)
	}
	if node.DirCount != 0 {
		t.Errorf("expected DirCount=0, got %d", node.DirCount)
	}
}

func TestScan_ContextCancellation(t *testing.T) {
	tempDir := t.TempDir()

	// Create a nested tree with multiple directories
	for i := range 20 {
		subDir := filepath.Join(tempDir, fmt.Sprintf("sub_%d", i))
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatalf("failed to create dir: %v", err)
		}
		for j := range 10 {
			fPath := filepath.Join(subDir, fmt.Sprintf("file_%d.txt", j))
			if err := os.WriteFile(fPath, []byte("data"), 0o644); err != nil {
				t.Fatalf("failed to write file: %v", err)
			}
		}
	}

	// Cancel context immediately
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-canceled

	scanner := New(WithWorkers(4))
	node, err := scanner.Scan(ctx, tempDir)

	if err == nil {
		t.Errorf("expected error from canceled context, got nil")
	}
	if node == nil {
		t.Errorf("expected non-nil node (partial tree or root), got nil")
	}
}

func TestScan_NonExistentPath(t *testing.T) {
	scanner := New()
	_, err := scanner.Scan(context.Background(), filepath.Join(t.TempDir(), "does_not_exist"))
	if err == nil {
		t.Fatalf("expected error for non-existent path, got nil")
	}
}

func TestScan_SymlinksAndCyclePrevention(t *testing.T) {
	tempDir := t.TempDir()

	realDir := filepath.Join(tempDir, "real_dir")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	realFile := filepath.Join(realDir, "file.txt")
	if err := os.WriteFile(realFile, []byte("symlink target data"), 0o644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	// Try creating a directory symlink
	linkDir := filepath.Join(tempDir, "link_to_real")
	symlinkErr := os.Symlink(realDir, linkDir)
	if symlinkErr != nil {
		t.Skipf("skipping symlink tests: symlinks not supported/permitted in this environment (%v)", symlinkErr)
		return
	}

	// 1. FollowSymlinks = false (default)
	t.Run("FollowSymlinksFalse", func(t *testing.T) {
		scanner := New(WithFollowSymlinks(false))
		root, err := scanner.Scan(context.Background(), tempDir)
		if err != nil {
			t.Fatalf("scan error: %v", err)
		}

		linkNode := root.Find(linkDir)
		if linkNode == nil {
			t.Fatalf("expected to find symlink node %s", linkDir)
		}
		if linkNode.IsDir {
			t.Errorf("expected IsDir=false for symlink when FollowSymlinks=false")
		}
		if len(linkNode.Children) != 0 {
			t.Errorf("expected 0 children for un-followed symlink, got %d", len(linkNode.Children))
		}
	})

	// 2. FollowSymlinks = true (should traverse and prevent cycles)
	t.Run("FollowSymlinksTrue_WithCycle", func(t *testing.T) {
		// Create a circular link inside realDir pointing back to realDir
		cycleLink := filepath.Join(realDir, "cycle_back")
		if err := os.Symlink(realDir, cycleLink); err != nil {
			t.Skipf("cannot create circular symlink: %v", err)
			return
		}

		scanner := New(WithFollowSymlinks(true))
		root, err := scanner.Scan(context.Background(), tempDir)
		if err != nil {
			t.Fatalf("scan error: %v", err)
		}

		// Verify scanner completed without getting stuck in an infinite loop
		verifyMathematicalIntegrity(t, root)

		cycleNode := root.Find(cycleLink)
		if cycleNode == nil {
			t.Fatalf("expected to find cycle node %s", cycleLink)
		}
		if cycleNode.Error != "symlink cycle detected" {
			t.Errorf("expected error 'symlink cycle detected', got %q", cycleNode.Error)
		}
		if len(cycleNode.Children) != 0 {
			t.Errorf("expected cycle node to have 0 children, got %d", len(cycleNode.Children))
		}
	})
}

func TestNode_ToDTO(t *testing.T) {
	tempDir := t.TempDir()
	nested := filepath.Join(tempDir, "a", "b", "c")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("failed to create nested dirs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nested, "leaf.txt"), []byte("data"), 0o644); err != nil {
		t.Fatalf("failed to write leaf file: %v", err)
	}

	scanner := New()
	root, err := scanner.Scan(context.Background(), tempDir)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	// 1. depth = 0
	dto0 := root.ToDTO(0)
	if dto0.Children != nil {
		t.Errorf("depth=0 must have nil Children")
	}
	if !dto0.HasMore {
		t.Errorf("depth=0 on dir with children must set HasMore=true")
	}

	// 2. depth = 1
	dto1 := root.ToDTO(1)
	if len(dto1.Children) == 0 {
		t.Fatalf("depth=1 must include direct children")
	}
	for _, child := range dto1.Children {
		if child.Children != nil {
			t.Errorf("depth=1 direct child must have nil Children")
		}
	}

	// 3. depth = -1 (unlimited)
	dtoAll := root.ToDTO(-1)
	jsonBytes, err := json.Marshal(dtoAll)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if len(jsonBytes) == 0 {
		t.Errorf("json bytes empty")
	}

	// Also verify that direct Node serialization works without cyclic error
	nodeBytes, err := json.Marshal(root)
	if err != nil {
		t.Fatalf("direct json.Marshal on *Node failed: %v", err)
	}
	if len(nodeBytes) == 0 {
		t.Errorf("node json bytes empty")
	}
}

func TestNode_Find(t *testing.T) {
	tempDir := t.TempDir()
	subDir := filepath.Join(tempDir, "sub")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	filePath := filepath.Join(subDir, "find_me.txt")
	if err := os.WriteFile(filePath, []byte("target"), 0o644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	scanner := New()
	root, err := scanner.Scan(context.Background(), tempDir)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	// Find root
	if found := root.Find(tempDir); found == nil {
		t.Errorf("failed to find root")
	}

	// Find subdir
	if found := root.Find(subDir); found == nil {
		t.Errorf("failed to find subdir")
	}

	// Find file
	if found := root.Find(filePath); found == nil {
		t.Errorf("failed to find file")
	} else if found.Name != "find_me.txt" {
		t.Errorf("found node name %q != 'find_me.txt'", found.Name)
	}

	// Non-existent path
	if found := root.Find(filepath.Join(tempDir, "not_there")); found != nil {
		t.Errorf("expected nil for non-existent path, got %v", found)
	}
}

func TestScan_WorkerPoolSizes(t *testing.T) {
	tempDir := t.TempDir()
	for i := range 10 {
		dir := filepath.Join(tempDir, fmt.Sprintf("dir_%d", i))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		for j := range 5 {
			f := filepath.Join(dir, fmt.Sprintf("file_%d.txt", j))
			if err := os.WriteFile(f, []byte("data"), 0o644); err != nil {
				t.Fatalf("write failed: %v", err)
			}
		}
	}

	for _, workers := range []int{1, 2, 8, 32, 64} {
		t.Run(fmt.Sprintf("Workers_%d", workers), func(t *testing.T) {
			s := New(WithWorkers(workers))
			root, err := s.Scan(context.Background(), tempDir)
			if err != nil {
				t.Fatalf("scan with %d workers failed: %v", workers, err)
			}
			if root.FileCount != 50 {
				t.Errorf("expected 50 files, got %d", root.FileCount)
			}
			if root.DirCount != 10 {
				t.Errorf("expected 10 dirs, got %d", root.DirCount)
			}
			verifyMathematicalIntegrity(t, root)
		})
	}
}

func TestScan_DeeplyNestedTree(t *testing.T) {
	tempDir := t.TempDir()
	current := tempDir
	depthCount := 25
	for depth := range depthCount {
		current = filepath.Join(current, fmt.Sprintf("level_%02d", depth))
		if err := os.MkdirAll(current, 0o755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		f := filepath.Join(current, "leaf.txt")
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}
	}

	s := New(WithWorkers(8))
	root, err := s.Scan(context.Background(), tempDir)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if root.FileCount != int64(depthCount) {
		t.Errorf("expected %d files, got %d", depthCount, root.FileCount)
	}
	if root.DirCount != int64(depthCount) {
		t.Errorf("expected %d dirs, got %d", depthCount, root.DirCount)
	}
	verifyMathematicalIntegrity(t, root)
}

func TestScan_EmptyDirectory(t *testing.T) {
	tempDir := t.TempDir()
	s := New()
	root, err := s.Scan(context.Background(), tempDir)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if root.Size != 0 || root.FileCount != 0 || root.DirCount != 0 {
		t.Errorf("expected empty root 0/0/0, got %d/%d/%d", root.Size, root.FileCount, root.DirCount)
	}
}

func TestScan_WithTelemetryStats(t *testing.T) {
	tempDir := t.TempDir()
	for i := range 5 {
		f := filepath.Join(tempDir, fmt.Sprintf("file_%d.txt", i))
		if err := os.WriteFile(f, []byte("12345"), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}
	}

	var progressCalled bool
	var finalStats ScanStats

	s := New(
		WithWorkers(4),
		WithOnProgress(func(stats ScanStats) {
			progressCalled = true
			finalStats = stats
		}),
	)

	root, err := s.Scan(context.Background(), tempDir)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if !progressCalled {
		t.Errorf("expected OnProgress to be invoked")
	}
	if finalStats.ScannedFiles != 5 {
		t.Errorf("expected 5 scanned files in stats, got %d", finalStats.ScannedFiles)
	}
	if finalStats.TotalBytes != 25 {
		t.Errorf("expected 25 total bytes in stats, got %d", finalStats.TotalBytes)
	}
	if root.Size != 25 {
		t.Errorf("expected root size 25, got %d", root.Size)
	}
}

func BenchmarkScan_SyntheticTree(b *testing.B) {
	tempDir := b.TempDir()

	// Generate a synthetic tree with 50 directories and 20 files each = 1,000 files
	numDirs := 50
	filesPerDir := 20
	payload := []byte("benchmark synthetic content payload")

	for i := range numDirs {
		dir := filepath.Join(tempDir, fmt.Sprintf("dir_%03d", i))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatalf("failed to create dir: %v", err)
		}
		for j := range filesPerDir {
			f := filepath.Join(dir, fmt.Sprintf("file_%03d.dat", j))
			if err := os.WriteFile(f, payload, 0o644); err != nil {
				b.Fatalf("failed to write file: %v", err)
			}
		}
	}

	scanner := New(WithWorkers(32), WithSortChildren(true))
	ctx := context.Background()

	b.ResetTimer()
	for range b.N {
		root, err := scanner.Scan(ctx, tempDir)
		if err != nil {
			b.Fatalf("benchmark scan failed: %v", err)
		}
		if root.FileCount != int64(numDirs*filesPerDir) {
			b.Fatalf("unexpected file count: %d", root.FileCount)
		}
	}
}
