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
	crand "crypto/rand"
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
	"syscall"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

var bin = flag.String("bin", "bin", "folder with mod2")
var parts = flag.String("parts", "1,2,3,4,5,6,7,8,9", "parts to run")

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
	claimFor    map[string]string            // account -> resource its module process claims at start
	capMode     bool
	caps        map[string]string // capability -> workspace, alive while its request is in work
	extra       []string          // module accounts that exist before a workspace uses them
	conns       []*nats.Conn
	claims      map[string]map[string]int // resource -> claimer (account/client id) -> count
	dropped     chan string               // claimers whose claims the hub dropped
}

func acct(mod, ver string) string { return "M_" + mod + "_" + ver }

func (h *hub) config() string {
	var b strings.Builder
	fmt.Fprintf(&b, "listen: 127.0.0.1:%d\nsystem_account: SYS\naccounts {\n  SYS { users [{user: sys, password: tok-sys}] }\n", h.port)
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
			if h.capMode {
				break // capability mode: no module account imports any process model
			}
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
	nc.Subscribe("pm."+ws+".>", func(m *nats.Msg) {
		var req struct{ Key, Val string }
		json.Unmarshal(m.Data, &req)
		key := req.Key
		// pm.<ws>.state.<module>.<op>: the module's state sidecar, in the hub's memory per workspace and module.
		if t := strings.Split(m.Subject, "."); len(t) == 5 && t[2] == "state" {
			key = "state/" + t[3] + "/" + req.Key
		}
		h.mu.Lock()
		switch {
		case strings.HasSuffix(m.Subject, ".put"):
			h.pm[ws][key] = req.Val
		case strings.HasSuffix(m.Subject, ".del"):
			delete(h.pm[ws], key)
		}
		v, ok := h.pm[ws][key]
		h.mu.Unlock()
		out, _ := json.Marshal(map[string]any{"ws": ws, "key": req.Key, "val": v, "provided": ok})
		m.Respond(out)
	})
	nc.Flush()
}

// serveClaims lets the processes of one account claim and release resources.
// The claimer is the account and the client id of its connection.
func (h *hub) serveClaims(account string) {
	nc, err := nats.Connect(h.url(), nats.UserInfo(account, "tok-"+account))
	must(err)
	h.conns = append(h.conns, nc)
	nc.Subscribe("hub.*", func(m *nats.Msg) {
		var req struct {
			Res string
			CID uint64
		}
		json.Unmarshal(m.Data, &req)
		who := fmt.Sprintf("%s/%d", account, req.CID)
		h.mu.Lock()
		c := h.claims[req.Res]
		switch m.Subject {
		case "hub.claim":
			if c == nil {
				c = map[string]int{}
				h.claims[req.Res] = c
			}
			c[who]++
		case "hub.release":
			if c[who] > 0 {
				c[who]--
				if c[who] == 0 {
					delete(c, who)
				}
			}
		}
		n := 0
		for _, k := range h.claims[req.Res] {
			n += k
		}
		h.mu.Unlock()
		m.Respond([]byte(strconv.Itoa(n)))
	})
	nc.Flush()
}

// watchClaimers drops every claim of a connection that closes (system account events).
func (h *hub) watchClaimers() {
	nc, err := nats.Connect(h.url(), nats.UserInfo("sys", "tok-sys"))
	must(err)
	h.conns = append(h.conns, nc)
	nc.Subscribe("$SYS.ACCOUNT.*.DISCONNECT", func(m *nats.Msg) {
		var ev struct {
			Client struct {
				ID  uint64 `json:"id"`
				Acc string `json:"acc"`
			} `json:"client"`
		}
		json.Unmarshal(m.Data, &ev)
		who := fmt.Sprintf("%s/%d", ev.Client.Acc, ev.Client.ID)
		h.mu.Lock()
		hit := false
		for _, c := range h.claims {
			if c[who] > 0 {
				delete(c, who)
				hit = true
			}
		}
		h.mu.Unlock()
		if hit {
			select {
			case h.dropped <- who:
			default:
			}
		}
	})
	nc.Flush()
}

func (h *hub) count(res string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, k := range h.claims[res] {
		n += k
	}
	return n
}

