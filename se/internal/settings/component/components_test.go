package component

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/editable"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/files/owns"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
)

// world is a clone at /w/app with two remotes: origin on the owner a and alpha on the owner b. alpha sorts before
// origin, so a test sees that origin is read first. The person's home is /w: a working copy at /w/<name> is in it.
type world struct {
	t    *testing.T
	tree *files.Fake
	g    *vcs.Fake
	x    sio.IO
}

const root = "/w/app"

func newWorld(t *testing.T, seYAML string) *world {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: root, Home: "/w"})
	g := vcs.NewFake(tree)
	g.Init("main")
	for _, r := range [][2]string{{"origin", "/srv/a/app.git"}, {"alpha", "/srv/b/app.git"}} {
		if err := g.AddRemote(r[0], r[1]); err != nil {
			t.Fatal(err)
		}
	}
	w := &world{t: t, tree: tree, g: g, x: sio.IO{Files: tree, VCS: g}}
	w.write(sio.ProjectFile, seYAML)
	return w
}

func (w *world) write(p, s string) {
	w.t.Helper()
	if err := w.tree.Seed(p, []byte(s)); err != nil {
		w.t.Fatal(err)
	}
}

// release publishes the release v<version> of the component name on the owner's repository; deps is its own
// se.yaml ("" for none). It gives the commit.
func (w *world) release(owner, name, version, deps string) string {
	fs := map[string]string{MarkFile: "name: " + name + "\nhelp: the " + name + " component\n"}
	if deps != "" {
		fs[sio.ProjectFile] = deps
	}
	return w.g.Release("/srv/"+owner+"/"+name+".git", "v"+version, fs)
}

// workingCopy writes a working copy of the component name at /w/<dir>, with its se.yaml ("" for none).
func (w *world) workingCopy(dir, name, deps string) {
	w.write("/w/"+dir+"/"+MarkFile, "name: "+name+"\n")
	if deps != "" {
		w.write("/w/"+dir+"/"+sio.ProjectFile, deps)
	}
}

func (w *world) plan() Plan { return Components(w.x, root) }

func (w *world) pin() Plan {
	w.t.Helper()
	p, err := Pin(w.x, root)
	if err != nil {
		w.t.Fatal(err)
	}
	return p
}

func (w *world) lock() Lock {
	w.t.Helper()
	l, err := ReadLock(w.tree)
	if err != nil {
		w.t.Fatal(err)
	}
	return l
}

func planned(p Plan, name string) (Item, bool) {
	i := slices.IndexFunc(p.Items, func(it Item) bool { return it.Name == name })
	if i < 0 {
		return Item{}, false
	}
	return p.Items[i], true
}

func names(p Plan) string {
	var out []string
	for _, it := range p.Items {
		out = append(out, it.Name)
	}
	return strings.Join(out, " ")
}

func says(rs []*msg.Refusal) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Cause+" | "+r.Expectation+" | "+r.Remedy)
	}
	return strings.Join(out, "\n")
}

// q5 checks that each problem has cause, expectation and remedy.
func q5(t *testing.T, rs []*msg.Refusal) {
	t.Helper()
	for _, r := range rs {
		if r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
			t.Errorf("not Q5: %+v", r)
		}
	}
}

func clean(t *testing.T, p Plan) {
	t.Helper()
	if len(p.Refused)+len(p.Warnings) > 0 {
		t.Fatalf("problems:\n%s\n%s", says(p.Refused), says(p.Warnings))
	}
}

