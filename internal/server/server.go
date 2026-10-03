package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"discoscope/internal/scanner"
	"discoscope/internal/telemetry"
	"discoscope/web"
)

// ScanSession holds the state and results of the current or most recent filesystem scan.
type ScanSession struct {
	sync.RWMutex
	Path     string            `json:"path"`
	Status   string            `json:"status"` // "idle", "scanning", "completed", "error"
	Root     *scanner.Node     `json:"root,omitempty"`
	Stats    scanner.ScanStats `json:"stats"`
	Duration time.Duration     `json:"duration"`
	Error    string            `json:"error,omitempty"`
}

// Config configures the embedded HTTP server and background services.
type Config struct {
	Addr        string
	InitialPath string
	Workers     int
	HubInterval time.Duration
	Telemetry   *telemetry.Manager
	Scanner     *scanner.Scanner
}

// ScanResponse represents the JSON output format for GET /api/scan.
type ScanResponse struct {
	Status     string           `json:"status"`
	Path       string           `json:"path"`
	Root       *scanner.NodeDTO `json:"root,omitempty"`
	DurationMS int64            `json:"duration_ms"`
	TotalSize  int64            `json:"total_size"`
	FileCount  int64            `json:"file_count"`
	DirCount   int64            `json:"dir_count"`
	Error      string           `json:"error,omitempty"`
}

// MemoryStats contains memory counters from runtime.MemStats.
type MemoryStats struct {
	AllocBytes      uint64 `json:"alloc_bytes"`
	TotalAllocBytes uint64 `json:"total_alloc_bytes"`
	SysBytes        uint64 `json:"sys_bytes"`
	HeapAllocBytes  uint64 `json:"heap_alloc_bytes"`
	NumGC           uint32 `json:"num_gc"`
}

// StatsResponse represents the JSON output format for GET /api/stats.
type StatsResponse struct {
	Status         string      `json:"status"`
	ScannedPath    string      `json:"scanned_path"`
	FileCount      int64       `json:"file_count"`
	DirCount       int64       `json:"dir_count"`
	TotalSize      int64       `json:"total_size"`
	ScanDurationMS int64       `json:"scan_duration_ms"`
	ScanError      string      `json:"scan_error,omitempty"`
	WSClients      int         `json:"ws_clients"`
	Memory         MemoryStats `json:"memory"`
}

// Server serves REST APIs, WebSocket streams, and embedded static web assets.
type Server struct {
	cfg        Config
	mux        *http.ServeMux
	httpServer *http.Server
	hub        *Hub
	scanner    *scanner.Scanner
	session    ScanSession
	scanMu     sync.Mutex
	cancelHub  context.CancelFunc
}

// NewServer initializes a new DiscoScope HTTP server.
func NewServer(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.InitialPath == "" {
		cfg.InitialPath = "."
	}
	if cfg.Workers <= 0 {
		cfg.Workers = 32
	}
	if cfg.HubInterval <= 0 {
		cfg.HubInterval = 1 * time.Second
	}
	if cfg.Telemetry == nil {
		cfg.Telemetry = telemetry.NewManager()
	}
	if cfg.Scanner == nil {
		cfg.Scanner = scanner.New(scanner.WithWorkers(cfg.Workers))
	}

	hub := NewHub(cfg.Telemetry, cfg.HubInterval)

	s := &Server{
		cfg:     cfg,
		mux:     http.NewServeMux(),
		hub:     hub,
		scanner: cfg.Scanner,
		session: ScanSession{
			Status: "idle",
			Path:   cfg.InitialPath,
		},
	}

	s.routes()

	s.httpServer = &http.Server{
		Addr:    cfg.Addr,
		Handler: s.Handler(),
	}

	return s
}

