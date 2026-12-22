package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

func TestDiagStart(t *testing.T) {
	for i := range 25 {
		tmp := t.TempDir()
		se := filepath.Join(tmp, "se.exe")
		at := time.Now()
		if out, err := exec.Command("go", "build", "-ldflags", fmt.Sprintf("-X main.zz=%d", time.Now().UnixNano()), "-o", se, "se/cmd/se").CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		built := time.Since(at)
		for n := range 2 { // a new file, and the same file again
			run := filepath.Join(tmp, "run"+fmt.Sprint(n))
			_ = os.MkdirAll(run, 0o700)
			diag := filepath.Join(tmp, "diag"+fmt.Sprint(n))
			m := hub.Real{Dir: run, Exe: se, Args: []string{"hub"}, Env: append(os.Environ(), hub.DirEnv+"="+run, "SE_DIAG="+diag),
				Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
			t0 := time.Now()
			err := m.Spawn()
			spawned := time.Since(t0)
			var st hub.Standing
			for time.Since(t0) < 30*time.Second {
				if st, err = m.Standing(); err == nil {
					break
				}
				time.Sleep(2 * time.Millisecond)
			}
			stands := time.Since(t0)
			b, _ := os.ReadFile(diag + "-hub")
			var made, first int64
			_, _ = fmt.Sscan(string(b), &made, &first)
			t.Logf("DIAG %d.%d built %s; spawn %s, process at %s, its init at %s, stands at %s %v", i, n, built.Round(time.Millisecond), spawned.Round(time.Millisecond),
				time.Unix(0, made).Sub(t0).Round(time.Millisecond), time.Unix(0, first).Sub(t0).Round(time.Millisecond), stands.Round(time.Millisecond), err)
			real.StopHub(st.Pid)
		}
	}
}
