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
		scanPath  string
		port      int
		workers   int
		noBrowser bool
	)

	fs.StringVar(&scanPath, "path", ".", "Target filesystem path to index")
	fs.IntVar(&port, "port", 8080, "HTTP server listening port")
	fs.IntVar(&workers, "workers", 32, "Number of concurrent scanner worker goroutines")
	fs.BoolVar(&noBrowser, "no-browser", false, "Disable automatic default browser launch")

	if err := fs.Parse(args); err != nil {
		return err
	}

	absPath, err := filepath.Abs(filepath.Clean(scanPath))
	if err != nil {
		absPath = scanPath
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
