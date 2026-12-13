package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// ScanError holds details about a non-fatal error encountered during scanning.
type ScanError struct {
	Path string `json:"path"`
	Err  error  `json:"-"`
	Msg  string `json:"error"`
}

func (e ScanError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Path, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Path, e.Msg)
}

// ScanStats provides real-time or final operational telemetry about a scan.
type ScanStats struct {
	ScannedDirs        int64         `json:"scanned_dirs"`
	ScannedFiles       int64         `json:"scanned_files"`
	TotalBytes         int64         `json:"total_bytes"`
	HardlinkSavedBytes int64         `json:"hardlink_saved_bytes"`
	ErrorsCount        int64         `json:"errors_count"`
	Duration           time.Duration `json:"duration"`
}

// ProgressFunc is an optional callback invoked periodically or on progress updates.
type ProgressFunc func(stats ScanStats)

// Config holds all configurable parameters for the directory scanner.
type Config struct {
	// Workers is the number of concurrent goroutines in the worker pool (default: 32).
	Workers int

	// FollowSymlinks dictates whether directory symbolic links are traversed (default: false).
	FollowSymlinks bool

	// SortChildren automatically sorts children from largest to smallest upon scan completion (default: true).
	SortChildren bool

	// Timeout specifies an optional maximum scan duration (default: 0 = unbounded).
	Timeout time.Duration

	// MaxErrors is the maximum number of non-fatal errors retained in memory (default: 1000).
	MaxErrors int

	// OnProgress is an optional callback for telemetry updates.
	OnProgress ProgressFunc
}

// DefaultConfig returns the recommended default scanning options.
func DefaultConfig() Config {
	return Config{
		Workers:        32,
		FollowSymlinks: false,
		SortChildren:   true,
		Timeout:        0,
		MaxErrors:      1000,
	}
}

// Option represents a functional option to configure the Scanner.
type Option func(*Config)

// WithWorkers sets the number of workers in the pool.
func WithWorkers(n int) Option {
	return func(c *Config) {
		if n > 0 {
			c.Workers = n
		}
	}
}

// WithFollowSymlinks enables or disables following directory symlinks.
func WithFollowSymlinks(follow bool) Option {
	return func(c *Config) {
		c.FollowSymlinks = follow
	}
}

// WithSortChildren enables or disables child sorting after aggregation.
func WithSortChildren(sort bool) Option {
	return func(c *Config) {
		c.SortChildren = sort
	}
}

// WithTimeout sets a maximum scan duration.
func WithTimeout(d time.Duration) Option {
	return func(c *Config) {
		c.Timeout = d
	}
}

// WithMaxErrors limits the number of non-fatal errors collected.
func WithMaxErrors(max int) Option {
	return func(c *Config) {
		if max > 0 {
			c.MaxErrors = max
		}
	}
}

// WithOnProgress sets a progress callback.
func WithOnProgress(fn ProgressFunc) Option {
	return func(c *Config) {
		c.OnProgress = fn
	}
}

// Scanner performs high-performance concurrent filesystem indexing.
type Scanner struct {
	config Config

	mu     sync.RWMutex
	errors []ScanError

	// Atomic counters for telemetry
	scannedDirs        int64
	scannedFiles       int64
	totalBytes         int64
	hardlinkSavedBytes int64
}

// New creates a new Scanner instance with the provided options.
func New(opts ...Option) *Scanner {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	return NewWithConfig(cfg)
}

// NewWithConfig creates a new Scanner configured with the supplied Config.
func NewWithConfig(cfg Config) *Scanner {
	if cfg.Workers <= 0 {
		cfg.Workers = 32
	}
	if cfg.MaxErrors <= 0 {
		cfg.MaxErrors = 1000
	}
	return &Scanner{
		config: cfg,
		errors: make([]ScanError, 0, 32),
	}
}

// Config returns the current configuration of the scanner.
func (s *Scanner) Config() Config {
	return s.config
}

// Errors returns a slice of non-fatal errors recorded during scanning.
func (s *Scanner) Errors() []ScanError {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copied := make([]ScanError, len(s.errors))
	copy(copied, s.errors)
	return copied
}

