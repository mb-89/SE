package work

import (
	"cmp"
	"encoding/json"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/issues"
	"se/internal/msg"
)

// PackagesName is the value of the person's queue: the packages that wait for the person (WQ5.1).
const PackagesName = "work/packages"

// Waiting is the person's queue as se-flow read it last. Its zero value says that it is not known.
type Waiting struct {
	Read     time.Time // when se-flow read the cards from GitHub
	Packages []msg.Message
}

// waitingIn reads the queue from the file that se-flow writes beside its saved copy of GitHub's answers at each read of
// all cards (se-flow, contract/flow.cue: #Waiting). SE asks GitHub nothing: se-flow is the one reader. The cards are
// those that se-flow's command waiting lists.
func waitingIn(data []byte) Waiting {
	var f struct {
		Read    time.Time
		Waiting []struct{ Card, State string }
	}
	if json.Unmarshal(data, &f) != nil || f.Read.IsZero() {
		return Waiting{}
	}
	w := Waiting{Read: f.Read, Packages: []msg.Message{}}
	for _, c := range f.Waiting {
		state := map[string]string{"wait-input": "input waiting", "wait-output": "output waiting"}[c.State]
		if state == "" {
			return Waiting{} // a newer se-flow with states that this SE does not know: a part of the queue is no count
		}
		w.Packages = append(w.Packages, &msg.Package{Type: "package", V: msg.Version("package"), ID: c.Card, Issue: c.Card, State: state})
	}
	return w
}

// originOf gives owner/name of the GitHub origin of the repository at top; "" for none.
func originOf(top string) string {
	g := &vcs.Real{Dir: top}
	defer func() { _ = g.Close() }()
	return issues.Origin(g)
}

// savedQueue gives the reader of the queue of the repository that origin names. A repository with no GitHub origin, and
// a machine where se-flow keeps no copy, have no queue. It calls origin once, so a later read is one small file.
func savedQueue(env map[string]string, origin func() string) func() Waiting {
	name := sync.OnceValue(func() string { return queueFile(origin()) })
	return func() Waiting {
		dir := copyFolder(env, runtime.GOOS)
		if dir == "" || name() == "" {
			return Waiting{}
		}
		b, err := files.Real{Root: dir, Clock: clock.Real{}}.Read(name())
		if err != nil {
			return Waiting{}
		}
		return waitingIn(b)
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
	home := env["HOME"]
	if goos == "windows" {
		home = env["USERPROFILE"]
	}
	if home != "" {
		home = filepath.Join(home, ".cache")
	}
	if c := cmp.Or(env["XDG_CACHE_HOME"], home); c != "" {
		return filepath.Join(c, "se-flow")
	}
	return ""
}
