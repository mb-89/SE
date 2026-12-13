package main

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
)

// genModel writes a model of nSteps step definitions (each used twice) and nTmpl templates, each derived from
// #Item, every fifth from the template before it (a chain), every one with a nested #SIPOC.
func genModel(nSteps, nTmpl int) string {
	var b strings.Builder
	tsrc, _ := os.ReadFile("model/templates.cue")
	ssrc, _ := os.ReadFile("model/steps.cue")
	b.Write(tsrc)
	b.WriteString(strings.Replace(string(ssrc), "package model", "", 1))
	for i := 0; i < nSteps; i++ {
		fmt.Fprintf(&b, "#S%d: #StepDef & {\n\t#params: close({chapter: string, n: int & >=0 | *%d, mode?: \"a\" | \"b\"})\n", i, i)
		fmt.Fprintf(&b, "\twith: #params\n\tkind: \"step\"\n\ttags: {t%d: true, common: true}\n\towns: [\"\\(with.chapter)/s%d.md\"]\n\tinputs: [\"\\(with.chapter)/s%d.md\"]\n}\n", i, i, max(i-1, 0))
		fmt.Fprintf(&b, "uses: \"ch5/s%d\": #S%d & {with: chapter: \"ch5\"}\n", i, i)
		fmt.Fprintf(&b, "uses: \"ch6/s%d\": #S%d & {with: {chapter: \"ch6\", n: %d, mode: \"b\"}}\n", i, i, i+1)
	}
	for i := 0; i < nTmpl; i++ {
		parent := "#Item"
		if i%5 != 0 {
			parent = fmt.Sprintf("#T%d", i-1)
		}
		fmt.Fprintf(&b, "// Template %d.\n#T%d: {\n\t%s\n\t// Field %d.\n\tf%d: string & !=\"\"\n\tn%d?: int & >=0\n\tsipoc%d: #SIPOC\n}\n", i, i, parent, i, i, i, i)
	}
	return b.String()
}

func median(d []time.Duration) time.Duration {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2]
}

func speed() {
	fmt.Println("\n== speed (median of runs)")
	src := genModel(200, 50)
	fmt.Printf("generated model: %d lines, %d bytes\n", strings.Count(src, "\n"), len(src))
	var load []time.Duration
	var ctx *cue.Context
	var model cue.Value
	for r := 0; r < 9; r++ {
		t0 := time.Now()
		ctx = cuecontext.New()
		model = ctx.CompileString(src, cue.Filename("gen.cue"))
		must(model.Err())
		must(model.LookupPath(cue.ParsePath("uses")).Validate(cue.Concrete(true)))
		load = append(load, time.Since(t0))
	}
	fmt.Printf("load 200 steps (400 uses) + 50 templates, compile + validate uses: %v (min %v, max %v)\n", median(load), load[0], load[len(load)-1])

	// Template resolution is lazy; force each template once (what a first check would pay).
	t0 := time.Now()
	for i := 0; i < 50; i++ {
		must(model.LookupPath(cue.ParsePath(fmt.Sprintf("#T%d", i))).Validate())
	}
	fmt.Printf("validate all 50 templates once: %v\n", time.Since(t0))

	item := []byte("---\nid: T7\ntitle: A deep item\nstatus: review\nf5: a\nf6: b\nf7: c\nn6: 3\n" +
		"sipoc5: {suppliers: [a], inputs: [], process: p, outputs: [o], customers: []}\n" +
		"sipoc6: {suppliers: [a], inputs: [], process: p, outputs: [o], customers: []}\n" +
		"sipoc7: {suppliers: [a], inputs: [], process: p, outputs: [o], customers: []}\n---\nbody\n")
	bad := []byte("---\nid: T7\ntitle: 3\nstatus: review\nf5: a\nf7: c\nextra: 1\n" +
		"sipoc5: {suppliers: [a], inputs: [], process: p, outputs: [o], customers: []}\n" +
		"sipoc6: {suppliers: [a], inputs: [], process: p, outputs: [], customers: []}\n" +
		"sipoc7: {suppliers: [a], inputs: [], process: p, outputs: [o], customers: []}\n---\nbody\n")
	tmpl := model.LookupPath(cue.ParsePath("#T7")) // depth 3 chain: #Item <- T5 <- T6 <- T7
	for _, c := range []struct {
		name string
		src  []byte
	}{{"good", item}, {"bad", bad}} {
		var ds []time.Duration
		var n int
		for r := 0; r < 500; r++ {
			t0 := time.Now()
			n = len(checkItemWalk(ctx, tmpl, "gen/T7.md", c.src))
			ds = append(ds, time.Since(t0))
		}
		fmt.Printf("check one %s item against #T7 (yaml parse + unify + validate + findings): %v, p95 %v, findings=%d\n",
			c.name, median(ds), ds[len(ds)*95/100], n)
	}
	// The same check in a fresh context each time (no shared cache with earlier checks).
	var ds []time.Duration
	for r := 0; r < 50; r++ {
		c2 := cuecontext.New()
		m2 := c2.CompileString(src, cue.Filename("gen.cue"))
		t0 := time.Now()
		checkItemWalk(c2, m2.LookupPath(cue.ParsePath("#T7")), "gen/T7.md", item)
		ds = append(ds, time.Since(t0))
	}
	fmt.Printf("first check in a fresh context (template not yet evaluated): %v\n", median(ds))

	// Memory: does a long-running daemon grow when it checks in one context? (CUE contexts keep values.)
	var before, after = memMB(), 0.0
	for r := 0; r < 5000; r++ {
		checkItemWalk(ctx, tmpl, "gen/T7.md", item)
	}
	after = memMB()
	fmt.Printf("heap after 5000 checks in one context: %.1f MB -> %.1f MB\n", before, after)
}

func contracts() {
	fmt.Println("\n== the real contracts.cue (read only)")
	p := "../../../../../ch6/i2/contracts/contracts.cue"
	src, err := os.ReadFile(p)
	must(err)
	var ds []time.Duration
	var v cue.Value
	var ctx *cue.Context
	for r := 0; r < 5; r++ {
		t0 := time.Now()
		ctx = cuecontext.New()
		v = ctx.CompileBytes(src, cue.Filename("contracts.cue"))
		must(v.Validate())
		ds = append(ds, time.Since(t0))
	}
	fmt.Printf("compile + validate contracts.cue (%d lines): %v\n", strings.Count(string(src), "\n"), median(ds))
	// A bad #Finding as a reader would get it: a missing remedy, a wrong severity, an unknown field.
	msg := ctx.CompileString(`{type: "finding", v: 1, id: "x", rule: "r", severity: "fatal", cause: "c", expectation: "e", link: "l", colour: "red"}`, cue.Filename("msg.json"))
	err = v.LookupPath(cue.ParsePath("#Finding")).Unify(msg).Validate(cue.Concrete(true), cue.All())
	for _, e := range errors.Errors(err) {
		f, a := e.Msg()
		fmt.Printf("  #Finding check (validate): path=%v pos=%v msg=%q\n", e.Path(), e.Position(), fmt.Sprintf(f, a...))
	}
	var out []finding
	walk(v.LookupPath(cue.ParsePath("#Finding")), msg, nil, "msg.json", 1, &out)
	for _, x := range out {
		fmt.Printf("  #Finding check (walk): %s [%s] expected %s. %s\n", x.Path, x.Kind, x.Expectation, x.Remedy)
	}
}

func memMB() float64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / 1e6
}
