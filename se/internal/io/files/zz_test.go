package files

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("ZZ_SLEEP") != "" {
		time.Sleep(6 * time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func (d disk) swapOld(tmp, full string) error {
	err := d.rename(tmp, full)
	if err == nil || !d.busy(err) {
		return err
	}
	put := func() error { return d.patient(func() error { return d.rename(tmp, full) }) }
	for i := range asideMax {
		aside := full + ".old"
		if i > 0 {
			aside += strconv.Itoa(i)
		}
		if d.rename(full, aside) == nil {
			if err = put(); err != nil {
				err = errors.Join(err, d.patient(func() error { return d.rename(aside, full) }))
			}
			return err
		}
	}
	return put()
}

func TestZZSwap(t *testing.T) {
	if os.Getenv("ZZ") == "" {
		t.Skip()
	}
	img, _ := os.ReadFile(os.Args[0])
	bad := map[string]int{}
	for i := range 160 {
		dir := t.TempDir()
		full := filepath.Join(dir, "p.exe")
		tail := fmt.Appendf(nil, "%d-%d", i, rand.Int63())
		if err := os.WriteFile(full, append(append([]byte{}, img...), tail...), 0o700); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(full)
		c.Env = append(os.Environ(), "ZZ_SLEEP=1")
		if err := c.Start(); err != nil {
			t.Log("DIAG start", err)
			continue
		}
		time.Sleep(time.Duration(rand.Intn(60)) * time.Millisecond)
		data := []byte("MZ-part-" + string(tail))
		if i%4 >= 2 {
			data = append(append([]byte{}, img...), append(tail, 'x')...)
		}
		tmp, err := tempFile(full, string(data), 0o700)
		if err != nil {
			t.Fatal(err)
		}
		var steps []string
		begin := time.Now()
		d := disk{func(a, b string) error {
			err := os.Rename(a, b)
			if err != nil {
				var le *os.LinkError
				why := err.Error()
				if errors.As(err, &le) {
					why = le.Err.Error()
				}
				steps = append(steps, fmt.Sprintf("%s>%s@%d:%.14s", strings.TrimPrefix(filepath.Ext(a), "."), strings.TrimPrefix(filepath.Ext(b), "."), time.Since(begin).Milliseconds(), why))
			}
			return err
		}, busy, time.Sleep}
		kind := "new"
		if i%2 == 0 {
			kind = "OLD"
			err = d.swapOld(tmp, full)
		} else {
			err = d.swap(tmp, full)
		}
		took := time.Since(begin)
		if err != nil {
			bad[kind]++
		}
		if err != nil || len(steps) > 1 {
			if len(steps) > 8 {
				steps = append(steps[:7], fmt.Sprint("... ", len(steps)), steps[len(steps)-1])
			}
			t.Log("DIAG", kind, "bytes", len(data), "took", took.Milliseconds(), "failed", err != nil, steps)
		}
		_ = c.Process.Kill()
		_ = c.Wait()
	}
	t.Log("DIAG failures of 80 each:", bad)
}
