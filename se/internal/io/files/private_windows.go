package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// privateFolder makes the folder dir, which only this user, the system and the administrators open, unless it is there.
// It has its access list from its first moment on, takes nothing from the folder above it, and gives the list to each file
// in it. So another user reads no token there and puts no file of their own there, wherever SE_HUB_DIR leads.
func privateFolder(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	const all = "(A;OICI;FA;;;"
	sd, err := windows.SecurityDescriptorFromString("D:P" + all + me.User.Sid.String() + ")" + all + "SY)" + all + "BA)")
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	if err := windows.CreateDirectory(name, &sa); err != nil && !errors.Is(err, fs.ErrExist) {
		return &os.PathError{Op: "mkdir", Path: dir, Err: err}
	}
	return nil
}
