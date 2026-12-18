//go:build !windows

package files

// long gives p as it is: only Windows has short 8.3 names (CI1.5).
func long(p string) string { return p }
