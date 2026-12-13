//go:build darwin

package telemetry

const collectorSupported = false

// getRawProcessIO is a safe fallback stub for macOS.
func getRawProcessIO() ([]RawProcessIO, error) {
	return []RawProcessIO{}, nil
}
