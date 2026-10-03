package telemetry

import "time"

// ProcessIO represents calculated I/O metrics for a process over a differential sampling window.
type ProcessIO struct {
	PID             uint32   `json:"pid"`
	Name            string   `json:"name"`
	ReadBytesSec    int64    `json:"read_bytes_sec"`
	WriteBytesSec   int64    `json:"write_bytes_sec"`
	TotalReadBytes  uint64   `json:"total_read_bytes"`
	TotalWriteBytes uint64   `json:"total_write_bytes"`
	PercentIO       float64  `json:"percent_io"`
	ProcessCount    int      `json:"process_count,omitempty"`
	PIDs            []uint32 `json:"pids,omitempty"`
}

// RawProcessIO represents raw low-level counter samples collected directly from OS APIs.
type RawProcessIO struct {
	PID        uint32
	Name       string
	ReadBytes  uint64
	WriteBytes uint64
	SampleTime time.Time
}
