//go:build !windows && !linux && !darwin

package telemetry

const collectorSupported = false

// getRawProcessIO is a safe fallback stub for unsupported platforms.
func getRawProcessIO() ([]RawProcessIO, error) {
	return []RawProcessIO{}, nil
}
