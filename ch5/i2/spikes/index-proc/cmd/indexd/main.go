// indexd is the index as its own process. It listens on a unix socket at once, builds the index in the
// background, and answers length-prefixed JSON (4 bytes big endian, then ix.Request). A query that comes before
// the build ends waits for it.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"flag"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"

	"indexproc/ix"
)

func main() {
	sock := flag.String("sock", "", "unix socket")
	root := flag.String("root", "", "workspace")
	snap := flag.String("snap", "", "saved index: load it at start when it is there")
	workers := flag.Int("workers", 4, "build workers")
	flag.Parse()
	os.Remove(*sock)
	l, err := net.Listen("unix", *sock)
	if err != nil {
		panic(err)
	}
	ready := make(chan struct{})
	var x *ix.Index
	go func() {
		if b, err := os.ReadFile(*snap); *snap != "" && err == nil {
			var es []ix.Entry
			if json.Unmarshal(b, &es) == nil {
				x = ix.FromEntries(es, *workers)
				close(ready)
				return
			}
		}
		fs, err := ix.ReadTree(*root)
		if err != nil {
			panic(err)
		}
		x = ix.Build(fs, *workers)
		close(ready)
	}()
	read := func(p string) ([]byte, error) { return os.ReadFile(filepath.Join(*root, p)) }
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			r := bufio.NewReader(c)
			var hdr [4]byte
			for {
				if _, err := io.ReadFull(r, hdr[:]); err != nil {
					return
				}
				in := make([]byte, binary.BigEndian.Uint32(hdr[:]))
				if _, err := io.ReadFull(r, in); err != nil {
					return
				}
				var out []byte
				switch {
				case string(in) == `{"op":"mem"}`:
					out = []byte(rss())
				case string(in) == `{"op":"save"}`:
					<-ready
					b, _ := json.Marshal(x.All())
					os.WriteFile(*snap, b, 0o644)
					out = []byte(`{}`)
				default:
					<-ready
					out = ix.Handle(x, in, read)
				}
				binary.BigEndian.PutUint32(hdr[:], uint32(len(out)))
				c.Write(append(hdr[:], out...))
			}
		}(c)
	}
}

func rss() string {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS:") {
			return strings.TrimSpace(strings.TrimPrefix(l, "VmRSS:"))
		}
	}
	return "?"
}