// spawn starts a module version (or an index process with role "index"
// in a workspace account) and waits until it answers.
func (h *hub) spawn(account, mod, ver string, idleMS int) (*exec.Cmd, time.Duration) {
	t := time.Now()
	cmd := exec.Command(h.modBin)
	cmd.Env = append(os.Environ(), "SE_CLAIM="+h.claimFor[account], "SE_URL="+h.url(), "SE_USER="+account, "SE_PASS=tok-"+account, "SE_MODULE="+mod, "SE_VERSION="+ver,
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

	for i, f := range []func(string, string){part1, part2, part3, part4, part5, part6, part7, part8, part9} {
		if strings.Contains(","+*parts+",", ","+strconv.Itoa(i+1)+",") {
			f(dir, abs)
		}
	}
}

func newHub(dir, abs string, ws []string, use map[string]map[string]string) *hub {
	h := &hub{dir: dir, modBin: filepath.Join(abs, "mod2"), ws: ws, use: use, pm: map[string]map[string]string{}, procs: map[string]*exec.Cmd{},
		claims: map[string]map[string]int{}, dropped: make(chan string, 16), claimFor: map[string]string{}}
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
	h.watchClaimers()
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
			mods := append(append([]string{}, elements...), "index") // one index per machine, a module like the others
			for _, ws := range k.ws {
				use[ws] = map[string]string{}
				for _, m := range mods {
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
				for _, m := range mods {
					a := acct(m, use[ws][m])
					if !started[a] {
						h.spawn(a, m, use[ws][m], idleMS)
						started[a] = true
					}
				}
			}
			hot := []string{"process", "checks", "items", "index"} // asked during a session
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
				label = "idle stop after 300 ms, 4 modules in use (process, checks, items, index)"
			}
			fmt.Printf("%s, %s: %d module processes (the index one of them) plus the hub; their RSS %.1f MB; hub (this bench) RSS %.1f MB\n",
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

// Part 6: the state sidecar. A module keeps private state in the hub's memory per
// workspace and module; it survives a swap; the no-state check tells the two apart.
func part6(dir, abs string) {
	fmt.Println("\n## Part 6: state sidecar per workspace and module")
	use := map[string]map[string]string{"ws1": {"log": "1"}, "ws2": {"log": "1"}}
	h := newHub(dir, abs, []string{"ws1", "ws2"}, use)
	defer h.stop()
	cmd, _ := h.spawn(acct("log", "1"), "log", "1", 0)
	c1, c2 := client(h, "ws1"), client(h, "ws2")
	ask(c1, "se.log.sput", map[string]string{"key": "seen", "val": "ws1-state"})
	fmt.Println("ws1 sget via v1:", show(ask(c1, "se.log.sget", map[string]string{"key": "seen"})["pm"]))
	fmt.Println("ws2 sget via v1 (its own sidecar):", show(ask(c2, "se.log.sget", map[string]string{"key": "seen"})["pm"]))
	// Swap ws1 to v2 as in part 4; the sidecar stays in the hub.
	h.extra = []string{acct("log", "1"), acct("log", "2")}
	h.reload()
	h.spawn(acct("log", "2"), "log", "2", 0)
	h.use["ws1"]["log"] = "2"
	h.reload()
	r := ask(c1, "se.log.sget", map[string]string{"key": "seen"})
	fmt.Println("ws1 sget via v2 after the swap:", r["v"], show(r["pm"]))
	// The round trip of one sidecar get and put, from the module's account (what the module pays).
	mc, err := nats.Connect(h.url(), nats.UserInfo(acct("log", "2"), "tok-"+acct("log", "2")))
	if _, err := mc0(h).Request("pm.ws1.state.log.get", []byte(`{"Key":"seen"}`), 200*time.Millisecond); err != nil {
		fmt.Println("v1 asks ws1's sidecar after ws1 moved to v2:", err)
	}
	must(err)
	for _, op := range []string{"get", "put"} {
		var d []time.Duration
		b, _ := json.Marshal(map[string]string{"key": "seen", "val": "x"})
		for i := 0; i < 10000; i++ {
			t := time.Now()
			_, err := mc.Request("pm.ws1.state.log."+op, b, time.Second)
			must(err)
			d = append(d, time.Since(t))
		}
		report("sidecar "+op+", module to hub and back", d)
	}
	mc.Close()
	// The no-state check: ask twice without a restart, and twice with a restart between; same second answer?
	check := func(op string) bool {
		reset := func() { ask(c2, "se.log.sdel", map[string]string{"key": "n"}) }
		reset()
		ask(c2, "se.log."+op, nil)
		a := show(ask(c2, "se.log."+op, nil)["n"])
		reset()
		h.procs[acct("log", "1")+"/log"].Process.Kill()
		h.spawn(acct("log", "1"), "log", "1", 0)
		ask(c2, "se.log."+op, nil)
		h.procs[acct("log", "1")+"/log"].Process.Kill()
		h.spawn(acct("log", "1"), "log", "1", 0)
		b := show(ask(c2, "se.log."+op, nil)["n"])
		fmt.Printf("no-state check, op %s: without restart %s, with a restart between %s: %v\n", op, a, b, map[bool]string{true: "passes", false: "fails"}[a == b])
		return a == b
	}
	_ = cmd
	check("count")  // a counter in the module's own memory
	check("scount") // the same counter in the sidecar
	c1.Close()
	c2.Close()
}

// Part 7: claims die with their claimer; a swap keeps the count above zero.
func part7(dir, abs string) {
	fmt.Println("\n## Part 7: claims")
	var kill, term []time.Duration
	for rep := 0; rep < 10; rep++ {
		use := map[string]map[string]string{"ws1": {"vc": "1"}}
		h := newHub(dir, abs, []string{"ws1"}, use)
		a := acct("vc", "1")
		h.serveClaims(a)
		h.claimFor[a] = "git-reader:/repo"
		for _, sig := range []os.Signal{os.Kill, syscall.SIGTERM} {
			cmd, _ := h.spawn(a, "vc", "1", 0)
			for h.count("git-reader:/repo") != 1 {
				time.Sleep(100 * time.Microsecond)
			}
			t := time.Now()
			cmd.Process.Signal(sig)
			for h.count("git-reader:/repo") != 0 {
				time.Sleep(50 * time.Microsecond)
			}
			if sig == os.Kill {
				kill = append(kill, time.Since(t))
			} else {
				term = append(term, time.Since(t))
			}
		}
		h.stop()
	}
	report("claim dropped after SIGKILL of its process (hub sees the closed connection)", kill)
	report("claim dropped after SIGTERM (drain and exit)", term)

	// A workspace (an SE instance) claims a folder and goes away.
	use := map[string]map[string]string{"ws1": {"vc": "1"}}
	h := newHub(dir, abs, []string{"ws1"}, use)
	h.serveClaims("ws1")
	c := client(h, "ws1")
	cid, _ := c.GetClientID()
	b, _ := json.Marshal(map[string]any{"Res": "folder:/repo", "CID": cid})
	c.Request("hub.claim", b, time.Second)
	c2 := client(h, "ws1")
	cid2, _ := c2.GetClientID()
	b2, _ := json.Marshal(map[string]any{"Res": "folder:/repo", "CID": cid2})
	c2.Request("hub.claim", b2, time.Second)
	fmt.Println("two SE instances claim folder:/repo: count", h.count("folder:/repo"))
	c.Close()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("the first instance closes: count", h.count("folder:/repo"))
	c2.Request("hub.release", b2, time.Second)
	fmt.Println("the second releases: count", h.count("folder:/repo"))
	c2.Close()
	h.stop()

	// A swap: v2 claims before v1 drains; the count never reaches zero.
	var mins []int
	for rep := 0; rep < 10; rep++ {
		use := map[string]map[string]string{"ws1": {"vc": "1"}}
		h := newHub(dir, abs, []string{"ws1"}, use)
		a1, a2 := acct("vc", "1"), acct("vc", "2")
		h.extra = []string{a1, a2}
		h.reload()
		h.serveClaims(a1)
		h.serveClaims(a2)
		h.claimFor[a1], h.claimFor[a2] = "git-reader:/repo", "git-reader:/repo"
		old, _ := h.spawn(a1, "vc", "1", 0)
		for h.count("git-reader:/repo") != 1 {
			time.Sleep(100 * time.Microsecond)
		}
		min := 99
		stop := make(chan struct{})
		done := make(chan struct{})
		go func() {
			for {
				select {
				case <-stop:
					close(done)
					return
				default:
				}
				if n := h.count("git-reader:/repo"); n < min {
					min = n
				}
				time.Sleep(20 * time.Microsecond)
			}
		}()
		h.spawn(a2, "vc", "2", 0) // claims at start
		for h.count("git-reader:/repo") != 2 {
			time.Sleep(100 * time.Microsecond)
		}
		h.use["ws1"]["vc"] = "2"
		h.reload()
		old.Process.Signal(syscall.SIGTERM)
		for h.count("git-reader:/repo") != 1 {
			time.Sleep(100 * time.Microsecond)
		}
		close(stop)
		<-done
		mins = append(mins, min)
		h.stop()
	}
	fmt.Printf("swap with claims: lowest count seen during each of 10 swaps: %v\n", mins)
}

func mc0(h *hub) *nats.Conn {
	nc, err := nats.Connect(h.url(), nats.UserInfo(acct("log", "1"), "tok-"+acct("log", "1")))
	must(err)
	return nc
}

// Part 8: mechanical separation. (a) A capability per request: the hub sits in the path, gives the request a
// random capability bound to the workspace, accepts process model calls only with it, and revokes it when the
// answer passes. Module accounts import no process model. (b) Pure function: the hub pushes the inputs and
// writes the outputs; the module holds no handle at all.
func part8(dir, abs string) {
	fmt.Println("\n## Part 8: mechanical separation")
	use := map[string]map[string]string{"ws1": {"log": "1"}, "ws2": {"log": "1"}}
	h := &hub{capMode: true}
	*h = *newHubCap(dir, abs, []string{"ws1", "ws2"}, use)
	defer h.stop()
	a := acct("log", "1")
	h.spawn(a, "log", "1", 0)
	mc, err := nats.Connect(h.url(), nats.UserInfo(a, "tok-"+a)) // the hub's connection in the module account
	must(err)
	h.conns = append(h.conns, mc)
	mc.Subscribe("pm.cap.*", func(m *nats.Msg) {
		h.mu.Lock()
		ws, ok := h.caps[m.Header.Get("Se-Cap")]
		h.mu.Unlock()
		if !ok {
			m.Respond([]byte(`{"refused":"no valid capability: it was revoked or never given. Remedy: use the capability of the request in work"}`))
			return
		}
		var req struct{ Key, Val string }
		json.Unmarshal(m.Data, &req)
		h.mu.Lock()
		v, okv := h.pm[ws][req.Key]
		h.mu.Unlock()
		out, _ := json.Marshal(map[string]any{"ws": ws, "key": req.Key, "val": v, "provided": okv})
		m.Respond(out)
	})
	mc.Flush()
	for _, ws := range []string{"ws1", "ws2"} {
		ws := ws
		nc, err := nats.Connect(h.url(), nats.UserInfo(ws, "tok-"+ws))
		must(err)
		h.conns = append(h.conns, nc)
		nc.Subscribe("cap.log.*", func(m *nats.Msg) {
			b := make([]byte, 16)
			cryptoRand(b)
			tok := fmt.Sprintf("%x", b)
			h.mu.Lock()
			h.caps[tok] = ws
			h.mu.Unlock()
			q := nats.NewMsg("se.log." + m.Subject[len("cap.log."):])
			q.Header.Set("Se-Cap", tok)
			q.Data = m.Data
			r, err := mc.RequestMsg(q, 2*time.Second)
			h.mu.Lock()
			delete(h.caps, tok) // revoked when the answer passes
			h.mu.Unlock()
			if err != nil {
				m.Respond([]byte(`{"refused":"` + err.Error() + `"}`))
				return
			}
			m.Respond(r.Data)
		})
		nc.Subscribe("pure.log.*", func(m *nats.Msg) {
			var req struct{ Key string }
			json.Unmarshal(m.Data, &req)
			h.mu.Lock()
			in := h.pm[ws][req.Key]
			h.mu.Unlock()
			b, _ := json.Marshal(map[string]string{"In": in})
			r, err := mc.Request("se.log.pure", b, 2*time.Second)
			if err != nil {
				m.Respond([]byte(`{"refused":"` + err.Error() + `"}`))
				return
			}
			var out struct{ Out string }
			json.Unmarshal(r.Data, &out)
			h.mu.Lock()
			h.pm[ws][req.Key+"/out"] = out.Out
			h.mu.Unlock()
			m.Respond(r.Data)
		})
		nc.Flush()
	}
	h.pm["ws1"]["k"], h.pm["ws2"]["k"] = "ws1-value", "ws2-value"
	c1, c2 := client(h, "ws1"), client(h, "ws2")
	fmt.Println("ws1 capget k:", show(ask(c1, "cap.log.capget", map[string]string{"key": "k"})["pm"]))
	fmt.Println("ws2 capget k:", show(ask(c2, "cap.log.capget", map[string]string{"key": "k"})["pm"]))
	fmt.Println("ws2 asks; the module uses ws1's capability kept from the request before:", show(ask(c2, "cap.log.capstale", map[string]string{"key": "k"})))
	fmt.Println("the module asks ws2's process model by name (no import):", show(ask(c1, "cap.log.capcross", nil)["refused"]))
	fmt.Println("ws1 pure k:", show(ask(c1, "pure.log.pure", map[string]string{"key": "k"})), "written:", h.pm["ws1"]["k/out"])
	body := map[string]string{"key": "k"}
	for _, c := range []struct{ name, subj string }{
		{"capability: client, hub, module, hub (value), module, hub, client", "cap.log.capget"},
		{"pure function: client, hub (reads input), module, hub (writes output), client", "pure.log.pure"},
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
}

func newHubCap(dir, abs string, ws []string, use map[string]map[string]string) *hub {
	h := &hub{dir: dir, modBin: filepath.Join(abs, "mod2"), ws: ws, use: use, pm: map[string]map[string]string{}, procs: map[string]*exec.Cmd{},
		claims: map[string]map[string]int{}, dropped: make(chan string, 16), claimFor: map[string]string{}, capMode: true, caps: map[string]string{}}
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

// Part 9: no second copy. Each module version takes an OS lock on its own file before it connects. Starts that
// race (two hubs, or one hub twice) leave one copy; the lock dies with its process, so no stale lock is left.
func part9(dir, abs string) {
	fmt.Println("\n## Part 9: one copy per module version per machine")
	use := map[string]map[string]string{"ws1": {"log": "1"}}
	h := newHub(dir, abs, []string{"ws1"}, use)
	defer h.stop()
	a := acct("log", "1")
	lock := filepath.Join(dir, a+".lock")
	start := func() *exec.Cmd {
		cmd := exec.Command(h.modBin)
		cmd.Env = append(os.Environ(), "SE_LOCK="+lock, "SE_URL="+h.url(), "SE_USER="+a, "SE_PASS=tok-"+a, "SE_MODULE=log", "SE_VERSION=1")
		must(cmd.Start())
		return cmd
	}
	race := func() (alive int, refused int, holder *exec.Cmd) {
		var cmds []*exec.Cmd
		var wg sync.WaitGroup
		var mu sync.Mutex
		for i := 0; i < 10; i++ { // ten starts at once, as from two hubs that race
			wg.Add(1)
			go func() {
				defer wg.Done()
				c := start()
				mu.Lock()
				cmds = append(cmds, c)
				mu.Unlock()
			}()
		}
		wg.Wait()
		time.Sleep(300 * time.Millisecond)
		for _, c := range cmds {
			if rss(c.Process.Pid) > 0 {
				alive++
				holder = c
			} else {
				c.Wait()
				if c.ProcessState != nil && c.ProcessState.ExitCode() == 4 {
					refused++
				}
			}
		}
		return
	}
	var rec []time.Duration
	for rep := 0; rep < 10; rep++ {
		alive, refused, holder := race()
		if rep == 0 {
			fmt.Printf("10 starts at once: %d copy runs, %d refused by the lock\n", alive, refused)
		}
		if alive != 1 {
			fmt.Printf("round %d: %d copies alive\n", rep, alive)
		}
		// Crash the holder, then start one new copy at once: no stale lock stops it.
		t := time.Now()
		holder.Process.Kill()
		holder.Wait()
		c := start()
		nc := client(h, "ws1")
		_ = nc
		mc, _ := nats.Connect(h.url(), nats.UserInfo(a, "tok-"+a))
		for {
			if _, err := mc.Request("se.log.echo", nil, 50*time.Millisecond); err == nil {
				break
			}
		}
		rec = append(rec, time.Since(t))
		mc.Close()
		nc.Close()
		c.Process.Kill()
		c.Wait()
	}
	report("after a crash (SIGKILL) of the copy: kill to a new copy answering", rec)
	alive, refused, _ := race()
	fmt.Printf("last round: %d copy runs, %d refused\n", alive, refused)
}

func cryptoRand(b []byte) { crand.Read(b) }