func (s *Scanner) recordError(path string, err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.errors) < s.config.MaxErrors {
		s.errors = append(s.errors, ScanError{
			Path: path,
			Err:  err,
			Msg:  err.Error(),
		})
	}
}

// Stats returns a snapshot of scan statistics.
func (s *Scanner) Stats(startTime time.Time) ScanStats {
	s.mu.RLock()
	errCount := int64(len(s.errors))
	s.mu.RUnlock()

	return ScanStats{
		ScannedDirs:        atomic.LoadInt64(&s.scannedDirs),
		ScannedFiles:       atomic.LoadInt64(&s.scannedFiles),
		TotalBytes:         atomic.LoadInt64(&s.totalBytes),
		HardlinkSavedBytes: atomic.LoadInt64(&s.hardlinkSavedBytes),
		ErrorsCount:        errCount,
		Duration:           time.Since(startTime),
	}
}

type cycleDetector struct {
	mu      sync.Mutex
	visited map[string]struct{}
}

func newCycleDetector() *cycleDetector {
	return &cycleDetector{
		visited: make(map[string]struct{}),
	}
}

// markIfUnvisited returns true if path was newly marked, false if already visited.
func (cd *cycleDetector) markIfUnvisited(path string) bool {
	cd.mu.Lock()
	defer cd.mu.Unlock()
	clean := filepath.Clean(path)
	if _, exists := cd.visited[clean]; exists {
		return false
	}
	cd.visited[clean] = struct{}{}
	return true
}

// hardlinkTracker is a thread-safe tracker for deduplicating hardlinks across directories.
type hardlinkTracker struct {
	mu   sync.Mutex
	seen map[HardlinkKey]struct{}
}

func newHardlinkTracker() *hardlinkTracker {
	return &hardlinkTracker{
		seen: make(map[HardlinkKey]struct{}),
	}
}

func (ht *hardlinkTracker) markIfSeen(key HardlinkKey) bool {
	if key.Dev == 0 && key.Ino == 0 {
		return false
	}
	ht.mu.Lock()
	defer ht.mu.Unlock()
	if _, exists := ht.seen[key]; exists {
		return true
	}
	ht.seen[key] = struct{}{}
	return false
}


// Scan traverses rootPath concurrently using a bounded worker pool and builds the aggregated tree.
func (s *Scanner) Scan(ctx context.Context, rootPath string) (*Node, error) {
	startTime := time.Now()

	// Apply optional timeout if configured and not already set on context
	if s.config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.config.Timeout)
		defer cancel()
	}

	cleanRoot := filepath.Clean(rootPath)
	absRoot, err := filepath.Abs(cleanRoot)
	if err != nil {
		absRoot = cleanRoot
	}

	// Stat root
	rootFi, err := os.Lstat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("scanner: failed to access root %q: %w", absRoot, err)
	}

	// If root itself is a symlink and FollowSymlinks is enabled, resolve it
	if rootFi.Mode()&os.ModeSymlink != 0 && s.config.FollowSymlinks {
		targetFi, statErr := os.Stat(absRoot)
		if statErr != nil {
			return nil, fmt.Errorf("scanner: broken root symlink %q: %w", absRoot, statErr)
		}
		rootFi = targetFi
	}

	// Handle root as a single file
	if !rootFi.IsDir() {
		atomic.AddInt64(&s.scannedFiles, 1)
		atomic.AddInt64(&s.totalBytes, rootFi.Size())
		rootNode := &Node{
			Name:         filepath.Base(absRoot),
			Path:         absRoot,
			Size:         rootFi.Size(),
			ApparentSize: rootFi.Size(),
			FileCount:    1,
			DirCount:     0,
			IsDir:        false,
			ModTime:      rootFi.ModTime(),
		}
		return rootNode, nil
	}

	// Setup root directory node
	rootName := filepath.Base(absRoot)
	if rootName == "." || rootName == string(filepath.Separator) || rootName == "" {
		rootName = absRoot
	}

	rootNode := &Node{
		Name:    rootName,
		Path:    absRoot,
		IsDir:   true,
		ModTime: rootFi.ModTime(),
	}
	atomic.AddInt64(&s.scannedDirs, 1)

	// Cycle detector for directory links
	cycleGuard := newCycleDetector()
	canonicalRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		canonicalRoot = absRoot
	}
	cycleGuard.markIfUnvisited(canonicalRoot)

	// Hardlink deduplication tracker for this scan session
	hlTracker := newHardlinkTracker()

	// Concurrency infrastructure: decentralized adaptive semaphore
	sem := make(chan struct{}, s.config.Workers)
	var wg sync.WaitGroup

	sem <- struct{}{}
	wg.Add(1)
	go func() {
		defer func() {
			<-sem
			wg.Done()
		}()
		s.scanSubtree(ctx, rootNode, sem, &wg, cycleGuard, hlTracker)
	}()
	wg.Wait()

	// Post-order bottom-up calculation of aggregated sizes and counts
	rootNode.ComputeAggregates()

	// Sort children (default largest to smallest)
	if s.config.SortChildren {
		rootNode.SortChildren()
	}

	// Telemetry callback
	if s.config.OnProgress != nil {
		s.config.OnProgress(s.Stats(startTime))
	}

	return rootNode, ctx.Err()
}

