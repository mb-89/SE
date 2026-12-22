//go:build !windows

package files

import "os"

// readShared reads the file at full.
func readShared(full string) ([]byte, error) { return os.ReadFile(full) }

// busy says whether err says that another program holds the file. No system but Windows refuses for that.
func busy(error) bool { return false }

// privateFolder makes the folder dir, which only this user opens, unless it is there.
func privateFolder(dir string) error { return os.MkdirAll(dir, 0o700) }
