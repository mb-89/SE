// Command bench runs the door spike: for each kind it starts the server, then measures start time, round trips
// of a long-lived client, short-lived clients like se-hook, events to a subscriber, and the server's memory.
// Usage: bench BIN_DIR [kinds...]
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	bin := os.Args[1]
	kinds := os.Args[2:]
	if len(kinds) == 0 {
		kinds = []string{"nats", "unix", "http"}
	}
	for _, k := range kinds {
		run(bin, k)
	}
}

func run(bin, kind string) {
	dir, _ := os.MkdirTemp("", "door-"+kind)
	defer os.RemoveAll(dir)
	start := time.Now()
	srv := exec.Command(filepath.Join(bin, "server-all"), "-kind", kind, "-dir", dir)
	srv.Stderr = os.Stderr
	if err := srv.Start(); err != nil {
		panic(err)
	}
	defer srv.Process.Kill()
	for {
		if _, err := os.Stat(filepath.Join(dir, "door.json")); err == nil {
			break
		}
		time.Sleep(100 * time.Microsecond)
	}
	ready := time.Since(start)
	cli := filepath.Join(bin, "client-"+kind)
	out := func(args ...string) string {
		c := exec.Command(cli, args...)
		c.Env = append(os.Environ(), "DOOR_DIR="+dir, "GOMAXPROCS=")
		c.Stderr = os.Stderr
		b, err := c.Output()
		if err != nil {
			panic(fmt.Sprint(kind, args, err))
		}
		return strings.TrimSpace(string(b))
	}
	fmt.Printf("== %s\n", kind)
	fmt.Printf("server ready (exec to standing file): %.2f ms\n", ms(ready))
	for i := 0; i < 3; i++ {
		fmt.Printf("loop 10000 x 2 KB  p50 p99 max µs: %s\n", out("loop", "10000", "2048"))
	}
	fmt.Printf("loop 2000 x 64 KB  p50 p99 max µs: %s\n", out("loop", "2000", "65536"))
	// short-lived clients, one after the other
	var wall, conn, first []float64
	for i := 0; i < 300; i++ {
		s := time.Now()
		f := strings.Fields(out("once", "2048"))
		wall = append(wall, ms(time.Since(s)))
		c, _ := strconv.ParseFloat(f[0], 64)
		a, _ := strconv.ParseFloat(f[1], 64)
		conn = append(conn, c/1000)
		first = append(first, (c+a)/1000)
	}
	fmt.Printf("short-lived x300: in-process connect   p50 p99 ms: %s\n", pct(conn))
	fmt.Printf("short-lived x300: start to 1st answer  p50 p99 ms: %s\n", pct(first))
	fmt.Printf("short-lived x300: exec to exit (wall)  p50 p99 ms: %s\n", pct(wall))
	fmt.Printf("events 2000 to one subscriber p50 p99 max µs: %s\n", out("sub", "2000"))
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", srv.Process.Pid)); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "VmRSS") || strings.HasPrefix(l, "Threads") {
				fmt.Println("server", strings.Join(strings.Fields(l), " "))
			}
		}
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func pct(v []float64) string {
	sort.Float64s(v)
	return fmt.Sprintf("%.2f %.2f", v[len(v)/2], v[int(0.99*float64(len(v)-1))])
}
