package telemetry

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

type processHistory struct {
	lastRead  uint64
	lastWrite uint64
	timestamp time.Time
}

// CollectorFunc defines the signature of a raw telemetry collector.
type CollectorFunc func() ([]RawProcessIO, error)

// Manager collects and calculates differential process IO telemetry.
type Manager struct {
	mu        sync.RWMutex
	history       map[uint32]processHistory
	latest        []ProcessIO
	latestGrouped []ProcessIO
	collector     CollectorFunc

	stopOnce sync.Once
	cancel   context.CancelFunc
	done     chan struct{}
}

// NewManager creates a new telemetry Manager.
func NewManager() *Manager {
	return NewManagerWithCollector(getRawProcessIO)
}

// NewManagerWithCollector creates a new telemetry Manager with a custom collector function.
func NewManagerWithCollector(collector CollectorFunc) *Manager {
	return &Manager{
		history:   make(map[uint32]processHistory),
		collector: collector,
	}
}

// Collect samples raw IO counters, computes differential rates, cleans up exited processes,
// calculates IO percentages, and sorts by total IO rate descending.
func (m *Manager) Collect() []ProcessIO {
	raws, err := m.collector()
	if err != nil {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	activePIDs := make(map[uint32]struct{}, len(raws))
	results := make([]ProcessIO, 0, len(raws))
	var totalSystemIOBytesSec int64

	for _, raw := range raws {
		activePIDs[raw.PID] = struct{}{}

		var readBytesSec int64
		var writeBytesSec int64

		if prev, ok := m.history[raw.PID]; ok {
			deltaSec := raw.SampleTime.Sub(prev.timestamp).Seconds()
			if deltaSec > 0 {
				if raw.ReadBytes >= prev.lastRead {
					readBytesSec = int64(float64(raw.ReadBytes-prev.lastRead) / deltaSec)
				}
				if raw.WriteBytes >= prev.lastWrite {
					writeBytesSec = int64(float64(raw.WriteBytes-prev.lastWrite) / deltaSec)
				}
			}
		}

		m.history[raw.PID] = processHistory{
			lastRead:  raw.ReadBytes,
			lastWrite: raw.WriteBytes,
			timestamp: raw.SampleTime,
		}

		totalProcessIO := readBytesSec + writeBytesSec
		totalSystemIOBytesSec += totalProcessIO

		results = append(results, ProcessIO{
			PID:             raw.PID,
			Name:            raw.Name,
			ReadBytesSec:    readBytesSec,
			WriteBytesSec:   writeBytesSec,
			TotalReadBytes:  raw.ReadBytes,
			TotalWriteBytes: raw.WriteBytes,
			PercentIO:       0,
		})
	}

	// Purge terminated processes from history to prevent memory leaks
	for pid := range m.history {
		if _, exists := activePIDs[pid]; !exists {
			delete(m.history, pid)
		}
	}

	// Calculate PercentIO
	if totalSystemIOBytesSec > 0 {
		systemTotalFloat := float64(totalSystemIOBytesSec)
		for i := range results {
			procIO := float64(results[i].ReadBytesSec + results[i].WriteBytesSec)
			results[i].PercentIO = (procIO / systemTotalFloat) * 100.0
		}
	}

	// Sort descending by total IO rate (ReadBytesSec + WriteBytesSec)
	sort.Slice(results, func(i, j int) bool {
		totalI := results[i].ReadBytesSec + results[i].WriteBytesSec
		totalJ := results[j].ReadBytesSec + results[j].WriteBytesSec
		if totalI != totalJ {
			return totalI > totalJ
		}
		return results[i].PID < results[j].PID
	})

	m.latest = results
	return results
}

// executableBaseName returns the trailing executable name regardless of OS path separators.
func executableBaseName(name string) string {
	trimmed := strings.TrimRight(name, `/\`)
	if trimmed == "" {
		return name
	}
	if idx := strings.LastIndexAny(trimmed, `/\`); idx >= 0 {
		return trimmed[idx+1:]
	}
	return trimmed
}

// GroupByExecutable consolidates individual process I/O metrics by executable name.
func GroupByExecutable(procs []ProcessIO) []ProcessIO {
	if len(procs) == 0 {
		return nil
	}

	type groupData struct {
		displayName     string
		readBytesSec    int64
		writeBytesSec   int64
		totalReadBytes  uint64
		totalWriteBytes uint64
		percentIO       float64
		pids            []uint32
	}

	groups := make(map[string]*groupData)
	order := make([]string, 0)

	for _, p := range procs {
		baseName := executableBaseName(p.Name)
		key := strings.ToLower(baseName)

		g, exists := groups[key]
		if !exists {
			displayName := baseName
			if displayName == "" || displayName == "." {
				displayName = p.Name
			}
			g = &groupData{
				displayName: displayName,
			}
			groups[key] = g
			order = append(order, key)
		}

		g.readBytesSec += p.ReadBytesSec
		g.writeBytesSec += p.WriteBytesSec
		g.totalReadBytes += p.TotalReadBytes
		g.totalWriteBytes += p.TotalWriteBytes
		g.percentIO += p.PercentIO
		g.pids = append(g.pids, p.PID)
	}

	result := make([]ProcessIO, 0, len(groups))
	for _, key := range order {
		g := groups[key]
		var primaryPID uint32
		if len(g.pids) > 0 {
			primaryPID = g.pids[0]
		}

		result = append(result, ProcessIO{
			PID:             primaryPID,
			Name:            g.displayName,
			ReadBytesSec:    g.readBytesSec,
			WriteBytesSec:   g.writeBytesSec,
			TotalReadBytes:  g.totalReadBytes,
			TotalWriteBytes: g.totalWriteBytes,
			PercentIO:       g.percentIO,
			ProcessCount:    len(g.pids),
			PIDs:            g.pids,
		})
	}

	// Sort grouped list descending by total I/O rate (ReadBytesSec + WriteBytesSec)
	sort.Slice(result, func(i, j int) bool {
		totalI := result[i].ReadBytesSec + result[i].WriteBytesSec
		totalJ := result[j].ReadBytesSec + result[j].WriteBytesSec
		if totalI != totalJ {
			return totalI > totalJ
		}
		return result[i].PID < result[j].PID
	})

	return result
}

// CollectGrouped calls Collect and returns metrics grouped by executable.
func (m *Manager) CollectGrouped() []ProcessIO {
	raw := m.Collect()
	grouped := GroupByExecutable(raw)
	m.mu.Lock()
	m.latestGrouped = grouped
	m.mu.Unlock()
	return grouped
}

// LatestGrouped returns a thread-safe copy of the latest grouped telemetry snapshot.
func (m *Manager) LatestGrouped() []ProcessIO {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.latestGrouped) == 0 {
		return nil
	}

	res := make([]ProcessIO, len(m.latestGrouped))
	copy(res, m.latestGrouped)
	return res
}

// Start launches a background polling loop at the specified interval.
func (m *Manager) Start(ctx context.Context, interval time.Duration) {
	m.mu.Lock()
	ctx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.done = make(chan struct{})
	m.stopOnce = sync.Once{}
	m.mu.Unlock()

	go func() {
		defer close(m.done)
		// Initial collection
		m.Collect()

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.Collect()
			}
		}
	}()
}

// Stop terminates the background collection loop and waits for completion.
func (m *Manager) Stop() {
	m.mu.Lock()
	cancel := m.cancel
	done := m.done
	m.mu.Unlock()

	if cancel != nil {
		m.stopOnce.Do(func() {
			cancel()
			if done != nil {
				<-done
			}
		})
	}
}

// Latest returns a thread-safe copy of the latest telemetry snapshot.
func (m *Manager) Latest() []ProcessIO {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.latest) == 0 {
		return nil
	}

	res := make([]ProcessIO, len(m.latest))
	copy(res, m.latest)
	return res
}
