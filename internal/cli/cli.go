package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"discoscope/internal/mcp"
	"discoscope/internal/scanner"
	"discoscope/internal/server"
	"discoscope/internal/telemetry"
)

type ioSamplerFunc func(ctx context.Context, duration time.Duration, topN int) telemetry.IOSnapshotResult

type cliDeps struct {
	in        io.Reader
	out       io.Writer
	errOut    io.Writer
	ioSampler ioSamplerFunc
}

type headlessOptions struct {
	targetPath string
	workers    int
	exportJSON string
	exportCSV  string
	jsonOut    bool
	topN       int
	ioSnapshot time.Duration
}

type agentJSONReport struct {
	*scanner.ScanSummary
	IOTelemetrySupported *bool                         `json:"io_telemetry_supported,omitempty"`
	IOSampleDurationMS   int64                         `json:"io_sample_duration_ms,omitempty"`
	TopIOProcesses       *[]telemetry.ProcessIOSummary `json:"top_io_processes,omitempty"`
	IONote               string                        `json:"io_note,omitempty"`
}

// OpenBrowser attempts to open the specified URL in the user's default browser.
func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

// Run parses CLI flags and starts the DiscoScope server, headless analyzer, or MCP stdio server.
func Run(args []string) error {
	return runWithDeps(args, cliDeps{
		in:        os.Stdin,
		out:       os.Stdout,
		errOut:    os.Stderr,
		ioSampler: telemetry.TakeSnapshot,
	})
}

func runWithDeps(args []string, deps cliDeps) error {
	if deps.in == nil {
		deps.in = os.Stdin
	}
	if deps.out == nil {
		deps.out = os.Stdout
	}
	if deps.errOut == nil {
		deps.errOut = os.Stderr
	}
	if deps.ioSampler == nil {
		deps.ioSampler = telemetry.TakeSnapshot
	}

	if len(args) > 0 && args[0] == "mcp" {
		return runMCP(args[1:], deps)
	}

	fs := flag.NewFlagSet("discoscope", flag.ContinueOnError)
	fs.SetOutput(deps.errOut)

	var (
		scanPath   string
		port       int
		workers    int
		noBrowser  bool
		exportJSON string
		exportCSV  string
		headless   bool
		jsonOut    bool
		topN       int
		ioSnapshot time.Duration
	)

	fs.StringVar(&scanPath, "path", ".", "Target filesystem path to index")
	fs.IntVar(&port, "port", 8080, "HTTP server listening port")
	fs.IntVar(&workers, "workers", 32, "Number of concurrent scanner worker goroutines")
	fs.BoolVar(&noBrowser, "no-browser", false, "Disable automatic default browser launch")
	fs.StringVar(&exportJSON, "export-json", "", "Path to write the structured JSON tree report")
	fs.StringVar(&exportCSV, "export-csv", "", "Path to write the tabular CSV report")
	fs.BoolVar(&headless, "headless", false, "Execute scan and export without starting the web server")
	fs.BoolVar(&jsonOut, "json", false, "Emit compact JSON summary to stdout (implies headless mode; diagnostics go to stderr)")
	fs.IntVar(&topN, "top", scanner.DefaultSummaryTopN, "Maximum entries in top_dirs, top_files, cache_candidates, and top_io_processes")
	fs.DurationVar(&ioSnapshot, "io-snapshot", 0, "Collect differential process I/O telemetry for this duration (e.g. 2s) in headless mode")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if topN < 0 {
		return fmt.Errorf("--top must be >= 0, got %d", topN)
	}
	if ioSnapshot < 0 {
		return fmt.Errorf("--io-snapshot must be >= 0, got %s", ioSnapshot)
	}

	absPath, err := filepath.Abs(filepath.Clean(scanPath))
	if err != nil {
		absPath = scanPath
	}

	if headless || jsonOut {
		return runHeadless(headlessOptions{
			targetPath: absPath,
			workers:    workers,
			exportJSON: exportJSON,
			exportCSV:  exportCSV,
			jsonOut:    jsonOut,
			topN:       topN,
			ioSnapshot: ioSnapshot,
		}, deps)
	}

	addr := fmt.Sprintf(":%d", port)
	cfg := server.Config{
		Addr:        addr,
		InitialPath: absPath,
		Workers:     workers,
	}

	srv := server.NewServer(cfg)

	// Clean shutdown on os.Interrupt / SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Println("\n[DiscoScope] Shutdown signal received. Gracefully closing connections...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("[DiscoScope] Server shutdown error: %v\n", err)
		}
	}()

	url := fmt.Sprintf("http://localhost:%d", port)

	fmt.Fprintln(deps.out, "==================================================")
	fmt.Fprintln(deps.out, "  DiscoScope - Disk Analyzer & Real-time I/O  ")
	fmt.Fprintln(deps.out, "==================================================")
	fmt.Fprintf(deps.out, "  Target Path: %s\n", absPath)
	fmt.Fprintf(deps.out, "  Web Server:  %s\n", url)
	fmt.Fprintf(deps.out, "  Workers:     %d goroutines\n", workers)
	fmt.Fprintln(deps.out, "==================================================")
	fmt.Fprintln(deps.out, "  Press Ctrl+C to terminate.")
	fmt.Fprintln(deps.out, "")

	// Trigger initial background scan
	srv.StartInitialScan(context.Background())
	// If export flags are provided in non-headless mode, export once initial scan completes
	if exportJSON != "" || exportCSV != "" {
		go func() {
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()
			for range ticker.C {
				sess := srv.Session()
				sess.RLock()
				status := sess.Status
				root := sess.Root
				sess.RUnlock()

				if status == "completed" && root != nil {
					if exportJSON != "" {
						if err := server.ExportJSONFile(root, exportJSON); err != nil {
							log.Printf("[DiscoScope] Error exporting JSON: %v\n", err)
						} else {
							log.Printf("[DiscoScope] Exported JSON tree to %s\n", exportJSON)
						}
					}
					if exportCSV != "" {
						if err := server.ExportCSVFile(root, exportCSV); err != nil {
							log.Printf("[DiscoScope] Error exporting CSV: %v\n", err)
						} else {
							log.Printf("[DiscoScope] Exported CSV report to %s\n", exportCSV)
						}
					}
					return
				}
				if status == "error" {
					return
				}
			}
		}()
	}

	// Launch default browser if not suppressed
	if !noBrowser {
		go func() {
			time.Sleep(200 * time.Millisecond)
			log.Printf("[DiscoScope] Launching browser at %s ...\n", url)
			if err := OpenBrowser(url); err != nil {
				log.Printf("[DiscoScope] Notice: could not automatically open browser: %v\n", err)
			}
		}()
	}

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server error: %w", err)
	}

	log.Println("[DiscoScope] Stopped cleanly.")
	return nil
}

