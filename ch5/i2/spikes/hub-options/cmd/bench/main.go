// Command bench measures option B of the hub decision: module processes per
// workspace on one NATS hub with accounts. Throw-away code.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

var bin = flag.String("bin", "bin", "folder with hub, mod and client")

func main() {
	flag.Parse()
	dir, _ := os.MkdirTemp("", "hubopts")
	defer os.RemoveAll(dir)
	stand := filepath.Join(dir, "hub.json")
	abs, _ := filepath.Abs(*bin)

	t0 := time.Now()
	hub := exec.Command(filepath.Join(abs, "hub"))
	hub.Env = append(os.Environ(), "HUB_WS=3", "HUB_MOD="+filepath.Join(abs, "mod"), "HUB_STAND="+stand)
	hub.Stderr = os.Stderr
	must(hub.Start())
	defer hub.Process.Kill()
	for {
		if b, _ := os.ReadFile(stand); len(b) > 0 {
			break
		}
		time.Sleep(100 * time.Microsecond)
	}
	fmt.Printf("hub ready (exec to standing file): %v\n", time.Since(t0).Round(10*time.Microsecond))
	url, _ := os.ReadFile(stand)
	conn := map[string]*nats.Conn{}
	for _, ws := range []string{"ws1", "ws2", "ws3"} {
		nc, err := nats.Connect(string(url), nats.UserInfo(ws, "tok-"+ws))
		must(err)
		conn[ws] = nc
	}
	nc := conn["ws1"]
	body := bytes.Repeat([]byte("x"), 2000)
	msg, _ := json.Marshal(map[string]any{"body": string(body)})

	// 1. Cold start of one module process through the hub, seen by a caller.
	var cold, startOnly []time.Duration
	for i := 0; i < 20; i++ {
		mod := fmt.Sprintf("cold%02d", i)
		t := time.Now()
		_, err := nc.Request("se."+mod+".get", msg, time.Second)
		if !errors.Is(err, nats.ErrNoResponders) {
			panic(err)
		}
		ts := time.Now()
		r, err := nc.Request("hub.start", []byte(mod), 6*time.Second)
		must(err)
		if string(r.Data) != "ok" {
			panic(string(r.Data))
		}
		startOnly = append(startOnly, time.Since(ts))
		_, err = nc.Request("se."+mod+".get", msg, time.Second)
		must(err)
		cold = append(cold, time.Since(t))
	}
	report("cold start through the hub, caller's view (no responders, hub.start, answer)", cold)
	report("  of which hub.start (exec, connect, subscribe, ready)", startOnly)
	stopall(conn)

	// 2. Round trips from a long-lived client: module process against an element in the hub.
	start(nc, "rt")
	for _, subj := range []string{"se.inhub.echo", "se.rt.get"} {
		var d []time.Duration
		for i := 0; i < 10000; i++ {
			t := time.Now()
			_, err := nc.Request(subj, msg, time.Second)
			must(err)
			d = append(d, time.Since(t))
		}
		report("2 KB round trip, long-lived client, "+subj, d)
	}
	stopall(conn)

	// 3. Memory of 12 module processes of one workspace.
	for i := 1; i <= 12; i++ {
		start(nc, fmt.Sprintf("m%02d", i))
	}
	for i := 1; i <= 12; i++ { // warm each once
		_, err := nc.Request(fmt.Sprintf("se.m%02d.get", i), msg, time.Second)
		must(err)
	}
	kids := children(hub.Process.Pid)
	var sum int
	var each []int
	for _, k := range kids {
		r := rss(k)
		sum += r
		each = append(each, r)
	}
	sort.Ints(each)
	fmt.Printf("12 module processes: %d processes, RSS sum %.1f MB, each %.1f to %.1f MB; hub RSS %.1f MB\n",
		len(kids), mb(sum), mb(each[0]), mb(each[len(each)-1]), mb(rss(hub.Process.Pid)))
	stopall(conn)

	// 4. Swap under load: overlap (new joins, old drains) and hard (kill, start).
	for _, mode := range []string{"overlap", "hard"} {
		var swapT, firstNew, gaps []time.Duration
		var fails []int
		for rep := 0; rep < 10; rep++ {
			start(nc, "sw")
			st, fn, gap, nfail := swap(nc, msg, "sw", mode, rep)
			swapT, firstNew, gaps = append(swapT, st), append(firstNew, fn), append(gaps, gap)
			fails = append(fails, nfail)
			stopall(conn)
		}
		report("swap "+mode+": hub.swap request to done", swapT)
		report("swap "+mode+": swap request to first answer of the new version", firstNew)
		report("swap "+mode+": longest gap between two answers (caller asks every 1 ms)", gaps)
		fmt.Printf("swap %s: failed requests per swap: %v\n", mode, fails)
	}

	// 5. Crash of one module: the others answer; the next ask restarts it.
	start(nc, "other")
	var rec []time.Duration
	for rep := 0; rep < 10; rep++ {
		start(nc, "cr")
		nc.Request("se.cr.crash", nil, 50*time.Millisecond)
		_, err := nc.Request("se.other.get", msg, time.Second)
		must(err)
		t := time.Now()
		for {
			_, err := nc.Request("se.cr.get", msg, time.Second)
			if err == nil {
				break
			}
			if errors.Is(err, nats.ErrNoResponders) {
				start(nc, "cr")
			}
		}
		rec = append(rec, time.Since(t))
	}
	report("crash of one module: next ask to answer (restart through the hub)", rec)
	fmt.Println("crash: the other module answered after each crash: yes")
	stopall(conn)

	// 6. Process count and memory: 3 workspaces, 5 SE instances each, all start at once.
	for _, m := range []int{5, 12} {
		var mods []string
		for i := 1; i <= m; i++ {
			mods = append(mods, fmt.Sprintf("e%02d", i))
		}
		t := time.Now()
		var wg sync.WaitGroup
		var clients []*exec.Cmd
		var mu sync.Mutex
		for _, ws := range []string{"ws1", "ws2", "ws3"} {
			for c := 0; c < 5; c++ {
				cmd := exec.Command(filepath.Join(abs, "client"))
				cmd.Env = append(os.Environ(), "HUB_STAND="+stand, "SE_USER="+ws, "SE_MODULES="+strings.Join(mods, " "))
				out, _ := cmd.StdoutPipe()
				stdin, _ := cmd.StdinPipe()
				_ = stdin
				must(cmd.Start())
				clients = append(clients, cmd)
				wg.Add(1)
				go func() {
					defer wg.Done()
					b := make([]byte, 64)
					n, _ := out.Read(b)
					if !strings.HasPrefix(string(b[:n]), "ok") {
						mu.Lock()
						fmt.Println("client failed:", string(b[:n]))
						mu.Unlock()
					}
				}()
			}
		}
		wg.Wait()
		all := time.Since(t)
		kids := children(hub.Process.Pid)
		sum := rss(hub.Process.Pid)
		for _, k := range kids {
			sum += rss(k)
		}
		fmt.Printf("3 workspaces x 5 SE instances x %d modules: module processes %d (expected %d, not %d); hub plus modules RSS %.1f MB; all 15 instances served in %v\n",
			m, len(kids), 3*m, 15*m, mb(sum), all.Round(time.Millisecond))
		for _, c := range clients {
			c.Process.Kill()
			c.Wait()
		}
		stopall(conn)
	}
}

