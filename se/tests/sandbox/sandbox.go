// Package sandbox is the sandbox repository of SB1: a fixed seed project, one reset to that seed, and a rule that
// lets no exchange reach a repository other than the sandbox.
package sandbox

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files/ondisk"
	"se/internal/io/vcport"
	"se/internal/io/vcs"
	"se/internal/msg"
)

// Options are what a reset needs.
type Options struct {
	URL     string                // the sandbox repository
	VCS     vcport.VersionControl // the clone of the sandbox; its remote origin leads to URL
	Tree    sio.Files             // the clone's working tree
	Port    sio.HubPort           // the port of the instance vc for log/append; nil: no log
	Session string                // the session of the log line; "" gives "se"
}

// Result tells what a reset did.
type Result struct {
	ID      string // the commit of main that holds the seed
	Changed bool   // false: main was at the seed already; nothing was committed or pushed
	Line    string // the text of the log line
	Warning string // a log/append that failed
}

const (
	origin = "origin"
	branch = "main"
	// person is the writer of the seed files (S11): the clone's files door has no owner table, so each path is the
	// person's, and the files door takes a write with no element name.
	person = ""
	// Message is the message of a reset commit.
	Message = "sandbox: reset to the seed"
)

// Seed gives the files of the seed project: a project SE knows, with one item. A new map each call.
func Seed() map[string][]byte {
	return map[string][]byte{
		"se.yaml": []byte("project:\n  name: se-sandbox\n"),
		"README.md": []byte("# SE sandbox\n\nA sandbox for SE's spikes and tests. `go run ./tests/sandbox/reset` in SE's " +
			"`se/` folder resets it to this seed. Do not keep work here.\n"),
		"docs/F1.md": []byte("---\nid: F1\ntitle: Greet\n---\n# F1 Greet\n\nThe tool prints a greeting.\n"),
	}
}

// Real gives the options of a reset of the clone in the folder dir with the real git and files doors; env holds
// more variables for git.
func Real(dir, url string, env ...string) Options {
	return Options{URL: url, VCS: &vcs.Real{Dir: dir, Env: env}, Tree: ondisk.Real{Root: dir}}
}

// Close ends the kept git of the real modules: it holds the clone's folder.
func (o Options) Close() {
	if g, ok := o.VCS.(*vcs.Real); ok {
		_ = g.Close()
	}
}

func refuse(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy)
}

// Reset makes the sandbox's main hold the seed (S3, S4): it moves the clone to the sandbox's main, makes the
// tracked files equal the seed, commits, moves main there and pushes it. At the seed it commits and pushes nothing.
// The clone ends on main. Each exchange goes through the sentinel; a clone whose origin is not the sandbox is refused
// before anything changes (S6).
func Reset(o Options) (Result, error) {
	if strings.TrimSpace(o.URL) == "" {
		return Result{}, refuse(errid.TestsSandboxUrl, "no sandbox URL is given", "a reset names the sandbox repository",
			"give the URL with -url or SE_SANDBOX_URL")
	}
	g := NewGuard(o.VCS, o.URL)
	if err := g.check(origin); err != nil {
		return Result{}, err
	}
	if err := g.Fetch(origin, branch); err != nil && !errors.Is(err, sio.ErrNotFound) { // an empty sandbox has no main
		return Result{}, err
	}
	var now map[string][]byte // the committed files the seed replaces
	r := Result{}
	log, err := g.Log(origin + "/" + branch)
	if err == nil && len(log) > 0 { // else the sandbox is empty: the seed starts on the unborn branch (S4)
		r.ID = log[0].ID
		if err := g.Checkout(r.ID); err != nil {
			return Result{}, err
		}
		if now, err = committed(g, r.ID); err != nil {
			return Result{}, err
		}
	}
	r.Line = fmt.Sprintf("sandbox: %s is at the seed", o.URL)
	if seed := Seed(); !equal(now, seed) {
		if r.ID, err = write(g, o.Tree, now, seed); err != nil {
			return Result{}, err
		}
		r.Changed = true
		r.Line = fmt.Sprintf("sandbox: reset %s to the seed at %s", o.URL, short(r.ID))
	}
	if b, _ := g.Branch(); b != branch {
		if err := g.FastForward(branch, r.ID); err != nil {
			return Result{}, refuse(errid.TestsSandboxClone, fmt.Sprintf("the clone's %s cannot move to the seed: %v", branch, err),
				"the clone's "+branch+" is behind the sandbox's", "delete the clone and clone the sandbox again")
		}
		if err := g.Checkout(branch); err != nil {
			return Result{}, err
		}
	}
	if r.Changed {
		if err := g.Push(origin, branch); err != nil {
			return Result{}, err
		}
	}
	r.Warning = logLine(o, r.Line)
	return r, nil
}

