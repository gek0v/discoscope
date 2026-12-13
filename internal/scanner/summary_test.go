package scanner

import (
	"testing"
	"time"
)

func TestBuildSummaryTopAndCacheCandidates(t *testing.T) {
	root := &Node{
		Name:         "project",
		Path:         "/project",
		IsDir:        true,
		Size:         1500,
		ApparentSize: 2000, // simulates 500 saved by hardlink
		FileCount:    5,
		DirCount:     4,
		Children: []*Node{
			{
				Name:         "node_modules",
				Path:         "/project/node_modules",
				IsDir:        true,
				Size:         900,
				ApparentSize: 900,
				FileCount:    2,
				DirCount:     1,
				Children: []*Node{
					{
						Name:         "node_modules", // nested should not double-count in cache_candidates
						Path:         "/project/node_modules/pkg/node_modules",
						IsDir:        true,
						Size:         300,
						ApparentSize: 300,
						FileCount:    1,
					},
					{
						Name:         "big-dep.js",
						Path:         "/project/node_modules/big-dep.js",
						IsDir:        false,
						Size:         600,
						ApparentSize: 600,
						FileCount:    1,
					},
				},
			},
			{
				Name:         "target",
				Path:         "/project/target",
				IsDir:        true,
				Size:         400,
				ApparentSize: 400,
				FileCount:    1,
				Children: []*Node{
					{
						Name:         "app.bin",
						Path:         "/project/target/app.bin",
						IsDir:        false,
						Size:         400,
						ApparentSize: 400,
						FileCount:    1,
					},
				},
			},
			{
				Name:         "main.bin",
				Path:         "/project/main.bin",
				IsDir:        false,
				Size:         200,
				ApparentSize: 200,
				FileCount:    1,
			},
			{
				Name:         "main-hardlink.bin",
				Path:         "/project/main-hardlink.bin",
				IsDir:        false,
				Size:         0,
				ApparentSize: 500,
				IsHardlink:   true,
				FileCount:    1,
			},
		},
	}

	stats := ScanStats{
		HardlinkSavedBytes: 500,
		Duration:           42 * time.Millisecond,
	}

	summary := BuildSummary(root, stats, SummaryOptions{TopN: 10})

	if summary.RootPath != "/project" {
		t.Fatalf("unexpected RootPath: %q", summary.RootPath)
	}
	if summary.PhysicalBytes != 1500 || summary.ApparentBytes != 2000 || summary.HardlinkSavedBytes != 500 {
		t.Fatalf("unexpected size totals: %+v", summary)
	}
	if summary.ScanDurationMS != 42 {
		t.Fatalf("expected ScanDurationMS 42, got %d", summary.ScanDurationMS)
	}
	if len(summary.TopDirs) != 3 {
		t.Fatalf("expected 3 top_dirs, got %d", len(summary.TopDirs))
	}
	if summary.TopDirs[0].Name != "node_modules" || summary.TopDirs[0].Percent != 60 {
		t.Fatalf("unexpected top_dirs[0]: %+v", summary.TopDirs[0])
	}
	if len(summary.TopFiles) != 4 {
		t.Fatalf("expected 4 top_files, got %d", len(summary.TopFiles))
	}
	if summary.TopFiles[0].Name != "big-dep.js" {
		t.Fatalf("expected big-dep.js first in top_files, got %s", summary.TopFiles[0].Name)
	}
	if !summary.TopFiles[3].IsHardlink || summary.TopFiles[3].ApparentBytes != 500 || summary.TopFiles[3].PhysicalBytes != 0 {
		t.Fatalf("expected hardlink details on top_files[3], got %+v", summary.TopFiles[3])
	}

	// Nested node_modules should NOT appear separately in cache_candidates
	if len(summary.CacheCandidates) != 2 {
		t.Fatalf("expected 2 cache_candidates, got %d: %+v", len(summary.CacheCandidates), summary.CacheCandidates)
	}
	if summary.CacheCandidates[0].Name != "node_modules" || summary.CacheCandidates[0].Kind != "dependencies" {
		t.Fatalf("unexpected cache_candidates[0]: %+v", summary.CacheCandidates[0])
	}
	if summary.CacheCandidates[1].Name != "target" || summary.CacheCandidates[1].Kind != "build_artifact" {
		t.Fatalf("unexpected cache_candidates[1]: %+v", summary.CacheCandidates[1])
	}

	// Test MaxDepth = 1 filters deeper directories from top_dirs
	depthLimited := BuildSummary(root, stats, SummaryOptions{TopN: 10, MaxDepth: 1})
	if len(depthLimited.TopDirs) != 2 {
		t.Fatalf("expected 2 top_dirs at max_depth=1, got %d", len(depthLimited.TopDirs))
	}
}
