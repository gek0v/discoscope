package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"discoscope/internal/scanner"
	"discoscope/internal/server"
)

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

// Run parses CLI flags and starts the DiscoScope embedded server.
func Run(args []string) error {
	fs := flag.NewFlagSet("discoscope", flag.ContinueOnError)

	var (
		scanPath   string
		port       int
		workers    int
		noBrowser  bool
		exportJSON string
		exportCSV  string
		headless   bool
	)

	fs.StringVar(&scanPath, "path", ".", "Target filesystem path to index")
	fs.IntVar(&port, "port", 8080, "HTTP server listening port")
	fs.IntVar(&workers, "workers", 32, "Number of concurrent scanner worker goroutines")
	fs.BoolVar(&noBrowser, "no-browser", false, "Disable automatic default browser launch")
	fs.StringVar(&exportJSON, "export-json", "", "Path to write the structured JSON tree report")
	fs.StringVar(&exportCSV, "export-csv", "", "Path to write the tabular CSV report")
	fs.BoolVar(&headless, "headless", false, "Execute scan and export without starting the web server")
	if err := fs.Parse(args); err != nil {
		return err
	}

	absPath, err := filepath.Abs(filepath.Clean(scanPath))
	if err != nil {
		absPath = scanPath
	}
	if headless {
		return runHeadless(absPath, workers, exportJSON, exportCSV)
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

	fmt.Println("==================================================")
	fmt.Println("  DiscoScope - Disk Analyzer & Real-time I/O  ")
	fmt.Println("==================================================")
	fmt.Printf("  Target Path: %s\n", absPath)
	fmt.Printf("  Web Server:  %s\n", url)
	fmt.Printf("  Workers:     %d goroutines\n", workers)
	fmt.Println("==================================================")
	fmt.Println("  Press Ctrl+C to terminate.")
	fmt.Println("")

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

func runHeadless(targetPath string, workers int, exportJSON, exportCSV string) error {
	fmt.Println("==================================================")
	fmt.Println("  DiscoScope - Headless Scan & Export             ")
	fmt.Println("==================================================")
	fmt.Printf("  Target Path: %s\n", targetPath)
	fmt.Printf("  Workers:     %d goroutines\n", workers)
	if exportJSON != "" {
		fmt.Printf("  Export JSON: %s\n", exportJSON)
	}
	if exportCSV != "" {
		fmt.Printf("  Export CSV:  %s\n", exportCSV)
	}
	fmt.Println("==================================================")
	fmt.Print("Indexing filesystem...")

	sc := scanner.New(scanner.WithWorkers(workers))
	startTime := time.Now()
	rootNode, err := sc.Scan(context.Background(), targetPath)
	if err != nil && rootNode == nil {
		fmt.Println(" Failed!")
		return fmt.Errorf("filesystem scan failed: %w", err)
	}
	duration := time.Since(startTime)
	fmt.Println(" Done!")

	if exportJSON != "" {
		if err := server.ExportJSONFile(rootNode, exportJSON); err != nil {
			return fmt.Errorf("failed to export JSON to %q: %w", exportJSON, err)
		}
		fmt.Printf("[+] JSON tree exported successfully to: %s\n", exportJSON)
	}

	if exportCSV != "" {
		if err := server.ExportCSVFile(rootNode, exportCSV); err != nil {
			return fmt.Errorf("failed to export CSV to %q: %w", exportCSV, err)
		}
		fmt.Printf("[+] CSV tabular report exported successfully to: %s\n", exportCSV)
	}

	fmt.Println("==================================================")
	fmt.Println("  Scan Summary")
	fmt.Println("==================================================")
	fmt.Printf("  Total Size:      %s (%d bytes)\n", server.FormatBytes(rootNode.Size), rootNode.Size)
	fmt.Printf("  Files Indexed:   %d\n", rootNode.FileCount)
	fmt.Printf("  Dirs Indexed:    %d\n", rootNode.DirCount)
	fmt.Printf("  Scan Duration:   %v\n", duration.Round(time.Millisecond))
	fmt.Println("==================================================")

	return nil
}
