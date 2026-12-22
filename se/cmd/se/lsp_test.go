package main

import (
	"fmt"
	"strings"
	"testing"
)

// se lsp gives an editor the values of a port from the catalog and the modules built into se (MOD1.14, F44.e).
func TestLSPOffersTheValuesBuiltIn(t *testing.T) {
	var in, out, errs strings.Builder
	for _, m := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"file:///c%3A/w/se.yaml","text":"components:\n  se:\n    connect:\n      work.status: \n"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"textDocument/completion","params":{"textDocument":{"uri":"file:///c%3A/w/se.yaml"},"position":{"line":3,"character":19}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"shutdown"}`,
		`{"jsonrpc":"2.0","method":"exit"}`,
	} {
		fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(m), m)
	}
	if code := serveLSP(strings.NewReader(in.String()), &out, &errs); code != 0 || errs.String() != "" {
		t.Errorf("se lsp: %d %q", code, errs.String())
	}
	if !strings.Contains(out.String(), `"label":"work/state"`) {
		t.Errorf("se lsp offers no work/state for work.status: %s", out.String())
	}
	if code := serveLSP(strings.NewReader(""), &out, &errs); code != 1 || !strings.Contains(errs.String(), "no shutdown") {
		t.Errorf("an editor that goes with no shutdown: %d %q", code, errs.String())
	}
}
