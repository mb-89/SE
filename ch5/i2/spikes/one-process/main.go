// Command oneprocess measures one design of SE from the outside: the built se and se-hook of a folder, on a machine
// folder of its own (HOME, XDG_RUNTIME_DIR, XDG_CONFIG_HOME). It never touches the installed SE.
//
//	oneprocess -bin <folder> -name today -repo <a clone of the repository> -part speed|memory|check|swap|fault|two
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// box is the machine folder of one run.
type box struct {
	dir, bin string
	port     int
	env      []string
}

const token = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func newBox(src string) *box {
	dir, err := os.MkdirTemp("", "se-one-")
	must(err)
	b := &box{dir: dir, bin: filepath.Join(dir, "bin")}
	for _, d := range []string{"bin", "home", "run", "cfg/se", "tmp"} {
		must(os.MkdirAll(filepath.Join(dir, d), 0o700))
	}
	for _, p := range []string{"se", "se-hook"} {
		b.install(src, p)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	b.port = l.Addr().(*net.TCPAddr).Port
	l.Close()
	conf, _ := json.Marshal(map[string]any{"port": b.port, "token": token})
	must(os.WriteFile(filepath.Join(dir, "cfg/se/hook.json"), conf, 0o600))
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !strings.HasPrefix(k, "SE_") && k != "HOME" && !strings.HasPrefix(k, "XDG_") &&
			!strings.HasPrefix(k, "GH_") && !strings.HasPrefix(k, "GITHUB_") {
			b.env = append(b.env, kv)
		}
	}
	b.env = append(b.env, "HOME="+dir+"/home", "XDG_RUNTIME_DIR="+dir+"/run", "XDG_CONFIG_HOME="+dir+"/cfg", "TMPDIR="+dir+"/tmp")
	b.project("a")
	b.project("b")
	return b
}

// install puts the program p of the folder src in place, as an installer does: a new file, then a rename.
func (b *box) install(src, p string) {
	data, err := os.ReadFile(filepath.Join(src, p))
	must(err)
	at := filepath.Join(b.bin, p)
	must(os.WriteFile(at+".new", data, 0o755))
	must(os.Rename(at+".new", at))
}

// project makes the small SE project name, with the background checks off, so that they disturb no measurement.
func (b *box) project(name string) {
	d := filepath.Join(b.dir, name)
	must(os.MkdirAll(d, 0o700))
	yaml := "project:\n  name: " + name + "\ncomponents:\n  se:\n    config:\n      checks:\n        checks:\n          background: \"off\"\n"
	must(os.WriteFile(filepath.Join(d, "se.yaml"), []byte(yaml), 0o600))
	for _, a := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "start"}} {
		c := exec.Command("git", a...)
		c.Dir = d
		out, err := c.CombinedOutput()
		if err != nil {
			panic(string(out))
		}
	}
}

// se runs se in the project ws and gives its output and time.
func (b *box) se(ws string, args ...string) (string, time.Duration) {
	c := exec.Command(filepath.Join(b.bin, "se"), args...)
	c.Dir, c.Env = filepath.Join(b.dir, ws), b.env
	t := time.Now()
	out, _ := c.CombinedOutput()
	return string(out), time.Since(t)
}

// event is a PreToolUse of the shell line in the project ws.
func (b *box) event(ws, line string) []byte {
	e, _ := json.Marshal(map[string]any{"session_id": "s-" + ws, "cwd": filepath.Join(b.dir, ws),
		"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": map[string]any{"command": line}})
	return e
}

const push = "git push --force origin main" // the guard denies it: a deny is an answer, {} is a silent pass

// hook posts the event as the harness does and says whether the guard answered.
func (b *box) hook(c *http.Client, event []byte) error {
	r, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(b.port)+"/hook/claude", bytes.NewReader(event))
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")
	res, err := c.Do(r)
	if err != nil {
		var op *net.OpError
		if errors.As(err, &op) && op.Op == "dial" {
			return errors.New("refused")
		}
		if os.IsTimeout(err) {
			return errors.New("timeout")
		}
		return errors.New("cut")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return errors.New("cut")
	}
	if !bytes.Contains(body, []byte(`"deny"`)) {
		return errors.New("passed with no check")
	}
	return nil
}

func client(keep bool) *http.Client {
	return &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: !keep}}
}

