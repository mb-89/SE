//go:build !windows

package wholefile

import "os"

// readShared reads the file at full.
func readShared(full string) ([]byte, error) { return os.ReadFile(full) }

// busy says whether err says that another program holds the file. No system but Windows refuses for that.
func busy(error) bool { return false }

// PrivateFolder makes the folder dir, which only this user opens, unless it is there.
func PrivateFolder(dir string) error { return os.MkdirAll(dir, 0o700) }

// createTemp is os.CreateTemp, which makes each file private; the mode of a file that is not comes later.
func createTemp(dir, pattern string, _ bool) (*os.File, error) { return os.CreateTemp(dir, pattern) }
