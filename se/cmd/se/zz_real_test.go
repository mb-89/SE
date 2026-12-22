package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

func TestDiagStart(t *testing.T) {
	tmp := t.TempDir()
	first := filepath.Join(tmp, "first.exe")
	if out, err := exec.Command("go", "build", "-o", first, "se/cmd/se").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	b, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, busy := range []bool{true} {
		stop := make(chan struct{})
		if busy { // the disk writes, and compilers work
			for w := range 6 {
				go func() {
					for i := 0; ; i++ {
						select {
						case <-stop:
							return
						default:
						}
						p := filepath.Join(tmp, fmt.Sprint("fill", w, i%4))
						_ = os.WriteFile(p, append(slices.Clone(b), byte(i)), 0o600)
						_ = exec.Command("go", "build", "-a", "-o", p+".exe", "se/internal/msg").Run()
					}
				}()
			}
		}
		var made, inside, direct, ended []time.Duration
		for i := range 140 {
			d := filepath.Join(tmp, fmt.Sprint(busy, i))
			_ = os.MkdirAll(d, 0o700)
			se := filepath.Join(d, "se.exe")
			if err := os.WriteFile(se, fmt.Append(slices.Clone(b), time.Now().UnixNano()), 0o700); err != nil {
				t.Fatal(err)
			}
			if false { // as Successor starts one
				c := exec.Command(se, "id", "--help")
				t0 := time.Now()
				err := c.Start()
				x := time.Since(t0)
				direct = append(direct, x)
				_ = c.Wait()
				if x > time.Second || err != nil {
					t.Logf("DIAG slow busy=%v %d: direct start %s, ended at %s %v", busy, i, x, time.Since(t0), err)
				}
				continue
			}
			diag := filepath.Join(d, "diag")
			m := hub.Real{Dir: d, Exe: se, Args: []string{"hub"}, Env: append(os.Environ(), hub.DirEnv+"="+d, "SE_DIAG="+diag),
				Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
			t0 := time.Now()
			starter := exec.Command("cmd.exe", "/d", "/c", "start", "", "/b", se, "hub")
			starter.Dir, starter.Env = os.TempDir(), m.Env
			_ = starter.Start()
			gone := make(chan time.Duration, 1)
			go func() { _ = starter.Wait(); gone <- time.Since(t0) }()
			var st hub.Standing
			for time.Since(t0) < 30*time.Second {
				if st, err = m.Standing(); err == nil {
					break
				}
				time.Sleep(2 * time.Millisecond)
			}
			stands := time.Since(t0)
			x, _ := os.ReadFile(diag + "-hub")
			var a, f int64
			_, _ = fmt.Sscan(string(x), &a, &f)
			at, in, over := time.Unix(0, a).Sub(t0), stands-time.Unix(0, a).Sub(t0), <-gone
			made, inside, ended = append(made, at), append(inside, in), append(ended, over)
			if stands > 700*time.Millisecond || err != nil {
				line := ""
				y, _ := os.ReadFile(diag + "-stages")
				last := a
				for _, l := range strings.Split(strings.TrimSpace(string(y)), "\n") {
					var name string
					var at int64
					_, _ = fmt.Sscan(l, &name, &at)
					line += fmt.Sprintf(" %s+%dms", name, (at-last)/1e6)
					last = at
				}
				t.Log("DIAG stages", line)
				t.Logf("DIAG slow busy=%v %d: process at %s, starter ended at %s, init %s, stands at %s %v", busy, i, at, over, time.Unix(0, f).Sub(t0), stands, err)
			}
			real.StopHub(st.Pid)
		}
		close(stop)
		for _, x := range []struct {
			name string
			d    []time.Duration
		}{{"process made", made}, {"starter ended", ended}, {"process to standing", inside}} {
			slices.Sort(x.d)
			n := len(x.d)
			t.Logf("DIAG busy=%v %s: min %s median %s p90 %s max %s", busy, x.name, x.d[0], x.d[n/2], x.d[n*9/10], x.d[n-1])
		}
	}
}