// C-1 (the card): a component on a remote is found and pinned.
func TestFoundOnRemoteAndPinned(t *testing.T) {
	w := newWorld(t, "components:\n  obs:\n    version: \"^4.0\"\n")
	w.release("a", "obs", "3.9.0", "")
	w.release("a", "obs", "4.0.0", "")
	id := w.release("a", "obs", "4.2.1", "")
	w.release("a", "obs", "5.0.0", "")
	p := w.pin()
	clean(t, p)
	want := Locked{Version: "4.2.1", Commit: id, Remote: "/srv/a/obs.git"}
	if got := w.lock().Components["obs"]; got != want {
		t.Fatalf("se.lock obs: %+v, want %+v", got, want)
	}
	if it, ok := planned(p, "obs"); !ok || it.Version != "4.2.1" || it.Commit != id || it.Editable || it.Optional ||
		!slices.Equal(it.Via, []string{"app"}) {
		t.Fatalf("plan: %+v", p.Items)
	}
}

// C-2 (the card): a development-only component only in its host's own clone.
func TestDevOnlyInHostsOwnClone(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n  bench: {version: \"^1.0\", dev: true}\n")
	w.release("a", "obs", "4.0.0", "components:\n  style: {version: \"^1.0\"}\n  lint: {version: \"^1.0\", dev: true}\n")
	w.release("a", "bench", "1.0.0", "")
	w.release("a", "style", "1.0.0", "")
	w.release("a", "lint", "1.0.0", "")
	p := w.plan()
	clean(t, p)
	if names(p) != "bench obs style" {
		t.Fatalf("plan %q, want bench obs style: the root's dev entry, not obs's", names(p))
	}
	if b, _ := planned(p, "bench"); !b.Dev {
		t.Errorf("bench is not marked dev: %+v", b)
	}
	if s, _ := planned(p, "style"); !slices.Equal(s.Via, []string{"app", "obs"}) {
		t.Errorf("style via %v, want app obs", s.Via)
	}
}

// C-3: two owners offer obs; origin's wins, though alpha sorts first.
func TestOriginFirst(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	w.release("a", "obs", "4.0.0", "")
	w.release("b", "obs", "4.9.0", "")
	p := w.plan()
	clean(t, p)
	if it, _ := planned(p, "obs"); it.Remote != "/srv/a/obs.git" || it.Version != "4.0.0" {
		t.Fatalf("obs from %s %s, want origin's owner a, 4.0.0", it.Remote, it.Version)
	}
}

// C-4: a release without the mark, or with another name's mark, is no component.
func TestNoMarkIsNoComponent(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	w.release("a", "obs", "4.0.0", "")
	w.g.Release("/srv/a/obs.git", "v4.1.0", map[string]string{"README.md": "no mark\n"})
	w.g.Release("/srv/a/obs.git", "v4.2.0", map[string]string{MarkFile: "name: other\n"})
	p := w.plan()
	clean(t, p)
	if it, _ := planned(p, "obs"); it.Version != "4.0.0" {
		t.Fatalf("obs %s, want 4.0.0: 4.1.0 has no mark, 4.2.0 names another", it.Version)
	}
}

// C-4: only v<major>.<minor>.<patch> is the tag of a release, so no two tags are of one version.
func TestOnlyTheTagOfAReleaseCounts(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	id := w.release("a", "obs", "4.2.3", "")
	w.g.Release("/srv/a/obs.git", "vv4.2.3", map[string]string{"README.md": "no mark\n"})
	w.release("a", "obs", "v4.9.0", "")
	p := w.plan()
	clean(t, p)
	if it, _ := planned(p, "obs"); it.Version != "4.2.3" || it.Commit != id {
		t.Fatalf("obs %+v, want 4.2.3 of the tag v4.2.3", it)
	}
}

// second is the files of a clone where another setup writes its own tag right after the first write here.
type second struct {
	sio.Files
	done bool
}

func (f *second) Write(p string, b []byte, by string) error {
	err := f.Files.Write(p, b, by)
	if err == nil && p == LocalFile && !f.done {
		f.done = true
		err = f.Files.Write(p, []byte("components:\n  obs: {editable: ../obs}\n  vale: {editable: ../vale}\n"), by)
	}
	return err
}

