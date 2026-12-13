package scanner

import (
	"math"
	"sort"
	"strings"
)

// DefaultSummaryTopN is the default number of top entries included in compact summaries.
const DefaultSummaryTopN = 20

// SummaryOptions configures how a scanned Node tree is summarized for CLI/MCP consumers.
type SummaryOptions struct {
	TopN     int
	MaxDepth int // 0 or negative means unlimited depth for top_dirs
}

// DirSummary is a compact representation of a directory's disk consumption.
type DirSummary struct {
	Path          string  `json:"path"`
	Name          string  `json:"name"`
	PhysicalBytes int64   `json:"physical_bytes"`
	ApparentBytes int64   `json:"apparent_bytes"`
	Percent       float64 `json:"percent"`
	FileCount     int64   `json:"file_count"`
	DirCount      int64   `json:"dir_count"`
}

// FileSummary is a compact representation of an individual file's disk consumption.
type FileSummary struct {
	Path          string  `json:"path"`
	Name          string  `json:"name"`
	PhysicalBytes int64   `json:"physical_bytes"`
	ApparentBytes int64   `json:"apparent_bytes"`
	Percent       float64 `json:"percent"`
	IsHardlink    bool    `json:"is_hardlink,omitempty"`
}

// CacheCandidate represents a known build/dependency/cache directory detected read-only.
type CacheCandidate struct {
	Path          string  `json:"path"`
	Name          string  `json:"name"`
	Kind          string  `json:"kind"`
	PhysicalBytes int64   `json:"physical_bytes"`
	ApparentBytes int64   `json:"apparent_bytes"`
	Percent       float64 `json:"percent"`
	FileCount     int64   `json:"file_count"`
}

// ScanSummary provides a token-efficient, structured overview of a scanned directory tree.
type ScanSummary struct {
	RootPath           string           `json:"root_path"`
	ApparentBytes      int64            `json:"apparent_bytes"`
	PhysicalBytes      int64            `json:"physical_bytes"`
	HardlinkSavedBytes int64            `json:"hardlink_saved_bytes,omitempty"`
	TotalFiles         int64            `json:"total_files"`
	TotalDirs          int64            `json:"total_dirs"`
	ScanDurationMS     int64            `json:"scan_duration_ms"`
	ErrorsCount        int64            `json:"errors_count,omitempty"`
	TopDirs            []DirSummary     `json:"top_dirs"`
	TopFiles           []FileSummary    `json:"top_files"`
	CacheCandidates    []CacheCandidate `json:"cache_candidates"`
}

var cacheDirKinds = map[string]string{
	"node_modules":  "dependencies",
	"target":        "build_artifact",
	".venv":         "venv",
	"venv":          "venv",
	"dist":          "build_artifact",
	"build":         "build_artifact",
	".next":         "build_cache",
	".nuxt":         "build_cache",
	".turbo":        "build_cache",
	".parcel-cache": "build_cache",
	".svelte-kit":   "build_cache",
	".angular":      "build_cache",
	".gradle":       "build_cache",
	"__pycache__":   "cache",
	".pytest_cache": "cache",
	".mypy_cache":   "cache",
	".cache":        "cache",
	".git":          "vcs",
}

// ClassifyCacheDir returns the candidate category if name matches a known heavy cache/artifact directory.
func ClassifyCacheDir(name string) (string, bool) {
	kind, ok := cacheDirKinds[strings.ToLower(name)]
	return kind, ok
}

