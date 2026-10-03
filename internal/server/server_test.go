package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"discoscope/internal/scanner"
	"discoscope/internal/telemetry"
	"github.com/coder/websocket"
)

func createTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	subDir1 := filepath.Join(dir, "alpha")
	subDir2 := filepath.Join(dir, "beta")
	if err := os.MkdirAll(subDir1, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(subDir2, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(subDir1, "hello.txt"), []byte("Hello DiscoScope!"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir2, "data.bin"), make([]byte, 1024), 0644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestAPIScan(t *testing.T) {
	testDir := createTestDir(t)
	srv := NewServer(Config{
		InitialPath: testDir,
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Initial scan
	reqURL := ts.URL + "/api/scan?path=" + url.QueryEscape(testDir)
	resp, err := http.Get(reqURL)
	if err != nil {
		t.Fatalf("GET /api/scan failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var scanResp ScanResponse
	if err := json.NewDecoder(resp.Body).Decode(&scanResp); err != nil {
		t.Fatalf("failed to decode scan response: %v", err)
	}

	// The immediate scan response starts with "scanning" (or "completed" if instant)
	if scanResp.Status != "scanning" && scanResp.Status != "completed" {
		t.Fatalf("expected status 'scanning' or 'completed', got %q", scanResp.Status)
	}
	if scanResp.Root == nil {
		t.Fatal("expected non-nil root in scan response")
	}

	// Poll until background scan completes
	deadline := time.Now().Add(5 * time.Second)
	for scanResp.Status != "completed" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		pollResp, err := http.Get(reqURL)
		if err == nil {
			_ = json.NewDecoder(pollResp.Body).Decode(&scanResp)
			pollResp.Body.Close()
		}
	}
	if scanResp.Status != "completed" {
		t.Fatalf("expected status to transition to 'completed', got %q", scanResp.Status)
	}
	if scanResp.FileCount < 2 {
		t.Fatalf("expected at least 2 files, got %d", scanResp.FileCount)
	}
	if scanResp.TotalSize <= 0 {
		t.Fatalf("expected total_size > 0, got %d", scanResp.TotalSize)
	}
	// 2. Fast-path cached scan (same path, no force)
	resp2, err := http.Get(reqURL)
	if err != nil {
		t.Fatalf("cached GET /api/scan failed: %v", err)
	}
	defer resp2.Body.Close()

	var scanResp2 ScanResponse
	if err := json.NewDecoder(resp2.Body).Decode(&scanResp2); err != nil {
		t.Fatalf("failed to decode cached scan response: %v", err)
	}
	if scanResp2.Status != "completed" {
		t.Fatalf("expected status 'completed', got %q", scanResp2.Status)
	}
	if scanResp2.TotalSize != scanResp.TotalSize {
		t.Fatalf("expected cached total_size to match, got %d vs %d", scanResp2.TotalSize, scanResp.TotalSize)
	}

	// 3. Forced scan (force=true)
	forceURL := reqURL + "&force=true"
	resp3, err := http.Get(forceURL)
	if err != nil {
		t.Fatalf("forced GET /api/scan failed: %v", err)
	}
	defer resp3.Body.Close()

	var scanResp3 ScanResponse
	if err := json.NewDecoder(resp3.Body).Decode(&scanResp3); err != nil {
		t.Fatalf("failed to decode forced scan response: %v", err)
	}
	if scanResp3.Status != "scanning" && scanResp3.Status != "completed" {
		t.Fatalf("expected status 'scanning' or 'completed', got %q", scanResp3.Status)
	}

	// Wait for background completion
	deadline = time.Now().Add(5 * time.Second)
	for scanResp3.Status != "completed" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		pollResp, err := http.Get(reqURL)
		if err == nil {
			_ = json.NewDecoder(pollResp.Body).Decode(&scanResp3)
			pollResp.Body.Close()
		}
	}
	if scanResp3.Status != "completed" {
		t.Fatalf("expected forced status to transition to 'completed', got %q", scanResp3.Status)
	}
}
func TestAPIExport(t *testing.T) {
	testDir := createTestDir(t)
	srv := NewServer(Config{
		InitialPath: testDir,
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Scan first
	reqURL := ts.URL + "/api/scan?path=" + url.QueryEscape(testDir)
	resp, err := http.Get(reqURL)
	if err != nil {
		t.Fatalf("GET /api/scan failed: %v", err)
	}
	resp.Body.Close()

	// Wait for completion
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		srv.session.RLock()
		status := srv.session.Status
		srv.session.RUnlock()
		if status == "completed" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Test JSON export
	jsonResp, err := http.Get(ts.URL + "/api/export?format=json")
	if err != nil {
		t.Fatalf("GET /api/export?format=json failed: %v", err)
	}
	defer jsonResp.Body.Close()
	if jsonResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for JSON export, got %d", jsonResp.StatusCode)
	}
	var dto scanner.NodeDTO
	if err := json.NewDecoder(jsonResp.Body).Decode(&dto); err != nil {
		t.Fatalf("failed to decode exported JSON: %v", err)
	}
	if dto.Name == "" || dto.Size == 0 {
		t.Errorf("unexpected exported DTO: %+v", dto)
	}

	// Test CSV export
	csvResp, err := http.Get(ts.URL + "/api/export?format=csv")
	if err != nil {
		t.Fatalf("GET /api/export?format=csv failed: %v", err)
	}
	defer csvResp.Body.Close()
	if csvResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for CSV export, got %d", csvResp.StatusCode)
	}
	bodyBytes, err := io.ReadAll(csvResp.Body)
	if err != nil {
		t.Fatalf("failed to read CSV body: %v", err)
	}
	if !strings.Contains(string(bodyBytes), "Ruta,Nombre,Tipo,Tamano_Bytes,Tamano_Legible,Archivos,Carpetas") {
		t.Errorf("CSV output missing header: %s", string(bodyBytes))
	}

	// Test invalid format
	badResp, err := http.Get(ts.URL + "/api/export?format=yaml")
	if err != nil {
		t.Fatalf("GET /api/export?format=yaml failed: %v", err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", badResp.StatusCode)
	}
}


func TestAPINode(t *testing.T) {
	testDir := createTestDir(t)
	srv := NewServer(Config{
		InitialPath: testDir,
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Initial scan first
	scanResp, err := http.Get(ts.URL + "/api/scan?path=" + url.QueryEscape(testDir))
	if err != nil {
		t.Fatal(err)
	}
	scanResp.Body.Close()

	// 1. Query existing subdirectory node with depth=1
	subDir1 := filepath.Join(testDir, "alpha")
	nodeURL := ts.URL + "/api/node?path=" + url.QueryEscape(subDir1) + "&depth=1"
	nodeResp, err := http.Get(nodeURL)
	if err != nil {
		t.Fatalf("GET /api/node failed: %v", err)
	}
	defer nodeResp.Body.Close()

	if nodeResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for existing node, got %d", nodeResp.StatusCode)
	}

	var node scanner.NodeDTO
	if err := json.NewDecoder(nodeResp.Body).Decode(&node); err != nil {
		t.Fatalf("failed to parse node response: %v", err)
	}

	if node.Name != "alpha" {
		t.Fatalf("expected node name 'alpha', got %q", node.Name)
	}
	if !node.IsDir {
		t.Fatal("expected alpha to be a directory")
	}
	if len(node.Children) == 0 {
		t.Fatal("expected alpha to have children at depth=1")
	}
	if node.Children[0].Name != "hello.txt" {
		t.Fatalf("expected child 'hello.txt', got %q", node.Children[0].Name)
	}

	// 2. Query non-existent node -> 404 JSON {"error": "path not found"}
	nonExistent := filepath.Join(testDir, "missing_subdir")
	errResp, err := http.Get(ts.URL + "/api/node?path=" + url.QueryEscape(nonExistent))
	if err != nil {
		t.Fatalf("GET /api/node non-existent failed: %v", err)
	}
	defer errResp.Body.Close()

	if errResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found, got %d", errResp.StatusCode)
	}

	var errMap map[string]string
	if err := json.NewDecoder(errResp.Body).Decode(&errMap); err != nil {
		t.Fatalf("failed to parse 404 error payload: %v", err)
	}
	if errMap["error"] != "path not found" {
		t.Fatalf("expected error 'path not found', got %q", errMap["error"])
	}

	// 3. Query without path param -> 400 Bad Request
	badResp, err := http.Get(ts.URL + "/api/node")
	if err != nil {
		t.Fatal(err)
	}
	defer badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for empty path, got %d", badResp.StatusCode)
	}
}

func TestAPIStats(t *testing.T) {
	testDir := createTestDir(t)
	srv := NewServer(Config{
		InitialPath: testDir,
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Check stats before scanning (idle state)
	resp, err := http.Get(ts.URL + "/api/stats")
	if err != nil {
		t.Fatalf("GET /api/stats failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var stats StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatalf("failed to decode stats: %v", err)
	}

	if stats.Status != "idle" {
		t.Fatalf("expected initial status 'idle', got %q", stats.Status)
	}
	if stats.Memory.AllocBytes == 0 {
		t.Fatal("expected runtime.MemStats alloc_bytes > 0")
	}

	// 2. Trigger scan
	scanResp, err := http.Get(ts.URL + "/api/scan?path=" + url.QueryEscape(testDir))
	if err != nil {
		t.Fatal(err)
	}
	scanResp.Body.Close()

	// 3. Check stats after scanning (completed state)
	respAfter, err := http.Get(ts.URL + "/api/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer respAfter.Body.Close()

	var statsAfter StatsResponse
	if err := json.NewDecoder(respAfter.Body).Decode(&statsAfter); err != nil {
		t.Fatal(err)
	}

	// Wait until background scan finishes if status is still scanning
	deadline := time.Now().Add(5 * time.Second)
	for statsAfter.Status != "completed" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		pResp, err := http.Get(ts.URL + "/api/stats")
		if err == nil {
			_ = json.NewDecoder(pResp.Body).Decode(&statsAfter)
			pResp.Body.Close()
		}
	}

	if statsAfter.Status != "completed" {
		t.Fatalf("expected status 'completed', got %q", statsAfter.Status)
	}
	if statsAfter.FileCount < 2 {
		t.Fatalf("expected at least 2 files, got %d", statsAfter.FileCount)
	}
	if statsAfter.TotalSize <= 0 {
		t.Fatalf("expected total_size > 0, got %d", statsAfter.TotalSize)
	}
}

func TestWebSocketStream(t *testing.T) {
	var collectCount atomic.Int64
	mockCollector := func() ([]telemetry.RawProcessIO, error) {
		collectCount.Add(1)
		return []telemetry.RawProcessIO{
			{
				PID:        9999,
				Name:       "disco_stream_test",
				ReadBytes:  uint64(collectCount.Load() * 1024),
				WriteBytes: uint64(collectCount.Load() * 512),
				SampleTime: time.Now(),
			},
		}, nil
	}

	mgr := telemetry.NewManagerWithCollector(mockCollector)
	srv := NewServer(Config{
		HubInterval: 30 * time.Millisecond,
		Telemetry:   mgr,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv.Hub().Start(ctx)
	defer srv.Shutdown(context.Background())

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// ADR Optimization: with 0 connected clients, Collect() MUST NOT be called (0% CPU)
	time.Sleep(100 * time.Millisecond)
	if count := collectCount.Load(); count != 0 {
		t.Fatalf("ADR CPU violation: expected 0 collects with 0 clients, got %d", count)
	}

	// Connect WebSocket client
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws/io-stream"
	dialCtx, dialCancel := context.WithTimeout(ctx, 3*time.Second)
	defer dialCancel()

	conn, _, err := websocket.Dial(dialCtx, wsURL, nil)
	if err != nil {
		t.Fatalf("failed to dial websocket: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "done")

	// Verify client receives at least one JSON message
	readCtx, readCancel := context.WithTimeout(ctx, 3*time.Second)
	defer readCancel()

	typ, msg, err := conn.Read(readCtx)
	if err != nil {
		t.Fatalf("failed to read message from websocket: %v", err)
	}
	if typ != websocket.MessageText {
		t.Fatalf("expected MessageText, got %v", typ)
	}

	var procs []telemetry.ProcessIO
	if err := json.Unmarshal(msg, &procs); err != nil {
		t.Fatalf("failed to unmarshal process telemetry payload %q: %v", string(msg), err)
	}

	// Verify collectCount incremented now that 1 client is active
	if collectCount.Load() == 0 {
		t.Fatal("expected collectCount > 0 after client connected")
	}

	// Verify stats endpoint reports 1 connected WS client
	statsResp, err := http.Get(ts.URL + "/api/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer statsResp.Body.Close()

	var stats StatsResponse
	if err := json.NewDecoder(statsResp.Body).Decode(&stats); err != nil {
		t.Fatal(err)
	}
	if stats.WSClients != 1 {
		t.Fatalf("expected 1 ws_client in stats, got %d", stats.WSClients)
	}
}

func TestStaticAssets(t *testing.T) {
	srv := NewServer(Config{})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Test GET / serves index.html
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for /, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}
	if !strings.Contains(string(body), "DiscoScope") {
		t.Fatalf("expected HTML body to contain 'DiscoScope', got: %s", string(body)[:200])
	}

	// 2. Test GET /static/style.css
	cssResp, err := http.Get(ts.URL + "/static/style.css")
	if err != nil {
		t.Fatalf("GET /static/style.css failed: %v", err)
	}
	defer cssResp.Body.Close()

	if cssResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for /static/style.css, got %d", cssResp.StatusCode)
	}

	cssBody, err := io.ReadAll(cssResp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cssBody), "--bg-base") {
		t.Fatal("expected style.css to contain CSS variables")
	}

	// 3. Test GET /static/app.js
	jsResp, err := http.Get(ts.URL + "/static/app.js")
	if err != nil {
		t.Fatalf("GET /static/app.js failed: %v", err)
	}
	defer jsResp.Body.Close()

	if jsResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for /static/app.js, got %d", jsResp.StatusCode)
	}

	jsBody, err := io.ReadAll(jsResp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jsBody), "DiscoScope") {
		t.Fatal("expected app.js to contain DiscoScope client code")
	}
}

func TestHubSlowClientDrop(t *testing.T) {
	mgr := telemetry.NewManagerWithCollector(func() ([]telemetry.RawProcessIO, error) {
		return nil, nil
	})
	hub := NewHub(mgr, 10*time.Millisecond)

	if hub.ClientCount() != 0 {
		t.Fatalf("expected 0 clients initially, got %d", hub.ClientCount())
	}

	// Register client with small buffer capacity 1
	client := &wsClient{
		hub:    hub,
		sendCh: make(chan []byte, 1),
		done:   make(chan struct{}),
	}
	hub.Register(client)

	if hub.ClientCount() != 1 {
		t.Fatalf("expected 1 client, got %d", hub.ClientCount())
	}

	// Fill the buffer
	client.sendCh <- []byte("pending_message")

	// Broadcast another message: since buffer is full, it should drop client asynchronously
	hub.Broadcast([]byte("second_message"))

	// Allow goroutine to execute Unregister
	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 0 {
		t.Fatalf("expected slow client to be dropped, remaining: %d", hub.ClientCount())
	}
}
