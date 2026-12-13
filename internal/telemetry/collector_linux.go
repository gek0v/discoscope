//go:build linux

package telemetry

import (
	"bufio"
	"bytes"
	"os"
	"strconv"
	"strings"
	"time"
)

const collectorSupported = true

// getRawProcessIO collects IO metrics from /proc/[pid]/io on Linux.
func getRawProcessIO() ([]RawProcessIO, error) {
	now := time.Now()

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	var results []RawProcessIO

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pidInt, err := strconv.ParseUint(entry.Name(), 10, 32)
		if err != nil {
			// Not a numeric PID directory
			continue
		}
		pid := uint32(pidInt)

		// Read process name from /proc/[pid]/comm
		commBytes, err := os.ReadFile("/proc/" + entry.Name() + "/comm")
		name := ""
		if err == nil {
			name = strings.TrimSpace(string(commBytes))
		}
		if name == "" {
			name = entry.Name()
		}

		// Read /proc/[pid]/io
		ioData, err := os.ReadFile("/proc/" + entry.Name() + "/io")
		if err != nil {
			// Permissions or process exited
			continue
		}

		var readBytes, writeBytes uint64
		scanner := bufio.NewScanner(bytes.NewReader(ioData))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "read_bytes:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					readBytes, _ = strconv.ParseUint(fields[1], 10, 64)
				}
			} else if strings.HasPrefix(line, "write_bytes:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					writeBytes, _ = strconv.ParseUint(fields[1], 10, 64)
				}
			}
		}

		results = append(results, RawProcessIO{
			PID:        pid,
			Name:       name,
			ReadBytes:  readBytes,
			WriteBytes: writeBytes,
			SampleTime: now,
		})
	}

	return results, nil
}
