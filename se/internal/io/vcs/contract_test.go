package vcs

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs/gitwords"
	"se/internal/resolve"
)

// rig is one git module on a repository with one commit ("start") on main, and the ways a test changes the world.
// Its commits carry the author and the date of the rig.
type rig struct {
	g      sio.VersionControl
	id     sio.Identity // the identity door, beside the module
	author string
	write  func(path, text string)
	read   func(path string) string // "" when the file is not there
	remove func(path string)
	branch func(name string)        // a new branch at HEAD, checked out
	remote func(name string) string // a bare remote that takes pushes; it gives its URL
	// outside commits the file with the text as another git process would (not through the module)
	outside func(path, text, message string)
	refuse  func(name, reason string)             // a bare remote whose pre-receive hook refuses
	norepo  func(t *testing.T) sio.VersionControl // the module on a folder that is not a repository
	config  func(key, value string)               // git config in the repository
	stage   func(path string)                     // git add of the path (the fake: Fake.Stage)
	orphan  func(name string)                     // a new branch with no commit, checked out
	join    func(ref string) string               // a merge of ref, whose history is another one: its id
	head    func(remote, branch string)           // the branch the remote's HEAD names (origin/HEAD)
	// refs gives every ref by its full name with the commit it names, tags peeled (git for-each-ref)
	refs func() map[string]string
	// far gives the commit messages of a branch on the remote's side (the bare repository), newest first; false
	// when the remote has no such branch
	far func(remote, branch string) ([]string, bool)
	// elsewhere is another worker's commit on the remote's branch, pushed there not through the module; it gives
	// the commit's id. A branch the remote does not have starts at the remote's main.
	elsewhere func(remote, branch, message string) string
	// spare gives a new folder outside the repository that is not there yet (WE1.1 D-1)
	spare func() string
	// worktree gives the branch and the commit the working tree in dir is on; ok is false when dir holds no
	// working tree of the repository
	worktree func(dir string) (branch, head string, ok bool)
	// beside makes the branch at main with a working tree in the folder dir, not through the module
	beside func(dir, branch string)
	// tagElsewhere is another worker's tag on the remote's main, pushed there not through the module
	tagElsewhere func(remote, name string)
	// below is the module on a folder below the top, as when git did not say in time which folder is the top
	below func(dir string) sio.VersionControl
	// pull is a pull request at the remote's main, as GitHub keeps one: refs/pull/<n>/head, and a merge while it is open
	pull func(remote string, n int, open bool)
	// clone is a new machine: a clone of the remote's repository (git clone), as a module of its own
	clone func(remote string) sio.VersionControl
}

// date is the date of the rig's commits.
var date = time.Date(2026, 12, 8, 19, 27, 20, 0, time.UTC)