func swap(nc *nats.Conn, msg []byte, mod, mode string, rep int) (swapT, firstNew, gap time.Duration, fails int) {
	stop := make(chan struct{})
	ver := strconv.Itoa(rep + 2)
	type ans struct {
		at  time.Time
		v   string
		err error
	}
	var log []ans
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tick := time.NewTicker(time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
			}
			r, err := nc.Request("se."+mod+".get", msg, 2*time.Second)
			a := ans{at: time.Now(), err: err}
			if err == nil {
				var v map[string]any
				json.Unmarshal(r.Data, &v)
				a.v, _ = v["v"].(string)
			}
			mu.Lock()
			log = append(log, a)
			mu.Unlock()
		}
	}()
	time.Sleep(50 * time.Millisecond)
	req, _ := json.Marshal(map[string]string{"Module": mod, "Version": ver, "Mode": mode})
	t := time.Now()
	r, err := nc.Request("hub.swap", req, 10*time.Second)
	must(err)
	if string(r.Data) != "ok" {
		panic(string(r.Data))
	}
	swapT = time.Since(t)
	time.Sleep(50 * time.Millisecond)
	close(stop)
	wg.Wait()
	last := time.Time{}
	for _, a := range log {
		if a.err != nil {
			fails++
			continue
		}
		if !last.IsZero() && a.at.Sub(last) > gap {
			gap = a.at.Sub(last)
		}
		last = a.at
		if a.v == ver && firstNew == 0 {
			firstNew = a.at.Sub(t)
		}
	}
	return
}

func start(nc *nats.Conn, mod string) {
	r, err := nc.Request("hub.start", []byte(mod), 6*time.Second)
	must(err)
	if string(r.Data) != "ok" {
		panic(string(r.Data))
	}
}

func stopall(conn map[string]*nats.Conn) {
	for _, c := range conn {
		_, err := c.Request("hub.stopall", nil, 10*time.Second)
		must(err)
	}
}

func children(pid int) []int {
	var out []int
	ds, _ := os.ReadDir("/proc")
	for _, d := range ds {
		p, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", p))
		if err != nil {
			continue
		}
		s := string(b)
		f := strings.Fields(s[strings.LastIndex(s, ")")+2:])
		if pp, _ := strconv.Atoi(f[1]); pp == pid && f[0] != "Z" {
			out = append(out, p)
		}
	}
	return out
}

func rss(pid int) int {
	b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS:") {
			n, _ := strconv.Atoi(strings.Fields(l)[1])
			return n
		}
	}
	return 0
}

func mb(kb int) float64 { return float64(kb) / 1024 }

func report(name string, d []time.Duration) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	p := func(q float64) time.Duration { return d[int(q*float64(len(d)-1))].Round(time.Microsecond) }
	fmt.Printf("%s: n %d, p50 %v, p99 %v, max %v\n", name, len(d), p(0.5), p(0.99), d[len(d)-1].Round(time.Microsecond))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
