package wholefile

import (
	"errors"
	"io"
	"os"
	"syscall"
)

// The errors of a file that another program holds: a rename over it, and an open of it.
const (
	accessDenied     = syscall.Errno(5)
	sharingViolation = syscall.Errno(32)
	lockViolation    = syscall.Errno(33)
)

// readShared reads the file at full and lets another program rename a new file over it, or remove it, at the same
// time: os.ReadFile does not. FILE_FLAG_BACKUP_SEMANTICS opens a folder too: its read then fails at once with an error
// of its own. Without the flag the open gives accessDenied, as for a held file, and ReadWhole waits for nothing.
func readShared(full string) ([]byte, error) {
	name, err := syscall.UTF16PtrFromString(full)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: full, Err: err}
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING,
		syscall.FILE_ATTRIBUTE_NORMAL|syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: full, Err: err}
	}
	f := os.NewFile(uintptr(h), full)
	defer f.Close()
	return io.ReadAll(f)
}

// busy says whether err says that another program holds the file. Windows also gives accessDenied for a file that this
// person may not read or write: the caller then waits for nothing, and gives the same error.
func busy(err error) bool {
	return errors.Is(err, sharingViolation) || errors.Is(err, accessDenied) || errors.Is(err, lockViolation)
}
