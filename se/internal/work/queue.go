package work

import (
	"cmp"
	"encoding/json"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/files/wholefile"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
)

// PackagesName is the value of the person's queue: the packages that wait for the person (WQ5.1).
const PackagesName = "work/packages"

// Waiting is the person's queue as se-flow read it last. Its zero value says that it is not known.
type Waiting struct {
	Read     time.Time // when se-flow read the cards from GitHub
	Packages []msg.Message
	File     string // the name of its file, one for each repository; "" with no GitHub origin
}

// waitingIn reads the queue from the file that se-flow writes beside its saved copy of GitHub's answers at each read of
// all cards (se-flow, contract/flow.cue: #Waiting). SE asks GitHub nothing: se-flow is the one reader. The cards are
// those that se-flow's command waiting lists.
func waitingIn(data []byte) Waiting {
	var f struct {
		Read    time.Time
		Waiting []struct{ Card, State string }
	}
	if json.Unmarshal(data, &f) != nil || f.Read.IsZero() || f.Waiting == nil {
		return Waiting{} // also with no list: only an empty one says that no card waits
	}
	w := Waiting{Read: f.Read, Packages: []msg.Message{}}
	for _, c := range f.Waiting {
		state := map[string]string{"wait-input": "input waiting", "wait-output": "output waiting"}[c.State]
		if state == "" || c.Card == "" {
			return Waiting{} // a newer se-flow with states or fields that this SE does not know: a part of the queue is no count
		}
		w.Packages = append(w.Packages, &msg.Package{Type: "package", V: msg.Version("package"), ID: c.Card, Issue: c.Card, State: state})
	}
	return w
}

// originOf gives owner/name of the GitHub origin of the repository at top; "" for none.
func originOf(mem filerules.Memory, top string) (string, error) {
	g := &vcs.Real{Dir: top, Memory: mem}
	defer func() { _ = g.Close() }()
	return sio.Origin(g)
}

// gitSettings gives a mark of the repository's own Git settings at top, which hold its remotes: each change of them
// changes it. It starts no git.
func gitSettings(top string) string {
	dir, _ := gitwords.Common(top, wholefile.ReadWhole)
	return programs.StampOf(filepath.Join(dir, "config"))
}

// SavedQueue gives the reader of the queue of the repository at top. Keep it: it asks git only when an origin can be new.
func SavedQueue(mem filerules.Memory, env map[string]string, top string) func() Waiting {
	return savedQueue(env, func() string { return gitSettings(top) }, func() (string, error) { return originOf(mem, top) })
}

// savedQueue gives the reader of the queue of the repository that origin names. A repository with no GitHub origin, and
// a machine where se-flow keeps no copy, have no queue. It calls origin again only when settings, the mark of what origin
// reads, changed or origin failed: so another read is one small file and two looks at the disk.
func savedQueue(env map[string]string, settings func() string, origin func() (string, error)) func() Waiting {
	var mu sync.Mutex
	var name, at string
	return func() Waiting {
		mu.Lock()
		defer mu.Unlock()
		if now := settings(); now != at {
			repo, err := origin()
			if err != nil {
				return Waiting{File: name}
			}
			name, at = queueFile(repo), now
		}
		dir := copyFolder(env, runtime.GOOS)
		if dir == "" || name == "" {
			return Waiting{File: name}
		}
		b, err := files.Real{Root: dir, Clock: clock.Real{}}.Read(name)
		if err != nil {
			return Waiting{File: name}
		}
		w := waitingIn(b)
		w.File = name
		return w
	}
}

// queueFile gives the name of the queue's file for repo, owner/name; "" for none.
func queueFile(repo string) string {
	if repo == "" {
		return ""
	}
	return strings.ToLower(strings.Replace(repo, "/", "__", 1)) + ".waiting.json"
}

// copyFolder gives the folder of se-flow's saved copy, as se-flow finds it: FLOW_CACHE, else se-flow in XDG_CACHE_HOME,
// else in .cache of the home folder. "" when there is none (FLOW_CACHE=off).
func copyFolder(env map[string]string, goos string) string {
	switch c := env["FLOW_CACHE"]; c {
	case "":
	case "off":
		return ""
	default:
		return c
	}
	home := sio.HomeOn(goos, env)
	if home != "" {
		home = filepath.Join(home, ".cache")
	}
	if c := cmp.Or(env["XDG_CACHE_HOME"], home); c != "" {
		return filepath.Join(c, "se-flow")
	}
	return ""
}
