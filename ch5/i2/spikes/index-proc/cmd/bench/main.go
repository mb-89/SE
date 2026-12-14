// bench measures the index in three placements: in the hub process, in a wasm module (wazero), and in its own
// process over a unix socket. Run it from the module folder: go run ./cmd/bench -dir <scratch folder>.
package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"indexproc/gen"
	"indexproc/ix"
)

func ms(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }
func us(d time.Duration) string { return fmt.Sprintf("%.0f us", float64(d.Nanoseconds())/1000) }

// stats gives the median and the 99th percentile.
func stats(ds []time.Duration) string {
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	return fmt.Sprintf("p50 %s, p99 %s", us(ds[len(ds)/2]), us(ds[len(ds)*99/100]))
}

// probe is a hub caller that does a small routed call every millisecond: marshal, hop to another goroutine,
// unmarshal, answer. It gives the latency of the calls while stop is open.
func probe(stop chan struct{}) func() string {
	type m struct {
		Kind, Session string
		Args          map[string]any
	}
	in, back := make(chan []byte), make(chan []byte)
	go func() {
		for b := range in {
			var v m
			json.Unmarshal(b, &v)
			back <- b
		}
	}()
	var ds []time.Duration
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				close(in)
				return
			default:
			}
			t := time.Now()
			b, _ := json.Marshal(m{"vc/read", "se", map[string]any{"op": "log", "ref": "HEAD"}})
			in <- b
			<-back
			ds = append(ds, time.Since(t))
			time.Sleep(time.Millisecond)
		}
	}()
	return func() string {
		<-done
		if len(ds) == 0 {
			return "no calls"
		}
		sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
		return fmt.Sprintf("%d calls, p50 %s, p99 %s, max %s", len(ds), us(ds[len(ds)/2]), us(ds[len(ds)*99/100]), ms(ds[len(ds)-1]))
	}
}

// during runs f while a probe runs, and gives the probe's report.
func during(f func()) string {
	stop := make(chan struct{})
	rep := probe(stop)
	time.Sleep(20 * time.Millisecond)
	f()
	close(stop)
	return rep()
}

// queries runs the typical queries through q and prints their latencies.
func queries(name string, n int, q func(op, arg string) int) {
	r := rand.New(rand.NewSource(1))
	run := func(label string, k int, op string, arg func() string) {
		ds := make([]time.Duration, k)
		res := 0
		for i := range ds {
			a := arg()
			t := time.Now()
			res = q(op, a)
			ds[i] = time.Since(t)
		}
		fmt.Printf("  %s query %-16s %s (last answer %d)\n", name, label, stats(ds), res)
	}
	run("by id", 2000, "id", func() string { return gen.ID(r.Intn(n)) })
	run("by kind", 200, "kind", func() string { return gen.Kinds[r.Intn(len(gen.Kinds))] })
	run("by link (back)", 2000, "back", func() string { return gen.ID(r.Intn(n)) })
	run("text rare", 30, "search", func() string { return "zephyr" })
	run("text common", 30, "search", func() string { return "mitigation" })
}

func heap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func touch(root string, i, n int, salt int64) string {
	p := gen.Path(i)
	os.WriteFile(filepath.Join(root, p), gen.Text(i, n, salt), 0o644)
	return p
}

