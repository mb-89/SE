package main

import (
	"context"
	"os"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// inst is one wazero instance of the guest module. Only one goroutine may call it at a time.
type inst struct {
	m   api.Module
	ptr uint32
	fn  map[string]api.Function
}

type rt struct {
	r  wazero.Runtime
	cm wazero.CompiledModule
}

func newRT(ctx context.Context) *rt {
	wasm, err := os.ReadFile(*guestFlag)
	if err != nil {
		panic("build the guest first: " + err.Error())
	}
	cache, _ := wazero.NewCompilationCacheWithDir("cache")
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler().WithCompilationCache(cache))
	wasi_snapshot_preview1.MustInstantiate(ctx, r)
	cm, err := r.CompileModule(ctx, wasm)
	if err != nil {
		panic(err)
	}
	return &rt{r, cm}
}

func (x *rt) inst(ctx context.Context, name string) *inst {
	// WithSysWalltime and WithSysNanotime give the guest a real clock, so time.Sleep in the guest is not instant.
	m, err := x.r.InstantiateModule(ctx, x.cm, wazero.NewModuleConfig().WithName(name).
		WithStartFunctions("_initialize").WithSysWalltime().WithSysNanotime().WithSysNanosleep())
	if err != nil {
		panic(err)
	}
	i := &inst{m: m, fn: map[string]api.Function{}}
	for _, n := range []string{"bufptr", "handle", "seen", "job_all", "job_start", "job_step", "job_result", "noop",
		"spawn", "spawn_sleeper", "bg", "yield", "chanwait", "sleep", "parallel", "deadlock"} {
		i.fn[n] = m.ExportedFunction(n)
	}
	p, _ := i.fn["bufptr"].Call(ctx)
	i.ptr = uint32(p[0])
	return i
}

func (i *inst) call(ctx context.Context, name string, args ...uint64) (uint64, error) {
	r, err := i.fn[name].Call(ctx, args...)
	if err != nil || len(r) == 0 {
		return 0, err
	}
	return r[0], nil
}

// handle runs the 1 KB message and gives a copy of the answer.
func (i *inst) handle(ctx context.Context, in []byte) ([]byte, error) {
	i.m.Memory().Write(i.ptr, in)
	n, err := i.call(ctx, "handle", uint64(len(in)))
	if err != nil {
		return nil, err
	}
	out, _ := i.m.Memory().Read(i.ptr, uint32(n))
	return append([]byte(nil), out...), nil
}
