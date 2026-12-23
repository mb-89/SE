package programs

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"strings"
)

// The build ID that the Go linker writes at the start of each program: it is of what the program is made of, so two builds
// of changed sources have two, and a copy has the one of its original. debug/buildinfo does not give it: what it gives is
// the same for two builds between two commits.

// idIn is how many bytes at the start of a program hold its build ID, as the go command has it.
const idIn = 32 << 10

// BuildID gives the build ID of the program file at path; "" when it has none, or when the file is not the one with the
// stamp any more.
func BuildID(path, stamp string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, idIn)
	n, _ := io.ReadFull(f, b)
	if StampOf(path) != stamp {
		return ""
	}
	return idOf(b[:n])
}

// BuildID gives the build ID of this program, whose stamp was stamp at its start.
func (p Process) BuildID(stamp string) string {
	if id := idOf(image(idIn)); id != "" {
		return id
	}
	exe, err := p.Exe()
	if err != nil {
		return ""
	}
	return BuildID(exe, stamp)
}

// idOf finds the build ID in the first bytes of a program: in a note of an ELF file, else before the code.
func idOf(b []byte) string {
	if _, rest, ok := bytes.Cut(b, []byte("\xff Go build ID: \"")); ok {
		if id, _, ok := bytes.Cut(rest, []byte("\"")); ok {
			return string(id)
		}
	}
	const size, kind = 4, 4 // the note has the name "Go\0\0" and the type 4
	for at := 0; ; at += size {
		i := bytes.Index(b[at:], []byte("Go\x00\x00"))
		if i < 0 {
			return ""
		}
		if at += i; at < 3*size {
			continue
		}
		head := b[at-3*size : at]
		n := int(binary.NativeEndian.Uint32(head[size:]))
		if binary.NativeEndian.Uint32(head) == size && binary.NativeEndian.Uint32(head[2*size:]) == kind && n < len(b)-at-size {
			return strings.TrimRight(string(b[at+size:at+size+n]), "\x00")
		}
	}
}
