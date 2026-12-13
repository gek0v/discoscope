package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"discoscope/internal/scanner"
	"discoscope/internal/telemetry"
)

const (
	defaultProtocolVersion = "2024-11-05"
	serverName             = "discoscope"
	serverVersion          = "1.0.0"

	errCodeParseError     = -32700
	errCodeInvalidRequest = -32600
	errCodeMethodNotFound = -32601
	errCodeInvalidParams  = -32602
	errCodeInternalError  = -32603
)

var supportedProtocolVersions = map[string]bool{
	"2025-06-18": true,
	"2025-03-26": true,
	"2024-11-05": true,
}

// Config configures the MCP stdio server.
type Config struct {
	Workers   int
	In        io.Reader
	Out       io.Writer
	ErrOut    io.Writer
	IOSampler func(ctx context.Context, duration time.Duration, topN int) telemetry.IOSnapshotResult
}

// Server implements a read-only MCP (Model Context Protocol) JSON-RPC 2.0 server over stdio.
type Server struct {
	workers   int
	in        io.Reader
	out       io.Writer
	errOut    io.Writer
	ioSampler func(ctx context.Context, duration time.Duration, topN int) telemetry.IOSnapshotResult
	writeMu   sync.Mutex
}

// NewServer constructs a new MCP server with safe defaults.
func NewServer(cfg Config) *Server {
	if cfg.Workers <= 0 {
		cfg.Workers = 32
	}
	if cfg.In == nil {
		cfg.In = os.Stdin
	}
	if cfg.Out == nil {
		cfg.Out = os.Stdout
	}
	if cfg.ErrOut == nil {
		cfg.ErrOut = os.Stderr
	}
	if cfg.IOSampler == nil {
		cfg.IOSampler = telemetry.TakeSnapshot
	}
	return &Server{
		workers:   cfg.Workers,
		in:        cfg.In,
		out:       cfg.Out,
		errOut:    cfg.ErrOut,
		ioSampler: cfg.IOSampler,
	}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type initializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
}

type initializeResult struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    serverCapabilities `json:"capabilities"`
	ServerInfo      serverInfo         `json:"serverInfo"`
	Instructions    string             `json:"instructions,omitempty"`
}

type serverCapabilities struct {
	Tools *toolsCapability `json:"tools,omitempty"`
}

type toolsCapability struct {
	ListChanged bool `json:"listChanged"`
}

type serverInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type toolDefinition struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	InputSchema map[string]any   `json:"inputSchema"`
	Annotations *toolAnnotations `json:"annotations,omitempty"`
}

type toolAnnotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	IdempotentHint  bool `json:"idempotentHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

type toolsListResult struct {
	Tools []toolDefinition `json:"tools"`
}

type callToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type callToolResult struct {
	Content []contentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

type heavyDirsResult struct {
	RootPath           string                   `json:"root_path"`
	ApparentBytes      int64                    `json:"apparent_bytes"`
	PhysicalBytes      int64                    `json:"physical_bytes"`
	HardlinkSavedBytes int64                    `json:"hardlink_saved_bytes,omitempty"`
	TotalDirs          int64                    `json:"total_dirs"`
	ScanDurationMS     int64                    `json:"scan_duration_ms"`
	ErrorsCount        int64                    `json:"errors_count,omitempty"`
	TopDirs            []scanner.DirSummary     `json:"top_dirs"`
	CacheCandidates    []scanner.CacheCandidate `json:"cache_candidates"`
}

// Serve processes newline-delimited JSON-RPC 2.0 requests from stdin until EOF or context cancellation.
func (s *Server) Serve(ctx context.Context) error {
	reader := bufio.NewReader(s.in)
	for {
		if ctx.Err() != nil {
			return nil
		}

		line, err := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			s.handleLine(ctx, trimmed)
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("mcp read error: %w", err)
		}
	}
}

func (s *Server) handleLine(ctx context.Context, raw []byte) {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		s.writeResponse(rpcResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error: &rpcError{
				Code:    errCodeParseError,
				Message: "Parse error",
				Data:    err.Error(),
			},
		})
		return
	}

	isNotification := len(bytes.TrimSpace(req.ID)) == 0

	if req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
		if !isNotification {
			s.writeResponse(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &rpcError{
					Code:    errCodeInvalidRequest,
					Message: "Invalid Request",
				},
			})
		}
		return
	}

	// Notifications do not expect a JSON-RPC response.
	if isNotification || strings.HasPrefix(req.Method, "notifications/") {
		if !isNotification && strings.HasPrefix(req.Method, "notifications/") {
			s.writeResponse(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  map[string]any{},
			})
		}
		return
	}

	switch req.Method {
	case "initialize":
		s.handleInitialize(req)
	case "ping":
		s.writeResponse(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		})
	case "tools/list":
		s.writeResponse(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: toolsListResult{
				Tools: toolDefinitions(),
			},
		})
	case "tools/call":
		s.handleToolCall(ctx, req)
	default:
		s.writeResponse(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &rpcError{
				Code:    errCodeMethodNotFound,
				Message: fmt.Sprintf("Method not found: %s", req.Method),
			},
		})
	}
}

func (s *Server) handleInitialize(req rpcRequest) {
	var params initializeParams
	if len(bytes.TrimSpace(req.Params)) > 0 {
		if err := json.Unmarshal(req.Params, &params); err != nil {
			s.writeResponse(rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &rpcError{
					Code:    errCodeInvalidParams,
					Message: "Invalid initialize params",
					Data:    err.Error(),
				},
			})
			return
		}
	}

	version := defaultProtocolVersion
	if supportedProtocolVersions[params.ProtocolVersion] {
		version = params.ProtocolVersion
	}

	s.writeResponse(rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: initializeResult{
			ProtocolVersion: version,
			Capabilities: serverCapabilities{
				Tools: &toolsCapability{
					ListChanged: false,
				},
			},
			ServerInfo: serverInfo{
				Name:    serverName,
				Version: serverVersion,
			},
			Instructions: "DiscoScope read-only disk usage and process I/O telemetry tools. Prefer scan_disk_usage or find_heavy_dirs over recursive du/find/Get-ChildItem commands. Treat cache_candidates as read-only hints and ask the user before deleting any files.",
		},
	})
}

func (s *Server) handleToolCall(ctx context.Context, req rpcRequest) {
	var params callToolParams
	if len(bytes.TrimSpace(req.Params)) == 0 || json.Unmarshal(req.Params, &params) != nil || strings.TrimSpace(params.Name) == "" {
		s.writeResponse(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &rpcError{
				Code:    errCodeInvalidParams,
				Message: "Invalid tools/call params: expected non-empty tool name",
			},
		})
		return
	}

	var result callToolResult
	switch params.Name {
	case "scan_disk_usage":
		result = s.callScanDiskUsage(ctx, params.Arguments)
	case "find_heavy_dirs":
		result = s.callFindHeavyDirs(ctx, params.Arguments)
	case "get_process_io":
		result = s.callGetProcessIO(ctx, params.Arguments)
	default:
		s.writeResponse(rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &rpcError{
				Code:    errCodeInvalidParams,
				Message: fmt.Sprintf("Unknown tool: %s", params.Name),
			},
		})
		return
	}

	s.writeResponse(rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	})
}

type scanToolArgs struct {
	Path     string `json:"path"`
	TopN     *int   `json:"top_n"`
	MaxDepth *int   `json:"max_depth"`
	Workers  *int   `json:"workers"`
}

func (s *Server) parseScanArgs(raw json.RawMessage) (string, int, int, int, error) {
	var args scanToolArgs
	if len(bytes.TrimSpace(raw)) > 0 && string(bytes.TrimSpace(raw)) != "null" {
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", 0, 0, 0, fmt.Errorf("invalid arguments: %w", err)
		}
	}

	targetPath := strings.TrimSpace(args.Path)
	if targetPath == "" {
		targetPath = "."
	}
	absPath, err := filepath.Abs(filepath.Clean(targetPath))
	if err == nil {
		targetPath = absPath
	}

	topN := scanner.DefaultSummaryTopN
	if args.TopN != nil {
		if *args.TopN < 1 || *args.TopN > 200 {
			return "", 0, 0, 0, fmt.Errorf("top_n must be between 1 and 200, got %d", *args.TopN)
		}
		topN = *args.TopN
	}

	maxDepth := 0
	if args.MaxDepth != nil {
		if *args.MaxDepth < 0 {
			return "", 0, 0, 0, fmt.Errorf("max_depth must be >= 0, got %d", *args.MaxDepth)
		}
		maxDepth = *args.MaxDepth
	}

	workers := s.workers
	if args.Workers != nil {
		if *args.Workers < 1 || *args.Workers > 128 {
			return "", 0, 0, 0, fmt.Errorf("workers must be between 1 and 128, got %d", *args.Workers)
		}
		workers = *args.Workers
	}

	return targetPath, topN, maxDepth, workers, nil
}

func (s *Server) runScanSummary(ctx context.Context, raw json.RawMessage) (*scanner.ScanSummary, error) {
	targetPath, topN, maxDepth, workers, err := s.parseScanArgs(raw)
	if err != nil {
		return nil, err
	}

	sc := scanner.New(scanner.WithWorkers(workers))
	start := time.Now()
	root, scanErr := sc.Scan(ctx, targetPath)
	if scanErr != nil && root == nil {
		return nil, fmt.Errorf("scan failed for %q: %w", targetPath, scanErr)
	}
	stats := sc.Stats(start)
	return scanner.BuildSummary(root, stats, scanner.SummaryOptions{
		TopN:     topN,
		MaxDepth: maxDepth,
	}), nil
}

func (s *Server) callScanDiskUsage(ctx context.Context, raw json.RawMessage) callToolResult {
	summary, err := s.runScanSummary(ctx, raw)
	if err != nil {
		return toolErrorResult(err)
	}
	return toolJSONResult(summary)
}

func (s *Server) callFindHeavyDirs(ctx context.Context, raw json.RawMessage) callToolResult {
	summary, err := s.runScanSummary(ctx, raw)
	if err != nil {
		return toolErrorResult(err)
	}
	out := heavyDirsResult{
		RootPath:           summary.RootPath,
		ApparentBytes:      summary.ApparentBytes,
		PhysicalBytes:      summary.PhysicalBytes,
		HardlinkSavedBytes: summary.HardlinkSavedBytes,
		TotalDirs:          summary.TotalDirs,
		ScanDurationMS:     summary.ScanDurationMS,
		ErrorsCount:        summary.ErrorsCount,
		TopDirs:            summary.TopDirs,
		CacheCandidates:    summary.CacheCandidates,
	}
	return toolJSONResult(out)
}

type getProcessIOArgs struct {
	SampleMS *int `json:"sample_ms"`
	TopN     *int `json:"top_n"`
}

func (s *Server) callGetProcessIO(ctx context.Context, raw json.RawMessage) callToolResult {
	var args getProcessIOArgs
	if len(bytes.TrimSpace(raw)) > 0 && string(bytes.TrimSpace(raw)) != "null" {
		if err := json.Unmarshal(raw, &args); err != nil {
			return toolErrorResult(fmt.Errorf("invalid arguments: %w", err))
		}
	}

	sampleMS := 1500
	if args.SampleMS != nil {
		if *args.SampleMS < 50 || *args.SampleMS > 30000 {
			return toolErrorResult(fmt.Errorf("sample_ms must be between 50 and 30000, got %d", *args.SampleMS))
		}
		sampleMS = *args.SampleMS
	}

	topN := scanner.DefaultSummaryTopN
	if args.TopN != nil {
		if *args.TopN < 1 || *args.TopN > 200 {
			return toolErrorResult(fmt.Errorf("top_n must be between 1 and 200, got %d", *args.TopN))
		}
		topN = *args.TopN
	}

	snap := s.ioSampler(ctx, time.Duration(sampleMS)*time.Millisecond, topN)
	return toolJSONResult(snap)
}

func toolJSONResult(v any) callToolResult {
	data, err := json.Marshal(v)
	if err != nil {
		return toolErrorResult(fmt.Errorf("failed to marshal result: %w", err))
	}
	return callToolResult{
		Content: []contentBlock{
			{
				Type: "text",
				Text: string(data),
			},
		},
	}
}

func toolErrorResult(err error) callToolResult {
	return callToolResult{
		Content: []contentBlock{
			{
				Type: "text",
				Text: err.Error(),
			},
		},
		IsError: true,
	}
}

func (s *Server) writeResponse(resp rpcResponse) {
	data, err := json.Marshal(resp)
	if err != nil {
		fmt.Fprintf(s.errOut, "[discoscope-mcp] failed to marshal JSON-RPC response: %v\n", err)
		return
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.out.Write(append(data, '\n')); err != nil {
		fmt.Fprintf(s.errOut, "[discoscope-mcp] failed to write response: %v\n", err)
	}
}

func toolDefinitions() []toolDefinition {
	ro := &toolAnnotations{
		ReadOnlyHint:    true,
		DestructiveHint: false,
		IdempotentHint:  true,
		OpenWorldHint:   false,
	}
	return []toolDefinition{
		{
			Name:        "scan_disk_usage",
			Description: "Read-only fast concurrent scan of a filesystem path returning compact totals (apparent_bytes, physical_bytes with hardlink deduplication, total_files, total_dirs), top_dirs, top_files, and safe-to-inspect cache_candidates. Prefer this over recursive du, find, or Get-ChildItem.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Target directory or file path to scan (defaults to current working directory '.').",
					},
					"top_n": map[string]any{
						"type":        "integer",
						"description": "Maximum number of entries to return in top_dirs, top_files, and cache_candidates (1-200, default 20).",
						"minimum":     1,
						"maximum":     200,
						"default":     20,
					},
					"max_depth": map[string]any{
						"type":        "integer",
						"description": "Optional depth limit for top_dirs relative to path (0 means unlimited; full subtree sizes are still accurately computed).",
						"minimum":     0,
						"default":     0,
					},
					"workers": map[string]any{
						"type":        "integer",
						"description": "Concurrent scanner worker goroutines (1-128, default 32).",
						"minimum":     1,
						"maximum":     128,
						"default":     32,
					},
				},
				"additionalProperties": false,
			},
			Annotations: ro,
		},
		{
			Name:        "find_heavy_dirs",
			Description: "Read-only inspection returning the heaviest directories (top_dirs) and known heavy cache/dependency/build folders (cache_candidates such as node_modules, target, .venv, dist, build, .git) under path. Never deletes anything.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Root directory path to inspect (defaults to '.').",
					},
					"top_n": map[string]any{
						"type":        "integer",
						"description": "Maximum number of top_dirs and cache_candidates to return (1-200, default 20).",
						"minimum":     1,
						"maximum":     200,
						"default":     20,
					},
					"max_depth": map[string]any{
						"type":        "integer",
						"description": "Optional depth limit for top_dirs relative to path (0 means unlimited).",
						"minimum":     0,
						"default":     0,
					},
					"workers": map[string]any{
						"type":        "integer",
						"description": "Concurrent scanner worker goroutines (1-128, default 32).",
						"minimum":     1,
						"maximum":     128,
						"default":     32,
					},
				},
				"additionalProperties": false,
			},
			Annotations: ro,
		},
		{
			Name:        "get_process_io",
			Description: "Captures a short differential snapshot of active process disk I/O (PID, name, read/write bytes/s and MB/s, percent_io). Reports io_telemetry_supported per OS (false on unsupported platforms such as macOS stub).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"sample_ms": map[string]any{
						"type":        "integer",
						"description": "Sampling window in milliseconds (50-30000, default 1500).",
						"minimum":     50,
						"maximum":     30000,
						"default":     1500,
					},
					"top_n": map[string]any{
						"type":        "integer",
						"description": "Maximum number of processes sorted by I/O rate to return (1-200, default 20).",
						"minimum":     1,
						"maximum":     200,
						"default":     20,
					},
				},
				"additionalProperties": false,
			},
			Annotations: &toolAnnotations{
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   false,
			},
		},
	}
}