// A refused tag goes again alone: the tag that another setup wrote meanwhile stays, and so does the one that was there before.
func TestARefusedTagGoesAlone(t *testing.T) {
	for before, want := range map[string]string{"": "map[vale:../vale]", "components:\n  obs: {editable: ../old}\n": "map[obs:../old vale:../vale]"} {
		w := newWorld(t, "components:\n  style: {version: \"^1.0\"}\n") // it names no obs
		w.workingCopy("obs", "obs", "")
		if before != "" {
			w.write(LocalFile, before)
		}
		w.x.Files = &second{Files: w.tree}
		if _, r := SetEditable(w.x, root, "/w/obs", "../obs"); r == nil {
			t.Fatal("obs, which no list names, is tagged")
		}
		if tags, _ := editable.Tags(w.x); fmt.Sprint(tags) != want {
			t.Errorf("the tags %v, want %s", tags, want)
		}
	}
}

// C-5: one version per name. Pins with no common release are refused, naming both paths and pins; pins with one
// get it.
func TestPinsWithNoCommonRelease(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n  style: {version: \"^1.0\"}\n")
	w.release("a", "obs", "4.3.0", "")
	w.release("a", "obs", "5.0.0", "")
	w.release("a", "style", "1.0.0", "components:\n  obs: {version: \"^5.0\"}\n")
	p := w.plan()
	if len(p.Refused) != 1 {
		t.Fatalf("refused %d, want 1:\n%s", len(p.Refused), says(p.Refused))
	}
	q5(t, p.Refused)
	for _, s := range []string{"obs", "app > obs", "app > style > obs", "^4.0", "^5.0"} {
		if !strings.Contains(p.Refused[0].Cause, s) {
			t.Errorf("cause %q lacks %q", p.Refused[0].Cause, s)
		}
	}

	w = newWorld(t, "components:\n  obs: {version: \">=4.0,<6\"}\n  style: {version: \"^1.0\"}\n")
	w.release("a", "obs", "4.1.2", "")
	w.release("a", "obs", "4.3.0", "")
	w.release("a", "obs", "5.0.0", "")
	w.release("a", "style", "1.0.0", "components:\n  obs: {version: \"~4.1\"}\n")
	p = w.plan()
	clean(t, p)
	if it, _ := planned(p, "obs"); it.Version != "4.1.2" {
		t.Fatalf("obs %s, want 4.1.2, the newest that both pins admit", it.Version)
	}
}

// C-6: a remote that cannot be read is named where it matters; finding goes on.
func TestUnreadableRemoteWarns(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n  style: {version: \"^1.0\", optional: true}\n")
	w.release("b", "obs", "4.0.0", "") // origin's owner a has no obs: its read fails, alpha's owner b has it
	p := w.plan()
	if it, _ := planned(p, "obs"); it.Remote != "/srv/b/obs.git" {
		t.Fatalf("obs not found on alpha's owner: %+v", p.Items)
	}
	if len(p.Refused) != 0 || len(p.Warnings) != 1 {
		t.Fatalf("want one warning (style), got:\n%s\n%s", says(p.Refused), says(p.Warnings))
	}
	q5(t, p.Warnings)
	for _, s := range []string{"style", "origin", "alpha", "/srv/a/style.git", "does not appear to be a git repository"} {
		if !strings.Contains(p.Warnings[0].Cause, s) {
			t.Errorf("warning %q lacks %q", p.Warnings[0].Cause, s)
		}
	}
}

func TestRequiredMissingRefused(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	p := w.plan()
	if len(p.Refused) != 1 || len(p.Items) != 0 {
		t.Fatalf("want one refusal and no item:\n%s\n%v", says(p.Refused), p.Items)
	}
	q5(t, p.Refused)
	r := p.Refused[0]
	for _, s := range []string{"obs", "origin", "alpha"} {
		if !strings.Contains(r.Cause, s) {
			t.Errorf("cause %q lacks %q", r.Cause, s)
		}
	}
	if !strings.Contains(r.Remedy, "git remote add") {
		t.Errorf("remedy %q does not say to add a remote", r.Remedy)
	}
}

