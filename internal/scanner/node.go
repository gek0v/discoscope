package scanner

import (
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Node represents a file or directory in the scanned hierarchy.
type Node struct {
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	Size         int64     `json:"size"`
	ApparentSize int64     `json:"apparent_size,omitempty"`
	FileCount    int64     `json:"file_count"`
	DirCount     int64     `json:"dir_count"`
	IsDir        bool      `json:"is_dir"`
	IsSymlink    bool      `json:"is_symlink,omitempty"`
	IsHardlink   bool      `json:"is_hardlink,omitempty"`
	IsJunction   bool      `json:"is_junction,omitempty"`
	IsCloud      bool      `json:"is_cloud,omitempty"`
	ReparseTag   uint32    `json:"reparse_tag,omitempty"`
	ModTime      time.Time `json:"mod_time,omitempty"`
	Children     []*Node   `json:"children,omitempty"`
	Error        string    `json:"error,omitempty"`

	// Parent points to the parent directory node in the tree.
	// Ignored in JSON serialization to avoid circular reference cycles.
	Parent *Node `json:"-"`
}

// NodeDTO is a clean, serializable data transfer object with optional depth limit and pagination support.
type NodeDTO struct {
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	Size         int64      `json:"size"`
	ApparentSize int64      `json:"apparent_size,omitempty"`
	FileCount    int64      `json:"file_count"`
	DirCount     int64      `json:"dir_count"`
	IsDir        bool       `json:"is_dir"`
	IsSymlink    bool       `json:"is_symlink,omitempty"`
	IsHardlink   bool       `json:"is_hardlink,omitempty"`
	IsJunction   bool       `json:"is_junction,omitempty"`
	IsCloud      bool       `json:"is_cloud,omitempty"`
	ReparseTag   uint32     `json:"reparse_tag,omitempty"`
	ModTime      time.Time  `json:"mod_time,omitempty"`
	Error        string     `json:"error,omitempty"`
	Children     []*NodeDTO `json:"children,omitempty"`
	HasMore      bool       `json:"has_more,omitempty"`
}

// ComputeAggregates performs a post-order / bottom-up traversal of the subtree,
// computing accumulated Size, FileCount, and DirCount for directory nodes.
func (n *Node) ComputeAggregates() {
	if n == nil {
		return
	}

	if !n.IsDir {
		n.FileCount = 1
		n.DirCount = 0
		if n.ApparentSize == 0 && n.Size > 0 {
			n.ApparentSize = n.Size
		}
		return
	}

	var totalSize int64
	var totalApparentSize int64
	var totalFiles int64
	var totalDirs int64

	for _, child := range n.Children {
		child.ComputeAggregates()
		totalSize += child.Size
		totalApparentSize += child.ApparentSize
		totalFiles += child.FileCount
		if child.IsDir {
			totalDirs += 1 + child.DirCount
		}
	}

	n.Size = totalSize
	n.ApparentSize = totalApparentSize
	n.FileCount = totalFiles
	n.DirCount = totalDirs
}

// SortChildren recursively orders children nodes.
// By default, it orders descending by Size (largest first),
// directories before files on size ties, and alphabetically by Name as tie-breaker.
func (n *Node) SortChildren() {
	if n == nil || !n.IsDir || len(n.Children) == 0 {
		return
	}

	sort.Slice(n.Children, func(i, j int) bool {
		ci, cj := n.Children[i], n.Children[j]
		if ci.Size != cj.Size {
			return ci.Size > cj.Size
		}
		if ci.IsDir != cj.IsDir {
			return ci.IsDir
		}
		return ci.Name < cj.Name
	})

	for _, child := range n.Children {
		if child.IsDir {
			child.SortChildren()
		}
	}
}

// ToDTO converts the Node hierarchy into a serializable NodeDTO truncated to maxDepth.
// - maxDepth < 0: unlimited depth (returns entire subtree).
// - maxDepth == 0: returns this node only without children; HasMore is true if children exist.
// - maxDepth > 0: returns this node with children up to maxDepth levels deep.
func (n *Node) ToDTO(maxDepth int) *NodeDTO {
	if n == nil {
		return nil
	}

	dto := &NodeDTO{
		Name:         n.Name,
		Path:         n.Path,
		Size:         n.Size,
		ApparentSize: n.ApparentSize,
		FileCount:    n.FileCount,
		DirCount:     n.DirCount,
		IsDir:        n.IsDir,
		IsSymlink:    n.IsSymlink,
		IsHardlink:   n.IsHardlink,
		IsJunction:   n.IsJunction,
		IsCloud:      n.IsCloud,
		ReparseTag:   n.ReparseTag,
		ModTime:      n.ModTime,
		Error:        n.Error,
	}

	childCount := len(n.Children)
	if childCount == 0 {
		return dto
	}

	if maxDepth == 0 {
		dto.HasMore = true
		return dto
	}

	nextDepth := maxDepth - 1
	if maxDepth < 0 {
		nextDepth = -1
	}

	dto.Children = make([]*NodeDTO, childCount)
	for i, child := range n.Children {
		dto.Children[i] = child.ToDTO(nextDepth)
	}

	return dto
}

// Find searches for a node with the given targetPath within the subtree rooted at n.
// Returns nil if no matching node is found.
func (n *Node) Find(targetPath string) *Node {
	if n == nil {
		return nil
	}

	cleanTarget := filepath.Clean(targetPath)
	cleanCurrent := filepath.Clean(n.Path)

	if pathsEqual(cleanCurrent, cleanTarget) {
		return n
	}

	if !n.IsDir {
		return nil
	}

	// Optimize traversal by following the branch that is an ancestor of cleanTarget
	for _, child := range n.Children {
		cleanChild := filepath.Clean(child.Path)
		if pathsEqual(cleanChild, cleanTarget) {
			return child
		}
		if child.IsDir && isPathAncestor(cleanChild, cleanTarget) {
			if found := child.Find(cleanTarget); found != nil {
				return found
			}
		}
	}

	// Fallback exhaustive search if path structures differ (e.g. symlinks or relative mismatches)
	for _, child := range n.Children {
		if found := child.Find(cleanTarget); found != nil {
			return found
		}
	}

	return nil
}

func pathsEqual(p1, p2 string) bool {
	return strings.EqualFold(filepath.Clean(p1), filepath.Clean(p2))
}

func IsPathAncestor(ancestor, target string) bool {
	return isPathAncestor(ancestor, target)
}

func isPathAncestor(ancestor, target string) bool {
	ancestor = filepath.Clean(ancestor)
	target = filepath.Clean(target)
	if pathsEqual(ancestor, target) {
		return true
	}
	sep := string(filepath.Separator)
	prefix := ancestor
	if !strings.HasSuffix(prefix, sep) {
		prefix += sep
	}
	return strings.HasPrefix(strings.ToLower(target), strings.ToLower(prefix))
}
