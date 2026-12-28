package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
)

// The status bar's counts Q, N and S have their writers in a daemon of its own (AB5.6, SE_REAL=1): Q is the cards that
// se-flow saved as waiting, N the open notes, S the items that name nothing they serve. Each count with nothing to count
// is 0, and each follows its source with no new chat.
func TestRealTheCountsHaveTheirWriters(t *testing.T) {
	d := startWorld(t)
	put := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const item = "---\nid: F1\nkind: requirement\ntraces: [UC1]\n---\n\nIt works.\n"
	f1, cache := filepath.Join(d.proj, "docs", "F1.md"), filepath.Join(d.home, "flow")
	d.env = append(d.env, "FLOW_CACHE="+cache)
	put(filepath.Join(d.proj, "docs", "UC1.md"), "---\nid: UC1\nkind: story\n---\n\nUse it.\n")
	put(f1, item)
	put(filepath.Join(cache, "acme__app.waiting.json"), `{"repo":"acme/app","read":"2026-12-14T09:00:00.123Z",`+
		`"waiting":[{"card":"acme/app#12","state":"wait-input"},{"card":"acme/app#3","state":"wait-output"}]}`)
	d.run("", "git", "remote", "add", "origin", "https://github.com/acme/app.git")
	d.commit(t)
	shows := func(what string, want ...string) {
		t.Helper()
		var got, missing string
		for i := 0; i < 120; i++ {
			got, missing = d.run("", d.se, "status"), ""
			for _, w := range want {
				if !strings.Contains(got+" ", " "+w+" ") {
					missing = w
				}
			}
			if missing == "" {
				t.Logf("%s: %q", what, got)
				return
			}
			<-clock.Real{}.After(500 * time.Millisecond)
		}
		t.Errorf("%s: se status shows no %s: %q", what, missing, got)
	}
	shows("two cards wait, no note, each item names one", "Q 2", "N 0", "S 0")
	d.run("", d.se, "note", "the pump is loud")
	put(f1, strings.Replace(item, "UC1", "UC9", 1))
	shows("a note, and an item that names nothing", "Q 2", "N 1", "S 1")
	put(f1, item)
	shows("the item names one again", "Q 2", "N 1", "S 0")
}