func native(root string, n int, fs []ix.File) {
	fmt.Println("native (in the hub process)")
	h0 := heap()
	for _, w := range []int{1, 4} {
		t := time.Now()
		x := ix.Build(fs, w)
		fmt.Printf("  build %d worker(s): %s for %d items\n", w, ms(time.Since(t)), x.Len())
	}
	t := time.Now()
	fs2, _ := ix.ReadTree(root)
	rd := time.Since(t)
	x := ix.Build(fs2, 4)
	fmt.Printf("  read the files from disk (warm cache): %s\n", ms(rd))
	fs2 = nil
	fmt.Printf("  heap of the index: %d MB\n", (heap()-h0)>>20)
	queries("native", n, func(op, arg string) int {
		switch op {
		case "id":
			e, _ := x.ByID(arg)
			return len(e.Body)
		case "kind":
			return len(x.ByKind(arg))
		case "back":
			return len(x.Backlinks(x.PathOf(arg)))
		}
		return len(x.Search(arg))
	})
	// incremental update after one file change
	for _, mode := range []string{"apply 1 worker (today)", "apply 4 workers", "patch"} {
		var ds []time.Duration
		for k := 0; k < 5; k++ {
			p := touch(root, 17+k, n, int64(k+1))
			t := time.Now()
			b, _ := os.ReadFile(filepath.Join(root, p))
			e := ix.Parse(p, b)
			switch mode {
			case "patch":
				x.Patch(e)
			case "apply 4 workers":
				x.Apply([]ix.Entry{e}, 4)
			default:
				x.Apply([]ix.Entry{e}, 1)
			}
			ds = append(ds, time.Since(t))
		}
		fmt.Printf("  one file changed, %s: %s\n", mode, stats(ds))
	}
	// readers of the index while a full derive holds the write lock
	var wait []time.Duration
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			t := time.Now()
			x.ByID(gen.ID(5))
			wait = append(wait, time.Since(t))
			time.Sleep(200 * time.Microsecond)
		}
	}()
	for k := 0; k < 3; k++ {
		p := touch(root, 40+k, n, 9)
		b, _ := os.ReadFile(filepath.Join(root, p))
		x.Apply([]ix.Entry{ix.Parse(p, b)}, 1)
	}
	close(stop)
	wg.Wait()
	sort.Slice(wait, func(i, j int) bool { return wait[i] < wait[j] })
	fmt.Printf("  by-id readers during 3 full derives: %d calls, p99 %s, max %s\n", len(wait), us(wait[len(wait)*99/100]), ms(wait[len(wait)-1]))
	fmt.Printf("  hub calls idle: %s\n", during(func() { time.Sleep(time.Second) }))
	fmt.Printf("  hub calls during a build, 1 worker: %s\n", during(func() { ix.Build(fs, 1) }))
	fmt.Printf("  hub calls during a build, 4 workers: %s\n", during(func() { ix.Build(fs, 4) }))
	// restart from a saved index
	t = time.Now()
	snap, _ := json.Marshal(x.All())
	sv := time.Since(t)
	t = time.Now()
	var es []ix.Entry
	json.Unmarshal(snap, &es)
	y := ix.FromEntries(es, 4)
	fmt.Printf("  saved index %d MB: save %s, load and derive %s (%d items)\n", len(snap)>>20, ms(sv), ms(time.Since(t)), y.Len())
}

var lastFinish time.Duration

type wmod struct {
	m                                    api.Module
	reserve, add, finish, handle, outptr api.Function
	mu                                   sync.Mutex // one instance: one call at a time
}

func (w *wmod) put(ctx context.Context, b []byte) uint32 {
	r, err := w.reserve.Call(ctx, uint64(len(b)))
	if err != nil {
		panic(err)
	}
	w.m.Memory().Write(uint32(r[0]), b)
	return uint32(r[0])
}

func (w *wmod) call(ctx context.Context, in []byte) []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.put(ctx, in)
	r, err := w.handle.Call(ctx, uint64(len(in)))
	if err != nil {
		panic(err)
	}
	p, _ := w.outptr.Call(ctx)
	out, _ := w.m.Memory().Read(uint32(p[0]), uint32(r[0]))
	return append([]byte(nil), out...)
}

func (w *wmod) load(ctx context.Context, fs []ix.File) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, f := range fs {
		w.put(ctx, append([]byte(f.Path), f.Data...))
		if _, err := w.add.Call(ctx, uint64(len(f.Path)), uint64(len(f.Data))); err != nil {
			panic(err)
		}
	}
	t := time.Now()
	r, err := w.finish.Call(ctx)
	if err != nil {
		panic(err)
	}
	lastFinish = time.Since(t)
	return int(r[0])
}