func TestOptionalMissingWarns(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\", optional: true}\n")
	w.release("a", "obs", "3.0.0", "") // a release, but none the pin admits
	p := w.plan()
	if len(p.Refused) != 0 || len(p.Warnings) != 1 || len(p.Items) != 0 {
		t.Fatalf("want one warning and no item:\n%s\n%s\n%v", says(p.Refused), says(p.Warnings), p.Items)
	}
	q5(t, p.Warnings)
	if !strings.Contains(p.Warnings[0].Cause, "^4.0") {
		t.Errorf("warning %q does not name the pin", p.Warnings[0].Cause)
	}
}

// C-7: a pin that se.lock meets is not resolved again; one that it does not meet is.
func TestLockMetIsNotResolvedAgain(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	id := w.release("a", "obs", "4.0.0", "")
	w.pin()
	newer := w.release("a", "obs", "4.2.0", "")
	if p := w.pin(); w.lock().Components["obs"].Commit != id {
		t.Fatalf("lock moved to %+v; the pin ^4.0 met 4.0.0 already", p.Items)
	}
	w.write(sio.ProjectFile, "components:\n  obs: {version: \"^4.1\"}\n")
	w.pin()
	if got := w.lock().Components["obs"]; got.Version != "4.2.0" || got.Commit != newer {
		t.Fatalf("lock %+v, want 4.2.0: the new pin ^4.1 does not admit 4.0.0", got)
	}
}

// C-8: an editable component comes from its working copy; se.lock is the same as without the tag.
func TestEditableReplacesTheRelease(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	w.release("a", "obs", "4.0.0", "")
	w.pin()
	before, _ := w.tree.Read(LockFile)
	w.workingCopy("obs", "obs", "")
	w.write(LocalFile, "components:\n  obs:\n    editable: ../obs\n")
	p := w.pin()
	clean(t, p)
	if after, _ := w.tree.Read(LockFile); string(after) != string(before) {
		t.Fatalf("se.lock changed with the tag:\n%s\nwas\n%s", after, before)
	}
	if it, _ := planned(p, "obs"); !it.Editable || it.Path != "/w/obs" || it.Commit != "" || it.Version != "" {
		t.Fatalf("obs %+v, want editable from /w/obs", it)
	}
}

// C-9: what only the working copy needs is planned, not locked; its pin conflicts are refused, naming it.
func TestEditableDependenciesNotLocked(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n  style: {version: \"^1.0\"}\n")
	w.release("a", "obs", "4.0.0", "")
	w.release("a", "style", "1.0.0", "")
	w.release("a", "style", "2.0.0", "")
	w.release("a", "vale", "1.0.0", "")
	w.workingCopy("obs", "obs", "components:\n  vale: {version: \"^1.0\"}\n")
	w.write(LocalFile, "components:\n  obs: {editable: ../obs}\n")
	p := w.pin()
	clean(t, p)
	if _, ok := planned(p, "vale"); !ok {
		t.Fatalf("vale, which the working copy needs, is not in the plan: %s", names(p))
	}
	if _, ok := w.lock().Components["vale"]; ok {
		t.Fatalf("vale is in se.lock: %+v", w.lock())
	}

	w.workingCopy("obs", "obs", "components:\n  style: {version: \"^2.0\"}\n")
	p = w.plan()
	if len(p.Refused) != 1 || !strings.Contains(p.Refused[0].Cause, "obs (editable ../obs)") {
		t.Fatalf("want one refusal naming the working copy:\n%s", says(p.Refused))
	}
}

