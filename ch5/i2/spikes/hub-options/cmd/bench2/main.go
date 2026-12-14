// Command bench2 measures option B as the person reshaped it: one process per
// module version per machine, shared by every workspace that uses that version.
// Each workspace keeps its own NATS account; a module version has an account
// of its own that exports its service; each workspace imports it with
// "share: true". The hub (here: inside this bench) holds the process model of
// each workspace and serves it on pm.<workspace>.*; a module account imports
// only the process models of the workspaces assigned to it. A swap of one
// workspace rewrites the accounts and reloads the server. Throw-away code.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

var bin = flag.String("bin", "bin", "folder with mod2")

// The hub elements of iteration 2 (the integrator's list), each a module.
var elements = []string{"process", "checks", "learn", "workq", "vc", "items", "settings", "log", "help", "clock", "programs"}

type hub struct {
	dir, modBin string
	port        int
	s           *server.Server
	mu          sync.Mutex
	ws          []string
	use         map[string]map[string]string // workspace -> module -> version
	pm          map[string]map[string]string // workspace -> key -> value (the process model's values)
	procs       map[string]*exec.Cmd         // account name -> process
	extra       []string                     // module accounts that exist before a workspace uses them
	conns       []*nats.Conn
}

func acct(mod, ver string) string { return "M_" + mod + "_" + ver }