func answer(out []byte) int {
	var r ix.Response
	json.Unmarshal(out, &r)
	if r.Err != "" {
		panic(r.Err)
	}
	if r.Entry != nil {
		return len(r.Entry.Body)
	}
	return len(r.Paths) + len(r.Links) + r.N
}

func wasm(root string, n int, fs []ix.File, code []byte) {
	fmt.Println("wasm (wazero, one instance)")
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())
	defer r.Close(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, r)
	t := time.Now()
	cm, err := r.CompileModule(ctx, code)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  compile %s\n", ms(time.Since(t)))
	start := func(name string) *wmod {
		m, err := r.InstantiateModule(ctx, cm, wazero.NewModuleConfig().WithName(name).WithStartFunctions("_initialize"))
		if err != nil {
			panic(err)
		}
		f := m.ExportedFunction
		return &wmod{m: m, reserve: f("reserve"), add: f("add"), finish: f("finish"), handle: f("handle"), outptr: f("outptr")}
	}
	t = time.Now()
	w := start("index")
	fmt.Printf("  instantiate %s\n", ms(time.Since(t)))
	t = time.Now()
	got := w.load(ctx, fs)
	fmt.Printf("  hand in the files and build (1 thread, no choice): %s for %d items (parse and derive: %s)\n", ms(time.Since(t)), got, ms(lastFinish))
	fmt.Printf("  linear memory of the module: %d MB\n", w.m.Memory().Size()>>20)
	queries("wasm", n, func(op, arg string) int {
		b, _ := json.Marshal(ix.Request{Op: op, Arg: arg})
		return answer(w.call(ctx, b))
	})
	for _, op := range []string{"putfull", "put"} {
		var ds []time.Duration
		for k := 0; k < 5; k++ {
			p := touch(root, 17+k, n, int64(k+11))
			t := time.Now()
			data, _ := os.ReadFile(filepath.Join(root, p))
			b, _ := json.Marshal(ix.Request{Op: op, Arg: p, Data: data})
			answer(w.call(ctx, b))
			ds = append(ds, time.Since(t))
		}
		fmt.Printf("  one file changed, %s: %s\n", map[string]string{"putfull": "apply (today)", "put": "patch"}[op], stats(ds))
	}
	// a second instance builds; a query to it waits for the build
	w2 := start("index2")
	var qwait time.Duration
	rep := during(func() {
		go func() {
			time.Sleep(10 * time.Millisecond)
			t := time.Now()
			b, _ := json.Marshal(ix.Request{Op: "len"})
			w2.call(ctx, b)
			qwait = time.Since(t)
		}()
		w2.load(ctx, fs)
		time.Sleep(5 * time.Millisecond)
	})
	fmt.Printf("  hub calls during a build in the module: %s\n", rep)
	fmt.Printf("  a query sent 10 ms into the build waits %s\n", ms(qwait))
	t = time.Now()
	w2.m.Close(ctx)
	w3 := start("index3")
	w3.load(ctx, fs)
	fmt.Printf("  restart after a fault (new instance, hand in and build again): %s\n", ms(time.Since(t)))
}

type pconn struct {
	c  net.Conn
	mu sync.Mutex
}

func (p *pconn) call(in []byte) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(in)))
	if _, err := p.c.Write(append(hdr[:], in...)); err != nil {
		panic(err)
	}
	if _, err := io.ReadFull(p.c, hdr[:]); err != nil {
		panic(err)
	}
	out := make([]byte, binary.BigEndian.Uint32(hdr[:]))
	io.ReadFull(p.c, out)
	return out
}

func spawn(bin, sock, root, snap string, workers int) (*exec.Cmd, *pconn) {
	cmd := exec.Command(bin, "-sock", sock, "-root", root, "-snap", snap, "-workers", strconv.Itoa(workers))
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		panic(err)
	}
	for {
		c, err := net.Dial("unix", sock)
		if err == nil {
			return cmd, &pconn{c: c}
		}
		time.Sleep(200 * time.Microsecond)
	}
}