// residents gives the pids of the resident processes of this box: se hub, and today se modules.
func (b *box) residents() []int {
	var out []int
	ps, _ := os.ReadDir("/proc")
	for _, p := range ps {
		pid, err := strconv.Atoi(p.Name())
		if err != nil {
			continue
		}
		cmd, _ := os.ReadFile("/proc/" + p.Name() + "/cmdline")
		w := strings.Split(string(cmd), "\x00")
		if len(w) > 1 && strings.HasPrefix(w[0], b.bin) && (w[1] == "hub" || w[1] == "modules") {
			out = append(out, pid)
		}
	}
	return out
}

func (b *box) kill() {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		ps := b.residents()
		if len(ps) == 0 {
			break
		}
		for _, p := range ps {
			_ = syscall.Kill(p, syscall.SIGKILL)
		}
	}
	os.RemoveAll(filepath.Join(b.dir, "run"))
	must(os.MkdirAll(filepath.Join(b.dir, "run"), 0o700))
}

func (b *box) close() { b.kill(); os.RemoveAll(b.dir) }

// field gives the number of kB of the field in the file of /proc.
func field(pid int, file, name string) float64 {
	data, _ := os.ReadFile(fmt.Sprintf("/proc/%d/%s", pid, file))
	for _, l := range strings.Split(string(data), "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[0] == name+":" {
			n, _ := strconv.ParseFloat(f[1], 64)
			return n / 1024
		}
	}
	return 0
}

// memory gives the resident processes, the sum of their proportional sizes, and the sum of their peaks, in MB.
func (b *box) memory() (n int, pss, peak float64) {
	for _, p := range b.residents() {
		n++
		pss += field(p, "smaps_rollup", "Pss")
		peak += field(p, "status", "VmHWM")
	}
	return n, pss, peak
}