func (h *hub) config() string {
	var b strings.Builder
	fmt.Fprintf(&b, "listen: 127.0.0.1:%d\naccounts {\n", h.port)
	users := map[string][]string{} // module account -> workspaces
	for _, ws := range h.ws {
		fmt.Fprintf(&b, "  %s {\n    users [{user: %s, password: tok-%s}]\n    exports [{service: \"pm.%s.>\"}]\n    imports [\n", ws, ws, ws, ws)
		var mods []string
		for m := range h.use[ws] {
			mods = append(mods, m)
		}
		sort.Strings(mods)
		for _, m := range mods {
			a := acct(m, h.use[ws][m])
			users[a] = append(users[a], ws)
			fmt.Fprintf(&b, "      {service: {account: %s, subject: \"se.%s.>\"}, share: true}\n", a, m)
		}
		b.WriteString("    ]\n  }\n")
	}
	var accs []string
	for a := range users {
		accs = append(accs, a)
	}
	for _, a := range h.extra { // a new version gets its account before any workspace uses it
		if _, ok := users[a]; !ok {
			accs = append(accs, a)
		}
	}
	sort.Strings(accs)
	for _, a := range accs {
		mod := strings.Split(a, "_")[1]
		fmt.Fprintf(&b, "  %s {\n    users [{user: %s, password: tok-%s}]\n    exports [{service: \"se.%s.>\"}]\n    imports [\n", a, a, a, mod)
		for _, ws := range users[a] {
			fmt.Fprintf(&b, "      {service: {account: %s, subject: \"pm.%s.>\"}}\n", ws, ws)
		}
		b.WriteString("    ]\n  }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func (h *hub) opts() *server.Options {
	f := filepath.Join(h.dir, "hub.conf")
	must(os.WriteFile(f, []byte(h.config()), 0o600))
	o, err := server.ProcessConfigFile(f)
	must(err)
	o.NoSigs, o.NoLog = true, true
	return o
}

func (h *hub) reload() time.Duration {
	t := time.Now()
	must(h.s.ReloadOptions(h.opts()))
	return time.Since(t)
}

func (h *hub) url() string { return fmt.Sprintf("nats://127.0.0.1:%d", h.port) }

// serveProcessModels: the hub's own connection per workspace answers pm.<ws>.get and put.
func (h *hub) servePM(ws string) {
	nc, err := nats.Connect(h.url(), nats.UserInfo(ws, "tok-"+ws))
	must(err)
	h.conns = append(h.conns, nc)
	nc.Subscribe("pm."+ws+".*", func(m *nats.Msg) {
		var req struct{ Key, Val string }
		json.Unmarshal(m.Data, &req)
		h.mu.Lock()
		if strings.HasSuffix(m.Subject, ".put") {
			h.pm[ws][req.Key] = req.Val
		}
		v, ok := h.pm[ws][req.Key]
		h.mu.Unlock()
		out, _ := json.Marshal(map[string]any{"ws": ws, "key": req.Key, "val": v, "provided": ok})
		m.Respond(out)
	})
	nc.Flush()
}

// spawn starts a module version (or an index process with role "index"
// in a workspace account) and waits until it answers.
func (h *hub) spawn(account, mod, ver string, idleMS int) (*exec.Cmd, time.Duration) {
	t := time.Now()
	cmd := exec.Command(h.modBin)
	cmd.Env = append(os.Environ(), "SE_URL="+h.url(), "SE_USER="+account, "SE_PASS=tok-"+account, "SE_MODULE="+mod, "SE_VERSION="+ver,
		"SE_IDLE_MS="+strconv.Itoa(idleMS))
	cmd.Stderr = os.Stderr
	must(cmd.Start())
	go cmd.Wait()
	nc, err := nats.Connect(h.url(), nats.UserInfo(account, "tok-"+account))
	must(err)
	defer nc.Close()
	for {
		if _, err := nc.Request("se."+mod+".echo", nil, 100*time.Millisecond); err == nil {
			break
		}
		time.Sleep(200 * time.Microsecond)
	}
	h.procs[account+"/"+mod] = cmd
	return cmd, time.Since(t)
}

func main() {
	flag.Parse()
	abs, _ := filepath.Abs(*bin)
	dir, _ := os.MkdirTemp("", "hubopts2")
	defer os.RemoveAll(dir)

	part1(dir, abs)
	part2(dir, abs)
	part3(dir, abs)
	part4(dir, abs)
	part5(dir, abs)
}

func newHub(dir, abs string, ws []string, use map[string]map[string]string) *hub {
	h := &hub{dir: dir, modBin: filepath.Join(abs, "mod2"), ws: ws, use: use, pm: map[string]map[string]string{}, procs: map[string]*exec.Cmd{}}
	for _, w := range ws {
		h.pm[w] = map[string]string{}
	}
	h.port = -1
	o := h.opts()
	o.Port = -1
	s, err := server.NewServer(o)
	must(err)
	go s.Start()
	for !s.ReadyForConnections(time.Millisecond) {
	}
	h.s = s
	h.port = s.Addr().(*net.TCPAddr).Port
	for _, w := range ws {
		h.servePM(w)
	}
	return h
}

func (h *hub) stop() {
	for _, c := range h.procs {
		c.Process.Kill()
	}
	for _, c := range h.conns {
		c.Close()
	}
	h.s.Shutdown()
	time.Sleep(100 * time.Millisecond)
}

func client(h *hub, ws string) *nats.Conn {
	nc, err := nats.Connect(h.url(), nats.UserInfo(ws, "tok-"+ws))
	must(err)
	return nc
}

func ask(nc *nats.Conn, subj string, body any) map[string]any {
	b, _ := json.Marshal(body)
	r, err := nc.Request(subj, b, 2*time.Second)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	var out map[string]any
	json.Unmarshal(r.Data, &out)
	return out
}

func show(v any) string { b, _ := json.Marshal(v); return string(b) }

// Part 1: a shared module across accounts. Who asked, isolation, latency.
func part1(dir, abs string) {
	fmt.Println("## Part 1: one shared module process for two workspaces")
	use := map[string]map[string]string{"ws1": {"log": "1"}, "ws2": {"log": "1"}}
	h := newHub(dir, abs, []string{"ws1", "ws2", "ws3"}, use)
	defer h.stop()
	_, st := h.spawn(acct("log", "1"), "log", "1", 0)
	fmt.Printf("module process start to first answer: %v\n", st.Round(10*time.Microsecond))
	c1, c2, c3 := client(h, "ws1"), client(h, "ws2"), client(h, "ws3")

	fmt.Println("ws1 asks echo:", show(ask(c1, "se.log.echo", nil)))
	fmt.Println("ws2 asks echo:", show(ask(c2, "se.log.echo", nil)))
	fmt.Println("ws3 (does not import log) asks echo:", show(ask(c3, "se.log.echo", nil)))
	ask(c1, "se.log.put", map[string]string{"key": "k", "val": "ws1-value"})
	ask(c2, "se.log.put", map[string]string{"key": "k", "val": "ws2-value"})
	fmt.Println("ws1 get k:", show(ask(c1, "se.log.get", map[string]string{"key": "k"})))
	fmt.Println("ws2 get k:", show(ask(c2, "se.log.get", map[string]string{"key": "k"})))
	// Forged header: the client claims to be ws2.
	m := nats.NewMsg("se.log.get")
	m.Header.Set("Nats-Request-Info", `{"acc":"ws2"}`)
	m.Data = []byte(`{"key":"k"}`)
	r, err := c1.RequestMsg(m, 2*time.Second)
	if err == nil {
		fmt.Println("ws1 with a forged Nats-Request-Info header naming ws2, get k:", string(r.Data))
	}
	fmt.Println("ws1 asks the process model of ws2 directly:", show(ask(c1, "pm.ws2.get", map[string]string{"key": "k"})))
	fmt.Println("ws1 asks the module to read ws2 (a module bug on purpose):", show(ask(c1, "se.log.cross", map[string]string{"WS": "ws2", "Key": "k"})))
	fmt.Println("ws1 asks the module to read ws3 (not assigned to this version):", show(ask(c1, "se.log.cross", map[string]string{"WS": "ws3", "Key": "k"})))

	// Latency: shared module (service import), against a module process inside the workspace account.
	h.spawn("ws1", "own", "1", 0)
	body := map[string]string{"key": "k", "pad": string(bytes.Repeat([]byte("x"), 2000))}
	for _, c := range []struct{ name, subj string }{
		{"shared module through the import, echo 2 KB", "se.log.echo"},
		{"module process in the workspace account, echo 2 KB", "se.own.echo"},
		{"shared module through the import, read one value from the process model", "se.log.get"},
		{"module process in the workspace account, read one value from the process model", "se.own.get"},
	} {
		var d []time.Duration
		b, _ := json.Marshal(body)
		for i := 0; i < 10000; i++ {
			t := time.Now()
			_, err := c1.Request(c.subj, b, time.Second)
			must(err)
			d = append(d, time.Since(t))
		}
		report(c.name, d)
	}
	c1.Close()
	c2.Close()
	c3.Close()
}

// Part 2: the module keeps no state. Kill it between two asks: same answers.
func part2(dir, abs string) {
	fmt.Println("\n## Part 2: no state in the module")
	use := map[string]map[string]string{"ws1": {"log": "1"}, "ws2": {"log": "1"}}
	h := newHub(dir, abs, []string{"ws1", "ws2"}, use)
	defer h.stop()
	cmd, _ := h.spawn(acct("log", "1"), "log", "1", 0)
	c1, c2 := client(h, "ws1"), client(h, "ws2")
	ask(c1, "se.log.put", map[string]string{"key": "a", "val": "1"})
	ask(c2, "se.log.put", map[string]string{"key": "a", "val": "2"})
	before := []string{show(ask(c1, "se.log.get", map[string]string{"key": "a"})["pm"]), show(ask(c2, "se.log.get", map[string]string{"key": "a"})["pm"])}
	cmd.Process.Kill()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("after the kill, ws1 get a:", show(ask(c1, "se.log.get", map[string]string{"key": "a"})))
	h.spawn(acct("log", "1"), "log", "1", 0)
	after := []string{show(ask(c1, "se.log.get", map[string]string{"key": "a"})["pm"]), show(ask(c2, "se.log.get", map[string]string{"key": "a"})["pm"])}
	fmt.Println("before the restart:", before)
	fmt.Println("after the restart: ", after)
	fmt.Println("same answers:", before[0] == after[0] && before[1] == after[1])
}

// Part 3: process count and memory for the three cases of the person.
func part3(dir, abs string) {
	fmt.Println("\n## Part 3: processes and memory")
	type kase struct {
		name string
		ws   []string
		own  map[string][]string // workspace -> modules in its own (editable) version
	}
	for _, k := range []kase{
		{"1 workspace", []string{"ws1"}, nil},
		{"3 workspaces, same versions", []string{"ws1", "ws2", "ws3"}, nil},
		{"3 workspaces, ws3 editable with its own versions of 2 modules", []string{"ws1", "ws2", "ws3"}, map[string][]string{"ws3": {"items", "checks"}}},
	} {
		for _, idle := range []bool{false, true} {
			use := map[string]map[string]string{}
			for _, ws := range k.ws {
				use[ws] = map[string]string{}
				for _, m := range elements {
					use[ws][m] = "1"
				}
				for _, m := range k.own[ws] {
					use[ws][m] = "dev" + ws
				}
			}
			h := newHub(dir, abs, k.ws, use)
			idleMS := 0
			if idle {
				idleMS = 300
			}
			started := map[string]bool{}
			for _, ws := range k.ws {
				for _, m := range elements {
					a := acct(m, use[ws][m])
					if !started[a] {
						h.spawn(a, m, use[ws][m], idleMS)
						started[a] = true
					}
				}
				h.spawn(ws, "index", "1", 0) // the index: state, one per workspace
			}
			hot := []string{"process", "checks", "items", "log"} // asked during a session
			if idle {
				var cs []*nats.Conn
				for _, ws := range k.ws {
					cs = append(cs, client(h, ws))
				}
				end := time.Now().Add(1500 * time.Millisecond)
				for time.Now().Before(end) {
					for _, c := range cs {
						for _, m := range hot {
							c.Request("se."+m+".echo", nil, time.Second)
						}
					}
					time.Sleep(50 * time.Millisecond)
				}
				for _, c := range cs {
					c.Close()
				}
			}
			n, sum := 0, 0
			for _, c := range h.procs {
				if r := rss(c.Process.Pid); r > 0 {
					n++
					sum += r
				}
			}
			label := "no idle stop"
			if idle {
				label = "idle stop after 300 ms, 4 modules in use"
			}
			fmt.Printf("%s, %s: %d module and index processes plus the hub; their RSS %.1f MB; hub (this bench) RSS %.1f MB\n",
				k.name, label, n, mb(sum), mb(rss(os.Getpid())))
			h.stop()
		}
	}
}

// Part 4: swap per version. ws1 moves to log v2; ws2 stays on v1.
func part4(dir, abs string) {
	fmt.Println("\n## Part 4: swap per version")
	var moveT, reloadT, firstNew, addT []time.Duration
	var fail1, fail2, wrong2 []int
	for rep := 0; rep < 10; rep++ {
		use := map[string]map[string]string{"ws1": {"log": "1"}, "ws2": {"log": "1"}}
		h := newHub(dir, abs, []string{"ws1", "ws2"}, use)
		h.spawn(acct("log", "1"), "log", "1", 0)
		c1, c2 := client(h, "ws1"), client(h, "ws2")
		type ans struct {
			at  time.Time
			v   string
			err error
		}
		var mu sync.Mutex
		logs := map[string][]ans{}
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for ws, c := range map[string]*nats.Conn{"ws1": c1, "ws2": c2} {
			wg.Add(1)
			go func(ws string, c *nats.Conn) {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					case <-time.After(time.Millisecond):
					}
					r, err := c.Request("se.log.echo", nil, 2*time.Second)
					a := ans{at: time.Now(), err: err}
					if err == nil {
						var v map[string]any
						json.Unmarshal(r.Data, &v)
						a.v, _ = v["v"].(string)
					}
					mu.Lock()
					logs[ws] = append(logs[ws], a)
					mu.Unlock()
				}
			}(ws, c)
		}
		time.Sleep(50 * time.Millisecond)
		t := time.Now()
		h.extra = []string{acct("log", "1"), acct("log", "2")}
		addT = append(addT, h.reload())          // 1. the account of the new version
		h.spawn(acct("log", "2"), "log", "2", 0) // 2. start the new version
		h.mu.Lock()
		h.use["ws1"]["log"] = "2"
		h.mu.Unlock()
		reloadT = append(reloadT, h.reload())
		moveT = append(moveT, time.Since(t))
		time.Sleep(100 * time.Millisecond)
		close(stop)
		wg.Wait()
		var f1, f2, w2 int
		var fn time.Duration
		for _, a := range logs["ws1"] {
			if a.err != nil {
				f1++
			} else if a.v == "2" && fn == 0 {
				fn = a.at.Sub(t)
			}
		}
		for _, a := range logs["ws2"] {
			if a.err != nil {
				f2++
			} else if a.v != "1" {
				w2++
			}
		}
		firstNew, fail1, fail2, wrong2 = append(firstNew, fn), append(fail1, f1), append(fail2, f2), append(wrong2, w2)
		c1.Close()
		c2.Close()
		h.stop()
	}
	report("ws1 moves to v2: start v2 plus reload, to done", moveT)
	report("  of which the reload that adds the account of v2", addT)
	report("  of which the reload that moves ws1's import to v2", reloadT)
	report("ws1: swap start to first answer of v2", firstNew)
	fmt.Printf("ws1 failed requests per swap: %v\nws2 failed requests per swap: %v\nws2 answers not from v1: %v\n", fail1, fail2, wrong2)
}

func rss(pid int) int {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	if st := string(b); strings.Contains(st, "State:\tZ") {
		return 0
	}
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

var _ = errors.New

// Part 5: a module process ends when its hub ends (no orphan).
func part5(dir, abs string) {
	fmt.Println("\n## Part 5: the module ends with the hub")
	var d []time.Duration
	left := 0
	for rep := 0; rep < 10; rep++ {
		use := map[string]map[string]string{"ws1": {"log": "1"}}
		h := newHub(dir, abs, []string{"ws1"}, use)
		cmd, _ := h.spawn(acct("log", "1"), "log", "1", 0)
		pid := cmd.Process.Pid
		for _, c := range h.conns {
			c.Close()
		}
		t := time.Now()
		h.s.Shutdown()
		for rss(pid) > 0 && time.Since(t) < 2*time.Second {
			time.Sleep(100 * time.Microsecond)
		}
		if rss(pid) > 0 {
			left++
			cmd.Process.Kill()
		}
		d = append(d, time.Since(t))
	}
	report("hub shutdown to module process gone", d)
	fmt.Printf("module processes still alive after 2 s: %d of 10\n", left)
}