// scanSubtree reads a single directory node, creates child nodes, and recursively traverses
// subdirectories using the adaptive semaphore worker pool.
func (s *Scanner) scanSubtree(ctx context.Context, dirNode *Node, sem chan struct{}, wg *sync.WaitGroup, cycleGuard *cycleDetector, hlTracker *hardlinkTracker) {
	if ctx.Err() != nil {
		return
	}

	entries, err := ReadDirEntriesFast(dirNode.Path)
	if err != nil {
		dirNode.Error = err.Error()
		s.recordError(dirNode.Path, err)
		return
	}

	var subdirs []*Node
	children := make([]*Node, 0, len(entries))

	for _, entry := range entries {
		if ctx.Err() != nil {
			break
		}

		entryName := entry.Name
		entryPath := filepath.Join(dirNode.Path, entryName)

		// Case 1: Symlink or Junction entry
		if entry.IsSymlink || entry.IsJunction {
			if s.config.FollowSymlinks {
				targetFi, statErr := os.Stat(entryPath)
				if statErr != nil {
					// Broken symlink/junction: treat as leaf node with error
					fileNode := &Node{
						Name:         entryName,
						Path:         entryPath,
						Size:         entry.Size,
						ApparentSize: entry.ApparentSize,
						FileCount:    1,
						IsDir:        false,
						IsSymlink:    entry.IsSymlink,
						IsJunction:   entry.IsJunction,
						ReparseTag:   entry.ReparseTag,
						ModTime:      entry.ModTime,
						Parent:       dirNode,
						Error:        statErr.Error(),
					}
					children = append(children, fileNode)
					atomic.AddInt64(&s.scannedFiles, 1)
					atomic.AddInt64(&s.totalBytes, entry.Size)
					continue
				}

				// Symlink/junction points to a directory
				if targetFi.IsDir() {
					canonical, evalErr := filepath.EvalSymlinks(entryPath)
					if evalErr != nil {
						canonical = entryPath
					}

					// Cycle check
					if !cycleGuard.markIfUnvisited(canonical) {
						// Cycle detected: record node but do not recurse into subdirs
						cycleNode := &Node{
							Name:       entryName,
							Path:       entryPath,
							IsDir:      true,
							IsSymlink:  entry.IsSymlink,
							IsJunction: entry.IsJunction,
							ReparseTag: entry.ReparseTag,
							ModTime:    targetFi.ModTime(),
							Parent:     dirNode,
							Error:      "symlink cycle detected",
						}
						children = append(children, cycleNode)
						continue
					}

					// Not a cycle: proceed with directory recursion
					atomic.AddInt64(&s.scannedDirs, 1)
					subNode := &Node{
						Name:       entryName,
						Path:       entryPath,
						IsDir:      true,
						IsSymlink:  entry.IsSymlink,
						IsJunction: entry.IsJunction,
						ReparseTag: entry.ReparseTag,
						ModTime:    targetFi.ModTime(),
						Parent:     dirNode,
					}
					children = append(children, subNode)
					subdirs = append(subdirs, subNode)
					continue
				}

				// Symlink points to a regular file
				fileNode := &Node{
					Name:         entryName,
					Path:         entryPath,
					Size:         targetFi.Size(),
					ApparentSize: targetFi.Size(),
					FileCount:    1,
					IsDir:        false,
					IsSymlink:    true,
					ReparseTag:   entry.ReparseTag,
					ModTime:      targetFi.ModTime(),
					Parent:       dirNode,
				}
				children = append(children, fileNode)
				atomic.AddInt64(&s.scannedFiles, 1)
				atomic.AddInt64(&s.totalBytes, targetFi.Size())
				continue
			}

			// FollowSymlinks == false: record the un-followed symlink/junction leaf node
			fileNode := &Node{
				Name:         entryName,
				Path:         entryPath,
				Size:         entry.Size,
				ApparentSize: entry.ApparentSize,
				FileCount:    1,
				IsDir:        false,
				IsSymlink:    entry.IsSymlink,
				IsJunction:   entry.IsJunction,
				ReparseTag:   entry.ReparseTag,
				ModTime:      entry.ModTime,
				Parent:       dirNode,
			}
			children = append(children, fileNode)
			atomic.AddInt64(&s.scannedFiles, 1)
			atomic.AddInt64(&s.totalBytes, entry.Size)
			continue
		}

		// Case 2: Regular directory (never a symlink, cannot cycle in normal traversal)
		if entry.IsDir {
			atomic.AddInt64(&s.scannedDirs, 1)
			subNode := &Node{
				Name:       entryName,
				Path:       entryPath,
				IsDir:      true,
				IsCloud:    entry.IsCloud,
				ReparseTag: entry.ReparseTag,
				ModTime:    entry.ModTime,
				Parent:     dirNode,
			}
			children = append(children, subNode)
			subdirs = append(subdirs, subNode)
			continue
		}

		// Case 3: Regular file (with hardlink deduplication)
		fileSize := entry.Size
		apparentSize := entry.ApparentSize
		if apparentSize == 0 && fileSize > 0 {
			apparentSize = fileSize
		}
		isHardlink := false

		if entry.Nlink > 1 && (entry.HardlinkKey.Dev != 0 || entry.HardlinkKey.Ino != 0) {
			if hlTracker.markIfSeen(entry.HardlinkKey) {
				// Secondary hardlink: physical size is 0,
				// ApparentSize preserves nominal size, and space saved is tracked.
				isHardlink = true
				fileSize = 0
				atomic.AddInt64(&s.hardlinkSavedBytes, apparentSize)
			}
		}

		fileNode := &Node{
			Name:         entryName,
			Path:         entryPath,
			Size:         fileSize,
			ApparentSize: apparentSize,
			FileCount:    1,
			IsDir:        false,
			IsHardlink:   isHardlink,
			IsCloud:      entry.IsCloud,
			ReparseTag:   entry.ReparseTag,
			ModTime:      entry.ModTime,
			Parent:       dirNode,
		}
		children = append(children, fileNode)
		atomic.AddInt64(&s.scannedFiles, 1)
		atomic.AddInt64(&s.totalBytes, fileSize)
	}

	dirNode.Children = children

	// Traverse subdirectories using adaptive semaphore concurrency
	for _, sub := range subdirs {
		if ctx.Err() != nil {
			break
		}

		select {
		case sem <- struct{}{}:
			wg.Add(1)
			go func(child *Node) {
				defer func() {
					<-sem
					wg.Done()
				}()
				s.scanSubtree(ctx, child, sem, wg, cycleGuard, hlTracker)
			}(sub)
		default:
			// All worker slots taken: process inline on current goroutine
			s.scanSubtree(ctx, sub, sem, wg, cycleGuard, hlTracker)
		}
	}
}