// BuildSummary produces a compact ScanSummary from a scanned root Node and ScanStats.
func BuildSummary(root *Node, stats ScanStats, opts SummaryOptions) *ScanSummary {
	if root == nil {
		return &ScanSummary{
			TopDirs:         []DirSummary{},
			TopFiles:        []FileSummary{},
			CacheCandidates: []CacheCandidate{},
		}
	}

	topN := opts.TopN
	if topN < 0 {
		topN = DefaultSummaryTopN
	}

	rootPhysical := root.Size
	rootApparent := nodeApparentSize(root)

	hardlinkSaved := stats.HardlinkSavedBytes
	if hardlinkSaved == 0 && rootApparent > rootPhysical {
		hardlinkSaved = rootApparent - rootPhysical
	}

	// Denominator for percentage calculations: prefer physical bytes unless 0.
	denom := rootPhysical
	if denom <= 0 {
		denom = rootApparent
	}

	var dirs []DirSummary
	var files []FileSummary
	var candidates []CacheCandidate

	var walk func(n *Node, depth int, insideCache bool)
	walk = func(n *Node, depth int, insideCache bool) {
		if n == nil {
			return
		}

		apparent := nodeApparentSize(n)
		pct := calcPercent(n.Size, denom)

		if !n.IsDir {
			files = append(files, FileSummary{
				Path:          n.Path,
				Name:          n.Name,
				PhysicalBytes: n.Size,
				ApparentBytes: apparent,
				Percent:       pct,
				IsHardlink:    n.IsHardlink,
			})
			return
		}

		matchedCacheHere := false
		if depth > 0 {
			if opts.MaxDepth <= 0 || depth <= opts.MaxDepth {
				dirs = append(dirs, DirSummary{
					Path:          n.Path,
					Name:          n.Name,
					PhysicalBytes: n.Size,
					ApparentBytes: apparent,
					Percent:       pct,
					FileCount:     n.FileCount,
					DirCount:      n.DirCount,
				})
			}

			if !insideCache {
				if kind, ok := ClassifyCacheDir(n.Name); ok {
					candidates = append(candidates, CacheCandidate{
						Path:          n.Path,
						Name:          n.Name,
						Kind:          kind,
						PhysicalBytes: n.Size,
						ApparentBytes: apparent,
						Percent:       pct,
						FileCount:     n.FileCount,
					})
					matchedCacheHere = true
				}
			}
		}

		nextInsideCache := insideCache || matchedCacheHere
		for _, child := range n.Children {
			walk(child, depth+1, nextInsideCache)
		}
	}

	walk(root, 0, false)

	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].PhysicalBytes != dirs[j].PhysicalBytes {
			return dirs[i].PhysicalBytes > dirs[j].PhysicalBytes
		}
		if dirs[i].ApparentBytes != dirs[j].ApparentBytes {
			return dirs[i].ApparentBytes > dirs[j].ApparentBytes
		}
		return dirs[i].Path < dirs[j].Path
	})

	sort.Slice(files, func(i, j int) bool {
		if files[i].PhysicalBytes != files[j].PhysicalBytes {
			return files[i].PhysicalBytes > files[j].PhysicalBytes
		}
		if files[i].ApparentBytes != files[j].ApparentBytes {
			return files[i].ApparentBytes > files[j].ApparentBytes
		}
		return files[i].Path < files[j].Path
	})

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].PhysicalBytes != candidates[j].PhysicalBytes {
			return candidates[i].PhysicalBytes > candidates[j].PhysicalBytes
		}
		if candidates[i].ApparentBytes != candidates[j].ApparentBytes {
			return candidates[i].ApparentBytes > candidates[j].ApparentBytes
		}
		return candidates[i].Path < candidates[j].Path
	})

	if len(dirs) > topN {
		dirs = dirs[:topN]
	}
	if len(files) > topN {
		files = files[:topN]
	}
	if len(candidates) > topN {
		candidates = candidates[:topN]
	}

	if dirs == nil {
		dirs = []DirSummary{}
	}
	if files == nil {
		files = []FileSummary{}
	}
	if candidates == nil {
		candidates = []CacheCandidate{}
	}

	return &ScanSummary{
		RootPath:           root.Path,
		ApparentBytes:      rootApparent,
		PhysicalBytes:      rootPhysical,
		HardlinkSavedBytes: hardlinkSaved,
		TotalFiles:         root.FileCount,
		TotalDirs:          root.DirCount,
		ScanDurationMS:     stats.Duration.Milliseconds(),
		ErrorsCount:        stats.ErrorsCount,
		TopDirs:            dirs,
		TopFiles:           files,
		CacheCandidates:    candidates,
	}
}

func nodeApparentSize(n *Node) int64 {
	if n.ApparentSize > 0 {
		return n.ApparentSize
	}
	return n.Size
}

func calcPercent(physical, denom int64) float64 {
	if denom <= 0 || physical <= 0 {
		return 0
	}
	pct := (float64(physical) / float64(denom)) * 100.0
	return math.Round(pct*100) / 100
}
