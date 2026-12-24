package testsel

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/io/doorset"
	"se/internal/io/osdoor"
)

// F40: chk-044 is info when the OS door's suite passes, a warning naming the failed case when it fails.
func TestOSSuite(t *testing.T) {
	win := osdoor.NewFake("windows")
	got, err := OSSuiteCall(doorset.IO{OS: win}, json.RawMessage(`{"tested_on": ["linux"]}`))
	f, _ := got.(api.Finding)
	if err != nil || f.Rule != "chk-044" || f.Severity != "info" || f.Remedy == "" || strings.Contains(f.Cause, "warning") ||
		!strings.Contains(f.Cause, "windows 11 24H2") || !strings.Contains(f.Cause, "tested on linux") {
		t.Fatalf("pass: %+v %v", f, err)
	}
	win.Fail = []string{"install git"}
	if f, err := OSSuite(doorset.IO{OS: win}, []string{"linux"}); err != nil || f.Severity != "warning" || !strings.Contains(f.Cause, "C44.u7") {
		t.Fatalf("fail: %+v %v", f, err)
	}
	if _, err := OSSuite(doorset.IO{}, nil); err == nil {
		t.Fatal("no OS door: no error")
	}
}
