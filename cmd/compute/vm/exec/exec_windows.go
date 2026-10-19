//go:build windows

package exec

// handleResize is a no-op on Windows; console resize handling is not implemented here.
func handleResize(_ *Terminal) {
	// Intentionally left empty — no resize events available on Windows
}
