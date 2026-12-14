package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/tetratelabs/wazero"
)

func TestCache(t *testing.T) {
	ctx := context.Background()
	wasm, _ := os.ReadFile("../guest.wasm")
	for i := 0; i < 2; i++ {
		c, _ := wazero.NewCompilationCacheWithDir("../cache")
		r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler().WithCompilationCache(c))
		s := time.Now()
		if _, err := r.CompileModule(ctx, wasm); err != nil { t.Fatal(err) }
		t.Logf("load %d: %v", i, time.Since(s))
		r.Close(ctx)
	}
}
