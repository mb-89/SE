package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// PG2.2: a command that runs in a folder of the project takes the files that it names from there.
func TestAFileOfACommandIsFromItsFolder(t *testing.T) {
	for _, c := range []struct{ file, to, wantFile, wantTo string }{
		{"back.html", "f2.md", "docs/req/back.html", "docs/req/f2.md"},
		{"../../back.html", `..\new.md`, "back.html", "docs/new.md"},
		{"/home/p/back.html", "/r/docs/new.md", "/home/p/back.html", "docs/new.md"},
	} {
		h := hubkit.New(t, "shell")
		h.Script(hubkit.Call{Name: "pages/form", Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": "Saved 1 answer in docs/new.md."}}`)})
		x := doorset.IO{Files: fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Repo: "/r"}), Dir: "/r/docs/req",
			Clock: clock.NewFake(time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}, Hub: h.Hub()}
		var out, errs strings.Builder
		if code := Run([]string{"form", c.file, "--to", c.to}, strings.NewReader(""), &out, &errs, x); code != 0 {
			t.Fatalf("%+v: %d %s", c, code, errs.String())
		}
		var ask msg.Request
		if err := json.Unmarshal(h.Made()[0].Ask, &ask); err != nil || ask.Args["file"] != c.wantFile || ask.Args["to"] != c.wantTo {
			t.Errorf("%+v: %v", c, ask.Args)
		}
	}
}