func proc(root string, n int, bin, dir string) {
	fmt.Println("process (unix socket, length-prefixed JSON)")
	sock := filepath.Join(dir, "index.sock")
	snap := filepath.Join(dir, fmt.Sprintf("snap-%d.json", n))
	os.Remove(snap)
	lenq, _ := json.Marshal(ix.Request{Op: "len"})
	for _, w := range []int{1, 4} {
		t := time.Now()
		cmd, c := spawn(bin, sock, root, "", w)
		up := time.Since(t)
		got := answer(c.call(lenq))
		fmt.Printf("  start, read from disk and build, %d worker(s): socket open after %s, ready after %s for %d items\n", w, ms(up), ms(time.Since(t)), got)
		cmd.Process.Kill()
		cmd.Wait()
	}
	var cmd *exec.Cmd
	var c *pconn
	var qwait time.Duration
	rep := during(func() {
		cmd, c = spawn(bin, sock, root, snap, 4)
		t := time.Now()
		time.Sleep(10 * time.Millisecond)
		c.call(lenq)
		qwait = time.Since(t)
	})
	fmt.Printf("  hub calls during a build in the process: %s\n", rep)
	fmt.Printf("  a query sent 10 ms into the build waits %s\n", ms(qwait))
	fmt.Printf("  resident memory of the process: %s\n", c.call([]byte(`{"op":"mem"}`)))
	queries("process", n, func(op, arg string) int {
		b, _ := json.Marshal(ix.Request{Op: op, Arg: arg})
		return answer(c.call(b))
	})
	for _, op := range []string{"putfull", "put"} {
		var ds []time.Duration
		for k := 0; k < 5; k++ {
			p := touch(root, 17+k, n, int64(k+21))
			t := time.Now()
			b, _ := json.Marshal(ix.Request{Op: op, Arg: p})
			answer(c.call(b))
			ds = append(ds, time.Since(t))
		}
		fmt.Printf("  one file changed, %s: %s\n", map[string]string{"putfull": "apply (today)", "put": "patch"}[op], stats(ds))
	}
	c.call([]byte(`{"op":"save"}`))
	st, _ := os.Stat(snap)
	cmd.Process.Kill() // a crash: kill -9
	cmd.Wait()
	t := time.Now()
	cmd, c = spawn(bin, sock, root, snap, 4)
	answer(c.call(lenq))
	fmt.Printf("  restart after kill -9, from the saved index (%d MB): ready after %s\n", st.Size()>>20, ms(time.Since(t)))
	cmd.Process.Kill()
	cmd.Wait()
}

func main() {
	dir := flag.String("dir", os.TempDir(), "scratch folder for the workspaces")
	sizes := flag.String("n", "5000,50000", "workspace sizes")
	only := flag.String("only", "native,wasm,process,bridge", "placements")
	flag.Parse()
	code, err := os.ReadFile("guest.wasm")
	if err != nil {
		panic("build guest.wasm first: " + err.Error())
	}
	bin, _ := filepath.Abs("indexd")
	fmt.Printf("cores %d, %s\n", runtime.NumCPU(), runtime.Version())
	for _, s := range strings.Split(*sizes, ",") {
		n, _ := strconv.Atoi(s)
		root := filepath.Join(*dir, "ws-"+s)
		t := time.Now()
		if err := gen.Write(root, n); err != nil {
			panic(err)
		}
		fs, _ := ix.ReadTree(root)
		var total int
		for _, f := range fs {
			total += len(f.Data)
		}
		fmt.Printf("\n== %d items, %d MB of Markdown (made or found in %s)\n", n, total>>20, ms(time.Since(t)))
		if strings.Contains(*only, "native") {
			native(root, n, fs)
		}
		if strings.Contains(*only, "wasm") {
			wasm(root, n, fs, code)
		}
		if strings.Contains(*only, "bridge") {
			bridge(root, n, fs)
		}
		if strings.Contains(*only, "process") {
			proc(root, n, bin, *dir)
		}
	}
}