// C-10: the working copy is the one version of its name and meets every pin.
func TestEditableMeetsEveryPin(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n  style: {version: \"^1.0\"}\n")
	w.release("a", "obs", "4.0.0", "")
	w.release("a", "obs", "5.0.0", "")
	w.release("a", "style", "1.0.0", "components:\n  obs: {version: \"^5.0\"}\n")
	if p := w.plan(); len(p.Refused) != 1 {
		t.Fatalf("without the tag, the pins conflict: want one refusal, got\n%s", says(p.Refused))
	}
	w.workingCopy("obs", "obs", "")
	w.write(LocalFile, "components:\n  obs: {editable: ../obs}\n")
	p := w.plan()
	clean(t, p)
	if names(p) != "obs style" {
		t.Fatalf("plan %q", names(p))
	}
	if it, _ := planned(p, "obs"); !it.Editable {
		t.Fatalf("obs %+v", it)
	}
}

// C-11: a missing path, or a folder with another component's mark, is refused; no quiet release.
func TestEditablePathMissingRefused(t *testing.T) {
	for _, c := range []struct{ name, local, want string }{
		{"missing", "components:\n  obs: {editable: ../none}\n", "../none"},
		{"another mark", "components:\n  obs: {editable: ../vale}\n", "vale"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
			w.release("a", "obs", "4.0.0", "")
			w.workingCopy("vale", "vale", "")
			w.write(LocalFile, c.local)
			p := w.plan()
			if len(p.Refused) != 1 {
				t.Fatalf("want one refusal:\n%s", says(p.Refused))
			}
			q5(t, p.Refused)
			r := p.Refused[0]
			if !strings.Contains(r.Cause, "obs") || !strings.Contains(r.Cause, c.want) ||
				!strings.Contains(r.Remedy, "fix the path") || !strings.Contains(r.Remedy, "remove") {
				t.Errorf("refusal %q", says(p.Refused))
			}
			if it, ok := planned(p, "obs"); ok {
				t.Errorf("obs is in the plan: %+v", it)
			}
		})
	}
}

// C-12: the tag lives only in se.local.yaml, which holds nothing else, is never committed, and names only
// components of the tree.
func TestEditableOnlyInLocalFile(t *testing.T) {
	if !owns.IsLocal(resolve.BuiltinTable().Local, LocalFile) {
		t.Errorf("%s is not a machine-local path: Git could take it", LocalFile)
	}
	for _, c := range []struct {
		name, se, local string
		commit          bool
		want            []string
	}{
		{name: "editable in se.yaml", se: "components:\n  obs: {version: \"^4.0\", editable: ../obs}\n",
			want: []string{sio.ProjectFile, "editable", LocalFile}},
		{name: "another key in se.local.yaml", local: "rule:\n  links: off\n",
			want: []string{LocalFile, "rule", sio.ProjectFile}},
		{name: "another field in se.local.yaml", local: "components:\n  obs: {editable: ../obs, version: \"^5\"}\n",
			want: []string{LocalFile, "version"}},
		{name: "tracked se.local.yaml", local: "components:\n  obs: {editable: ../obs}\n", commit: true,
			want: []string{LocalFile, "git rm --cached"}},
		{name: "a name outside the tree", local: "components:\n  vale: {editable: ../vale}\n",
			want: []string{"vale", sio.ProjectFile}},
	} {
		t.Run(c.name, func(t *testing.T) {
			se := c.se
			if se == "" {
				se = "components:\n  obs: {version: \"^4.0\"}\n"
			}
			w := newWorld(t, se)
			w.release("a", "obs", "4.0.0", "")
			w.workingCopy("obs", "obs", "")
			w.workingCopy("vale", "vale", "")
			if c.local != "" {
				w.write(LocalFile, c.local)
			}
			if c.commit {
				if _, err := w.g.CommitAll("by hand", false); err != nil {
					t.Fatal(err)
				}
			}
			p := w.plan()
			if len(p.Refused) != 1 {
				t.Fatalf("want one refusal:\n%s", says(p.Refused))
			}
			q5(t, p.Refused)
			all := says(p.Refused)
			for _, s := range c.want {
				if !strings.Contains(all, s) {
					t.Errorf("%q lacks %q", all, s)
				}
			}
		})
	}
}

