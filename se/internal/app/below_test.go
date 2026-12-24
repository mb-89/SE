package app

import (
	"os"
	"path/filepath"
	"testing"

	"se/internal/io/files"
	"se/internal/io/port"
	"se/internal/io/vcs"
)

// otherGit is a Git door that reads other repositories, as the one of the machine does.
type otherGit struct {
	*vcs.Fake
	of map[string]*vcs.Fake
}

func (g otherGit) Of(dir string) port.Origins { return g.of[dir] }

// WQ5.1: the queue of a project that only se-flow manages is of the origin of that project, which the Git door of the call reads.
func TestTheQueueOfAProjectBelowIsOfItsOrigin(t *testing.T) {
	top, cache := t.TempDir(), t.TempDir()
	for p, text := range map[string]string{filepath.Join(top, ".git", "config"): "x",
		filepath.Join(cache, "acme__app.waiting.json"): `{"read":"2026-12-14T09:00:00Z","waiting":[{"card":"acme/app#12","state":"wait-input"}]}`} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	x, _ := world(t, false)
	x.Env = map[string]string{"FLOW_CACHE": cache}
	below := vcs.NewFake(files.NewFake(files.Rules{}))
	if err := below.Init("main"); err != nil {
		t.Fatal(err)
	}
	if err := below.AddRemote("origin", "https://github.com/acme/app.git"); err != nil {
		t.Fatal(err)
	}
	here := vcs.NewFake(files.NewFake(files.Rules{}))
	x.VCS = otherGit{here, map[string]*vcs.Fake{top: below}}
	if w := queueOf(x, top); len(w.Packages) != 1 {
		t.Errorf("the queue of the project below: %+v; want one card", w)
	}
	x.VCS = here
	if w := queueOf(x, top); !w.Read.IsZero() {
		t.Errorf("a Git door that reads no other repository: %+v; want not known", w)
	}
}
