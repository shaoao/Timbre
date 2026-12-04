//go:build darwin

package bridge

// setMacAppearance is intentionally a no-op in the native MyGo build: the
// appearance is applied by lobe-mygo's theme tokens from the current system
// or the application's own theme setting. Keeping this method preserves the
// original backend API without any cgo dependency.
func setMacAppearance(mode string) bool {
	return false
}