// committed gives the files of commit id.
func committed(g vcport.VersionControl, id string) (map[string][]byte, error) {
	paths, err := g.Files(id)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(paths))
	for _, p := range paths {
		if out[p], err = g.Show(id, p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func equal(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for p, x := range a {
		if y, ok := b[p]; !ok || !bytes.Equal(x, y) {
			return false
		}
	}
	return true
}

// write makes the tracked files of the working tree the seed and commits them: the seed's paths and the removed
// ones only, so an untracked file of the clone stays out of the sandbox.
func write(g vcport.VersionControl, tree sio.Files, now, seed map[string][]byte) (string, error) {
	var paths []string
	for p := range now {
		if _, ok := seed[p]; !ok {
			if err := tree.Remove(p, person); err != nil {
				return "", err
			}
			paths = append(paths, p)
		}
	}
	for p, b := range seed {
		if err := tree.Write(p, b, person); err != nil {
			return "", err
		}
		paths = append(paths, p)
	}
	slices.Sort(paths)
	return g.Commit(Message, nil, paths)
}

func short(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

// logLine sends the line to log/append as an operation (S8). It gives a warning when the log refuses or fails.
func logLine(o Options, line string) string {
	if o.Port == nil {
		return ""
	}
	session := o.Session
	if session == "" {
		session = "se"
	}
	if _, err := o.Port.Call("log/append", &msg.Log{Session: session, Kind: "operation", Text: line}); err != nil {
		return "the log did not take the line: " + err.Error()
	}
	return ""
}

// Same says whether two URLs lead to the same repository (S7).
func Same(a, b string) bool {
	x, y := key(a), key(b)
	return x != "" && x == y
}

// key gives the form two URLs of one repository share: github.com/<owner>/<name> for a GitHub URL, the cleaned
// path otherwise.
func key(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	host, rest := "", u
	switch {
	case strings.Contains(u, "://"):
		_, after, _ := strings.Cut(u, "://")
		host, rest, _ = strings.Cut(after, "/")
		if _, h, ok := strings.Cut(host, "@"); ok {
			host = h
		}
	case strings.Contains(u, "@") && strings.Contains(u, ":"): // git@host:owner/name
		_, after, _ := strings.Cut(u, "@")
		host, rest, _ = strings.Cut(after, ":")
	}
	host = strings.ToLower(host)
	if h, _, ok := strings.Cut(host, ":"); ok { // a port
		host = h
	}
	rest = strings.TrimSuffix(strings.TrimSuffix(rest, "/"), ".git")
	if host == "" {
		return path.Clean(strings.ReplaceAll(rest, "\\", "/"))
	}
	if host == "github.com" {
		rest = strings.ToLower(rest) // GitHub names do not depend on case
	}
	return host + "/" + strings.Trim(path.Clean("/"+rest), "/")
}

// Guard is a version control port that exchanges only with the sandbox (S5): each Fetch, Push and PushWithLease
// to a remote, by name or as a URL, that does not lead to URL is refused, and nothing is called.
type Guard struct {
	vcport.VersionControl
	URL string
}

// NewGuard wraps v.
func NewGuard(v vcport.VersionControl, url string) *Guard { return &Guard{VersionControl: v, URL: url} }

// check refuses a remote that does not lead to the sandbox.
func (g *Guard) check(remote string) error {
	url := remote
	remotes, err := g.VersionControl.Remotes()
	if err != nil {
		return err
	}
	for _, r := range remotes {
		if r.Name == remote {
			url = r.URL
		}
	}
	if Same(url, g.URL) {
		return nil
	}
	return refuse(errid.TestsSandboxUrl, fmt.Sprintf("%s leads to %s, not to the sandbox %s", remote, url, g.URL),
		"the sandbox exchanges only with the sandbox repository",
		"use a clone of the sandbox whose origin is "+g.URL)
}

func (g *Guard) Fetch(remote, branch string) error {
	if err := g.check(remote); err != nil {
		return err
	}
	return g.VersionControl.Fetch(remote, branch)
}

func (g *Guard) Push(remote, ref string) error {
	if err := g.check(remote); err != nil {
		return err
	}
	return g.VersionControl.Push(remote, ref)
}

func (g *Guard) PushWithLease(remote, branch, expect string) error {
	if err := g.check(remote); err != nil {
		return err
	}
	return g.VersionControl.PushWithLease(remote, branch, expect)
}

// New gives the new repository's port, guarded.
func (g *Guard) New(dir string) (vcport.VersionControl, error) {
	v, err := g.VersionControl.New(dir)
	if err != nil {
		return nil, err
	}
	return NewGuard(v, g.URL), nil
}
