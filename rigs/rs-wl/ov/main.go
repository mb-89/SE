package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// stdin: from to new|main|del
func main() {
	mem := files.NewMemory()
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		f := strings.Fields(in.Text())
		vc := vcs.In(mem, os.Args[1])
		owned := resolve.BuiltinTable()
		vc.Local = owned.Local
		x := sio.IO{Files: files.Real{Root: vc.Dir, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local}, Clock: clock.Real{}, Memory: mem},
			VCS: vc, Harness: harness.NewReal(vc.Dir, map[string]string{}), Clock: clock.Real{}, Env: map[string]string{}, Dir: vc.Dir}
		at := time.Now()
		var fs []checks.Finding
		var err error
		left := 0
		if f[2] == "del" {
			to := f[1]
			if to == "-" {
				to = ""
			}
			fs, err = checks.LostByDeletion(x, f[0], to)
		} else {
			fs, left, err = checks.Lost(x, checks.Span{Remote: "origin", From: f[0], To: f[1], New: f[2] == "new"})
		}
		e := ""
		if err != nil {
			e = err.Error()
		}
		b, _ := json.Marshal(map[string]any{"from": f[0], "to": f[1], "ms": time.Since(at).Milliseconds(), "err": e, "left": left, "found": fs})
		fmt.Println(string(b))
	}
}