func runMCP(args []string, deps cliDeps) error {
	fs := flag.NewFlagSet("discoscope mcp", flag.ContinueOnError)
	fs.SetOutput(deps.errOut)

	var workers int
	fs.IntVar(&workers, "workers", 32, "Number of concurrent scanner worker goroutines")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := mcp.NewServer(mcp.Config{
		Workers:   workers,
		In:        deps.in,
		Out:       deps.out,
		ErrOut:    deps.errOut,
		IOSampler: deps.ioSampler,
	})
	return srv.Serve(ctx)
}

func runHeadless(opts headlessOptions, deps cliDeps) error {
	diagOut := deps.out
	if opts.jsonOut {
		diagOut = deps.errOut
	}

	if !opts.jsonOut {
		fmt.Fprintln(diagOut, "==================================================")
		fmt.Fprintln(diagOut, "  DiscoScope - Headless Scan & Export             ")
		fmt.Fprintln(diagOut, "==================================================")
		fmt.Fprintf(diagOut, "  Target Path: %s\n", opts.targetPath)
		fmt.Fprintf(diagOut, "  Workers:     %d goroutines\n", opts.workers)
		if opts.exportJSON != "" {
			fmt.Fprintf(diagOut, "  Export JSON: %s\n", opts.exportJSON)
		}
		if opts.exportCSV != "" {
			fmt.Fprintf(diagOut, "  Export CSV:  %s\n", opts.exportCSV)
		}
		if opts.ioSnapshot > 0 {
			fmt.Fprintf(diagOut, "  I/O Window:  %s\n", opts.ioSnapshot)
		}
		fmt.Fprintln(diagOut, "==================================================")
		fmt.Fprint(diagOut, "Indexing filesystem...")
	}

	sc := scanner.New(scanner.WithWorkers(opts.workers))
	startTime := time.Now()
	ctx := context.Background()
	rootNode, err := sc.Scan(ctx, opts.targetPath)
	if err != nil && rootNode == nil {
		if !opts.jsonOut {
			fmt.Fprintln(diagOut, " Failed!")
		} else {
			fmt.Fprintf(diagOut, "[DiscoScope] filesystem scan failed: %v\n", err)
		}
		return fmt.Errorf("filesystem scan failed: %w", err)
	}
	stats := sc.Stats(startTime)
	if !opts.jsonOut {
		fmt.Fprintln(diagOut, " Done!")
	}

	if opts.exportJSON != "" {
		if err := server.ExportJSONFile(rootNode, opts.exportJSON); err != nil {
			return fmt.Errorf("failed to export JSON to %q: %w", opts.exportJSON, err)
		}
		fmt.Fprintf(diagOut, "[+] JSON tree exported successfully to: %s\n", opts.exportJSON)
	}

	if opts.exportCSV != "" {
		if err := server.ExportCSVFile(rootNode, opts.exportCSV); err != nil {
			return fmt.Errorf("failed to export CSV to %q: %w", opts.exportCSV, err)
		}
		fmt.Fprintf(diagOut, "[+] CSV tabular report exported successfully to: %s\n", opts.exportCSV)
	}

	var ioSnap *telemetry.IOSnapshotResult
	if opts.ioSnapshot > 0 {
		snap := deps.ioSampler(ctx, opts.ioSnapshot, opts.topN)
		ioSnap = &snap
	}

	if opts.jsonOut {
		summary := scanner.BuildSummary(rootNode, stats, scanner.SummaryOptions{
			TopN: opts.topN,
		})
		report := agentJSONReport{
			ScanSummary: summary,
		}
		if ioSnap != nil {
			supported := ioSnap.IOTelemetrySupported
			procs := ioSnap.TopIOProcesses
			if procs == nil {
				procs = []telemetry.ProcessIOSummary{}
			}
			report.IOTelemetrySupported = &supported
			report.IOSampleDurationMS = ioSnap.SampleDurationMS
			report.TopIOProcesses = &procs
			report.IONote = ioSnap.Note
		}
		enc := json.NewEncoder(deps.out)
		if err := enc.Encode(report); err != nil {
			return fmt.Errorf("failed to encode JSON summary: %w", err)
		}
		return nil
	}

	fmt.Fprintln(deps.out, "==================================================")
	fmt.Fprintln(deps.out, "  Scan Summary")
	fmt.Fprintln(deps.out, "==================================================")
	fmt.Fprintf(deps.out, "  Total Size:      %s (%d bytes)\n", server.FormatBytes(rootNode.Size), rootNode.Size)
	fmt.Fprintf(deps.out, "  Files Indexed:   %d\n", rootNode.FileCount)
	fmt.Fprintf(deps.out, "  Dirs Indexed:    %d\n", rootNode.DirCount)
	fmt.Fprintf(deps.out, "  Scan Duration:   %v\n", stats.Duration.Round(time.Millisecond))
	if ioSnap != nil {
		fmt.Fprintf(deps.out, "  I/O Supported:   %t\n", ioSnap.IOTelemetrySupported)
		if len(ioSnap.TopIOProcesses) > 0 {
			fmt.Fprintln(deps.out, "  Top I/O Processes:")
			for _, p := range ioSnap.TopIOProcesses {
				fmt.Fprintf(deps.out, "    - [%d] %s: R %.3f MB/s | W %.3f MB/s (%.1f%%)\n",
					p.PID, p.Name, p.ReadMBPerSec, p.WriteMBPerSec, p.PercentIO)
			}
		} else if ioSnap.Note != "" {
			fmt.Fprintf(deps.out, "  I/O Note:        %s\n", ioSnap.Note)
		}
	}
	fmt.Fprintln(deps.out, "==================================================")

	return nil
}