// C-13 (Story 9): SE is an entry of every tree, so SE's own clone runs SE from its working tree.
func TestSEEditableInItsOwnClone(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	w.release("a", "obs", "4.0.0", "")
	w.write(MarkFile, "name: se\n")
	w.write(LocalFile, "components:\n  se: {editable: .}\n")
	p := w.plan()
	clean(t, p)
	if it, ok := planned(p, "se"); !ok || !it.Editable || it.Path != root {
		t.Fatalf("se %+v, want editable from %s", it, root)
	}
}

// The pin syntax of old SE (docs/modules.md): caret, tilde, a partial version, an exact one, and a list of bounds.
func TestPinSyntax(t *testing.T) {
	for pin, cases := range map[string]map[string]bool{
		"^4.0":      {"4.0.0": true, "4.9.9": true, "5.0.0": false, "3.9.9": false},
		"^0.4":      {"0.4.0": true, "0.4.9": true, "0.5.0": false},
		"~1.4.2":    {"1.4.2": true, "1.4.9": true, "1.5.0": false, "1.4.1": false},
		"~4.1":      {"4.1.0": true, "4.2.0": false},
		"1.4":       {"1.4.0": true, "1.4.7": true, "1.5.0": false},
		"1.4.2":     {"1.4.2": true, "1.4.3": false},
		">=1.2,<2":  {"1.2.0": true, "1.9.9": true, "2.0.0": false, "1.1.9": false},
		">1.2":      {"1.2.0": false, "1.2.1": true, "2.0.0": true, "1.1.9": false},
		"<=1.4":     {"1.4.0": true, "1.4.1": false, "0.0.1": true},
		"=1.4.2":    {"1.4.2": true, "1.4.3": false, "1.4.1": false},
		"=1.4":      {"1.4.0": true, "1.4.1": false},
		"^1.2,<1.5": {"1.2.0": true, "1.4.9": true, "1.5.0": false, "1.1.9": false},
		"<1.5,>1.2": {"1.2.0": false, "1.2.1": true, "1.4.9": true, "1.5.0": false},
	} {
		r, err := parsePin(pin)
		if err != nil {
			t.Errorf("%s: %v", pin, err)
			continue
		}
		for v, want := range cases {
			sv, _ := parseVersion("v" + v)
			if got := r.admits(sv); got != want {
				t.Errorf("%s admits %s: %v, want %v", pin, v, got, want)
			}
		}
	}
	for _, bad := range []string{"", "four", "^x.1", ">>1"} {
		if _, err := parsePin(bad); err == nil {
			t.Errorf("pin %q: no error", bad)
		}
	}
}

// se.lock is YAML with the fields the design input names.
func TestLockFileShape(t *testing.T) {
	w := newWorld(t, "components:\n  obs: {version: \"^4.0\"}\n")
	id := w.release("a", "obs", "4.0.0", "")
	w.pin()
	b, err := w.tree.Read(LockFile)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]map[string]map[string]string
	if err := yaml.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if got := m["components"]["obs"]; got["version"] != "4.0.0" || got["commit"] != id || got["remote"] != "/srv/a/obs.git" {
		t.Fatalf("se.lock:\n%s", b)
	}
}

// TF2: an entry with a hash is a tool file, which the module toolfile reads: it is no component to install and no fault.
func TestAToolFileIsNoComponentToInstall(t *testing.T) {
	list, probs := ReadList([]byte("components:\n  flow: {source: .flow/flow.html, version: 0.1.0, sha256: ab}\n  a: {version: ^1.0}\n"), sio.ProjectFile)
	if len(probs) != 0 || len(list) != 1 || list[0].Name != "a" {
		t.Errorf("%+v %v; want a alone, and no problem", list, probs)
	}
}
