package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"indexproc/ix"
)

// bridge measures the bridgehead placement: the index is native Go in the host (the module's bridgehead), and a
// wasm core holds the query logic. The core asks the bridgehead through the host function se.index.
func bridge(root string, n int, fs []ix.File) {
	fmt.Println("bridgehead (native index in the host, query logic in a wasm core)")
	ctx := context.Background()
	t := time.Now()
	x := ix.Build(fs, 4)
	fmt.Printf("  bridgehead build, 4 workers: %s (same code as native)\n", ms(time.Since(t)))
	code, err := os.ReadFile("core.wasm")
	if err != nil {
		panic("build core.wasm first: " + err.Error())
	}
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())
	defer r.Close(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, r)
	var pending []byte // one instance: one call at a time, so one pending answer
	_, err = r.NewHostModuleBuilder("se").
		NewFunctionBuilder().WithFunc(func(ctx context.Context, m api.Module, ptr, l uint32) uint64 {
		in, _ := m.Memory().Read(ptr, l)
		pending = ix.Handle(x, in, nil)
		return 1<<32 | uint64(len(pending))
	}).Export("index").
		NewFunctionBuilder().WithFunc(func(ctx context.Context, m api.Module, h, ptr uint32) {
		m.Memory().Write(ptr, pending)
		pending = nil
	}).Export("take").
		Instantiate(ctx)
	if err != nil {
		panic(err)
	}
	t = time.Now()
	cm, err := r.CompileModule(ctx, code)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  compile the core %s\n", ms(time.Since(t)))
	start := func(name string) *wmod {
		m, err := r.InstantiateModule(ctx, cm, wazero.NewModuleConfig().WithName(name).WithStartFunctions("_initialize"))
		if err != nil {
			panic(err)
		}
		f := m.ExportedFunction
		return &wmod{m: m, reserve: f("reserve"), handle: f("handle"), outptr: f("outptr")}
	}
	t = time.Now()
	w := start("core")
	fmt.Printf("  start the core %s; its linear memory %d MB\n", ms(time.Since(t)), w.m.Memory().Size()>>20)
	queries("bridgehead", n, func(op, arg string) int {
		b, _ := json.Marshal(ix.Request{Op: op, Arg: arg})
		return answer(w.call(ctx, b))
	})
	pw := &wmod{m: w.m, reserve: w.reserve, handle: w.m.ExportedFunction("pass"), outptr: w.outptr}
	queries("bridgehead pass", n, func(op, arg string) int {
		b, _ := json.Marshal(ix.Request{Op: op, Arg: arg})
		return answer(pw.call(ctx, b))
	})
	t = time.Now()
	w.m.Close(ctx)
	w = start("core2")
	b, _ := json.Marshal(ix.Request{Op: "len"})
	got := answer(w.call(ctx, b))
	fmt.Printf("  swap the core (or restart it after a fault): %s, the index keeps %d items\n", ms(time.Since(t)), got)
	fmt.Printf("  wasm linear memory after the queries: %d MB\n", w.m.Memory().Size()>>20)
}
