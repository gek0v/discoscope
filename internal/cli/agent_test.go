package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"discoscope/internal/scanner"
	"discoscope/internal/telemetry"
)

func createAgentTestTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	files := map[string]int{
		"node_modules/pkg/index.js":    4096,
		"node_modules/pkg/bundle.min":  2048,
		"target/debug/discoscope.bin":  3072,
		".venv/lib/site.py":            1024,
		".git/objects/pack/pack.idx":   512,
		"src/main.go":                  256,
		"large_dump.bin":               8192,
	}

	for rel, size := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, bytes.Repeat([]byte("a"), size), 0644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestHeadlessJSONStdoutSummary(t *testing.T) {
	dir := createAgentTestTree(t)
	exportPath := filepath.Join(t.TempDir(), "tree.json")

	var stdout, stderr bytes.Buffer
	err := runWithDeps([]string{
		"--path", dir,
		"--headless",
		"--json",
		"--top", "3",
		"--export-json", exportPath,
	}, cliDeps{
		out:    &stdout,
		errOut: &stderr,
	})
	if err != nil {
		t.Fatalf("runWithDeps failed: %v", err)
	}

	// Diagnostics must go to stderr, leaving stdout as pure valid JSON
	if !strings.Contains(stderr.String(), "JSON tree exported successfully") {
		t.Errorf("expected export diagnostic log on stderr, got: %q", stderr.String())
	}
	if strings.Contains(stdout.String(), "DiscoScope") {
		t.Errorf("stdout should not contain human banner in --json mode: %q", stdout.String())
	}

	var report agentJSONReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\noutput: %s", err, stdout.String())
	}

	if report.RootPath != dir {
		t.Errorf("expected root_path %q, got %q", dir, report.RootPath)
	}
	expectedTotal := int64(4096 + 2048 + 3072 + 1024 + 512 + 256 + 8192)
	if report.PhysicalBytes != expectedTotal {
		t.Errorf("expected physical_bytes %d, got %d", expectedTotal, report.PhysicalBytes)
	}
	if report.ApparentBytes != expectedTotal {
		t.Errorf("expected apparent_bytes %d, got %d", expectedTotal, report.ApparentBytes)
	}
	if report.TotalFiles != 7 {
		t.Errorf("expected total_files 7, got %d", report.TotalFiles)
	}
	if len(report.TopDirs) != 3 {
		t.Fatalf("expected 3 top_dirs due to --top 3, got %d", len(report.TopDirs))
	}
	if report.TopDirs[0].Name != "node_modules" {
		t.Errorf("expected node_modules to be top_dirs[0], got %q", report.TopDirs[0].Name)
	}
	if len(report.TopFiles) != 3 {
		t.Fatalf("expected 3 top_files due to --top 3, got %d", len(report.TopFiles))
	}
	if report.TopFiles[0].Name != "large_dump.bin" {
		t.Errorf("expected large_dump.bin to be top_files[0], got %q", report.TopFiles[0].Name)
	}
	if len(report.CacheCandidates) != 3 {
		t.Fatalf("expected 3 cache_candidates due to --top 3, got %d", len(report.CacheCandidates))
	}
	if report.CacheCandidates[0].Name != "node_modules" {
		t.Errorf("expected node_modules first in cache_candidates, got %q", report.CacheCandidates[0].Name)
	}
	if report.IOTelemetrySupported != nil || report.TopIOProcesses != nil {
		t.Errorf("expected IO fields omitted when --io-snapshot is not specified")
	}
}

func TestJSONFlagImpliesHeadless(t *testing.T) {
	dir := createAgentTestTree(t)

	var stdout, stderr bytes.Buffer
	err := runWithDeps([]string{
		"--path", dir,
		"--json",
	}, cliDeps{
		out:    &stdout,
		errOut: &stderr,
	})
	if err != nil {
		t.Fatalf("runWithDeps failed: %v", err)
	}

	var summary scanner.ScanSummary
	if err := json.Unmarshal(stdout.Bytes(), &summary); err != nil {
		t.Fatalf("expected valid JSON summary on stdout, got error %v: %s", err, stdout.String())
	}
	if len(summary.CacheCandidates) != 4 {
		t.Errorf("expected all 4 cache candidates with default --top 20, got %d", len(summary.CacheCandidates))
	}
}

