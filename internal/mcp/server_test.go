package mcp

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

func createMCPTestDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	files := map[string]int{
		"node_modules/a/mod.js": 2048,
		"dist/bundle.js":        1024,
		"src/app.go":            512,
		"huge.iso":              4096,
	}
	for rel, size := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, bytes.Repeat([]byte("x"), size), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestMCPLifecycleAndTools(t *testing.T) {
	testDir := createMCPTestDir(t)

	calls := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","clientInfo":{"name":"test-client","version":"0.1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":"ping-1","method":"ping"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		mustMarshalRPC(t, 3, "tools/call", map[string]any{
			"name": "scan_disk_usage",
			"arguments": map[string]any{
				"path":  testDir,
				"top_n": 3,
			},
		}),
		mustMarshalRPC(t, 4, "tools/call", map[string]any{
			"name": "find_heavy_dirs",
			"arguments": map[string]any{
				"path":      testDir,
				"top_n":     5,
				"max_depth": 1,
			},
		}),
		mustMarshalRPC(t, 5, "tools/call", map[string]any{
			"name": "get_process_io",
			"arguments": map[string]any{
				"sample_ms": 100,
				"top_n":     5,
			},
		}),
	}

	var stdout, stderr bytes.Buffer
	srv := NewServer(Config{
		Workers: 8,
		In:      strings.NewReader(strings.Join(calls, "\n") + "\n"),
		Out:     &stdout,
		ErrOut:  &stderr,
		IOSampler: func(ctx context.Context, duration time.Duration, topN int) telemetry.IOSnapshotResult {
			return telemetry.IOSnapshotResult{
				OS:                   "windows",
				IOTelemetrySupported: true,
				SampleDurationMS:     duration.Milliseconds(),
				TopIOProcesses: []telemetry.ProcessIOSummary{
					{PID: 777, Name: "go.exe", ReadBytesSec: 1024, WriteBytesSec: 2048, ReadMBPerSec: 0.001, WriteMBPerSec: 0.002, PercentIO: 100},
				},
			}
		},
	})

	if err := srv.Serve(context.Background()); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	// 7 inputs, 1 notification => 6 responses
	if len(lines) != 6 {
		t.Fatalf("expected 6 responses, got %d:\n%s", len(lines), stdout.String())
	}

	// 1. initialize
	var initResp struct {
		ID     int              `json:"id"`
		Result initializeResult `json:"result"`
	}
	mustUnmarshal(t, lines[0], &initResp)
	if initResp.Result.ProtocolVersion != "2025-03-26" {
		t.Errorf("expected echoed protocolVersion 2025-03-26, got %q", initResp.Result.ProtocolVersion)
	}
	if initResp.Result.ServerInfo.Name != "discoscope" {
		t.Errorf("unexpected serverInfo.name: %q", initResp.Result.ServerInfo.Name)
	}

	// 2. ping
	var pingResp struct {
		ID     string         `json:"id"`
		Result map[string]any `json:"result"`
	}
	mustUnmarshal(t, lines[1], &pingResp)
	if pingResp.ID != "ping-1" {
		t.Errorf("expected string id ping-1, got %q", pingResp.ID)
	}

	// 3. tools/list
	var listResp struct {
		ID     int             `json:"id"`
		Result toolsListResult `json:"result"`
	}
	mustUnmarshal(t, lines[2], &listResp)
	if len(listResp.Result.Tools) != 3 {
		t.Fatalf("expected 3 tools, got %d", len(listResp.Result.Tools))
	}
	for _, tool := range listResp.Result.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint {
			t.Errorf("expected read-only non-destructive annotations on %s, got %+v", tool.Name, tool.Annotations)
		}
	}

	// 4. scan_disk_usage
	var scanResp struct {
		Result callToolResult `json:"result"`
	}
	mustUnmarshal(t, lines[3], &scanResp)
	if scanResp.Result.IsError || len(scanResp.Result.Content) != 1 {
		t.Fatalf("unexpected scan_disk_usage result: %+v", scanResp.Result)
	}
	var summary scanner.ScanSummary
	mustUnmarshal(t, scanResp.Result.Content[0].Text, &summary)
	if summary.PhysicalBytes != 2048+1024+512+4096 {
		t.Errorf("unexpected physical_bytes: %d", summary.PhysicalBytes)
	}
	if summary.TopFiles[0].Name != "huge.iso" {
		t.Errorf("expected huge.iso first, got %q", summary.TopFiles[0].Name)
	}

	// 5. find_heavy_dirs (with max_depth=1)
	var heavyResp struct {
		Result callToolResult `json:"result"`
	}
	mustUnmarshal(t, lines[4], &heavyResp)
	var heavy heavyDirsResult
	mustUnmarshal(t, heavyResp.Result.Content[0].Text, &heavy)
	if len(heavy.TopDirs) != 3 {
		t.Errorf("expected 3 depth-1 dirs (node_modules, dist, src), got %d", len(heavy.TopDirs))
	}
	if len(heavy.CacheCandidates) != 2 {
		t.Errorf("expected 2 cache_candidates (node_modules, dist), got %d", len(heavy.CacheCandidates))
	}

	// 6. get_process_io
	var ioResp struct {
		Result callToolResult `json:"result"`
	}
	mustUnmarshal(t, lines[5], &ioResp)
	var ioSnap telemetry.IOSnapshotResult
	mustUnmarshal(t, ioResp.Result.Content[0].Text, &ioSnap)
	if !ioSnap.IOTelemetrySupported || len(ioSnap.TopIOProcesses) != 1 || ioSnap.TopIOProcesses[0].Name != "go.exe" {
		t.Fatalf("unexpected get_process_io result: %+v", ioSnap)
	}
}

func TestMCPErrorHandling(t *testing.T) {
	inputs := []string{
		`{not valid json`,
		`{"jsonrpc":"1.0","id":1,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":2,"method":"unknown/method"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"does_not_exist"}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"scan_disk_usage","arguments":{"path":"Z:\\definitely_missing_path_xyz_98765"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_process_io","arguments":{"sample_ms":10}}}`,
	}

	var stdout, stderr bytes.Buffer
	srv := NewServer(Config{
		In:     strings.NewReader(strings.Join(inputs, "\n") + "\n"),
		Out:    &stdout,
		ErrOut: &stderr,
	})
	if err := srv.Serve(context.Background()); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("expected 6 error responses, got %d:\n%s", len(lines), stdout.String())
	}

	expectedCodes := []int{errCodeParseError, errCodeInvalidRequest, errCodeMethodNotFound, errCodeInvalidParams}
	for i, code := range expectedCodes {
		var resp rpcResponse
		mustUnmarshal(t, lines[i], &resp)
		if resp.Error == nil || resp.Error.Code != code {
			t.Errorf("line %d: expected JSON-RPC error %d, got %+v", i, code, resp.Error)
		}
	}

	for i := 4; i <= 5; i++ {
		var resp struct {
			Result callToolResult `json:"result"`
			Error  *rpcError      `json:"error"`
		}
		mustUnmarshal(t, lines[i], &resp)
		if resp.Error != nil {
			t.Errorf("line %d: expected tool-level isError rather than RPC error, got %+v", i, resp.Error)
		}
		if !resp.Result.IsError {
			t.Errorf("line %d: expected isError=true, got %+v", i, resp.Result)
		}
	}
}

func mustMarshalRPC(t *testing.T, id any, method string, params any) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustUnmarshal(t *testing.T, raw string, dst any) {
	t.Helper()
	if err := json.Unmarshal([]byte(raw), dst); err != nil {
		t.Fatalf("failed to unmarshal %q: %v", raw, err)
	}
}
