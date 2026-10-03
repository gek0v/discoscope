//go:build !windows && !linux && !darwin

package telemetry

// getRawProcessIO is a safe fallback stub for unsupported platforms.
func getRawProcessIO() ([]RawProcessIO, error) {
	return []RawProcessIO{}, nil
}
