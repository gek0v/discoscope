package telemetry

import (
	"context"
	"math"
	"runtime"
	"time"
)

const bytesPerMiB = 1024.0 * 1024.0

// ProcessIOSummary provides a compact process I/O summary for CLI JSON and MCP outputs.
type ProcessIOSummary struct {
	PID             uint32  `json:"pid"`
	Name            string  `json:"name"`
	ReadBytesSec    int64   `json:"read_bytes_sec"`
	WriteBytesSec   int64   `json:"write_bytes_sec"`
	ReadMBPerSec    float64 `json:"read_mb_s"`
	WriteMBPerSec   float64 `json:"write_mb_s"`
	TotalReadBytes  uint64  `json:"total_read_bytes"`
	TotalWriteBytes uint64  `json:"total_write_bytes"`
	PercentIO       float64 `json:"percent_io"`
}

// IOSnapshotResult holds the outcome of a timed differential I/O snapshot.
type IOSnapshotResult struct {
	OS                   string             `json:"os"`
	IOTelemetrySupported bool               `json:"io_telemetry_supported"`
	SampleDurationMS     int64              `json:"sample_duration_ms"`
	TopIOProcesses       []ProcessIOSummary `json:"top_io_processes"`
	Note                 string             `json:"note,omitempty"`
}

// IsSupported reports whether the current platform implements native per-process I/O collection.
func IsSupported() bool {
	return collectorSupported
}

// TakeSnapshot collects differential process I/O over the given duration using the native collector.
func TakeSnapshot(ctx context.Context, duration time.Duration, topN int) IOSnapshotResult {
	return NewManager().Snapshot(ctx, duration, topN, IsSupported())
}

// Snapshot collects differential process I/O over the given duration using the Manager's collector.
// When supported is false, it returns cleanly without sleeping or failing.
func (m *Manager) Snapshot(ctx context.Context, duration time.Duration, topN int, supported bool) IOSnapshotResult {
	res := IOSnapshotResult{
		OS:                   runtime.GOOS,
		IOTelemetrySupported: supported,
		SampleDurationMS:     duration.Milliseconds(),
		TopIOProcesses:       []ProcessIOSummary{},
	}

	if !supported {
		res.SampleDurationMS = 0
		res.Note = "process I/O telemetry is not supported on this platform"
		return res
	}

	if duration <= 0 {
		duration = 1500 * time.Millisecond
		res.SampleDurationMS = duration.Milliseconds()
	}

	start := time.Now()
	m.Collect()

	timer := time.NewTimer(duration)
	select {
	case <-ctx.Done():
		timer.Stop()
	case <-timer.C:
	}

	procs := m.Collect()
	res.SampleDurationMS = time.Since(start).Milliseconds()

	if topN < 0 {
		topN = 20
	}
	if len(procs) > topN {
		procs = procs[:topN]
	}

	summaries := make([]ProcessIOSummary, 0, len(procs))
	for _, p := range procs {
		summaries = append(summaries, ProcessIOSummary{
			PID:             p.PID,
			Name:            p.Name,
			ReadBytesSec:    p.ReadBytesSec,
			WriteBytesSec:   p.WriteBytesSec,
			ReadMBPerSec:    round3(float64(p.ReadBytesSec) / bytesPerMiB),
			WriteMBPerSec:   round3(float64(p.WriteBytesSec) / bytesPerMiB),
			TotalReadBytes:  p.TotalReadBytes,
			TotalWriteBytes: p.TotalWriteBytes,
			PercentIO:       round2(p.PercentIO),
		})
	}
	res.TopIOProcesses = summaries
	return res
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
