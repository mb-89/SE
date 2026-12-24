package fakefiles

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/filerules"
)

// #2943: Holder gives the repository that holds a path outside this repository, and whether it is an SE project.
func TestFakeHolder(t *testing.T) {
	f := NewFake(filerules.Rules{Repo: "/w/proj", Temp: "/tmp/se"})
	f.Repos = map[string]bool{"/w/flow": false, "/w/other": true}
	f.Link("/v", "/w")
	for _, c := range []struct {
		p    string
		want sio.Holder
		ok   bool
	}{
		{"/w/flow/src/a.go", sio.Holder{Top: "/w/flow", Path: "src/a.go"}, true},
		{"/w/flow", sio.Holder{Top: "/w/flow", Path: "."}, true},
		{"/v/other/se.yaml", sio.Holder{Top: "/w/other", Path: "se.yaml", SE: true}, true},
		{"/w/proj/a.md", sio.Holder{}, false}, // this repository is no other one
		{"/w/a.md", sio.Holder{}, false},
		{"/etc/hosts", sio.Holder{}, false},
		{"a.md", sio.Holder{}, false},
	} {
		if got, ok := f.Holder(c.p); got != c.want || ok != c.ok {
			t.Errorf("%s: %+v %v, want %+v %v", c.p, got, ok, c.want, c.ok)
		}
	}
	if in, err := f.At("sub"); err != nil {
		t.Fatal(err)
	} else if _, ok := in.Holder("/w/flow/x"); !ok {
		t.Error("At keeps no Repos")
	}
}