// routes sets up native HTTP routing using Go 1.22+ ServeMux patterns.
func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/scan", s.handleScan)
	s.mux.HandleFunc("GET /api/node", s.handleNode)
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
	s.mux.HandleFunc("GET /ws/io-stream", s.hub.HandleWS)
	s.mux.HandleFunc("GET /api/export", s.handleExport)

	// Embedded Static Assets
	fileServer := http.FileServer(http.FS(web.Assets))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))
	s.mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		data, err := web.Assets.ReadFile("favicon.ico")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	})
	s.mux.HandleFunc("GET /icon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		data, err := web.Assets.ReadFile("icon.png")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	})
	s.mux.Handle("GET /", fileServer)
}

// Handler returns the HTTP handler with CORS middleware attached.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		s.mux.ServeHTTP(w, r)
	})
}

// ListenAndServe begins listening for HTTP and WebSocket requests.
func (s *Server) ListenAndServe() error {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelHub = cancel
	s.hub.Start(ctx)

	return s.httpServer.ListenAndServe()
}

// Shutdown cleanly stops the server and terminates the hub.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.cancelHub != nil {
		s.cancelHub()
	}
	s.hub.Stop()
	return s.httpServer.Shutdown(ctx)
}

// Hub returns the underlying WebSocket Hub.
func (s *Server) Hub() *Hub {
	return s.hub
}

// Session returns a pointer to the current ScanSession.
func (s *Server) Session() *ScanSession {
	return &s.session
}

// Scanner returns the underlying scanner instance.
func (s *Server) Scanner() *scanner.Scanner {
	return s.scanner
}

// StartInitialScan kicks off an asynchronous scan of the configured initial path.
func (s *Server) StartInitialScan(ctx context.Context) {
	go func() {
		target := s.cfg.InitialPath
		if target == "" {
			target = "."
		}
		abs, err := filepath.Abs(filepath.Clean(target))
		if err != nil {
			abs = target
		}

		s.scanMu.Lock()
		defer s.scanMu.Unlock()

		// Immediate shallow read for initial display
		shallowRoot := readShallowRoot(abs)
		s.session.Lock()
		s.session.Status = "scanning"
		s.session.Path = abs
		s.session.Error = ""
		if shallowRoot != nil {
			s.session.Root = shallowRoot
		}
		s.session.Unlock()

		startTime := time.Now()
		root, scanErr := s.scanner.Scan(ctx, abs)
		duration := time.Since(startTime)
		stats := s.scanner.Stats(startTime)

		s.session.Lock()
		s.session.Duration = duration
		s.session.Stats = stats

		if scanErr != nil && root == nil {
			s.session.Status = "error"
			s.session.Error = scanErr.Error()
		} else {
			s.session.Status = "completed"
			s.session.Root = root
			if scanErr != nil {
				s.session.Error = scanErr.Error()
			}
		}
		s.session.Unlock()

		if s.hub != nil && root != nil {
			event, _ := json.Marshal(map[string]any{
				"type":       "scan_completed",
				"path":       abs,
				"total_size": root.Size,
				"file_count": root.FileCount,
				"dir_count":  root.DirCount,
			})
			s.hub.Broadcast(event)
		}
	}()
}

// readShallowRoot generates an immediate, fast (<10ms) directory read of targetPath and its direct children.
func readShallowRoot(targetPath string) *scanner.Node {
	absPath, err := filepath.Abs(filepath.Clean(targetPath))
	if err != nil {
		absPath = filepath.Clean(targetPath)
	}

	fi, err := os.Stat(absPath)
	if err != nil {
		return &scanner.Node{
			Name:  filepath.Base(absPath),
			Path:  absPath,
			IsDir: true,
			Error: err.Error(),
		}
	}

	root := &scanner.Node{
		Name:    fi.Name(),
		Path:    absPath,
		IsDir:   fi.IsDir(),
		ModTime: fi.ModTime(),
	}
	if root.Name == "" || root.Name == "." || root.Name == string(filepath.Separator) {
		root.Name = absPath
	}

	if !fi.IsDir() {
		root.Size = fi.Size()
		root.FileCount = 1
		return root
	}

	entries, err := scanner.ReadDirEntriesFast(absPath)
	if err != nil {
		root.Error = err.Error()
		return root
	}

	var totalSize int64
	var fileCount, dirCount int64
	children := make([]*scanner.Node, 0, len(entries))

	for _, entry := range entries {
		childPath := filepath.Join(absPath, entry.Name)
		childNode := &scanner.Node{
			Name:      entry.Name,
			Path:      childPath,
			Size:      entry.Size,
			IsDir:     entry.IsDir,
			ModTime:   entry.ModTime,
			Parent:    root,
			FileCount: 0,
			DirCount:  0,
		}

		if entry.IsDir {
			dirCount++
		} else {
			fileCount++
			childNode.FileCount = 1
			totalSize += entry.Size
		}

		children = append(children, childNode)
	}

	root.Children = children
	root.Size = totalSize
	root.FileCount = fileCount
	root.DirCount = dirCount
	root.SortChildren()

	return root
}

