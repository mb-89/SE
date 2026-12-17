// Command host measures the CUE guest in wazero against the same checker in native Go.
// Run from this folder after building ../guest into guest.wasm: go run .
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	"cuewasm/check"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

func ms(d time.Duration) string { return fmt.Sprintf("%.2f ms", float64(d.Microseconds())/1000) }

type inst struct {
	m              api.Module
	alloc, handle  api.Function
}

func newInst(ctx context.Context, r wazero.Runtime, cm wazero.CompiledModule, name string) *inst {
	m, err := r.InstantiateModule(ctx, cm, wazero.NewModuleConfig().WithName(name).WithStartFunctions("_initialize"))
	if err != nil {
		panic(err)
	}
	return &inst{m, m.ExportedFunction("se_alloc"), m.ExportedFunction("se_handle")}
}

func (i *inst) init(ctx context.Context, which uint64) {
	if _, err := i.m.ExportedFunction("se_init").Call(ctx, which); err != nil {
		panic(err)
	}
}

func (i *inst) call(ctx context.Context, in []byte) []byte {
	p, err := i.alloc.Call(ctx, uint64(len(in)))
	if err != nil {
		panic(err)
	}
	i.m.Memory().Write(uint32(p[0]), in)
	r, err := i.handle.Call(ctx, uint64(len(in)))
	if err != nil {
		panic(err)
	}
	out, _ := i.m.Memory().Read(uint32(r[0]>>32), uint32(r[0]))
	return append([]byte{}, out...)
}

func req(model, def, file, kind, body string) []byte {
	b, _ := json.Marshal(check.Request{Model: model, Def: def, File: file, Kind: kind, Body: body})
	return b
}

func item(name string) string {
	b, err := check.Data.ReadFile("data/items/" + name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func median(d []time.Duration) (time.Duration, time.Duration) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2], d[len(d)*95/100]
}

func short(b []byte) string {
	var r struct{ Answer []check.Finding }
	json.Unmarshal(b, &r)
	return fmt.Sprintf("%d findings", len(r.Answer))
}

func heapMB() float64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