// The contract suite of C37, run against the fake always and against the real module when SE_REAL=1 (the real
// suite pushes to a local bare repository, never to a service).
func suite(t *testing.T, make func(t *testing.T) rig) {
	t.Run("outgoing: the addresses, the commits that the remote lacks and the lines that they add", func(t *testing.T) { // WQ4.4
		r := make(t)
		url := r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Fetch("origin", "main"); err != nil {
			t.Fatal(err)
		}
		r.write("a b.md", "one\ntwo\nthree\n")
		first, err := r.g.Commit("first\n\n+ a line", nil, []string{"a b.md"})
		if err != nil {
			t.Fatal(err)
		}
		r.write("a b.md", "one\ntwo and more\nthree\n++ four\nfive\n")
		if _, err = r.g.Commit("second", nil, []string{"a b.md"}); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Tag("v1", "the message of v1"); err != nil {
			t.Fatal(err)
		}
		added := func(sent []sio.Sent) string {
			var out []string
			for _, c := range sent {
				subject, _, _ := strings.Cut(c.Message, "\n")
				out = append(out, subject)
				for _, a := range c.Adds {
					out = append(out, fmt.Sprintf("%s:%d %q", a.Path, a.Line, a.Text))
				}
			}
			return strings.Join(out, "; ")
		}
		const want = `second; a b.md:2 "two and more"; a b.md:4 "++ four\nfive"; first; a b.md:1 "one\ntwo\nthree"`
		for _, to := range []string{"origin", url} { // the address of a remote counts as the remote
			at, sent, err := r.g.Outgoing(to, "HEAD", 0, nil)
			if err != nil || !slices.Equal(at, []string{url}) || added(sent) != want {
				t.Errorf("to %s: %v %v %s; want %s to %s", to, at, err, added(sent), want, url)
			} else if last := sent[len(sent)-1]; last.ID != first || last.Author != r.author || last.Message != "first\n\n+ a line" {
				t.Errorf("the first commit: %+v", last)
			}
		}
		if _, sent, err := r.g.Outgoing("https://github.com/o/r.git", "HEAD", 0, nil); err != nil || len(sent) != 3 {
			t.Errorf("to an unknown place: %d commits, %v; want the whole history", len(sent), err)
		}
		if at, _, err := r.g.Outgoing("origin", "HEAD", 10, nil); !errors.Is(err, sio.ErrTooMuch) || len(at) != 1 {
			t.Errorf("with a limit: %v %v; want ErrTooMuch and the address", at, err)
		}
		if _, sent, err := r.g.Outgoing("origin", "refs/tags/v1", 0, nil); err != nil || len(sent) != 3 || sent[0].Message != "the message of v1" {
			t.Errorf("a tag: %+v %v; want its message first", sent, err)
		}
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Fetch("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if _, sent, err := r.g.Outgoing("origin", "main", 0, nil); err != nil || len(sent) != 0 {
			t.Errorf("after the push: %+v %v; want nothing", sent, err)
		}
		if at, sent, err := r.g.Outgoing("origin", "nosuch", 1, func(string) bool { return false }); err != nil || len(sent) != 0 || len(at) != 1 {
			t.Errorf("an address that nobody asks for: %v %v %v; want the address, and no commit read", at, sent, err)
		}
		if _, _, err := r.g.Outgoing("origin", "nosuch", 0, nil); err == nil {
			t.Error("a ref that is not there gives no error")
		}
	})
	t.Run("commit: the paths count from the folder of the module, also below the top", func(t *testing.T) {
		r := make(t)
		for _, p := range []string{"b", "r/b", "r/sub/a", "r/sub/in/c"} {
			r.write(p, p+"\n")
		}
		g := r.below("r/sub")
		for _, c := range []struct {
			paths []string
			want  string
		}{{[]string{"a"}, "r/sub/a"}, {[]string{"."}, "r/sub/in/c"}, {[]string{"../b"}, "r/b"}} {
			if _, err := g.Commit("below", nil, c.paths); err != nil {
				t.Errorf("%v: %v", c.paths, err)
			} else if l, err := r.g.Log("HEAD"); err != nil || strings.Join(l[0].Files, " ") != c.want {
				t.Errorf("%v: %v %v; want %s", c.paths, l[0].Files, err, c.want)
			}
		}
		if _, err := g.Commit("nothing", nil, []string{"b"}); err == nil {
			t.Error("a path of the top is taken for one of the folder below")
		}
	})
	t.Run("trailers: the double reads each message as git does", func(t *testing.T) {
		r := make(t)
		for m, want := range map[string]string{
			"title\n\nK: v\nL: w": "[{K v} {L w}]", "K: v": "[]", "title\n\nK: v\n\nno trailer": "[]", "title\n\nK : v": "[{K v}]",
			"title\n\nK: v\n  goes on": "[{K v goes on}]", "title\n\nK: v\nno trailer": "[]", "title\n\n# a comment\nK: v": "[{K v}]", "title\n\ntext\r\n\r\nK: v": "[{K v}]",
		} {
			id, err := r.g.CommitEmpty(m, nil)
			if err != nil {
				t.Fatal(err)
			}
			c, err := r.g.Head(id)
			cs, no := r.g.Newest("HEAD", 1)
			if err != nil || no != nil || fmt.Sprint([]sio.Trailer(c.Trailers)) != want || fmt.Sprint([]sio.Trailer(cs[0].Trailers)) != want {
				t.Errorf("%q: Head %v %v, Newest %v %v; want %s", m, c.Trailers, err, cs, no, want)
			}
		}
	})
	t.Run("lost: the commits that go with the branches that a push deletes", func(t *testing.T) {
		r := make(t)
		url := r.remote("origin")
		push := func(b string) {
			t.Helper()
			if err := errors.Join(r.g.Push("origin", b), r.g.Fetch("origin", b)); err != nil {
				t.Fatal(err)
			}
		}
		push("main")
		id := map[string]string{}
		for _, b := range []string{"a", "a/b", "c"} { // each goes on from the one before it; Git has no a beside a/b
			name := strings.ReplaceAll(b, "/", "-")
			r.branch(name)
			r.write(name+".txt", b+"\n")
			var err error
			if id[b], err = r.g.Commit("of "+b, nil, []string{name + ".txt"}); err != nil {
				t.Fatal(err)
			}
			push(name)
		}
		r.head("origin", "main")
		says := func(remote, of string, gone ...string) string {
			t.Helper()
			cs, err := r.g.Lost(remote, of, gone)
			if err != nil {
				t.Fatal(err)
			}
			var out []string
			for _, c := range cs {
				if c.Author != r.author || c.Date.IsZero() || len(c.Files) > 0 {
					t.Errorf("a commit %+v; want its author and its date, and no files", c)
				}
				out = append(out, strings.TrimSpace(c.Message))
			}
			return strings.Join(out, ", ")
		}
		for _, c := range []struct {
			remote, id string
			gone       []string
			want       string
		}{
			{"origin", id["a"], []string{"a"}, ""},
			{"origin", id["c"], []string{"c"}, "of c"},
			{url, id["c"], []string{"c"}, "of c"},
			{"origin", id["c"], []string{"a", "a-b", "c"}, "of c, of a/b, of a"},
			{"origin", id["c"], []string{"c", "a-b"}, "of c, of a/b"},
			{"https://github.com/o/r.git", id["a"], []string{"a"}, "of a, start"}, // nobody here knows what that place has
		} {
			if got := says(c.remote, c.id, c.gone...); got != c.want {
				t.Errorf("%s without %v: %q; want %q", c.remote, c.gone, got, c.want)
			}
		}
		if _, err := r.g.Lost("origin", strings.Repeat("a", 40), []string{"a"}); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("a commit that is not here: %v; want ErrNotFound", err)
		}
	})
	t.Run("pulls: the pull requests of the remote by the commit of their branch", func(t *testing.T) {
		r := make(t)
		url := r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if got, err := r.g.Pulls("origin"); err != nil || len(got) > 0 {
			t.Errorf("a remote with none: %v %v", got, err)
		}
		r.pull("origin", 7, false)
		r.pull("origin", 12, true)
		id, _ := r.g.Tip("HEAD")
		for _, to := range []string{"origin", url} {
			if got, err := r.g.Pulls(to); err != nil || len(got) != 1 || !slices.Equal(got[id], []sio.Pull{{Number: 7}, {Number: 12, Open: true}}) {
				t.Errorf("of %s: %v %v; want 7, and 12 that is open, at %s", to, got, err, id)
			}
		}
		if _, err := r.g.Pulls(url + "-none"); err == nil {
			t.Error("a remote that does not answer has no error")
		}
	})
	t.Run("carries: each text of each commit that the remote does not have", func(t *testing.T) {
		r := make(t)
		r.remote("origin")
		r.write("held.txt", "a text of the remote\n")
		r.write("grows.txt", "1\n")
		if _, err := r.g.Commit("held", nil, []string{"held.txt", "grows.txt"}); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(r.g.Push("origin", "main"), r.g.Fetch("origin", "main")); err != nil {
			t.Fatal(err)
		}
		base, _ := r.g.Tip("HEAD")
		names := map[string]string{base: "base"}
		commit := func(m string, ps ...string) string {
			t.Helper()
			id, err := r.g.Commit(m, nil, ps)
			if err != nil {
				t.Fatal(err)
			}
			names[id] = m
			return id
		}
		says := func(remote, id, far string, most int) string {
			t.Helper()
			c, err := r.g.Carries(remote, id, far, most)
			if err != nil {
				t.Fatal(err)
			}
			out := []string{fmt.Sprintf("all %v known %v from %s", c.All, c.Known, names[c.From])}
			for _, f := range c.Files {
				out = append(out, fmt.Sprintf("%s %s %d<%d %v", names[f.Commit], f.Path, f.Was, f.Size, f.Last))
				if f.Elsewhere {
					out[len(out)-1] += " elsewhere"
				}
			}
			return strings.Join(out, "; ")
		}
		r.write("a ü b.md", "one\n")
		r.write("grows.txt", "12345\n")
		first := commit("first", "a ü b.md", "grows.txt")
		r.remove("held.txt")
		r.write("other.txt", "a text of the remote\n")
		commit("renamed", "held.txt", "other.txt")
		r.remove("other.txt")
		r.write("held.txt", "a text of the remote\n")
		commit("back", "held.txt", "other.txt")
		r.remove("a ü b.md")
		last := commit("gone", "a ü b.md")
		const all = "first a ü b.md -1<4 false; first grows.txt 2<6 true"
		if got, want := says("origin", last, "", 100), "all true known true from base; "+all; got != want {
			t.Errorf("a line of commits: %s; want %s", got, want)
		}
		if got, want := says("origin", last, first, 100), "all true known true from first"; got != want {
			t.Errorf("the branch has a part: %s; want %s", got, want)
		}
		if got, want := says("origin", last, "", 2), "all false known true from "; got != want {
			t.Errorf("with a limit: %s; want %s", got, want)
		}
		if got := says("https://github.com/o/r.git", last, "", 100); !strings.HasPrefix(got, "all true known false from ;") || !strings.Contains(got, "first a ü b.md -1<4 false; ") || !strings.Contains(got, " held.txt -1<21 true elsewhere") {
			t.Errorf("a place that nobody here knows: %s", got)
		}
		r.branch("side")
		r.write("side.txt", "s\n")
		commit("side", "side.txt")
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		r.write("main.txt", "m\n")
		commit("main", "main.txt")
		join, _, err := r.g.Merge("side", "join", nil)
		if err != nil {
			t.Fatal(err)
		}
		names[join] = "join"
		got := says("origin", join, last, 100)
		if !strings.HasPrefix(got, "all true known true from ;") || !strings.Contains(got, "side side.txt -1<2 true") || !strings.Contains(got, "main main.txt -1<2 true") || strings.Contains(got, "join ") {
			t.Errorf("a join: %s; want the files of both sides, none of the join, and no one line", got)
		}
		if _, err := r.g.Carries("origin", strings.Repeat("1", 40), "", 9); err == nil {
			t.Error("a commit that is not there gives no error")
		}
	})
	t.Run("outgoing: of a merge, the lines that no parent has", func(t *testing.T) { // WQ4.4
		r := make(t)
		r.write("a.md", "base\n")
		if _, err := r.g.Commit("base", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		r.branch("side")
		r.write("b.md", "side\n")
		if _, err := r.g.Commit("side", nil, []string{"b.md"}); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		r.write("c.md", "main\n")
		if _, err := r.g.Commit("main", nil, []string{"c.md"}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := r.g.Merge("side", "join", nil); err != nil {
			t.Fatal(err)
		}
		_, sent, err := r.g.Outgoing("https://github.com/o/r.git", "HEAD", 0, nil)
		if err != nil || len(sent) == 0 || sent[0].Message != "join" || len(sent[0].Adds) != 0 {
			t.Errorf("%+v %v; want a merge that adds nothing", sent, err)
		}
	})
	t.Run("identity: the one git commits with (the identity door)", func(t *testing.T) { // C37 (CR-13 #846)
		r := make(t)
		name, email, err := r.id.Identity()
		if err != nil || name != "SE Test" || email != "test@example.invalid" {
			t.Fatalf("%q %q %v", name, email, err)
		}
	})
	t.Run("same content: a merge would change nothing, whatever the commits (VC2.8)", func(t *testing.T) {
		r := make(t)
		commit := func(path, text string) {
			t.Helper()
			r.write(path, text)
			if _, err := r.g.Commit("write "+path, nil, []string{path}); err != nil {
				t.Fatal(err)
			}
		}
		same := func(branch string, want bool) {
			t.Helper()
			if got, err := r.g.SameContent("main", branch); err != nil || got != want {
				t.Errorf("%s: %v %v; want %v", branch, got, err, want)
			}
		}
		home := func() {
			t.Helper()
			if err := r.g.Checkout("main"); err != nil {
				t.Fatal(err)
			}
		}
		r.branch("squashed")
		commit("a.md", "one\n")
		commit("a.md", "two\n")
		home()
		r.branch("own")
		commit("own.md", "own\n")
		home()
		same("squashed", false)
		commit("a.md", "two\n") // the squash of both commits
		commit("b.md", "later\n")
		before, _ := r.g.Tips()
		same("squashed", true)
		same("own", false)
		same("main", true)
		commit("a.md", "three\n") // a merge would meet a conflict
		same("squashed", false)
		if _, err := r.g.SameContent("main", "no-such-branch"); err == nil {
			t.Error("a branch that is not there passed")
		}
		if after, _ := r.g.Tips(); after["squashed"] != before["squashed"] || after["own"] != before["own"] {
			t.Errorf("a branch moved: %v; want %v", after, before)
		}
	})
	t.Run("commit with trailers, then log", func(t *testing.T) {
		r := make(t)
		r.write("ch6/contracts.py", "x = 1\n")
		trailers := sio.Trailers{{Key: "SE-Step", Value: "6.1"}, {Key: "SE-Chat-Setting", Value: "a=b"}, {Key: "SE-Chat-Setting", Value: "c=d"}}
		id, err := r.g.Commit("step 6.1", trailers, []string{"ch6/contracts.py"})
		if err != nil || id == "" {
			t.Fatalf("%q %v", id, err)
		}
		l, err := r.g.Log("HEAD")
		if err != nil || len(l) != 2 {
			t.Fatalf("%+v %v", l, err)
		}
		c := l[0]
		if c.ID != id || c.Message != "step 6.1\n\nSE-Step: 6.1\nSE-Chat-Setting: a=b\nSE-Chat-Setting: c=d" ||
			!slices.Equal(c.Trailers, trailers) || c.Trailers.Get("SE-Chat-Setting") != "a=b" ||
			len(c.Files) != 1 || c.Files[0] != "ch6/contracts.py" || l[1].Message != "start" {
			t.Fatalf("%+v", l)
		}
		if !c.Date.Equal(date) || c.Author != r.author {
			t.Fatalf("date %v, author %q", c.Date, c.Author)
		}
	})
	t.Run("log since a time: only the commits from then on, with their files", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		id, err := r.g.Commit("two", nil, []string{"a.md"})
		if err != nil {
			t.Fatal(err)
		}
		l, err := r.g.LogSince("HEAD", date.Add(-time.Hour))
		if err != nil || len(l) == 0 || l[0].ID != id || !slices.Equal(l[0].Files, []string{"a.md"}) {
			t.Fatalf("since an hour before: %+v %v", l, err)
		}
		r.write("a.md", "b\n")
		_, _ = r.g.Commit("three", nil, []string{"a.md"})
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("back", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		l, err = r.g.LogSince("HEAD", date.Add(-time.Hour))
		if err != nil || len(l) < 3 {
			t.Fatalf("after two more commits: %+v %v", l, err)
		}
		two, three, back := l[2].Texts["a.md"], l[1].Texts["a.md"], l[0].Texts["a.md"]
		if two.Was != "" || two.Is == "" || three.Was != two.Is || three.Is == two.Is || back.Was != three.Is || back.Is != two.Is {
			t.Fatalf("the texts of a.md: %v, %v, %v; want one ID for each text", two, three, back)
		}
		if l, err = r.g.LogSince("HEAD", date.Add(time.Hour)); err != nil || len(l) != 0 {
			t.Fatalf("since an hour after: %+v %v; want none", l, err)
		}
		all, _ := r.g.Log("HEAD")
		if l, err = r.g.LogSince("HEAD", time.Time{}); err != nil || len(l) != len(all) {
			t.Fatalf("since the zero time: %d commits %v; want all %d", len(l), err, len(all))
		}
	})
	t.Run("the newest commits: so many and no more, with their trailers and no files", func(t *testing.T) {
		r := make(t)
		for _, n := range []string{"two", "three"} {
			r.write(n+".md", n+"\n")
			if _, err := r.g.Commit(n, sio.Trailers{{Key: "Key", Value: n}}, []string{n + ".md"}); err != nil {
				t.Fatal(err)
			}
		}
		l, err := r.g.Newest("HEAD", 2)
		if err != nil || len(l) != 2 || l[0].Trailers.Get("Key") != "three" || !strings.HasPrefix(l[1].Message, "two") || len(l[0].Files) > 0 {
			t.Fatalf("the newest two: %+v %v", l, err)
		}
		if l, err = r.g.Newest("HEAD", 9); err != nil || len(l) != 3 {
			t.Fatalf("more than there are: %d commits %v; want 3", len(l), err)
		}
		if _, err = r.g.Newest("no-such-branch", 2); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("no such branch: %v", err)
		}
	})
	t.Run("the commits with a trailer, of a ref and of a range, and where they begin", func(t *testing.T) {
		r := make(t)
		commit := func(name string, ts sio.Trailers) string {
			t.Helper()
			r.write(name+".md", name+"\n")
			id, err := r.g.Commit(name, ts, []string{name + ".md"})
			if err != nil {
				t.Fatal(err)
			}
			return id
		}
		want := func(ref string, from []string, cs ...string) {
			t.Helper()
			got, begin, err := r.g.Trailed(ref, "SE-Step")
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, c := range got {
				ids = append(ids, c.ID)
				if c.Trailers.Get("SE-Step") == "" || !c.Date.Equal(date) || len(c.Files) > 0 {
					t.Errorf("%s: %+v; want its date, its trailers and no file", ref, c)
				}
			}
			slices.Sort(from)
			slices.Sort(begin)
			if !slices.Equal(ids, cs) || !slices.Equal(begin, from) {
				t.Errorf("%s: %v from %v; want %v from %v", ref, ids, begin, cs, from)
			}
		}
		l, _ := r.g.Log("HEAD")
		first := l[0].ID
		step := sio.Trailers{{Key: "SE-Step", Value: "1"}, {Key: "SE-Inputs", Value: "h"}}
		a, b, c := commit("a", step), commit("b", nil), commit("c", step)
		want("HEAD", []string{first}, c, a)
		want(a+"..HEAD", []string{a}, c)
		want(c+"..HEAD", nil)
		want("HEAD.."+b, nil) // an older commit: the range is empty and builds on nothing
		if err := r.g.CheckoutNew("side"); err != nil {
			t.Fatal(err)
		}
		d := commit("d", step)
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		e := commit("e", nil)
		want(d+"..main", []string{c}) // another branch: the range builds on the commit where the two part
		m, _, err := r.g.Merge("side", "merge", nil)
		if err != nil {
			t.Fatal(err)
		}
		want(c+".."+m, []string{c}, d)
		want(e+".."+m, []string{e, c}, d) // the merge brings a commit that is no descendant of e
		r.orphan("old")
		o := commit("o", step)
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		n := r.join("old")
		want(m+".."+n, []string{m, o}, o) // the history of o begins in the range
		if _, _, err := r.g.Trailed("nowhere", "SE-Step"); err == nil {
			t.Error("a ref that is not there: no error")
		}
	})
	t.Run("the commits that Git finds by a trailer, and where two of them meet", func(t *testing.T) {
		r := make(t)
		commit := func(message string, ts sio.Trailers) string {
			t.Helper()
			id, err := r.g.CommitEmpty(message, ts)
			if err != nil {
				t.Fatal(err)
			}
			return id
		}
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("a file", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		first, _ := r.g.Tip("HEAD")
		a := commit("a", sio.Trailers{{Key: "SE-Fits", Value: "R1 UC1 h"}, {Key: "SE-Fits-By", Value: "agent"}})
		b := commit("b", sio.Trailers{{Key: "SE-Fits-Issue", Value: "R1 UC1 h 7"}})
		commit("quoted\n\nSE-Fits: R1 is what a trailer looks like\n\nand more text", nil)
		for _, c := range []struct {
			ref, key string
			most     int
			want     []string
		}{{"HEAD", "SE-Fits", 0, []string{b, a}}, {"HEAD", "SE-Fits", 1, []string{b}}, {a + "..HEAD", "SE-Fits", 0, []string{b}},
			{"HEAD", "SE-Fits-By", 1, []string{a}}, {"HEAD", "SE-Step", 1, nil}, {"HEAD..HEAD", "SE-Fits", 0, nil}} {
			cs, err := sio.WithTrailer(r.g, c.ref, c.key, c.most)
			var ids []string
			for _, m := range cs {
				if ids = append(ids, m.ID); m.Message == "" || len(m.Trailers) == 0 || len(m.Files) > 0 {
					t.Errorf("%+v; want its message, its trailers and no file", m)
				}
			}
			if err != nil || !slices.Equal(ids, c.want) {
				t.Errorf("%s %s %d: %v %v; want %v", c.ref, c.key, c.most, ids, err, c.want)
			}
		}
		if cs, err := r.g.Search("HEAD", "^(b|quoted)$", 0); err != nil || len(cs) != 2 || cs[1].ID != b {
			t.Errorf("a search of a line: %+v %v", cs, err)
		}
		meet := func(x, y, want string) {
			t.Helper()
			if got, err := r.g.Meet(x, y); err != nil || got != want {
				t.Errorf("%s and %s meet at %s %v; want %s", x, y, got, err, want)
			}
		}
		meet("HEAD", a, a)
		meet(first, "HEAD", first)
		meet("HEAD", "HEAD", commit("c", nil))
		if err := r.g.Checkout(a); err != nil {
			t.Fatal(err)
		}
		if err := r.g.CheckoutNew("side"); err != nil {
			t.Fatal(err)
		}
		commit("d", nil)
		meet("main", "side", a)
		if _, _, err := r.g.Merge("main", "merge", nil); err != nil {
			t.Fatal(err)
		}
		tip, _ := r.g.Tip("main")
		meet("main", "side", tip) // what the branch merged since counts
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		r.orphan("apart")
		commit("e", nil)
		if _, err := r.g.Meet("main", "apart"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("nothing in common: %v", err)
		}
		if _, err := r.g.Meet("main", strings.Repeat("12", 20)); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("a commit that is not there: %v", err)
		}
	})
	t.Run("a commit some steps back, and none before the first", func(t *testing.T) {
		r := make(t)
		first, err := r.g.Head("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{"1", "2"} {
			r.write("a.md", s)
			if _, err := r.g.Commit(s, nil, []string{"a.md"}); err != nil {
				t.Fatal(err)
			}
		}
		if c, err := r.g.Head("HEAD~2"); err != nil || c.ID != first.ID {
			t.Errorf("HEAD~2 is %s, %v; want %s", c.ID, err, first.ID)
		}
		if _, err := r.g.Head("HEAD~3"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("HEAD~3: %v; want not found", err)
		}
	})
	t.Run("the files at a path of a commit", func(t *testing.T) {
		r := make(t)
		r.write("a/x.md", "x\n")
		r.write("a/b/y.md", "y\n")
		two, err := r.g.Commit("one", nil, []string{"."})
		if err != nil {
			t.Fatal(err)
		}
		r.write("a/new.md", "not committed\n")
		for p, want := range map[string]string{"a": "a/b/y.md a/x.md", "a/x.md": "a/x.md", "": "a/b/y.md a/x.md",
			"a/": "a/b/y.md a/x.md", "./a/b": "a/b/y.md", "./": "a/b/y.md a/x.md"} {
			if fs, err := r.g.Files(two + ":" + p); err != nil || strings.Join(fs, " ") != want {
				t.Errorf("files at %s: %v %v; want %s", p, fs, err, want)
			}
		}
		if fs, err := r.g.Files(two + ":nope"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("files at no path: %v %v; want ErrNotFound", fs, err)
		}
	})
	t.Run("a commit takes only the named paths", func(t *testing.T) {
		r := make(t)
		for _, p := range []string{"a.md", "b.md", "ch6/x.md", "ch6/y.md"} {
			r.write(p, p+"\n")
		}
		if _, err := r.g.Commit("two", nil, []string{"a.md", "ch6/"}); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if strings.Join(l[0].Files, " ") != "a.md ch6/x.md ch6/y.md" {
			t.Fatalf("committed %v", l[0].Files)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "b.md" {
			t.Fatalf("left %v %v", ch, err)
		}
		r.remove("a.md")
		r.write("ch6/x.md", "changed\n")
		if _, err := r.g.Commit("gone", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		l, _ = r.g.Log("HEAD")
		if strings.Join(l[0].Files, " ") != "a.md" {
			t.Fatalf("committed %v", l[0].Files)
		}
		if ch, _ := r.g.Changed("HEAD"); strings.Join(ch, " ") != "b.md ch6/x.md" {
			t.Fatalf("left %v", ch)
		}
		if _, err := r.g.Commit("none", nil, []string{"a.md"}); err == nil || !strings.Contains(err.Error(), "nothing to commit") {
			t.Fatalf("a commit of an unchanged path: %v", err)
		}
	})
	t.Run("a commit of named paths leaves another path's staged change out, and staged (VC2.1 D-1)", func(t *testing.T) {
		r := make(t)
		r.write("notes.md", "half\n")
		r.stage("notes.md")
		r.write("docs/req.md", "req\n")
		if _, err := r.g.Commit("3.2 requirements", nil, []string{"docs/"}); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if strings.Join(l[0].Files, " ") != "docs/req.md" {
			t.Fatalf("committed %v", l[0].Files)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "notes.md" || r.read("notes.md") != "half\n" {
			t.Fatalf("left %v %v", ch, err)
		}
		if _, err := r.g.Commit("notes", nil, []string{"notes.md"}); err != nil {
			t.Fatalf("the staged file is lost: %v", err)
		}
	})
	t.Run("a commit takes a deletion and a rename that are staged already", func(t *testing.T) {
		r := make(t)
		for _, p := range []string{"d/a.md", "gone.md"} {
			r.write(p, "a\n")
		}
		if _, err := r.g.Commit("two", nil, []string{"d", "gone.md"}); err != nil {
			t.Fatal(err)
		}
		for _, c := range [][2]string{{"d/a.md", "d/b.md"}, {"gone.md", ""}} { // git mv, then git rm
			paths := []string{c[0]}
			r.remove(c[0])
			r.stage(c[0])
			if c[1] != "" {
				r.write(c[1], "a\n")
				r.stage(c[1])
				paths = append(paths, c[1])
			}
			r.write("mine.md", "not named\n")
			if _, err := r.g.Commit("without "+c[0], nil, paths); err != nil {
				t.Fatalf("%v: %v", paths, err)
			}
			if l, err := r.g.Log("HEAD"); err != nil || !slices.Equal(l[0].Files, paths) {
				t.Errorf("committed %v %v; want %v", l[0].Files, err, paths)
			}
		}
	})
	t.Run("a body of key-like lines before the trailers is not read as trailers (VC2.1 D-2)", func(t *testing.T) {
		r := make(t)
		r.write("docs/req.md", "req\n")
		body := "3.2 requirements\n\nopen: none\ndone: 3.1, 3.2\nnext: 3.3 qualities"
		tr := sio.Trailers{{Key: "SE-Step", Value: "3.2"}, {Key: "SE-Inputs", Value: "9f2c4e1a"}, {Key: "SE-Version", Value: "0.9.0"}}
		if _, err := r.g.Commit(body, tr, []string{"docs/req.md"}); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if !slices.Equal(l[0].Trailers, tr) || !strings.HasPrefix(l[0].Message, body+"\n\nSE-Step: 3.2") {
			t.Fatalf("trailers %+v, message %q", l[0].Trailers, l[0].Message)
		}
		if _, err := r.g.CommitEmpty("handover\n\nopen: 3.3\ndone: none\nnext: none", tr[2:]); err != nil {
			t.Fatal(err)
		}
		l, _ = r.g.Log("HEAD")
		if !slices.Equal(l[0].Trailers, tr[2:]) || len(l[0].Files) != 0 {
			t.Fatalf("the empty commit: %+v", l[0])
		}
	})
	t.Run("a commit takes a new file in a new folder, next to local paths (C41: .se/releases/ is committed)", func(t *testing.T) {
		r := make(t)
		r.write(".se/op.log", "x\n")
		r.write(".se/releases/0.1.0.yaml", "format: release/1\n")
		if _, err := r.g.Commit("release", nil, []string{".se/releases/0.1.0.yaml"}); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if strings.Join(l[0].Files, " ") != ".se/releases/0.1.0.yaml" {
			t.Fatalf("committed %v", l[0].Files)
		}
	})
	t.Run("show a file as committed", func(t *testing.T) {
		r := make(t)
		r.write("se.yaml", "a = 1\n")
		if _, err := r.g.Commit("se.yaml", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
		r.write("se.yaml", "a = 2\n")
		if b, err := r.g.Show("HEAD", "se.yaml"); err != nil || string(b) != "a = 1\n" {
			t.Fatalf("%q %v", b, err)
		}
		if _, err := r.g.Show("HEAD", "nope.toml"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("a missing file: %v", err)
		}
	})
	t.Run("the files of a commit", func(t *testing.T) {
		r := make(t)
		r.write("b/c.md", "c\n")
		r.write("a.md", "a\n")
		r.write(".se/op.log", "x\n")
		if _, err := r.g.Commit("two", nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
		r.write("d.md", "d\n")
		if fs, err := r.g.Files("HEAD"); err != nil || strings.Join(fs, " ") != "a.md b/c.md" {
			t.Fatalf("%v %v", fs, err)
		}
	})
	t.Run("tag HEAD, then list the tags", func(t *testing.T) {
		r := make(t)
		if tags, err := r.g.Tags(); err != nil || len(tags) != 0 {
			t.Fatalf("%v %v", tags, err)
		}
		if err := r.g.Tag("v0.1.0", "release 0.1.0\n\nrule.chk-029.on = false\n"); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		tags, err := r.g.Tags()
		if err != nil || len(tags) != 1 || tags[0] != (sio.Tag{Name: "v0.1.0", ID: l[0].ID}) {
			t.Fatalf("%v %v", tags, err)
		}
		if at, err := r.g.Log("v0.1.0"); err != nil || at[0].ID != l[0].ID {
			t.Fatalf("log of the tag: %v %v", at, err)
		}
		if err := r.g.Tag("v0.1.0", "again"); err == nil {
			t.Fatal("a second tag of the same name")
		}
	})
	t.Run("default branch and its remote", func(t *testing.T) {
		r := make(t)
		want := func(branch, remote string) {
			t.Helper()
			if b, rm, err := r.g.DefaultBranch(); err != nil || b != branch || rm != remote {
				t.Fatalf("(%q, %q) %v, want (%q, %q)", b, rm, err, branch, remote)
			}
		}
		want("main", "") // no origin/HEAD, no init.defaultBranch, main exists; no remote
		r.remote("origin")
		want("main", "origin") // the only remote
		r.remote("backup")
		want("main", "") // two remotes, no upstream
		r.config("branch.main.remote", "backup")
		want("main", "backup") // the upstream remote
		r.config("init.defaultBranch", "nope")
		want("main", "backup") // a branch that does not exist is not the default branch
		r.branch("trunk")
		r.config("init.defaultBranch", "trunk")
		want("trunk", "")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		r.head("origin", "main")
		want("main", "backup") // origin/HEAD beats init.defaultBranch
		if _, _, err := make(t).norepo(t).DefaultBranch(); !errors.Is(err, gitwords.ErrNoRepo) {
			t.Fatalf("not a repository: %v", err)
		}
	})
	t.Run("the remote of a push", func(t *testing.T) {
		r := make(t)
		for _, c := range []struct{ key, value, want string }{
			{"", "", ""}, {"branch.main.remote", "a", "a"}, {"remote.pushDefault", "b", "b"}, {"branch.main.pushRemote", "c", "c"},
		} {
			if c.key != "" {
				r.config(c.key, c.value)
			}
			if got, err := r.g.PushRemote("main"); err != nil || got != c.want {
				t.Fatalf("with %s: %q %v, want %q", c.key, got, err, c.want)
			}
		}
		if _, err := make(t).norepo(t).PushRemote("main"); !errors.Is(err, gitwords.ErrNoRepo) {
			t.Fatalf("not a repository: %v", err)
		}
	})
	t.Run("a hook of SE", func(t *testing.T) {
		r := make(t)
		set := func(g sio.VersionControl, name, script string) (string, error) {
			others, err := g.SetHooks(script, name)
			return others[name], err
		}
		const mine, newer, other = "#!/bin/sh\n# This hook is SE's: 1\n", "#!/bin/sh\n# This hook is SE's: 2\n", "#!/bin/sh\n# another one\n"
		for _, script := range []string{mine, mine, newer, other} { // a new SE replaces the hook of the old one
			if other, err := set(r.g, "pre-push", script); other != "" || err != nil {
				t.Fatalf("%q %v", other, err)
			}
		}
		if other, err := set(r.g, "pre-push", mine); !strings.HasSuffix(other, "hooks/pre-push") || err != nil {
			t.Fatalf("a hook of the repository itself: %q %v; want its path", other, err)
		}
		r.config("core.hooksPath", ".husky")
		if other, err := set(r.g, "commit-msg", mine); other != ".husky" || err != nil {
			t.Fatalf("a folder of hooks: %q %v; want its name", other, err)
		}
		if _, err := set(make(t).norepo(t), "pre-push", mine); !errors.Is(err, gitwords.ErrNoRepo) {
			t.Fatalf("not a repository: %v", err)
		}
	})
	t.Run("a whole repository is not shallow", func(t *testing.T) {
		r := make(t)
		if on, err := r.g.Shallow(); on || err != nil {
			t.Fatalf("%v %v", on, err)
		}
		if _, err := r.norepo(t).Shallow(); !errors.Is(err, gitwords.ErrNoRepo) {
			t.Fatalf("not a repository: %v", err)
		}
	})
	t.Run("commit with nothing changed fails", func(t *testing.T) {
		r := make(t)
		if _, err := r.g.Commit("empty", nil, nil); err == nil || !strings.Contains(err.Error(), "nothing to commit") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("an empty commit takes no file", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		id, err := r.g.CommitEmpty("step 6.1", sio.Trailers{{Key: "SE-Step", Value: "6.1"}})
		if err != nil || id == "" {
			t.Fatalf("%q %v", id, err)
		}
		l, _ := r.g.Log("HEAD")
		if len(l) != 2 || l[0].ID != id || l[0].Trailers.Get("SE-Step") != "6.1" || len(l[0].Files) != 0 {
			t.Fatalf("%+v", l)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "a.md" {
			t.Fatalf("changed %v %v", ch, err)
		}
	})
	t.Run("changed since a base", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("a", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		r.write("b.md", "b\n")
		ch, err := r.g.Changed("main")
		if err != nil || len(ch) != 1 || ch[0] != "b.md" {
			t.Fatalf("%v %v", ch, err)
		}
	})
	t.Run("a file that a commit removed and that is back as in the base did not change", func(t *testing.T) {
		r := make(t)
		for _, p := range []string{"a.md", "b.md"} {
			r.write(p, p+"\n")
		}
		base, err := r.g.Commit("two files", nil, []string{"."})
		if err != nil {
			t.Fatal(err)
		}
		r.remove("a.md")
		r.remove("b.md")
		if _, err := r.g.Commit("none", nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
		r.write("a.md", "a.md\n")
		r.write("b.md", "other\n")
		if ch, err := r.g.Changed(base); err != nil || strings.Join(ch, " ") != "b.md" {
			t.Errorf("changed: %v %v; want b.md, for a.md is as before", ch, err)
		}
	})
	t.Run("paths as they are: blanks, quotes, non-ASCII, renames (C37 porcelain; finding 7 of the wave 3 review)", func(t *testing.T) {
		r := make(t)
		quote := `q"uote.txt`
		if strings.HasSuffix(os.Args[0], ".exe") {
			quote = "q'uote.txt" // Windows has no file name with a double quote
		}
		names := []string{"a b/x y.md", "old.txt", quote, "ä/contracts.json"}
		for _, p := range names {
			r.write(p, "the same text, long enough for git to see a rename\n")
		}
		if _, err := r.g.Commit("add", nil, names); err != nil {
			t.Fatal(err)
		}
		want := strings.Join(names, "|")
		if l, err := r.g.Log("HEAD"); err != nil || strings.Join(l[0].Files, "|") != want {
			t.Fatalf("log: %q %v", l[0].Files, err)
		}
		if fs, err := r.g.Files("HEAD"); err != nil || strings.Join(fs, "|") != want {
			t.Fatalf("files: %q %v", fs, err)
		}
		r.remove("old.txt")
		r.write("new.txt", "the same text, long enough for git to see a rename\n")
		r.write("ü n.txt", "u\n")
		if u, err := r.g.Untracked(); err != nil || strings.Join(u, "|") != "new.txt|ü n.txt" {
			t.Fatalf("untracked: %q %v", u, err)
		}
		if _, err := r.g.Commit("rename", nil, []string{"old.txt", "new.txt"}); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if strings.Join(l[0].Files, "|") != "new.txt|old.txt" {
			t.Fatalf("a rename names both paths: %q", l[0].Files)
		}
		if ch, err := r.g.Changed(l[1].ID); err != nil || strings.Join(ch, "|") != "new.txt|old.txt|ü n.txt" {
			t.Fatalf("changed: %q %v", ch, err)
		}
	})
	t.Run("staged files: what a commit with no path takes", func(t *testing.T) {
		r := make(t)
		r.write("a b.md", "a\n")
		if _, err := r.g.Commit("a", nil, []string{"a b.md"}); err != nil {
			t.Fatal(err)
		}
		r.write("a b.md", "changed\n")
		r.write("new.md", "n\n")
		if s, err := r.g.Staged(); err != nil || len(s) != 0 {
			t.Fatalf("nothing is staged: %q %v", s, err)
		}
		r.stage("new.md")
		if s, err := r.g.Staged(); err != nil || strings.Join(s, "|") != "new.md" {
			t.Fatalf("a new file is staged: %q %v", s, err)
		}
		r.stage("a b.md")
		if s, err := r.g.Staged(); err != nil || strings.Join(s, "|") != "a b.md|new.md" {
			t.Fatalf("both are staged: %q %v", s, err)
		}
		if err := r.g.Unstage([]string{"new.md"}); err != nil {
			t.Fatal(err)
		}
		u, ch, err := r.g.Uncommitted()
		if s, no := r.g.Staged(); err != nil || no != nil || strings.Join(s, "|") != "a b.md" || strings.Join(u, "|") != "new.md" || strings.Join(ch, "|") != "a b.md" {
			t.Fatalf("one is taken out again: staged %q %v, untracked %q, changed %q, %v", s, no, u, ch, err)
		}
	})
	t.Run("uncommitted before the first commit: each file, and no error", func(t *testing.T) {
		r := make(t)
		g, err := r.g.New("fresh")
		if err != nil || g.Init("main") != nil {
			t.Fatal(err)
		}
		r.write("fresh/a.md", "a\n")
		if u, ch, err := g.Uncommitted(); err != nil || strings.Join(u, " ") != "a.md" || len(ch) != 0 {
			t.Errorf("%v %v %v; want a.md alone", u, ch, err)
		}
	})
	t.Run("untracked files; the local paths of C41 count as ignored with no .gitignore", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("a", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"a.md", "b.md", ".se/op.log", ".se/sessions/c1.yaml", ".se/results/a.json"} {
			r.write(p, "x\n")
		}
		u, err := r.g.Untracked()
		if err != nil || strings.Join(u, " ") != "b.md" {
			t.Fatalf("untracked %v %v", u, err)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "a.md b.md" {
			t.Fatalf("changed %v %v", ch, err)
		}
		if u, ch, err := r.g.Uncommitted(); err != nil || strings.Join(u, " ") != "b.md" || strings.Join(ch, " ") != "a.md" {
			t.Fatalf("not committed %v %v %v", u, ch, err)
		}
		if _, err := r.g.Commit("b", nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if strings.Join(l[0].Files, " ") != "a.md b.md" {
			t.Fatalf("committed %v", l[0].Files)
		}
		if _, err := r.g.Commit("local only", nil, []string{".se/op.log", ".se/"}); err == nil || !strings.Contains(err.Error(), "nothing") {
			t.Fatalf("a commit of local files only: %v", err)
		}
	})
	t.Run("branch", func(t *testing.T) {
		if b, err := make(t).g.Branch(); err != nil || b != "main" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("checkout new makes a branch at HEAD and moves to it", func(t *testing.T) {
		r := make(t)
		head, _ := r.g.Log("HEAD")
		if err := r.g.CheckoutNew("w1"); err != nil {
			t.Fatal(err)
		}
		if b, err := r.g.Branch(); err != nil || b != "w1" {
			t.Fatalf("%q %v", b, err)
		}
		if l, err := r.g.Log("w1"); err != nil || l[0].ID != head[0].ID {
			t.Fatalf("%+v %v", l, err)
		}
		if err := r.g.CheckoutNew("w1"); err == nil {
			t.Fatal("a second branch of the same name passed")
		}
	})
	t.Run("push to a bare remote", func(t *testing.T) {
		r := make(t)
		r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		far, err := r.g.Log("origin/main")
		near, _ := r.g.Log("main")
		if err != nil || len(far) == 0 || far[0].ID != near[0].ID {
			t.Fatalf("%+v %v", far, err)
		}
	})
	t.Run("refs by their full names, and a pushed branch on the remote's side", func(t *testing.T) {
		r := make(t)
		r.branch("work")
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("on work", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Tag("v1", "release 1"); err != nil {
			t.Fatal(err)
		}
		r.remote("origin")
		if err := r.g.Push("origin", "work"); err != nil {
			t.Fatal(err)
		}
		work, _ := r.g.Log("work")
		main, _ := r.g.Log("main")
		refs := r.refs()
		want := map[string]string{"refs/heads/main": main[0].ID, "refs/heads/work": work[0].ID, "refs/tags/v1": main[0].ID,
			"refs/remotes/origin/work": work[0].ID}
		for k, id := range want {
			if refs[k] != id {
				t.Errorf("ref %s = %q, want %q (all: %v)", k, refs[k], id, refs)
			}
		}
		if len(refs) != len(want) {
			t.Errorf("refs %v", refs)
		}
		for _, ref := range []string{"refs/heads/work", "refs/remotes/origin/work"} {
			if l, err := r.g.Log(ref); err != nil || l[0].Message != "on work" {
				t.Errorf("log %s: %+v %v", ref, l, err)
			}
		}
		if l, err := r.g.Log("refs/tags/v1"); err != nil || l[0].ID != main[0].ID {
			t.Errorf("log of the tag by its full name: %+v %v", l, err)
		}
		if far, ok := r.far("origin", "work"); !ok || len(far) != 2 || far[0] != "on work" || far[1] != "start" {
			t.Errorf("far side of work: %q %v", far, ok)
		}
		if far, ok := r.far("origin", "main"); ok {
			t.Errorf("main is on the far side, not pushed: %q", far)
		}
	})
	t.Run("a push of a commit that no branch holds yet", func(t *testing.T) {
		r := make(t)
		r.remote("far")
		l, _ := r.g.Log("main")
		if err := r.g.Checkout(l[0].ID); err != nil {
			t.Fatal(err)
		}
		r.write("a.md", "a\n")
		id, err := r.g.Commit("on no branch", nil, []string{"a.md"})
		if err != nil {
			t.Fatal(err)
		}
		if err := r.g.Push("far", id+":refs/heads/main"); err != nil {
			t.Fatal(err)
		}
		if ms, _ := r.far("far", "main"); len(ms) != 2 || ms[0] != "on no branch" {
			t.Errorf("the remote's main has %q", ms)
		}
		if c, err := r.g.Head("main"); err != nil || c.ID != l[0].ID {
			t.Errorf("main is at %s %v; want it unmoved", c.ID, err)
		}
	})
	t.Run("a refused push gives the remote's reason", func(t *testing.T) {
		r := make(t)
		r.refuse("origin", "pushes are closed today")
		err := r.g.Push("origin", "main")
		if err == nil || !strings.Contains(err.Error(), "remote: pushes are closed today") || !strings.Contains(err.Error(), "pre-receive hook declined") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("remotes", func(t *testing.T) {
		r := make(t)
		if l, err := r.g.Remotes(); err != nil || len(l) != 0 {
			t.Fatalf("%v %v", l, err)
		}
		url := r.remote("origin")
		if l, err := r.g.Remotes(); err != nil || len(l) != 1 || l[0] != (sio.Remote{Name: "origin", URL: url}) {
			t.Fatalf("%v %v, want origin at %s", l, err, url)
		}
	})
	t.Run("fetch brings the remote's branch to refs/remotes (VC1.1 G3)", func(t *testing.T) {
		r := make(t)
		r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		pushed, _ := r.g.Log("main")
		r.branch("work")
		r.write("w.md", "w\n")
		if _, err := r.g.Commit("on work", nil, []string{"w.md"}); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Push("origin", "work"); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Fetch("origin", "work"); err != nil {
			t.Fatal(err)
		}
		refs := r.refs()
		if refs["refs/remotes/origin/main"] != pushed[0].ID {
			t.Errorf("origin/main after fetch: %v", refs)
		}
		work, _ := r.g.Log("work")
		if refs["refs/remotes/origin/work"] != work[0].ID {
			t.Errorf("origin/work after fetch: %v", refs)
		}
		if err := r.g.Fetch("nowhere", "main"); err == nil {
			t.Error("a fetch from a remote that does not exist passed")
		}
	})
	t.Run("fetch brings the named branch only, no other branch and no tag (DEC-U60)", func(t *testing.T) {
		r := make(t)
		r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		now := r.elsewhere("origin", "main", "main moved")
		r.elsewhere("origin", "bench-results", "a big archive")
		r.elsewhere("origin", "other", "another branch")
		r.tagElsewhere("origin", "v9.9.9")
		before := r.refs()
		if err := r.g.Fetch("origin", "main"); err != nil {
			t.Fatal(err)
		}
		after := r.refs()
		if after["refs/remotes/origin/main"] != now {
			t.Errorf("origin/main = %q, want %q", after["refs/remotes/origin/main"], now)
		}
		delete(after, "refs/remotes/origin/main")
		delete(before, "refs/remotes/origin/main")
		if !maps.Equal(before, after) {
			t.Errorf("the fetch brought more than main:\nbefore %v\nafter  %v", before, after)
		}
		if err := r.g.Fetch("origin", "no-such-branch"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("a branch the remote lacks: %v, want ErrNotFound", err)
		}
	})
	// VC1.2: push with a lease. elsewhere is another worker's push to the remote's branch.
	lease := func(t *testing.T) (rig, string) {
		r := make(t)
		r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("main")
		return r, l[0].ID
	}
	mine := func(t *testing.T, r rig, path string) string {
		r.write(path, path+"\n")
		id, err := r.g.Commit("mine", nil, []string{path})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	t.Run("a clone of the remote after a lease push holds the pushed commit with its trailers (VC2.3 D-3)", func(t *testing.T) {
		r, _ := lease(t)
		r.branch("wp-3")
		r.write("g.md", "gate\n")
		id, err := r.g.Commit("gate G1", sio.Trailers{{Key: "SE-Step", Value: "G1"}}, []string{"g.md"})
		if err != nil {
			t.Fatal(err)
		}
		if err := r.g.PushWithLease("origin", "wp-3", ""); err != nil {
			t.Fatal(err)
		}
		c := r.clone("origin")
		l, err := c.Log("refs/remotes/origin/wp-3")
		if err != nil || len(l) == 0 || l[0].ID != id || l[0].Trailers.Get("SE-Step") != "G1" {
			t.Fatalf("the clone's origin/wp-3: %+v %v, want %s with SE-Step G1", l, err, id)
		}
		if b, err := c.Show("refs/remotes/origin/wp-3", "g.md"); err != nil || string(b) != "gate\n" {
			t.Fatalf("the clone's g.md: %q %v", b, err)
		}
		if br, err := c.Branch(); err != nil || br != "main" {
			t.Fatalf("the clone is on %q (%v), want main", br, err)
		}
	})
	t.Run("a lease that holds pushes the branch (VC1.2 P1)", func(t *testing.T) {
		r, seen := lease(t)
		id := mine(t, r, "m.md")
		if err := r.g.PushWithLease("origin", "main", seen); err != nil {
			t.Fatal(err)
		}
		if far, ok := r.far("origin", "main"); !ok || len(far) != 2 || far[0] != "mine" {
			t.Fatalf("far side of main: %q %v", far, ok)
		}
		if got := r.refs()["refs/remotes/origin/main"]; got != id {
			t.Errorf("origin/main = %q, want %q", got, id)
		}
	})
	t.Run("a stale lease is refused: Moved with the remote's id, the remote unchanged (VC1.2 P2, the card's test)", func(t *testing.T) {
		r, seen := lease(t)
		other := r.elsewhere("origin", "main", "other worker")
		mine(t, r, "m.md")
		err := r.g.PushWithLease("origin", "main", seen)
		var moved *sio.Moved
		if !errors.As(err, &moved) {
			t.Fatalf("want *Moved, got %v", err)
		}
		if *moved != (sio.Moved{Remote: "origin", Branch: "main", Now: other}) {
			t.Errorf("moved %+v, want now %s", *moved, other)
		}
		if far, _ := r.far("origin", "main"); len(far) != 2 || far[0] != "other worker" {
			t.Errorf("the remote changed: %q", far)
		}
	})
	t.Run("a lease that matches but is not merged is refused, not forced (VC1.2 P3, SP10)", func(t *testing.T) {
		r, _ := lease(t)
		other := r.elsewhere("origin", "main", "other worker")
		mine(t, r, "m.md")
		if err := r.g.Fetch("origin", "main"); err != nil {
			t.Fatal(err)
		}
		err := r.g.PushWithLease("origin", "main", other)
		var moved *sio.Moved
		if !errors.Is(err, sio.ErrNotMerged) || errors.As(err, &moved) {
			t.Errorf("the lease matched but main does not hold it: want ErrNotMerged, got %v", err)
		}
		if far, _ := r.far("origin", "main"); len(far) != 2 || far[0] != "other worker" {
			t.Errorf("another worker's commit is gone from the remote: %q", far)
		}
	})
	t.Run("after a fetch and a merge the lease push goes through (VC1.2 P4)", func(t *testing.T) {
		r, _ := lease(t)
		other := r.elsewhere("origin", "main", "other worker")
		mine(t, r, "m.md")
		if err := r.g.Fetch("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if _, conflicts, err := r.g.Merge("origin/main", "merge origin/main", nil); err != nil || len(conflicts) > 0 {
			t.Fatalf("%v %v", conflicts, err)
		}
		if err := r.g.PushWithLease("origin", "main", other); err != nil {
			t.Fatal(err)
		}
		far, _ := r.far("origin", "main")
		if len(far) != 4 || far[0] != "merge origin/main" {
			t.Errorf("far side of main: %q", far)
		}
		if !slices.Contains(far, "other worker") || !slices.Contains(far, "mine") {
			t.Errorf("a commit is missing on the remote: %q", far)
		}
	})
	t.Run("an empty lease makes a new branch, and is stale once the branch is there; nothing to send passes (VC1.2 P5)", func(t *testing.T) {
		r, _ := lease(t)
		r.branch("w1")
		mine(t, r, "w.md")
		if err := r.g.PushWithLease("origin", "w1", ""); err != nil {
			t.Fatal(err)
		}
		if far, ok := r.far("origin", "w1"); !ok || far[0] != "mine" {
			t.Fatalf("far side of w1: %q %v", far, ok)
		}
		l, _ := r.g.Log("w1")
		if err := r.g.PushWithLease("origin", "w1", ""); err != nil { // git: "up to date", the lease is not looked at
			t.Errorf("a push with nothing to send: %v", err)
		}
		mine(t, r, "w2.md")
		err := r.g.PushWithLease("origin", "w1", "")
		var moved *sio.Moved
		if !errors.As(err, &moved) || moved.Now != l[0].ID {
			t.Errorf("want *Moved at %s, got %v", l[0].ID, err)
		}
		if far, _ := r.far("origin", "w1"); len(far) != 2 {
			t.Errorf("the remote changed: %q", far)
		}
	})
	t.Run("a hook's refusal of a lease push is the remote's reason, not Moved (VC1.2 P6)", func(t *testing.T) {
		r := make(t)
		r.refuse("origin", "pushes are closed today")
		err := r.g.PushWithLease("origin", "main", "")
		var moved *sio.Moved
		if err == nil || errors.As(err, &moved) || !strings.Contains(err.Error(), "pushes are closed today") {
			t.Fatalf("got %v", err)
		}
		if _, ok := r.far("origin", "main"); ok {
			t.Error("the refused branch is on the remote")
		}
	})
	t.Run("a plain push that is not a fast-forward is refused, the remote unchanged (VC1.2 P7)", func(t *testing.T) {
		r, _ := lease(t)
		r.elsewhere("origin", "main", "other worker")
		mine(t, r, "m.md")
		err := r.g.Push("origin", "main")
		if err == nil {
			t.Fatal("a push that is not a fast-forward passed")
		}
		var moved *sio.Moved
		if errors.As(err, &moved) {
			t.Errorf("a plain push keeps the remote's text (C26), got %v", err)
		}
		if far, _ := r.far("origin", "main"); len(far) != 2 || far[0] != "other worker" {
			t.Errorf("the remote changed: %q", far)
		}
	})
	t.Run("reads see a commit made outside the module at once (VC1.1 G4, SP10 freshness)", func(t *testing.T) {
		r := make(t)
		if _, err := r.g.Show("HEAD", "a.md"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("a.md before: %v", err)
		}
		r.outside("a.md", "first\n", "first")
		if b, err := r.g.Show("HEAD", "a.md"); err != nil || string(b) != "first\n" {
			t.Fatalf("show after the outside commit: %q %v", b, err)
		}
		r.outside("d/b.md", "second\n", "second")
		if b, err := r.g.Show("HEAD", "a.md"); err != nil || string(b) != "first\n" {
			t.Fatalf("show after the second commit: %q %v", b, err)
		}
		if fs, err := r.g.Files("HEAD"); err != nil || strings.Join(fs, " ") != "a.md d/b.md" {
			t.Fatalf("files after the outside commit: %v %v", fs, err)
		}
		if _, err := r.g.Show("HEAD", "d"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("a folder is no file: %v", err)
		}
		if _, err := r.g.Show("HEAD", "nope.md"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("a missing file after reads: %v", err)
		}
		if _, err := r.g.Show("no-such-ref", "a.md"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("a missing ref: %v", err)
		}
		if _, err := r.g.Files("no-such-ref"); err == nil {
			t.Fatal("files of a missing ref passed")
		}
	})
	// diverged: main and work each have a commit after the commit "base".
	diverged := func(t *testing.T, r rig, base, work, main map[string]string) {
		commit := func(msg string, fs map[string]string) {
			var paths []string
			for p, s := range fs {
				r.write(p, s)
				paths = append(paths, p)
			}
			if _, err := r.g.Commit(msg, nil, paths); err != nil {
				t.Fatal(err)
			}
		}
		commit("base", base)
		r.branch("work")
		commit("work change", work)
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		commit("main change", main)
	}
	t.Run("land: merge on a detached main, then fast-forward", func(t *testing.T) {
		r := make(t)
		diverged(t, r, map[string]string{"a.md": "a\n"}, map[string]string{"w.md": "w\n"}, map[string]string{"m.md": "m\n"})
		l, _ := r.g.Log("main")
		if err := r.g.Checkout(l[0].ID); err != nil {
			t.Fatal(err)
		}
		if b, err := r.g.Branch(); err == nil {
			t.Fatalf("detached HEAD on branch %q", b)
		}
		id, conflicts, err := r.g.Merge("work", "push work to dev", sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}})
		if err != nil || len(conflicts) != 0 || id == "" {
			t.Fatalf("%q %v %v", id, conflicts, err)
		}
		l, err = r.g.Log("HEAD")
		if err != nil || len(l) != 5 || l[0].ID != id || l[0].Message != "push work to dev\n\nSE-Push-Dev: 1" || l[0].Trailers.Get("SE-Push-Dev") != "1" {
			t.Fatalf("%+v %v", l, err)
		}
		if ch, err := r.g.Changed("work"); err != nil || len(ch) != 1 || ch[0] != "m.md" {
			t.Fatalf("merged tree: %v %v", ch, err)
		}
		r.write("a.md", "edited\n")
		if ch, err := r.g.Changed("work..main"); err != nil || strings.Join(ch, " ") != "m.md w.md" {
			t.Fatalf("two commits, the tree is edited: %v %v; want m.md w.md", ch, err)
		}
		r.write("a.md", "a\n")
		base := l[slices.IndexFunc(l, func(c sio.Commit) bool { return c.Message == "base" })].ID
		if err := r.g.FastForward("work", base); err == nil || !strings.Contains(err.Error(), "not a fast-forward") {
			t.Fatalf("backward move: %v", err)
		}
		if err := r.g.FastForward("main", id); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		if b, err := r.g.Branch(); err != nil || b != "main" {
			t.Fatalf("%q %v", b, err)
		}
		if err := r.g.FastForward("main", id); err == nil {
			t.Fatal("fast-forward of the checked-out branch passed")
		}
		if _, _, err := r.g.Merge("work", "again", nil); err == nil {
			t.Fatal("a merge with nothing to merge passed")
		}
	})
	t.Run("fast-forward makes a missing branch at the commit (C32: the first release branch)", func(t *testing.T) {
		r := make(t)
		diverged(t, r, map[string]string{"a.md": "a\n"}, map[string]string{"w.md": "w\n"}, map[string]string{"m.md": "m\n"})
		l, _ := r.g.Log("main")
		if err := r.g.FastForward("release", l[0].ID); err != nil {
			t.Fatal(err)
		}
		if rl, err := r.g.Log("release"); err != nil || rl[0].ID != l[0].ID {
			t.Fatalf("%v %v", rl, err)
		}
		if err := r.g.FastForward("other", "no-such-commit"); err == nil {
			t.Fatal("a branch at a commit that is not there")
		}
	})
	t.Run("fast-forward of a branch that another working tree has checked out moves that tree too", func(t *testing.T) {
		r := make(t)
		dir := r.spare()
		r.beside(dir, "dev")
		r.write("a.md", "a\n")
		id, err := r.g.Commit("two", nil, []string{"a.md"})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 { // the second time there is nothing to move
			if err := r.g.FastForward("dev", id); err != nil {
				t.Fatal(err)
			}
			if b, head, ok := r.worktree(dir); !ok || b != "dev" || head != id {
				t.Fatalf("the other working tree: %q %q %v; want dev at %s", b, head, ok, id)
			}
		}
	})
	t.Run("a merge conflict gives the conflicting paths and changes nothing", func(t *testing.T) {
		r := make(t)
		diverged(t, r, map[string]string{"a.md": "base\n", "b.md": "b\n"}, map[string]string{"a.md": "work\n", "b.md": "w\n"},
			map[string]string{"a.md": "main\n", "b.md": "m\n"})
		id, conflicts, err := r.g.Merge("work", "land work", nil)
		if err != nil || id != "" || strings.Join(conflicts, " ") != "a.md b.md" {
			t.Fatalf("%q %v %v", id, conflicts, err)
		}
		l, _ := r.g.Log("HEAD")
		ch, err := r.g.Changed("HEAD")
		if err != nil || len(ch) != 0 || l[0].Message != "main change" {
			t.Fatalf("%v %v %s", ch, err, l[0].Message)
		}
	})
	t.Run("a new repository in a folder, on init.defaultBranch, else main", func(t *testing.T) {
		r := make(t)
		for _, d := range [][2]string{{"demo", "main"}, {"other", "trunk"}} { // in this order: "other" sets the config
			dir, branch := d[0], d[1]
			if branch != "main" {
				r.config("init.defaultBranch", branch)
			}
			g, err := r.g.New(dir)
			if err != nil {
				t.Fatal(err)
			}
			if c, ok := g.(*Real); ok {
				t.Cleanup(func() { _ = c.Close() })
			}
			r.write(dir+"/se.yaml", "{}\n")
			if _, err := g.Commit("se new "+dir, nil, []string{"se.yaml"}); err != nil {
				t.Fatal(err)
			}
			l, err := g.Log("HEAD")
			if b, _ := g.Branch(); err != nil || len(l) != 1 || b != branch || len(l[0].Files) != 1 || l[0].Files[0] != "se.yaml" {
				t.Fatalf("%s: %+v %v %s", dir, l, err, b)
			}
			r.write(dir+"/.se/op.log", "1\n") // a path of this machine is none for Git there too (C41)
			if ch, err := g.Changed("HEAD"); err != nil || len(ch) != 0 {
				t.Errorf("%s: Git sees %v %v", dir, ch, err)
			}
		}
		if _, err := r.g.New("../out"); err == nil {
			t.Fatal("a repository outside the working folder was made")
		}
	})
	t.Run("branches and unpushed work: a repeated change counts as pushed (the retro's cleanup, C31)", func(t *testing.T) {
		r := make(t)
		r.branch("w1")
		r.write("notes/w1.md", "Work 1.\n")
		if _, err := r.g.Commit("work 1", nil, []string{"notes/"}); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		r.write("notes/w1.md", "Work 1.\n")
		if _, err := r.g.Commit("Push to dev 1", nil, []string{"notes/"}); err != nil {
			t.Fatal(err)
		}
		r.branch("w2")
		r.write("notes/w2.md", "Work 2.\n")
		w2, err := r.g.Commit("work 2", nil, []string{"notes/"})
		if err != nil {
			t.Fatal(err)
		}
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		tips, err := r.g.Tips()
		for _, b := range []string{"main", "w1", "w2"} {
			if c, herr := r.g.Head(b); err != nil || herr != nil || len(tips) != 3 || tips[b] != c.ID {
				t.Errorf("tips %v %v; want 3 branches, and %s at %s", tips, err, b, c.ID)
			}
		}
		if b, err := r.g.Branches(); err != nil || strings.Join(b, " ") != "main w1 w2" {
			t.Fatalf("%v %v", b, err)
		}
		if u, err := r.g.Unpushed("main", "w1"); err != nil || len(u) != 0 {
			t.Fatalf("w1: %v %v", u, err)
		}
		if u, err := r.g.Unpushed("main", "w2"); err != nil || len(u) != 1 || u[0] != w2 {
			t.Fatalf("w2: %v %v, want %s", u, err, w2)
		}
		if err := r.g.BranchDelete("main"); err == nil {
			t.Fatal("deleted the branch checked out")
		}
		if err := r.g.BranchDelete("w1"); err != nil {
			t.Fatal(err)
		}
		if b, _ := r.g.Branches(); strings.Join(b, " ") != "main w2" {
			t.Fatalf("%v", b)
		}
	})
	t.Run("stash puts the tracked changes aside and unstash gives them back; untracked files stay (C18 use 4)", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		r.write("b.md", "b\n")
		if _, err := r.g.Commit("two", nil, []string{"a.md", "b.md"}); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(r.g.Stash(), r.g.Unstash()); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("nothing to put aside: %v", err)
		}
		r.write("a.md", "changed\n")
		r.remove("b.md")
		r.write("new.md", "new\n")
		r.write(".se/op.log", "x\n")
		if err := r.g.Stash(); err != nil {
			t.Fatalf("put aside: %v", err)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "new.md" || r.read("a.md") != "a\n" ||
			r.read("b.md") != "b\n" || r.read(".se/op.log") != "x\n" {
			t.Fatalf("after stash: %v %v", ch, err)
		}
		if err := r.g.Unstash(); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Unstash(); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("nothing is put aside: %v; want ErrNotFound", err)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "a.md b.md new.md" || r.read("a.md") != "changed\n" || r.read("b.md") != "" {
			t.Fatalf("after unstash: %v %v", ch, err)
		}
	})
	t.Run("the tags of a remote and one file of a release, with nothing fetched (ST1.6 C6)", func(t *testing.T) {
		r := make(t)
		url := r.remote("origin")
		var ids []string
		for _, v := range []string{"v1.0.0", "v1.1.0"} {
			r.write("component.yaml", "name: obs\nhelp: "+v+"\n")
			id, err := r.g.Commit("release "+v, nil, []string{"component.yaml"})
			if err != nil {
				t.Fatal(err)
			}
			if err := r.g.Tag(v, "release "+v); err != nil {
				t.Fatal(err)
			}
			if err := r.g.Push("origin", v); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		before := r.refs()
		tags, err := r.g.RemoteTags(url)
		if err != nil || len(tags) != 2 || tags[0] != (sio.Tag{Name: "v1.0.0", ID: ids[0]}) ||
			tags[1] != (sio.Tag{Name: "v1.1.0", ID: ids[1]}) {
			t.Fatalf("remote tags: %+v %v, want v1.0.0 at %s and v1.1.0 at %s (the commits, peeled)", tags, err, ids[0], ids[1])
		}
		if b, err := r.g.ShowRemote(url, "v1.0.0", "component.yaml"); err != nil || string(b) != "name: obs\nhelp: v1.0.0\n" {
			t.Errorf("show remote v1.0.0: %q %v", b, err)
		}
		if b, err := r.g.ShowRemote(url, "v1.1.0", "component.yaml"); err != nil || string(b) != "name: obs\nhelp: v1.1.0\n" {
			t.Errorf("show remote v1.1.0: %q %v", b, err)
		}
		if _, err := r.g.ShowRemote(url, "v1.0.0", "se.yaml"); !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("a file the release lacks: %v, want ErrNotFound", err)
		}
		if _, err := r.g.ShowRemote(url, "v9.0.0", "component.yaml"); err == nil || errors.Is(err, sio.ErrNotFound) {
			t.Errorf("a tag the remote lacks: %v, want git's error", err)
		}
		if _, err := r.g.RemoteTags(url + "-none"); err == nil {
			t.Error("tags of a url with no repository: no error")
		}
		if after := r.refs(); !maps.Equal(before, after) {
			t.Errorf("the reads changed the refs: %v, was %v", after, before)
		}
	})
	t.Run("the joins of a range: one that Git made alone lost nothing", func(t *testing.T) {
		r := make(t)
		commit := func(p string) string {
			t.Helper()
			r.write(p, p+"\n")
			id, err := r.g.Commit("add "+p, nil, []string{p})
			if err != nil {
				t.Fatal(err)
			}
			return id
		}
		base := commit("base.md")
		r.branch("side")
		commit("side.md")
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		commit("ours.md")
		id, _, err := r.g.Merge("side", "join side\n\nIt takes both.", nil)
		if err != nil {
			t.Fatal(err)
		}
		last := commit("last.md")
		each := func(p, line string) (string, string) { return line, line }
		js, err := r.g.Joins(base, last, "", each)
		if err != nil || len(js) != 1 || js[0].ID != id || js[0].Message != "join side\n\nIt takes both." || len(js[0].Lost) != 0 {
			t.Errorf("%+v %v; want one join that lost nothing", js, err)
		}
		if js, err := r.g.Joins(id, last, "", each); err != nil || len(js) != 0 {
			t.Errorf("a range with no join: %+v %v", js, err)
		}
		if _, err := r.g.Joins("nosuch", last, "", each); err == nil {
			t.Error("a commit that is not there: no error")
		}
	})
	t.Run("tracked (ST1.6 C11)", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("a", nil, []string{"a.md"}); err != nil {
			t.Fatal(err)
		}
		r.write("b.md", "b\n")
		for p, want := range map[string]bool{"a.md": true, "b.md": false, "c.md": false} {
			if got, err := r.g.Tracked(p); err != nil || got != want {
				t.Errorf("tracked %s: %v %v, want %v", p, got, err, want)
			}
		}
	})
	t.Run("not a repository", func(t *testing.T) {
		g := make(t).norepo(t)
		if _, err := g.Log("HEAD"); !errors.Is(err, gitwords.ErrNoRepo) || err.Error() != "no git repository here" {
			t.Fatalf("got %v", err)
		}
		if _, err := g.Show("HEAD", "a.md"); !errors.Is(err, gitwords.ErrNoRepo) {
			t.Fatalf("show: %v", err)
		}
		if _, err := g.Files("HEAD"); !errors.Is(err, gitwords.ErrNoRepo) {
			t.Fatalf("files: %v", err)
		}
		if _, err := g.Head("HEAD"); !errors.Is(err, sio.ErrNotFound) { // a folder with no repository has no commit
			t.Fatalf("head: %v", err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		spares, besides := 0, map[string]string{} // the other working trees: folder -> branch
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
		f := NewFake(tree)
		f.Clock = clock.NewFake(date)
		f.Init("main")
		if _, err := f.CommitAll("start", true); err != nil {
			t.Fatal(err)
		}
		bare := func(name string) *Bare {
			url := "/remotes/" + name + ".git"
			b := f.InitBare(url)
			if err := f.AddRemote(name, url); err != nil {
				t.Fatal(err)
			}
			return b
		}
		return rig{
			g:      f,
			id:     f,
			author: FakeAuthor,
			write:  func(p, s string) { _ = tree.Seed(p, []byte(s)) },
			read:   func(p string) string { b, _ := tree.Read(p); return string(b) },
			remove: tree.Delete,
			branch: func(n string) {
				if err := f.CheckoutNew(n); err != nil {
					t.Fatal(err)
				}
			},
			remote: func(n string) string { bare(n); return "/remotes/" + n + ".git" },
			refuse: func(n, reason string) { bare(n).Refuse(reason) },
			outside: func(p, s, m string) {
				_ = tree.Seed(p, []byte(s))
				if _, err := f.CommitAll(m, false); err != nil {
					t.Fatal(err)
				}
			},
			norepo: func(*testing.T) sio.VersionControl { return NewFake(files.NewFake(files.Rules{})) },
			config: func(key, value string) { _ = f.SetConfig(key, value) },
			stage:  f.Stage,
			orphan: func(b string) { _ = f.Init(b) },
			join: func(ref string) string {
				id, _, err := f.Merge(ref, "join", nil)
				if err != nil {
					t.Fatal(err)
				}
				return id
			},
			head: f.SetRemoteHEAD,
			refs: f.Refs,
			far: func(remote, branch string) ([]string, bool) {
				url, _ := f.RemoteURL(remote)
				b := f.Bare(url)
				if b == nil || b.Refs[branch] == "" {
					return nil, false
				}
				l, err := f.Log(b.Refs[branch])
				if err != nil {
					t.Fatal(err)
				}
				var msgs []string
				for _, c := range l {
					msgs = append(msgs, c.Message)
				}
				return msgs, true
			},
			elsewhere: func(remote, branch, m string) string {
				url, _ := f.RemoteURL(remote)
				b := f.Bare(url)
				parent := b.Refs[branch]
				if parent == "" {
					parent = b.Refs["main"]
				}
				tree := maps.Clone(f.treeOf(parent))
				tree["elsewhere.md"] = []byte(m + "\n")
				id := f.add([]string{parent}, m, tree, []string{"elsewhere.md"}) // another worker's commit: no local ref moves
				b.Refs[branch] = id
				return id
			},
			spare: func() string { spares++; return fmt.Sprintf("/state/worktrees/w%d", spares) },
			worktree: func(dir string) (string, string, bool) {
				branch, ok := besides[dir]
				return branch, f.refs["refs/heads/"+branch], ok
			},
			beside: func(dir, branch string) {
				besides[dir], f.refs["refs/heads/"+branch] = branch, f.refs["refs/heads/main"]
			},
			tagElsewhere: func(remote, name string) {
				url, _ := f.RemoteURL(remote)
				b := f.Bare(url)
				b.Tags[name] = b.Refs["main"]
			},
			below: func(dir string) sio.VersionControl { f.Below = dir; return f },
			pull: func(remote string, n int, open bool) {
				url, _ := f.RemoteURL(remote)
				b := f.Bare(url)
				id := b.Refs["main"]
				b.Pulls[id] = append(b.Pulls[id], sio.Pull{Number: n, Open: open})
			},
			clone: func(remote string) sio.VersionControl {
				url, _ := f.RemoteURL(remote)
				c, err := f.Clone(url, files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local}))
				if err != nil {
					t.Fatal(err)
				}
				return c
			},
		}
	})
}

// author is the identity and the date of the real suite's commits; the machine's own git config takes no part.
var author = []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
	"GIT_COMMITTER_NAME=SE Test", "GIT_COMMITTER_EMAIL=test@example.invalid",
	"GIT_AUTHOR_DATE=" + date.Format(time.RFC3339), "GIT_COMMITTER_DATE=" + date.Format(time.RFC3339),
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}

func TestReal(t *testing.T) { realSuite(t, author) }

// realSuite runs the suite on git with the environment env.
func realSuite(t *testing.T, env []string) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		d := t.TempDir()
		dir := filepath.Join(d, "repo")
		sh := func(dir string, args ...string) {
			c := exec.Command("git", args...)
			c.Dir, c.Env = dir, append(os.Environ(), author...)
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v: %s", args, err, out)
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		sh(dir, "init", "-q", "-b", "main")
		sh(dir, "commit", "-q", "--allow-empty", "-m", "start")
		spares := 0
		repo := func(string) string { return dir }
		bare := func(name string) string {
			p := filepath.Join(d, name+".git")
			sh(d, "init", "-q", "--bare", p)
			sh(dir, "remote", "add", name, p)
			return p
		}
		return rig{
			g:      real(t, &Real{Dir: dir, Env: env, Local: resolve.BuiltinTable().Local}),
			id:     RealIdentity{Env: env},
			author: "SE Test <test@example.invalid>",
			remove: func(p string) {
				if err := os.Remove(filepath.Join(dir, filepath.FromSlash(p))); err != nil {
					t.Fatal(err)
				}
			},
			read: func(p string) string {
				b, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
				return string(b)
			},
			write: func(p, s string) {
				full := filepath.Join(dir, filepath.FromSlash(p))
				_ = os.MkdirAll(filepath.Dir(full), 0o755)
				if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			branch: func(n string) { sh(dir, "checkout", "-q", "-b", n) },
			remote: func(n string) string { return bare(n) },
			outside: func(p, s, m string) {
				full := filepath.Join(dir, filepath.FromSlash(p))
				_ = os.MkdirAll(filepath.Dir(full), 0o755)
				if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
				sh(dir, "add", p)
				sh(dir, "commit", "-q", "-m", m)
			},
			refuse: func(n, reason string) {
				hook := filepath.Join(bare(n), "hooks", "pre-receive")
				if err := os.WriteFile(hook, []byte("#!/bin/sh\necho '"+reason+"' >&2\nexit 1\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			norepo: func(t *testing.T) sio.VersionControl { return real(t, &Real{Dir: t.TempDir()}) },
			config: func(k, v string) { sh(dir, "config", k, v) },
			stage:  func(p string) { sh(dir, "add", "--", p) },
			orphan: func(n string) { sh(dir, "checkout", "-q", "--orphan", n); sh(dir, "rm", "-q", "-r", "-f", ".") },
			join: func(ref string) string {
				sh(dir, "merge", "-q", "--allow-unrelated-histories", "--no-ff", "-m", "join", ref)
				return strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
			},
			head: func(remote, branch string) {
				sh(dir, "symbolic-ref", "refs/remotes/"+remote+"/HEAD", "refs/remotes/"+remote+"/"+branch)
			},
			refs: func() map[string]string {
				out := map[string]string{}
				for _, l := range strings.Split(strings.TrimSpace(gitOut(t, dir, "for-each-ref", "--format=%(refname) %(objectname) %(*objectname)")), "\n") {
					f := strings.Fields(l)
					if len(f) >= 2 {
						out[f[0]] = f[len(f)-1] // an annotated tag: the commit it points to
					}
				}
				return out
			},
			far: func(remote, branch string) ([]string, bool) {
				p := filepath.Join(d, remote+".git")
				c := exec.Command("git", "--git-dir="+p, "log", "--format=%B%x00", "refs/heads/"+branch, "--")
				out, err := c.Output()
				if err != nil {
					return nil, false
				}
				var msgs []string
				for _, m := range strings.Split(string(out), "\x00") {
					if m = strings.TrimSpace(m); m != "" {
						msgs = append(msgs, m)
					}
				}
				return msgs, true
			},
			elsewhere: func(remote, branch, m string) string {
				w := filepath.Join(t.TempDir(), "w")
				sh(d, "clone", "-q", "-b", "main", filepath.Join(d, remote+".git"), w)
				if branch != "main" {
					c := exec.Command("git", "checkout", "-q", branch)
					if c.Dir = w; c.Run() != nil {
						sh(w, "checkout", "-q", "-b", branch)
					}
				}
				if err := os.WriteFile(filepath.Join(w, "elsewhere.md"), []byte(m+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				sh(w, "add", "elsewhere.md")
				sh(w, "commit", "-q", "-m", m)
				sh(w, "push", "-q", "origin", branch)
				return strings.TrimSpace(gitOut(t, w, "rev-parse", "HEAD"))
			},
			spare: func() string { spares++; return filepath.Join(d, fmt.Sprintf("w%d", spares)) },
			worktree: func(dir string) (string, string, bool) {
				at, err := os.Stat(dir)
				if err != nil || !slices.ContainsFunc(strings.Split(gitOut(t, repo(dir), "worktree", "list", "--porcelain"), "\n"), func(l string) bool {
					p, ok := strings.CutPrefix(l, "worktree ") // Git writes a short name of Windows (RUNNER~1) in full
					fi, err := os.Stat(p)
					return ok && err == nil && os.SameFile(fi, at)
				}) {
					return "", "", false
				}
				branch := strings.TrimSpace(gitOut(t, dir, "branch", "--show-current"))
				head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
				return branch, head, true
			},
			beside: func(at, branch string) { sh(dir, "worktree", "add", "-q", "-b", branch, at, "main") },
			tagElsewhere: func(remote, name string) {
				w := filepath.Join(t.TempDir(), "w")
				sh(d, "clone", "-q", "-b", "main", filepath.Join(d, remote+".git"), w)
				sh(w, "tag", "-a", "-m", name, name)
				sh(w, "push", "-q", "origin", name)
			},
			below: func(p string) sio.VersionControl {
				return real(t, &Real{Dir: filepath.Join(dir, p), Env: env, Local: resolve.BuiltinTable().Local})
			},
			pull: func(remote string, n int, open bool) {
				bare := filepath.Join(d, remote+".git")
				sh(bare, "update-ref", fmt.Sprintf("refs/pull/%d/head", n), "refs/heads/main")
				if open {
					sh(bare, "update-ref", fmt.Sprintf("refs/pull/%d/merge", n), "refs/heads/main")
				}
			},
			clone: func(remote string) sio.VersionControl {
				w := filepath.Join(t.TempDir(), "clone")
				sh(d, "clone", "-q", "-b", "main", filepath.Join(d, remote+".git"), w)
				return real(t, &Real{Dir: w, Env: env})
			},
		}
	})
}

// gitOut runs git in dir and gives its output.
func gitOut(t *testing.T, dir string, args ...string) string {
	c := exec.Command("git", args...)
	c.Dir, c.Env = dir, append(os.Environ(), author...)
	out, err := c.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// C37 (CR-13 #846): a Git with no identity answers none; SetIdentity saves name and email in Git's global settings,
// and Identity reads them back. The fake starts with the identity of the real suite (SE Test).
func TestFakeIdentity(t *testing.T) {
	f := NewFake(files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local}))
	f.NoIdentity()
	var _ sio.Identity = f
	if n, e, err := f.Identity(); n != "" || e != "" || err != nil {
		t.Fatalf("no identity: %q %q %v", n, e, err)
	}
	if err := f.SetIdentity("Ada Lovelace", "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if n, e, _ := f.Identity(); n != "Ada Lovelace" || e != "ada@example.com" {
		t.Fatalf("%q %q", n, e)
	}
	if f.Global["user.name"] != "Ada Lovelace" || f.Global["user.email"] != "ada@example.com" {
		t.Fatalf("global settings: %v", f.Global)
	}
}

// The real module writes the global settings of the GIT_CONFIG_GLOBAL file the test names: never this machine's.
func TestRealIdentity(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	d := t.TempDir()
	global := filepath.Join(d, "gitconfig")
	var r sio.Identity = RealIdentity{Env: []string{"HOME=" + d, "GIT_CONFIG_GLOBAL=" + global, "GIT_CONFIG_NOSYSTEM=1"}}
	if err := r.SetIdentity("Ada Lovelace", "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if n, e, err := r.Identity(); n != "Ada Lovelace" || e != "ada@example.com" || err != nil {
		t.Fatalf("%q %q %v", n, e, err)
	}
	b, _ := os.ReadFile(global)
	if !strings.Contains(string(b), "name = Ada Lovelace") || !strings.Contains(string(b), "email = ada@example.com") {
		t.Fatalf("global settings: %s", b)
	}
}

// real is the real module, closed at the end of the test: its kept process ends with it.
func real(t *testing.T, r *Real) *Real {
	t.Cleanup(func() { _ = r.Close() })
	return r
}
