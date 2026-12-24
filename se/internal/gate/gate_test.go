package gate

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcport"
	"se/internal/msg"
	"se/internal/resolve"
)

// Each method of a door asks the gate first, for its outside thing, and says whether it changes that ("!"). The free ones tell nothing
// of what a thing holds, or only of this machine and this call.
func TestEachMethodOfADoorAsksTheGate(t *testing.T) {
	no := errors.New("not named")
	var asked Call
	may := func(c Call) error { asked = c; return no }
	for _, d := range []struct {
		door any
		want map[string]string
	}{
		{git{struct{ vcport.VersionControl }{}, may}, map[string]string{"free": "Close",
			"history": "Deepen Joins Log LogSince Newest Outgoing Search Trailed Unpushed",
			"vcs":     "Branch Branches Changed Cut DefaultBranch Files Head Meet Object PushRemote RemoteTags Remotes SameContent Shallow Show ShowRemote Staged Tags Tip Tips Tracked Uncommitted Unmerged Untracked",
			"vcs!":    "AddRemote BranchDelete Checkout CheckoutNew Commit CommitEmpty FastForward Fetch Init Merge MergeInto New Push PushWithLease SetConfig SetHooks Stash Tag Unstage Unstash"}},
		{files{nil, may, place{}}, map[string]string{"free": "Folder Holder In Owner Rel Within", "project-files": "List Look Read", "project-files!": "Append Head Remove RemoveAll Update Write"}},
		{system{struct{ sio.OS }{}, may}, map[string]string{"free": "Abs Env Join Lines Lock Name Start Users", "installation": "Packages", "installation!": "Install Mode Remove"}},
		{programs{nil, may}, map[string]string{"free": "Detach File OnPath Terminal Tool Where", "programs!": "Interactive Run Script Sealed"}},
		{chats{nil, may}, map[string]string{"free": "Answer Caller Door Event Folders Path SpawnDepth Starter Version WorkFolders", "harness": "Export Transcript Transcripts"}},
		{forge{nil, may}, map[string]string{"forge": "Issue Open"}},
	} {
		v, got := reflect.ValueOf(d.door), map[string][]string{}
		for i := range v.NumMethod() {
			what := "free"
			if refuses(v.Method(i), no) {
				if what = asked.Thing; asked.Changes {
					what += "!"
				}
			}
			got[what] = append(got[what], v.Type().Method(i).Name)
		}
		for what := range got {
			if strings.Join(got[what], " ") != d.want[what] {
				t.Errorf("%T: %s has the methods %q, want %q", d.door, what, got[what], d.want[what])
			}
		}
		if len(got) != len(d.want) {
			t.Errorf("%T: asks for %d things, want %d", d.door, len(got), len(d.want))
		}
	}
}

// refuses says whether the method gives the error of the gate; a method with no gate reaches the door, which is nil here.
func refuses(m reflect.Value, no error) (asked bool) {
	defer func() { _ = recover() }()
	var in []reflect.Value
	for i := range m.Type().NumIn() {
		in = append(in, reflect.Zero(m.Type().In(i)))
	}
	call := m.Call
	if m.Type().IsVariadic() {
		call = m.CallSlice
	}
	for _, o := range call(in) {
		if err, ok := o.Interface().(error); ok && errors.Is(err, no) {
			asked = true
		}
	}
	return asked
}

// A module gets what its manifest names. Another thing, or a change of a thing that it only reads, is refused with a number.
func TestAModuleGetsTheDoorsThatItNames(t *testing.T) {
	fs := fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h"})
	if err := errors.Join(fs.Seed("a.md", nil), fs.Seed("se.yaml", nil), fs.Seed("/h/.se/lock", nil)); err != nil {
		t.Fatal(err)
	}
	x := Through(doorset.IO{Files: fs, Install: "/h/.se", Home: "/h"}, Of("demo", map[string]string{"project-files" + ReadOnly: "the texts"}))
	if _, err := x.Files.Read("a.md"); err != nil {
		t.Errorf("a read that the manifest names: %v", err)
	}
	_, settings := x.Files.Read("se.yaml")
	_, installed := x.Files.Read("/h/.se/lock")
	for thing, err := range map[string]error{"project-files": x.Files.Write("a.md", nil, ""), "se-yaml": settings, "installation": installed} {
		var r *msg.Refusal
		if !errors.As(err, &r) || r.ID != errid.ModuleDoorUnnamed || !strings.Contains(r.Cause, "the module demo ") || !strings.Contains(r.Cause, thing) {
			t.Errorf("%s, which the manifest does not name: %v", thing, err)
		}
	}
}

// What an absolute path is of: the temp folder can be below the home folder, as on Windows, and a module that gets the files alone
// has the folders of its environment.
func TestWhatAPathIsOf(t *testing.T) {
	at := placeOf(doorset.IO{Env: map[string]string{"HOME": "/h", "TMPDIR": "/h/AppData/Local/Temp"}})
	for p, want := range map[string]string{"a/b.md": "project-files", "se.yaml": "se-yaml", "/h/.se/lock": "installation", "/h/.se": "installation",
		"/h/.claude/x": "home-folder", "/h/AppData/Local/Temp/se/x": "project-files", `/h/.se\bin`: "installation", "/other/x": "project-files"} {
		if got := at.thing(p); got != want {
			t.Errorf("%s is of %s, want %s", p, got, want)
		}
	}
	inHome := files{fakefiles.NewFake(filerules.Rules{Repo: "/h/work/proj"}), nil, at}
	for p, want := range map[string]string{"/h/work/proj/a.md": "project-files", "/h/work/proj/se.yaml": "se-yaml", "/h/work/other/a.md": "home-folder", "/h/.se/lock": "installation"} {
		if got := inHome.thing(p); got != want {
			t.Errorf("a project in the home folder: %s is of %s, want %s", p, got, want)
		}
	}
	heard := 0
	fs := fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h"})
	if err := fs.Seed("/h/.se/lock", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := Files("log", map[string]string{"HOME": "/h"}, fs, func(error) { heard++ }).Read("/h/.se/lock"); !Refused(err) || heard != 1 {
		t.Errorf("the log reads the installation: %v", err)
	}
}

// closer is a Git that has something to end.
type closer struct {
	vcport.VersionControl
	ended *bool
}

func (c closer) Close() error { *c.ended = true; return nil }

// Who ends a Git that he opened ends the one behind the gate.
func TestCloseReachesTheGitBehindTheGate(t *testing.T) {
	ended := false
	g := Through(doorset.IO{Repository: func(string) vcport.VersionControl { return closer{nil, &ended} }}, Of("demo", nil)).Repository("/x")
	if err := g.(io.Closer).Close(); err != nil || !ended {
		t.Errorf("%v, ended %v", err, ended)
	}
}

// Each module says of each thing what for, in one sentence with no end mark.
func TestEachThingHasItsSentence(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for thing, why := range m.IO {
			if len(strings.Fields(why)) < 2 || strings.HasSuffix(why, ".") {
				t.Errorf("%s: %s: %q", m.Element, thing, why)
			}
		}
	}
}
