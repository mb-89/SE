package programs

import (
	"net"
	"os/exec"
	"syscall"
	"testing"
)

func TestDiagClosedSocket(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ln.(*net.TCPListener).File()
	t.Log("File", err)
	h := passOn(exec.Command("x"), f)
	ft, err := syscall.GetFileType(syscall.Handle(h))
	t.Log("raw open: type", ft, err)
	fi, err := f.Stat()
	t.Log("Stat open", fi, err)
	t.Log("Close 1:", f.Close())
	ft, err = syscall.GetFileType(syscall.Handle(h))
	t.Log("raw closed: type", ft, err)
	_, err = f.Stat()
	t.Log("Stat closed", err)
	t.Log("Close 2:", f.Close())
}