// warm starts the resident and has the values of a and b written.
func (b *box) warm() {
	for _, ws := range []string{"a", "b"} {
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			b.se(ws, "next")
			if s, _ := b.se(ws, "status"); strings.Contains(s, ws+": ") {
				break
			}
		}
	}
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end) && b.hook(client(false), b.event("a", push)) != nil; {
		time.Sleep(20 * time.Millisecond)
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// row prints the median, the 95th percentile and the worst of xs.
func row(name, what string, xs []float64) {
	slices.Sort(xs)
	fmt.Printf("%s | %s | n %d | median %.1f | p95 %.1f | worst %.1f\n", name, what, len(xs), xs[len(xs)/2],
		xs[len(xs)*95/100], xs[len(xs)-1])
}

func speed(b *box, name string) {
	var cold, coldHook []float64
	for range 15 {
		b.kill()
		_, d := b.se("a", "status")
		cold = append(cold, ms(d))
	}
	row(name, "cold start to the first answer, se status (ms)", cold)
	for range 15 {
		b.kill()
		c := exec.Command(filepath.Join(b.bin, "se-hook"), "--harness", "claude")
		c.Dir, c.Env = filepath.Join(b.dir, "a"), b.env
		c.Stdin = strings.NewReader(`{"session_id":"s-a","cwd":"` + b.dir + `/a","hook_event_name":"SessionStart","source":"startup"}`)
		t := time.Now()
		out, err := c.Output()
		if err != nil || !strings.Contains(string(out), "systemMessage") {
			fmt.Println(name, "| a cold SessionStart got no answer:", string(out), err)
			continue
		}
		coldHook = append(coldHook, ms(time.Since(t)))
	}
	if len(coldHook) > 0 {
		row(name, "cold start to the answer of SessionStart (ms)", coldHook)
	}
	b.kill()
	b.warm()
	time.Sleep(time.Second)
	for _, l := range [][2]string{{"a hook answer, git status, HTTP (ms)", "git status"}, {"a hook answer, a denied push, HTTP (ms)", push}} {
		var xs []float64
		c := client(false)
		for range 500 {
			t := time.Now()
			err := b.hook(c, b.event("a", l[1]))
			xs = append(xs, ms(time.Since(t)))
			if l[1] == push && err != nil {
				fmt.Println(name, "| a hook failed:", err)
			}
		}
		row(name, l[0], xs)
	}
	for _, args := range [][]string{{"status"}, {"next"}, {"doc", "get", "nope.md"}} {
		var xs []float64
		for range 40 {
			_, d := b.se("a", args...)
			xs = append(xs, ms(d))
		}
		row(name, "se "+strings.Join(args, " ")+" (ms)", xs)
	}
}

func memory(b *box, name string) {
	b.kill()
	b.se("a", "status")
	time.Sleep(3 * time.Second)
	n, pss, _ := b.memory()
	fmt.Printf("%s | memory at rest, 1 workspace | %d processes | %.1f MB\n", name, n, pss)
	b.warm()
	time.Sleep(3 * time.Second)
	n, pss, _ = b.memory()
	fmt.Printf("%s | memory at rest, 2 workspaces used | %d processes | %.1f MB\n", name, n, pss)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, ws := client(true), []string{"a", "b"}[i%2]
			for range 400 {
				_ = b.hook(c, b.event(ws, push))
			}
		}()
	}
	wg.Wait()
	n, pss, peak := b.memory()
	fmt.Printf("%s | memory after 3200 hooks from 8 sessions | %d processes | %.1f MB | peak %.1f MB\n", name, n, pss, peak)
	c := exec.Command(filepath.Join(b.bin, "se"), "mcp")
	c.Dir, c.Env = filepath.Join(b.dir, "a"), b.env
	in, _ := c.StdinPipe()
	must(c.Start())
	fmt.Fprintln(in, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"x","version":"1"}}}`)
	time.Sleep(3 * time.Second)
	fmt.Printf("%s | memory of se mcp, one per session | %.1f MB\n", name, field(c.Process.Pid, "smaps_rollup", "Pss"))
	in.Close()
	_ = c.Wait()
}

func check(b *box, name, repo string) {
	c := exec.Command("git", "clone", "-q", repo, filepath.Join(b.dir, "repo"))
	out, err := c.CombinedOutput()
	if err != nil {
		panic(string(out))
	}
	// the resident's own background check of the clone would run beside the timed one
	f, err := os.OpenFile(filepath.Join(b.dir, "repo", "se.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	must(err)
	_, err = f.WriteString("components:\n  se:\n    config:\n      checks:\n        checks:\n          background: \"off\"\n")
	must(err)
	must(f.Close())
	b.kill()
	b.se("a", "status")
	var xs, mem []float64
	for range 3 {
		c := exec.Command(filepath.Join(b.bin, "se"), "check", "--all")
		c.Dir, c.Env = filepath.Join(b.dir, "repo"), b.env
		t := time.Now()
		_ = c.Run()
		xs = append(xs, ms(time.Since(t)))
		mem = append(mem, float64(c.ProcessState.SysUsage().(*syscall.Rusage).Maxrss)/1024)
	}
	row(name, "se check --all of the repository (ms)", xs)
	row(name, "se check --all, peak memory of its process (MB)", mem)
	_, _, peak := b.memory()
	fmt.Printf("%s | peak of the resident processes during the check | %.1f MB\n", name, peak)
}

// probe asks again and again until stop, and keeps the losses and the longest time without an answer.
type probe struct {
	what         string
	asks, lost   int
	gap, lastBad time.Duration
	why          map[string]int
	stop         chan struct{}
	done         chan struct{}
}

func start(what string, pause time.Duration, ask func() error) *probe {
	p := &probe{what: what, why: map[string]int{}, stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		t0 := time.Now()
		good := t0
		for {
			select {
			case <-p.stop:
				p.gap = max(p.gap, time.Since(good))
				return
			case <-time.After(pause):
			}
			p.asks++
			err := ask()
			now := time.Now()
			if err != nil {
				p.lost++
				p.why[err.Error()]++
				p.lastBad = now.Sub(t0)
				continue
			}
			p.gap = max(p.gap, now.Sub(good))
			good = now
		}
	}()
	return p
}

func (p *probe) end() string {
	close(p.stop)
	<-p.done
	why := ""
	if p.lost > 0 {
		why = fmt.Sprintf(" %v", p.why)
	}
	return fmt.Sprintf("%s: %d of %d lost, longest wait %.0f ms%s", p.what, p.lost, p.asks, ms(p.gap), why)
}

// doc asks the document part through the command line.
func (b *box) doc(ws string) error {
	out, _ := b.se(ws, "doc", "get", "nope.md")
	for _, bad := range []string{"no responder", "did not answer", "starting", "stopped while", "connection", "no hub", "failed", "gave no token", "no resident"} {
		if strings.Contains(out, bad) {
			return errors.New(bad)
		}
	}
	return nil
}

// kept says whether the values of ws are there: se status then names the project.
func (b *box) kept(ws string) bool {
	s, _ := b.se(ws, "status")
	return strings.Contains(s, ws+": ")
}

func (b *box) probes() []*probe {
	one, two := client(false), client(true)
	return []*probe{
		start("hooks of a", 5*time.Millisecond, func() error { return b.hook(one, b.event("a", push)) }),
		start("hooks of b (kept connection)", 5*time.Millisecond, func() error { return b.hook(two, b.event("b", push)) }),
		start("se doc of b", 20*time.Millisecond, func() error { return b.doc("b") }),
	}
}

// swap replaces the program while two sessions work.
func swap(b *box, name, bin string) {
	for i := range 5 {
		b.kill()
		b.install(bin, "se")
		b.warm()
		time.Sleep(1200 * time.Millisecond)
		before := b.residents()
		ps := b.probes()
		time.Sleep(500 * time.Millisecond)
		t := time.Now()
		b.install(bin, "se")
		for time.Since(t) < 10*time.Second {
			now := b.residents()
			if len(now) == len(before) && !slices.ContainsFunc(now, func(p int) bool { return slices.Contains(before, p) }) {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		took := time.Since(t)
		time.Sleep(2 * time.Second)
		var out []string
		for _, p := range ps {
			out = append(out, p.end())
		}
		fmt.Printf("%s | swap %d | new processes after %.0f ms | %s | values of a kept %v, of b kept %v\n", name, i+1, ms(took),
			strings.Join(out, " | "), b.kept("a"), b.kept("b"))
	}
}

// fault plants each fault in each part and looks at the other sessions.
func fault(b *box, name string, kinds []string, window time.Duration) {
	for _, part := range []string{"guard", "sedoc"} {
		for _, kind := range kinds {
			b.kill()
			b.warm()
			time.Sleep(300 * time.Millisecond)
			before := b.residents()
			ps := b.probes()
			time.Sleep(300 * time.Millisecond)
			t := time.Now()
			var got string
			if part == "guard" {
				if err := b.hook(client(false), b.event("a", push+" "+kind)); err != nil {
					got = err.Error()
				} else {
					got = "answered"
				}
			} else {
				out, _ := b.se("a", "doc", "get", kind)
				got = strings.TrimSpace(strings.ReplaceAll(out, "\n", " "))
				if len(got) > 160 {
					got = got[:160]
				}
			}
			time.Sleep(max(0, window-time.Since(t)))
			after := b.residents()
			gone := 0
			for _, p := range before {
				if !slices.Contains(after, p) {
					gone++
				}
			}
			var out []string
			for _, p := range ps {
				out = append(out, p.end())
			}
			_, _, peak := b.memory()
			fmt.Printf("%s | %s in %s | the ask: %s | %d of %d processes gone | %s | values of b kept %v | peak now %.0f MB\n",
				name, kind, part, got, gone, len(before), strings.Join(out, " | "), b.kept("b"), peak)
		}
	}
}

// two runs a second version of se beside the first: in the same machine folder, then in a folder of its own.
func two(b *box, name, bin string) {
	b.kill()
	b.warm()
	other := newBox(bin)
	defer other.close()
	other.env = append(slices.Clone(other.env), "HOME="+b.dir+"/home", "XDG_RUNTIME_DIR="+b.dir+"/run", "XDG_CONFIG_HOME="+b.dir+"/cfg")
	out, _ := other.se("b", "next")
	s, _ := other.se("b", "status")
	fmt.Printf("%s | a second version in the same folder | its next: %.60q | status: %.60q | values of a kept %v | residents %d and %d\n", name,
		out, s, b.kept("a"), len(b.residents()), len(other.residents()))
	other.env = append(other.env, "XDG_RUNTIME_DIR="+other.dir+"/run", "XDG_CONFIG_HOME="+other.dir+"/cfg")
	other.warm()
	n1, m1, _ := b.memory()
	n2, m2, _ := other.memory()
	fmt.Printf("%s | a second version in its own folder | both answer: %v %v | %d and %d processes | %.1f and %.1f MB\n", name,
		b.kept("a"), other.kept("b"), n1, n2, m1, m2)
}

func main() {
	bin := flag.String("bin", "", "the folder with se and se-hook")
	name := flag.String("name", "", "the design")
	repo := flag.String("repo", "", "the repository that is checked")
	part := flag.String("part", "speed", "speed, memory, check, swap, fault, slow or two")
	flag.Parse()
	b := newBox(*bin)
	defer b.close()
	switch *part {
	case "speed":
		speed(b, *name)
	case "memory":
		memory(b, *name)
	case "check":
		check(b, *name, *repo)
	case "swap":
		swap(b, *name, *bin)
	case "fault":
		fault(b, *name, []string{"fault-panic", "fault-goroutine", "fault-hang"}, 5*time.Second)
	case "memfault":
		fault(b, *name, []string{"fault-memory", "fault-memory-slow"}, 14*time.Second)
	case "slow":
		fault(b, *name, []string{"fault-hang", "fault-spin"}, 36*time.Second)
	case "two":
		two(b, *name, *bin)
	}
}