func main() {
	ctx := context.Background()
	wasm, err := os.ReadFile("guest.wasm")
	if err != nil {
		panic(err)
	}
	fmt.Printf("cores %d, %s, guest.wasm %.1f MB\n", runtime.NumCPU(), runtime.Version(), float64(len(wasm))/(1<<20))

	cases := []struct{ name string; in []byte }{
		{"good item F43 vs #Requirement", req("templates", "#Requirement", "F43.md", "item", item("F43.md"))},
		{"bad item F44 vs #Requirement (3 findings)", req("templates", "#Requirement", "F44-bad.md", "item", item("F44-bad.md"))},
		{"bad item S1 vs #StepItem, nested (3 findings)", req("templates", "#StepItem", "S1-bad.md", "item", item("S1-bad.md"))},
		{"bad #Finding vs contracts.cue (3 findings)", req("contracts", "#Finding", "msg.json", "json",
			`{"type": "finding", "v": 1, "id": "x", "rule": "r", "severity": "fatal", "cause": "c", "expectation": "e", "link": "l", "colour": "red"}`)},
	}

	// ---- native
	fmt.Println("\n== native")
	var ds []time.Duration
	for r := 0; r < 9; r++ {
		t := time.Now(); check.Templates(); ds = append(ds, time.Since(t))
	}
	nTmpl, _ := median(ds)
	ds = nil
	for r := 0; r < 5; r++ {
		t := time.Now(); check.Contracts(); ds = append(ds, time.Since(t))
	}
	nCon, _ := median(ds)
	fmt.Printf("load templates.cue %s, contracts.cue %s (median)\n", ms(nTmpl), ms(nCon))
	h0 := heapMB()
	models := map[string]*check.Model{"templates": check.Templates(), "contracts": check.Contracts()}
	fmt.Printf("heap of both models: %.1f MB\n", heapMB()-h0)
	native := map[string][2]time.Duration{}
	for _, c := range cases {
		ds = nil
		for r := 0; r < 2000; r++ {
			t := time.Now(); check.Handle(models, c.in); ds = append(ds, time.Since(t))
		}
		m, p := median(ds)
		native[c.name] = [2]time.Duration{m, p}
		fmt.Printf("  %-46s median %s p95 %s  %s\n", c.name, ms(m), ms(p), short(check.Handle(models, c.in)))
	}
	fmt.Printf("heap after 8000 checks: %.1f MB\n", heapMB()-h0)

	// ---- wasm, cold compile
	fmt.Println("\n== wasm (wazero, compiler engine)")
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())
	wasi_snapshot_preview1.MustInstantiate(ctx, r)
	t := time.Now()
	cm, err := r.CompileModule(ctx, wasm)
	if err != nil {
		panic(err)
	}
	fmt.Printf("compile, no cache: %s\n", ms(time.Since(t)))

	// compile cache: fill, then a new runtime reads it
	dir, _ := os.MkdirTemp("", "wzcache")
	defer os.RemoveAll(dir)
	for k := 0; k < 3; k++ {
		cache, _ := wazero.NewCompilationCacheWithDir(dir)
		r2 := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler().WithCompilationCache(cache))
		t = time.Now()
		if _, err := r2.CompileModule(ctx, wasm); err != nil {
			panic(err)
		}
		fmt.Printf("compile with file cache, run %d: %s\n", k+1, ms(time.Since(t)))
		r2.Close(ctx)
	}
	var sz int64
	filepath.Walk(dir, func(_ string, fi os.FileInfo, _ error) error { if fi != nil && !fi.IsDir() { sz += fi.Size() }; return nil })
	fmt.Printf("cache on disk: %.1f MB\n", float64(sz)/(1<<20))

	// instance start, then the CUE model compile inside the instance
	var tStart, tInitT, tInitC []time.Duration
	for k := 0; k < 5; k++ {
		t = time.Now()
		a := newInst(ctx, r, cm, fmt.Sprintf("s%d", k))
		tStart = append(tStart, time.Since(t))
		t = time.Now(); a.init(ctx, 1); tInitT = append(tInitT, time.Since(t))
		t = time.Now(); a.init(ctx, 2); tInitC = append(tInitC, time.Since(t))
		a.m.Close(ctx)
	}
	s, _ := median(tStart); it, _ := median(tInitT); ic, _ := median(tInitC)
	fmt.Printf("start one instance (_initialize): %s\n", ms(s))
	fmt.Printf("se_init in the instance: templates.cue %s (native %s, %.1fx), contracts.cue %s (native %s, %.1fx)\n",
		ms(it), ms(nTmpl), float64(it)/float64(nTmpl), ms(ic), ms(nCon), float64(ic)/float64(nCon))

	h0 = heapMB()
	a := newInst(ctx, r, cm, "a")
	m0 := a.m.Memory().Size()
	a.init(ctx, 3)
	m1 := a.m.Memory().Size()
	fmt.Printf("linear memory: after start %.1f MB, after se_init %.1f MB; host heap for the instance %.1f MB\n",
		float64(m0)/(1<<20), float64(m1)/(1<<20), heapMB()-h0)

	for _, c := range cases {
		if string(a.call(ctx, c.in)) != string(check.Handle(models, c.in)) {
			panic("different answer: " + c.name)
		}
	}
	fmt.Println("answers equal to native: yes")
	for _, c := range cases {
		ds = nil
		for k := 0; k < 2000; k++ {
			t := time.Now(); a.call(ctx, c.in); ds = append(ds, time.Since(t))
		}
		m, p := median(ds)
		fmt.Printf("  %-46s median %s p95 %s = %.1fx native\n", c.name, ms(m), ms(p), float64(m)/float64(native[c.name][0]))
	}
	fmt.Printf("linear memory after 8000 checks: %.1f MB\n", float64(a.m.Memory().Size())/(1<<20))
	for k := 0; k < 20000; k++ {
		a.call(ctx, cases[0].in)
	}
	fmt.Printf("linear memory after 28000 checks: %.1f MB\n", float64(a.m.Memory().Size())/(1<<20))

	fmt.Println("memory per instance over many checks (bad item S1, templates only):")
	for _, c := range [][2]int{{0, 0}, {1000, 0}, {0, 100}, {0, 10}, {0, 1}, {1000, 10}} {
		memory(ctx, r, cm, cases[2].in, 5000, c[0], c[1])
	}

	// parallel: one instance per core
	P := runtime.NumCPU()
	insts := make([]*inst, P)
	for k := range insts {
		insts[k] = newInst(ctx, r, cm, fmt.Sprintf("p%d", k))
		insts[k].init(ctx, 1)
	}
	const N = 2000
	t = time.Now()
	for k := 0; k < N; k++ { insts[0].call(ctx, cases[1].in) }
	one := time.Since(t)
	var wg sync.WaitGroup
	t = time.Now()
	for _, x := range insts {
		wg.Add(1)
		go func(x *inst) { defer wg.Done(); for k := 0; k < N; k++ { x.call(ctx, cases[1].in) } }(x)
	}
	wg.Wait()
	all := time.Since(t)
	fmt.Printf("%d instances on %d goroutines: %.1fx the throughput of one\n", P, P, float64(P)*float64(one)/float64(all))
}

// memory runs checks in a fresh instance and reports guest heap and linear memory, with and without a reset
// of the CUE context (se_init again) every `reset` checks.
func memory(ctx context.Context, r wazero.Runtime, cm wazero.CompiledModule, in []byte, n, reset, gc int) {
	a := newInst(ctx, r, cm, fmt.Sprintf("mem%d", reset))
	defer a.m.Close(ctx)
	a.init(ctx, 1)
	heap := a.m.ExportedFunction("se_heap")
	h0, _ := heap.Call(ctx)
	t := time.Now()
	for k := 1; k <= n; k++ {
		a.call(ctx, in)
		if reset > 0 && k%reset == 0 {
			a.init(ctx, 1)
		}
		if gc > 0 && k%gc == 0 {
			a.m.ExportedFunction("se_gc").Call(ctx)
		}
	}
	el := time.Since(t)
	h1, _ := heap.Call(ctx)
	fmt.Printf("  reset every %5d, GC every %4d: %d checks %s (%.2f ms each); guest heap %d KB -> %d KB; linear memory %.0f MB\n",
		reset, gc, n, ms(el), float64(el.Microseconds())/1000/float64(n), h0[0], h1[0], float64(a.m.Memory().Size())/(1<<20))
}
