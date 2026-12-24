package wholefile

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// onlyMe gives a new file or folder an access list from its first moment on: only this user, the system and the
// administrators open it. It takes nothing from the folder above it, and a folder gives the list to each file in it.
func onlyMe() (*windows.SecurityAttributes, error) {
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	const all = "(A;OICI;FA;;;"
	sd, err := windows.SecurityDescriptorFromString("D:P" + all + me.User.Sid.String() + ")" + all + "SY)" + all + "BA)")
	if err != nil {
		return nil, err
	}
	sa := &windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	return sa, nil
}

// PrivateFolder makes the folder dir, which only this user opens (onlyMe), unless it is there. So another user puts no
// file of their own there, wherever SE_HUB_DIR leads. The list of a folder that is there is the person's: it stays, and
// each private file in it has its own (createTemp).
func PrivateFolder(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	sa, err := onlyMe()
	if err != nil {
		return err
	}
	if err := windows.CreateDirectory(name, sa); err != nil && !errors.Is(err, fs.ErrExist) {
		return &os.PathError{Op: "mkdir", Path: dir, Err: err}
	}
	return nil
}

// createTemp is os.CreateTemp. Only this user opens a private file (onlyMe), and so the file that it takes the place of.
func createTemp(dir, pattern string, private bool) (*os.File, error) {
	if !private {
		return os.CreateTemp(dir, pattern)
	}
	sa, err := onlyMe()
	if err != nil {
		return nil, err
	}
	for {
		full := filepath.Join(dir, strings.Replace(pattern, "*", strconv.FormatUint(uint64(rand.Uint32()), 10), 1))
		name, err := windows.UTF16PtrFromString(full)
		if err != nil {
			return nil, err
		}
		h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, sa, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			return os.NewFile(uintptr(h), full), nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, &os.PathError{Op: "open", Path: full, Err: err}
		}
	}
}
