//go:build !windows

package files

import "os"

// readShared reads the file at full.
func readShared(full string) ([]byte, error) { return os.ReadFile(full) }

// busy says whether err says that another program holds the file. No system but Windows refuses for that.
func busy(error) bool { return false }