func TestHeadlessJSONWithIOSnapshot(t *testing.T) {
	dir := createAgentTestTree(t)

	t.Run("supported platform", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		err := runWithDeps([]string{
			"--path", dir,
			"--headless",
			"--json",
			"--top", "5",
			"--io-snapshot", "100ms",
		}, cliDeps{
			out:    &stdout,
			errOut: &stderr,
			ioSampler: func(ctx context.Context, duration time.Duration, topN int) telemetry.IOSnapshotResult {
				return telemetry.IOSnapshotResult{
					OS:                   "linux",
					IOTelemetrySupported: true,
					SampleDurationMS:     duration.Milliseconds(),
					TopIOProcesses: []telemetry.ProcessIOSummary{
						{
							PID:             4242,
							Name:            "rustc",
							ReadBytesSec:    524288,
							WriteBytesSec:   1048576,
							ReadMBPerSec:    0.5,
							WriteMBPerSec:   1.0,
							TotalReadBytes:  5242880,
							TotalWriteBytes: 10485760,
							PercentIO:       100.0,
						},
					},
				}
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var report agentJSONReport
		if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if report.IOTelemetrySupported == nil || !*report.IOTelemetrySupported {
			t.Fatalf("expected io_telemetry_supported=true, got %v", report.IOTelemetrySupported)
		}
		if report.TopIOProcesses == nil || len(*report.TopIOProcesses) != 1 {
			t.Fatalf("expected 1 top_io_process, got %v", report.TopIOProcesses)
		}
		if (*report.TopIOProcesses)[0].Name != "rustc" {
			t.Errorf("expected rustc process, got %+v", (*report.TopIOProcesses)[0])
		}
	})

	t.Run("unsupported platform (darwin stub)", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		err := runWithDeps([]string{
			"--path", dir,
			"--headless",
			"--json",
			"--io-snapshot", "2s",
		}, cliDeps{
			out:    &stdout,
			errOut: &stderr,
			ioSampler: func(ctx context.Context, duration time.Duration, topN int) telemetry.IOSnapshotResult {
				return telemetry.IOSnapshotResult{
					OS:                   "darwin",
					IOTelemetrySupported: false,
					SampleDurationMS:     0,
					TopIOProcesses:       []telemetry.ProcessIOSummary{},
					Note:                 "process I/O telemetry is not supported on this platform",
				}
			},
		})
		if err != nil {
			t.Fatalf("expected clean exit on unsupported platform, got error: %v", err)
		}

		var raw map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		supported, ok := raw["io_telemetry_supported"].(bool)
		if !ok || supported {
			t.Fatalf("expected io_telemetry_supported=false in JSON, got %v", raw["io_telemetry_supported"])
		}
		procs, ok := raw["top_io_processes"].([]any)
		if !ok || len(procs) != 0 {
			t.Fatalf("expected empty array top_io_processes, got %v", raw["top_io_processes"])
		}
	})

	t.Run("real native io-snapshot", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		err := runWithDeps([]string{
			"--path", dir,
			"--headless",
			"--json",
			"--top", "5",
			"--io-snapshot", "50ms",
		}, cliDeps{
			out:       &stdout,
			errOut:    &stderr,
			ioSampler: telemetry.TakeSnapshot,
		})
		if err != nil {
			t.Fatalf("unexpected error with real snapshot: %v", err)
		}

		var report agentJSONReport
		if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if report.IOTelemetrySupported == nil {
			t.Fatalf("expected io_telemetry_supported to be present")
		}
		if *report.IOTelemetrySupported != telemetry.IsSupported() {
			t.Fatalf("expected io_telemetry_supported=%v, got %v", telemetry.IsSupported(), *report.IOTelemetrySupported)
		}
	})
}

func TestInvalidAgentFlags(t *testing.T) {
	if err := runWithDeps([]string{"--top", "-1", "--json"}, cliDeps{out: &bytes.Buffer{}, errOut: &bytes.Buffer{}}); err == nil {
		t.Fatal("expected error for negative --top")
	}
	if err := runWithDeps([]string{"--io-snapshot", "-1s", "--json"}, cliDeps{out: &bytes.Buffer{}, errOut: &bytes.Buffer{}}); err == nil {
		t.Fatal("expected error for negative --io-snapshot")
	}
}

func TestCLIMCPSubcommand(t *testing.T) {
	req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}` + "\n" +
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n"

	var stdout, stderr bytes.Buffer
	err := runWithDeps([]string{"mcp", "--workers", "4"}, cliDeps{
		in:     strings.NewReader(req),
		out:    &stdout,
		errOut: &stderr,
	})
	if err != nil {
		t.Fatalf("mcp subcommand returned error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON-RPC responses (initialize + tools/list), got %d:\n%s", len(lines), stdout.String())
	}
}