// readShallowDTO generates a direct NodeDTO for targetPath via os.ReadDir when deep indexed node is unavailable.
func readShallowDTO(targetPath string, depth int, indexedRoot *scanner.Node) *scanner.NodeDTO {
	absPath, err := filepath.Abs(filepath.Clean(targetPath))
	if err != nil {
		absPath = filepath.Clean(targetPath)
	}
	fi, err := os.Stat(absPath)
	if err != nil {
		return nil
	}

	node := &scanner.Node{
		Name:    fi.Name(),
		Path:    absPath,
		IsDir:   fi.IsDir(),
		ModTime: fi.ModTime(),
	}
	if node.Name == "" || node.Name == "." || node.Name == string(filepath.Separator) {
		node.Name = absPath
	}

	if !fi.IsDir() {
		node.Size = fi.Size()
		node.FileCount = 1
		return node.ToDTO(depth)
	}

	entries, err := scanner.ReadDirEntriesFast(absPath)
	if err != nil {
		node.Error = err.Error()
		return node.ToDTO(depth)
	}

	var totalSize int64
	var fileCount, dirCount int64
	children := make([]*scanner.Node, 0, len(entries))

	for _, entry := range entries {
		childPath := filepath.Join(absPath, entry.Name)
		var childNode *scanner.Node
		// If indexedRoot is available and childPath is inside it or is it, reuse indexed node
		if indexedRoot != nil {
			if found := indexedRoot.Find(childPath); found != nil {
				childNode = found
			}
		}

		if childNode == nil {
			childNode = &scanner.Node{
				Name:      entry.Name,
				Path:      childPath,
				Size:      entry.Size,
				IsDir:     entry.IsDir,
				ModTime:   entry.ModTime,
				Parent:    node,
				FileCount: 0,
				DirCount:  0,
			}
			if !entry.IsDir {
				childNode.FileCount = 1
			}
		}

		if entry.IsDir {
			dirCount++
			if childNode.DirCount > 0 {
				dirCount += childNode.DirCount
			}
			fileCount += childNode.FileCount
			totalSize += childNode.Size
		} else {
			fileCount++
			totalSize += entry.Size
		}

		children = append(children, childNode)
	}

	node.Children = children
	node.Size = totalSize
	node.FileCount = fileCount
	node.DirCount = dirCount
	node.SortChildren()

	return node.ToDTO(depth)
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	targetPath := r.URL.Query().Get("path")
	if targetPath == "" {
		targetPath = s.cfg.InitialPath
	}
	if targetPath == "" {
		var err error
		targetPath, err = os.Getwd()
		if err != nil {
			targetPath = "."
		}
	}

	cleanPath := filepath.Clean(targetPath)
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		absPath = cleanPath
	}

	force := r.URL.Query().Get("force") == "true" || r.URL.Query().Get("force") == "1"
	depth := 2
	if depthStr := r.URL.Query().Get("depth"); depthStr != "" {
		if d, err := strconv.Atoi(depthStr); err == nil {
			depth = d
		}
	}

	// Fast-path: return cached completed scan if same path and not forced
	s.session.RLock()
	completed := s.session.Status == "completed" &&
		pathsEqual(s.session.Path, absPath) &&
		s.session.Root != nil
	if completed && !force {
		resp := ScanResponse{
			Status:     "completed",
			Path:       s.session.Path,
			Root:       s.session.Root.ToDTO(depth),
			DurationMS: s.session.Duration.Milliseconds(),
			TotalSize:  s.session.Root.Size,
			FileCount:  s.session.Root.FileCount,
			DirCount:   s.session.Root.DirCount,
		}
		s.session.RUnlock()
		_ = json.NewEncoder(w).Encode(resp)
		return
	}
	s.session.RUnlock()

	// Synchronize to prevent duplicate concurrent disk indexing
	s.scanMu.Lock()
	defer s.scanMu.Unlock()

	// Re-check cache after lock acquisition
	s.session.RLock()
	completed = s.session.Status == "completed" &&
		pathsEqual(s.session.Path, absPath) &&
		s.session.Root != nil
	if completed && !force {
		resp := ScanResponse{
			Status:     "completed",
			Path:       s.session.Path,
			Root:       s.session.Root.ToDTO(depth),
			DurationMS: s.session.Duration.Milliseconds(),
			TotalSize:  s.session.Root.Size,
			FileCount:  s.session.Root.FileCount,
			DirCount:   s.session.Root.DirCount,
		}
		s.session.RUnlock()
		_ = json.NewEncoder(w).Encode(resp)
		return
	}
	s.session.RUnlock()

	// 1. Generate immediate shallow root (<10ms)
	shallowRoot := readShallowRoot(absPath)

	// 2. Atomically store shallow root and mark status = scanning
	s.session.Lock()
	s.session.Status = "scanning"
	s.session.Path = absPath
	s.session.Error = ""
	s.session.Duration = 0
	if shallowRoot != nil {
		s.session.Root = shallowRoot
	}
	s.session.Unlock()

	// 3. Launch deep scan in background goroutine
	go func(targetAbs string) {
		startTime := time.Now()
		root, scanErr := s.scanner.Scan(context.Background(), targetAbs)
		duration := time.Since(startTime)
		stats := s.scanner.Stats(startTime)

		s.session.Lock()
		// Ensure we only update if the session is still targeting this path
		isTarget := pathsEqual(s.session.Path, targetAbs)
		if isTarget {
			s.session.Duration = duration
			s.session.Stats = stats
			if scanErr != nil && root == nil {
				s.session.Status = "error"
				s.session.Error = scanErr.Error()
			} else {
				s.session.Status = "completed"
				s.session.Root = root
				if scanErr != nil {
					s.session.Error = scanErr.Error()
				}
			}
		}
		s.session.Unlock()

		if s.hub != nil && root != nil && isTarget {
			event, _ := json.Marshal(map[string]any{
				"type":       "scan_completed",
				"path":       targetAbs,
				"total_size": root.Size,
				"file_count": root.FileCount,
				"dir_count":  root.DirCount,
			})
			s.hub.Broadcast(event)
		}
	}(absPath)

	// 4. Respond immediately (<50ms) to the client with shallow root & status: scanning
	var rootDTO *scanner.NodeDTO
	var totalSize, fileCount, dirCount int64
	if shallowRoot != nil {
		rootDTO = shallowRoot.ToDTO(depth)
		totalSize = shallowRoot.Size
		fileCount = shallowRoot.FileCount
		dirCount = shallowRoot.DirCount
	}

	resp := ScanResponse{
		Status:     "scanning",
		Path:       absPath,
		Root:       rootDTO,
		DurationMS: 0,
		TotalSize:  totalSize,
		FileCount:  fileCount,
		DirCount:   dirCount,
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleNode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	targetPath := r.URL.Query().Get("path")
	if targetPath == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "path parameter is required"})
		return
	}

	depth := 1
	if depthStr := r.URL.Query().Get("depth"); depthStr != "" {
		if d, err := strconv.Atoi(depthStr); err == nil {
			depth = d
		}
	}

	s.session.RLock()
	root := s.session.Root
	status := s.session.Status
	s.session.RUnlock()

	cleanTarget := filepath.Clean(targetPath)
	var node *scanner.Node
	if root != nil {
		node = root.Find(cleanTarget)
		if node == nil {
			if abs, err := filepath.Abs(cleanTarget); err == nil {
				node = root.Find(abs)
			}
		}
	}

	if node != nil {
		// If scan is completed, NEVER override indexed node with shallow reads!
		if status == "completed" || len(node.Children) > 0 || !node.IsDir || depth == 0 {
			_ = json.NewEncoder(w).Encode(node.ToDTO(depth))
			return
		}
		// Only if scan is still in progress AND this dir was a shallow placeholder without children
		if shallowDTO := readShallowDTO(cleanTarget, depth, root); shallowDTO != nil && len(shallowDTO.Children) > 0 {
			_ = json.NewEncoder(w).Encode(shallowDTO)
			return
		}
		_ = json.NewEncoder(w).Encode(node.ToDTO(depth))
		return
	}

	// If deep scan hasn't reached this subdirectory yet or root is shallow,
	// read directly from disk with os.ReadDir so user expansion is immediate and non-blocking
	dto := readShallowDTO(cleanTarget, depth, root)
	if dto != nil {
		_ = json.NewEncoder(w).Encode(dto)
		return
	}

	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "path not found"})
	return
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	s.session.RLock()
	status := s.session.Status
	if status == "" {
		status = "idle"
	}
	path := s.session.Path
	durMS := s.session.Duration.Milliseconds()
	errMsg := s.session.Error

	var fileCount, dirCount, totalSize int64
	if s.session.Root != nil {
		fileCount = s.session.Root.FileCount
		dirCount = s.session.Root.DirCount
		totalSize = s.session.Root.Size
	} else {
		fileCount = s.session.Stats.ScannedFiles
		dirCount = s.session.Stats.ScannedDirs
		totalSize = s.session.Stats.TotalBytes
	}
	s.session.RUnlock()

	resp := StatsResponse{
		Status:         status,
		ScannedPath:    path,
		FileCount:      fileCount,
		DirCount:       dirCount,
		TotalSize:      totalSize,
		ScanDurationMS: durMS,
		ScanError:      errMsg,
		WSClients:      s.hub.ClientCount(),
		Memory: MemoryStats{
			AllocBytes:      mem.Alloc,
			TotalAllocBytes: mem.TotalAlloc,
			SysBytes:        mem.Sys,
			HeapAllocBytes:  mem.HeapAlloc,
			NumGC:           mem.NumGC,
		},
	}

	_ = json.NewEncoder(w).Encode(resp)
}
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(r.URL.Query().Get("format"))
	s.session.RLock()
	root := s.session.Root
	status := s.session.Status
	s.session.RUnlock()

	if root == nil || status != "completed" {
		http.Error(w, `{"error":"No completed scan data available"}`, http.StatusNotFound)
		return
	}

	timestamp := time.Now().Format("2006-01-02-15-04-05")
	switch format {
	case "csv":
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"discoscope-scan-%s.csv\"", timestamp))
		if err := ExportCSV(root, w); err != nil {
			log.Printf("[DiscoScope] Export CSV error: %v", err)
		}
	case "json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"discoscope-scan-%s.json\"", timestamp))
		if err := ExportJSON(root, w); err != nil {
			log.Printf("[DiscoScope] Export JSON error: %v", err)
		}
	default:
		http.Error(w, `{"error":"Invalid format query parameter, expected 'json' or 'csv'"}`, http.StatusBadRequest)
	}
}


func pathsEqual(p1, p2 string) bool {
	return strings.EqualFold(filepath.Clean(p1), filepath.Clean(p2))
}
