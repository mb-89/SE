// Command leak measures native heap growth per check, per case, with one CUE context per model.
package main

import (
	"encoding/json"
	"fmt"
	"runtime"

	"cuewasm/check"
)

func heap() float64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

func main() {
	item := func(n string) string { b, _ := check.Data.ReadFile("data/items/" + n); return string(b) }
	req := func(model, def, file, kind, body string) []byte {
		b, _ := json.Marshal(check.Request{Model: model, Def: def, File: file, Kind: kind, Body: body})
		return b
	}
	cases := map[string][]byte{
		"F43 item":   req("templates", "#Requirement", "F43.md", "item", item("F43.md")),
		"S1 item":    req("templates", "#StepItem", "S1-bad.md", "item", item("S1-bad.md")),
		"#Finding":   req("contracts", "#Finding", "msg.json", "json", `{"type": "finding", "v": 1, "id": "x", "rule": "r", "severity": "fatal", "cause": "c", "expectation": "e", "link": "l", "colour": "red"}`),
	}
	for _, name := range []string{"F43 item", "S1 item", "#Finding"} {
		models := map[string]*check.Model{"templates": check.Templates(), "contracts": check.Contracts()}
		h0 := heap()
		defer runtime.KeepAlive(models)
		for i := 0; i < 5000; i++ {
			check.Handle(models, cases[name])
		}
		h1 := heap(); runtime.KeepAlive(models)
		fmt.Printf("%-10s heap growth over 5000 checks in one context: %.1f MB (%.1f KB per check)\n", name, h1-h0, (h1-h0)*1024/5000)
	}
}
