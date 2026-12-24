package known

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The file as se-flow writes it (se-flow, src/node/cache.js: waiting).
const savedTwo = `{"repo":"acme/app","read":"2026-12-14T09:00:00.123Z","waiting":[{"card":"acme/app#12","state":"wait-input"},{"card":"acme/lib#3","state":"wait-output"}]}`

// WQ5.1: the queue is the file that se-flow writes beside its saved copy, for the repository of origin.
func TestTheQueueIsWhatSeFlowSaved(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "acme__app.waiting.json")
	write := func(text string) {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"FLOW_CACHE": dir}
	asked := 0
	same := func() string { return "settings" }
	read := savedQueue(env, same, func() (string, error) { asked++; return "Acme/App", nil })
	if w := read(); !w.Read.IsZero() || w.Packages != nil {
		t.Errorf("no file: %+v; want not known", w)
	}
	write(savedTwo)
	if w := read(); len(w.Packages) != 2 || !w.Read.Equal(time.Date(2026, 12, 14, 9, 0, 0, 123e6, time.UTC)) {
		t.Errorf("two cards: %+v", w)
	}
	for what, text := range map[string]string{
		"a broken file":                      `{"read":`,
		"no time":                            `{"waiting":[]}`,
		"no list":                            `{"read":"2026-12-14T09:00:00Z","cards":[{"card":"acme/app#12","state":"wait-input"}]}`,
		"a list that is null":                `{"read":"2026-12-14T09:00:00Z","waiting":null}`,
		"a card with no name":                `{"read":"2026-12-14T09:00:00Z","waiting":[{"ref":"acme/app#12","state":"wait-input"}]}`,
		"a state that this SE does not know": `{"read":"2026-12-14T09:00:00Z","waiting":[{"card":"acme/app#12","state":"wait-more"}]}`,
	} {
		write(text)
		if w := read(); !w.Read.IsZero() {
			t.Errorf("%s: %+v; want not known", what, w)
		}
	}
	if asked != 1 {
		t.Errorf("Git was asked %d times for the origin; want once", asked)
	}
	write(savedTwo)
	if w := savedQueue(env, same, func() (string, error) { return "", nil })(); !w.Read.IsZero() {
		t.Errorf("no origin on GitHub: %+v; want not known", w)
	}
}

// Git is asked for the origin again when the repository's settings changed, and after it failed: so an origin that comes
// or changes while the hub runs is seen at the next read.
func TestTheQueueFollowsTheOrigin(t *testing.T) {
	dir, top := t.TempDir(), t.TempDir()
	put := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(dir, "acme__app.waiting.json"), savedTwo)
	put(filepath.Join(dir, "acme__new.waiting.json"), `{"read":"2026-12-14T09:00:00Z","waiting":[]}`)
	origin, fails, asked := "", errors.New("git did not start"), 0
	read := savedQueue(map[string]string{"FLOW_CACHE": dir}, func() string { return gitSettings(top) },
		func() (string, error) { asked++; return origin, fails })
	want := func(what, file string, n, asks int) {
		t.Helper()
		asked = 0
		for range 2 {
			if w := read(); w.File != file || len(w.Packages) != n || w.Read.IsZero() != (n < 0) && file != "" {
				t.Errorf("%s: %+v; want %d cards of %q", what, w, n, file)
			}
		}
		if asked != asks {
			t.Errorf("%s: Git was asked %d times in two reads; want %d", what, asked, asks)
		}
	}
	want("no repository", "", 0, 0)
	config := filepath.Join(top, ".git", "config")
	put(config, "[core]\n")
	want("git fails", "", 0, 2)
	fails = nil
	want("no origin", "", 0, 1)
	origin = "acme/app"
	put(config, "[core]\n[remote]\n")
	want("an origin comes", "acme__app.waiting.json", 2, 1)
	origin = "acme/new"
	put(config, "[core]\n[remote] # new\n")
	want("the origin changes", "acme__new.waiting.json", 0, 1)
}

// The folder is the one that se-flow finds (se-flow, src/node/cache.js: folder).
func TestTheFolderOfTheSavedCopy(t *testing.T) {
	for _, c := range []struct {
		goos, want string
		env        map[string]string
	}{
		{"linux", "/c", map[string]string{"FLOW_CACHE": "/c", "XDG_CACHE_HOME": "/x", "HOME": "/h"}},
		{"linux", "", map[string]string{"FLOW_CACHE": "off", "HOME": "/h"}},
		{"linux", filepath.Join("/x", "se-flow"), map[string]string{"XDG_CACHE_HOME": "/x", "HOME": "/h"}},
		{"linux", filepath.Join("/h", ".cache", "se-flow"), map[string]string{"HOME": "/h", "USERPROFILE": "/u"}},
		{"windows", filepath.Join("/u", ".cache", "se-flow"), map[string]string{"HOME": "/h", "USERPROFILE": "/u"}},
		{"linux", "", nil},
	} {
		if got := copyFolder(c.env, c.goos); got != c.want {
			t.Errorf("%s %v: %q; want %q", c.goos, c.env, got, c.want)
		}
	}
}
