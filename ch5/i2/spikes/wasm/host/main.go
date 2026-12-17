package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"wasmbench/work"
)

func ms(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }

type inst struct {
	m                       api.Module
	handle, compute, noop   api.Function
	ptr                     uint32
}

func newInst(ctx context.Context, r wazero.Runtime, cm wazero.CompiledModule, name string) *inst {
	m, err := r.InstantiateModule(ctx, cm, wazero.NewModuleConfig().WithName(name).WithStartFunctions("_initialize"))
	if err != nil { panic(err) }
	p, _ := m.ExportedFunction("bufptr").Call(ctx)
	return &inst{m, m.ExportedFunction("handle"), m.ExportedFunction("compute"), m.ExportedFunction("noop"), uint32(p[0])}
}

func (i *inst) call(ctx context.Context, in []byte) []byte {
	i.m.Memory().Write(i.ptr, in)
	r, err := i.handle.Call(ctx, uint64(len(in)))
	if err != nil { panic(err) }
	out, _ := i.m.Memory().Read(i.ptr, uint32(r[0]))
	return out
}

func main() {
	ctx := context.Background()
	wasm, _ := os.ReadFile("guest.wasm")
	in := work.Sample()
	const N = 20000
	const SIEVE = 5_000_000
	fmt.Printf("cores %d, message %d bytes\n", runtime.NumCPU(), len(in))

	// native
	t := time.Now()
	for i := 0; i < N; i++ { work.Handle(in) }
	nat := time.Since(t)
	t = time.Now(); work.Compute(SIEVE); natC := time.Since(t)
	fmt.Printf("native: %d messages %s (%.1f us each); sieve %s\n", N, ms(nat), float64(nat.Microseconds())/N, ms(natC))

	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())
	wasi_snapshot_preview1.MustInstantiate(ctx, r)
	t = time.Now()
	cm, err := r.CompileModule(ctx, wasm)
	if err != nil { panic(err) }
	fmt.Printf("wasm: compile at load %s (module %d KB)\n", ms(time.Since(t)), len(wasm)/1024)
	var m0, m1 runtime.MemStats
	runtime.GC(); runtime.ReadMemStats(&m0)
	t = time.Now()
	a := newInst(ctx, r, cm, "a")
	fmt.Printf("wasm: start one instance %s\n", ms(time.Since(t)))
	runtime.ReadMemStats(&m1)
	fmt.Printf("wasm: memory of one instance about %d MB (linear memory %d MB)\n", (m1.Sys-m0.Sys)>>20, a.m.Memory().Size()>>20)
	if string(a.call(ctx, in)) != string(work.Handle(in)) { panic("different answer") }
	t = time.Now()
	for i := 0; i < N; i++ { a.call(ctx, in) }
	w := time.Since(t)
	t = time.Now(); a.compute.Call(ctx, SIEVE); wC := time.Since(t)
	fmt.Printf("wasm: %d messages %s (%.1f us each) = %.1fx native; sieve %s = %.1fx native\n", N, ms(w), float64(w.Microseconds())/N, float64(w)/float64(nat), ms(wC), float64(wC)/float64(natC))
	t = time.Now()
	for i := 0; i < 100000; i++ { a.noop.Call(ctx) }
	fmt.Printf("wasm: empty call into a module %.2f us\n", float64(time.Since(t).Microseconds())/100000)

	// many cores: one instance per goroutine
	P := runtime.NumCPU()
	insts := make([]*inst, P)
	for i := range insts { insts[i] = newInst(ctx, r, cm, fmt.Sprint("p", i)) }
	t = time.Now()
	var wg sync.WaitGroup
	for _, x := range insts { wg.Add(1); go func(x *inst) { defer wg.Done(); for i := 0; i < N; i++ { x.call(ctx, in) } }(x) }
	wg.Wait()
	par := time.Since(t)
	fmt.Printf("wasm on %d instances in parallel: %d messages in %s = %.1fx the throughput of one instance\n", P, P*N, ms(par), float64(P)*float64(w)/float64(par))

	// a crash inside the module
	_, err = a.compute.Call(ctx, 0xFFFFFFFF)
	fmt.Printf("module fault: err=%v; host still alive\n", err != nil)
	t = time.Now(); a.m.Close(ctx); b := newInst(ctx, r, cm, "a2"); fmt.Printf("swap: close and start again %s\n", ms(time.Since(t)))
	_ = b
}
