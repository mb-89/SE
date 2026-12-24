package gate

import (
	"io"
	"path"
	"time"

	sio "se/internal/io"
)

// do, ask and ask2 make the call c of a door where may lets it through.
func do(may May, c Call, call func() error) error {
	if err := may(c); err != nil {
		return err
	}
	return call()
}

func ask[T any](may May, c Call, call func() (T, error)) (t T, err error) {
	err = do(may, c, func() error { t, err = call(); return err })
	return t, err
}

func ask2[T, U any](may May, c Call, call func() (T, U, error)) (t T, u U, err error) {
	err = do(may, c, func() error { t, u, err = call(); return err })
	return t, u, err
}

// get and see read the state of Git now, with no word and with one, and put changes it.
func get[T any](g git, name string, call func(vcs) (T, error)) (T, error) {
	return ask(g.may, reads(name), func() (T, error) { return call(g.v) })
}
func see[T any](g git, name string, call func(vcs, string) (T, error), a string) (T, error) {
	return ask(g.may, reads(name, a), func() (T, error) { return call(g.v, a) })
}
func (g git) put(name string, call func(vcs, string) error, a string) error {
	return do(g.may, writes(name, a), func() error { return call(g.v, a) })
}

// call gives a call of a door; reads, writes and past are those of Git: of the state now, of a change, and of the history.
func call(thing, name string, changes bool, of ...string) Call {
	return Call{Thing: thing, Name: name, Changes: changes, Of: of}
}
func reads(name string, of ...string) Call  { return call("vcs", name, false, of...) }
func writes(name string, of ...string) Call { return call("vcs", name, true, of...) }
func past(name string, of ...string) Call   { return call("history", name, false, of...) }

// git names its door and does not embed it, so a new method of the port does not compile until it asks here. A call names the method by its
// type (vcs.Tip): a door that is not there is touched only after the gate let the call through.
type (
	vcs = sio.VersionControl
	git struct {
		v   vcs
		may May
	}
)

func (g git) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	return ask(g.may, writes("Commit", paths...), func() (string, error) { return g.v.Commit(message, trailers, paths) })
}
func (g git) CommitEmpty(message string, trailers sio.Trailers) (string, error) {
	return ask(g.may, writes("CommitEmpty"), func() (string, error) { return g.v.CommitEmpty(message, trailers) })
}
func (g git) Stash() error { return do(g.may, writes("Stash"), func() error { return g.v.Stash() }) }
func (g git) Unstash() error {
	return do(g.may, writes("Unstash"), func() error { return g.v.Unstash() })
}
func (g git) Unstage(paths []string) error {
	return do(g.may, writes("Unstage", paths...), func() error { return g.v.Unstage(paths) })
}
func (g git) New(dir string) (sio.VersionControl, error) {
	v, err := ask(g.may, writes("New", dir), func() (vcs, error) { return g.v.New(dir) })
	return git{v, g.may}, err
}
func (g git) Log(ref string) ([]sio.Commit, error) {
	return ask(g.may, past("Log", ref), func() ([]sio.Commit, error) { return g.v.Log(ref) })
}
func (g git) LogSince(ref string, since time.Time) ([]sio.Commit, error) {
	return ask(g.may, past("LogSince", ref), func() ([]sio.Commit, error) { return g.v.LogSince(ref, since) })
}
func (g git) Newest(ref string, n int) ([]sio.Commit, error) {
	return ask(g.may, past("Newest", ref), func() ([]sio.Commit, error) { return g.v.Newest(ref, n) })
}
func (g git) Search(ref, line string, most int) ([]sio.Commit, error) {
	return ask(g.may, past("Search", ref, line), func() ([]sio.Commit, error) { return g.v.Search(ref, line, most) })
}

// one commit: where two states part
func (g git) Meet(a, b string) (string, error) {
	return ask(g.may, reads("Meet", a, b), func() (string, error) { return g.v.Meet(a, b) })
}
func (g git) Head(ref string) (sio.Commit, error) { return see(g, "Head", vcs.Head, ref) }
func (g git) Tip(ref string) (string, error)      { return see(g, "Tip", vcs.Tip, ref) }
func (g git) Show(ref, path string) ([]byte, error) {
	return ask(g.may, reads("Show", ref, path), func() ([]byte, error) { return g.v.Show(ref, path) })
}
func (g git) PushRemote(b string) (string, error)   { return see(g, "PushRemote", vcs.PushRemote, b) }
func (g git) Files(ref string) ([]string, error)    { return see(g, "Files", vcs.Files, ref) }
func (g git) Changed(base string) ([]string, error) { return see(g, "Changed", vcs.Changed, base) }
func (g git) Tracked(path string) (bool, error)     { return see(g, "Tracked", vcs.Tracked, path) }
func (g git) Setting(key string) (string, error)    { return see(g, "Setting", vcs.Setting, key) }
func (g git) Pulls(remote string) (map[string][]sio.Pull, error) {
	return see(g, "Pulls", vcs.Pulls, remote)
}
func (g git) RemoteTags(url string) ([]sio.Tag, error) {
	return see(g, "RemoteTags", vcs.RemoteTags, url)
}
func (g git) SameContent(a, b string) (bool, error) {
	return ask(g.may, reads("SameContent", a, b), func() (bool, error) { return g.v.SameContent(a, b) })
}
func (g git) Untracked() ([]string, error)     { return get(g, "Untracked", vcs.Untracked) }
func (g git) Staged() ([]string, error)        { return get(g, "Staged", vcs.Staged) }
func (g git) Unmerged() ([]string, error)      { return get(g, "Unmerged", vcs.Unmerged) }
func (g git) Branch() (string, error)          { return get(g, "Branch", vcs.Branch) }
func (g git) Branches() ([]string, error)      { return get(g, "Branches", vcs.Branches) }
func (g git) Tips() (map[string]string, error) { return get(g, "Tips", vcs.Tips) }
func (g git) Shallow() (bool, error)           { return get(g, "Shallow", vcs.Shallow) }
func (g git) Cut() (string, error)             { return get(g, "Cut", vcs.Cut) }
func (g git) Remotes() ([]sio.Remote, error)   { return get(g, "Remotes", vcs.Remotes) }
func (g git) Tags() ([]sio.Tag, error)         { return get(g, "Tags", vcs.Tags) }
func (g git) Uncommitted() ([]string, []string, error) {
	return ask2(g.may, reads("Uncommitted"), func() ([]string, []string, error) { return g.v.Uncommitted() })
}
func (g git) DefaultBranch() (string, string, error) {
	return ask2(g.may, reads("DefaultBranch"), func() (string, string, error) { return g.v.DefaultBranch() })
}
func (g git) Object(name string, most int) (int64, []byte, error) {
	return ask2(g.may, reads("Object", name), func() (int64, []byte, error) { return g.v.Object(name, most) })
}
func (g git) ShowRemote(url, tag, path string) ([]byte, error) {
	return ask(g.may, reads("ShowRemote", url, tag, path), func() ([]byte, error) { return g.v.ShowRemote(url, tag, path) })
}
func (g git) Joins(from, to, remote string, names sio.Names) ([]sio.Join, error) {
	return ask(g.may, past("Joins", from, to, remote), func() ([]sio.Join, error) { return g.v.Joins(from, to, remote, names) })
}
func (g git) Deepen(remote string, by int, cut []string) error {
	return do(g.may, past("Deepen", remote), func() error { return g.v.Deepen(remote, by, cut) })
}
func (g git) Carries(remote, id, far string, most int) (sio.Cargo, error) {
	return ask(g.may, past("Carries", remote), func() (sio.Cargo, error) { return g.v.Carries(remote, id, far, most) })
}
func (g git) Outgoing(remote, ref string, most int, wanted func(string) bool) ([]string, []sio.Sent, error) {
	return ask2(g.may, past("Outgoing", remote, ref), func() ([]string, []sio.Sent, error) { return g.v.Outgoing(remote, ref, most, wanted) })
}
func (g git) Lost(remote, id string, gone []string) ([]sio.Commit, error) {
	return ask(g.may, past("Lost", remote, id), func() ([]sio.Commit, error) { return g.v.Lost(remote, id, gone) })
}
func (g git) Trailed(ref, key string) ([]sio.Commit, []string, error) {
	return ask2(g.may, past("Trailed", ref, key), func() ([]sio.Commit, []string, error) { return g.v.Trailed(ref, key) })
}
func (g git) Unpushed(base, branch string) ([]string, error) {
	return ask(g.may, past("Unpushed", base, branch), func() ([]string, error) { return g.v.Unpushed(base, branch) })
}
func (g git) Merge(ref, message string, trailers sio.Trailers) (string, []string, error) {
	return ask2(g.may, writes("Merge", ref), func() (string, []string, error) { return g.v.Merge(ref, message, trailers) })
}
func (g git) Checkout(ref string) error       { return g.put("Checkout", vcs.Checkout, ref) }
func (g git) CheckoutNew(branch string) error { return g.put("CheckoutNew", vcs.CheckoutNew, branch) }
func (g git) BranchDelete(name string) error  { return g.put("BranchDelete", vcs.BranchDelete, name) }
func (g git) Init(branch string) error        { return g.put("Init", vcs.Init, branch) }
func (g git) FastForward(branch, id string) error {
	return do(g.may, writes("FastForward", branch, id), func() error { return g.v.FastForward(branch, id) })
}
func (g git) Fetch(remote, branch string) error {
	return do(g.may, writes("Fetch", remote, branch), func() error { return g.v.Fetch(remote, branch) })
}
func (g git) Push(remote, ref string) error {
	return do(g.may, writes("Push", remote, ref), func() error { return g.v.Push(remote, ref) })
}
func (g git) AddRemote(name, url string) error {
	return do(g.may, writes("AddRemote", name, url), func() error { return g.v.AddRemote(name, url) })
}
func (g git) PushWithLease(remote, branch, expect string) error {
	return do(g.may, writes("PushWithLease", remote, branch, expect), func() error { return g.v.PushWithLease(remote, branch, expect) })
}
func (g git) Tag(name, message string) error {
	return do(g.may, writes("Tag", name), func() error { return g.v.Tag(name, message) })
}
func (g git) SetConfig(key, value string) error {
	return do(g.may, writes("SetConfig", key), func() error { return g.v.SetConfig(key, value) })
}
func (g git) SetHooks(script string, names ...string) (map[string]string, error) {
	return ask(g.may, writes("SetHooks"), func() (map[string]string, error) { return g.v.SetHooks(script, names...) })
}

// Behind gives the door behind the gate, for an ability that only the real one has (behind.As).
func (g git) Behind() (any, May)    { return g.v, g.may }
func (g system) Behind() (any, May) { return g.OS, g.may }

// Close ends the Git behind, where it has something to end.
func (g git) Close() error {
	if c, ok := g.v.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

type files struct {
	sio.Files
	may May
	at  place
}

// thing gives the outside thing of the path p. A project mostly lies in the home folder, so an absolute path of the project is
// told first; a door that stands on the home folder itself has no project. It asks the disk only where the answer can differ.
func (g files) thing(p string) string {
	if at := g.at.thing(p); at != home && (at != project || path.Base(p) != sio.ProjectFile) || !path.IsAbs(p) && !sio.Drive(p) {
		return at
	}
	if _, err := g.Files.Rel(g.at.home); g.at.home == "" || err != nil {
		if in, err := g.Files.Rel(p); err == nil {
			p = in
		}
	}
	return g.at.thing(p)
}
func (g files) reads(name, p string) Call  { return call(g.thing(p), name, false, p) }
func (g files) writes(name, p string) Call { return call(g.thing(p), name, true, p) }

func (g files) Read(p string) ([]byte, error) {
	return ask(g.may, g.reads("Read", p), func() ([]byte, error) { return g.Files.Read(p) })
}
func (g files) List(p string) ([]string, error) {
	return ask(g.may, g.reads("List", p), func() ([]string, error) { return g.Files.List(p) })
}
func (g files) Look(p string, most int) (int64, []byte, error) {
	return ask2(g.may, g.reads("Look", p), func() (int64, []byte, error) { return g.Files.Look(p, most) })
}
func (g files) Stamp(p string) (string, error) {
	return ask(g.may, g.reads("Stamp", p), func() (string, error) { return g.Files.Stamp(p) })
}
func (g files) Write(p string, data []byte, by string) error {
	return do(g.may, g.writes("Write", p), func() error { return g.Files.Write(p, data, by) })
}
func (g files) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	return do(g.may, g.writes("Update", p), func() error { return g.Files.Update(p, by, change) })
}
func (g files) Append(p, line, by string) error {
	return do(g.may, g.writes("Append", p), func() error { return g.Files.Append(p, line, by) })
}
func (g files) Head(p, first, by string) (string, error) {
	return ask(g.may, g.writes("Head", p), func() (string, error) { return g.Files.Head(p, first, by) })
}
func (g files) Remove(p, by string) error {
	return do(g.may, g.writes("Remove", p), func() error { return g.Files.Remove(p, by) })
}
func (g files) RemoveAll(dir, by string) error {
	return do(g.may, g.writes("RemoveAll", dir), func() error { return g.Files.RemoveAll(dir, by) })
}

// In gives the folder behind the same gate.
func (g files) In(dir string) (sio.Files, error) {
	f, err := g.Files.In(dir)
	return files{f, g.may, g.at}, err
}

// system is the operating system: the calls that change the machine or read its packages.
type system struct {
	sio.OS
	may May
}

func (g system) Mode(path string, mode uint32) error {
	return do(g.may, call(installation, "Mode", true), func() error { return g.OS.Mode(path, mode) })
}
func (g system) Install(pkg string) error {
	return do(g.may, call(installation, "Install", true), func() error { return g.OS.Install(pkg) })
}
func (g system) Remove(pkg string) error {
	return do(g.may, call(installation, "Remove of a package", true), func() error { return g.OS.Remove(pkg) })
}
func (g system) Packages() (map[string]string, error) {
	return ask(g.may, call(installation, "Packages", false), func() (map[string]string, error) { return g.OS.Packages() })
}

// programs is the door of the programs.
type programs struct {
	sio.Programs
	may May
}

func (g programs) Run(name string, args []string, stdin string) (sio.Result, error) {
	return ask(g.may, call(program(name), "Run of "+name, true), func() (sio.Result, error) { return g.Programs.Run(name, args, stdin) })
}
func (g programs) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	return ask(g.may, call(program(name), "Run of "+name, true), func() (sio.Result, error) { return g.Programs.Sealed(name, args, stdin) })
}
func (g programs) Interactive(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return ask(g.may, call(program(name), "Run of "+name, true), func() (int, error) { return g.Programs.Interactive(name, args, stdin, stdout, stderr) })
}
func (g programs) Script(file string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return ask(g.may, call("programs", "Script", true), func() (int, error) { return g.Programs.Script(file, args, stdin, stdout, stderr) })
}

// chats is the harness: the texts of the chats of the person, which it keeps outside the project.
type chats struct {
	sio.Harness
	may May
}

func (g chats) Transcript(chat string) ([]string, error) {
	return ask(g.may, call("harness", "Transcript", false), func() ([]string, error) { return g.Harness.Transcript(chat) })
}
func (g chats) Transcripts(since time.Time, at string) (map[string][]string, error) {
	return ask(g.may, call("harness", "Transcripts", false), func() (map[string][]string, error) { return g.Harness.Transcripts(since, at) })
}
func (g chats) Export(env map[string]string) (string, error) {
	return ask(g.may, call("harness", "Export", false), func() (string, error) { return g.Harness.Export(env) })
}

// forge is the code host, which is on the network.
type forge struct {
	sio.Asker
	may May
}

func (g forge) Open(repo string) error {
	return do(g.may, call("forge", "Open", false), func() error { return g.Asker.Open(repo) })
}
func (g forge) Issue(repo string, number int) (sio.AskedIssue, error) {
	return ask(g.may, call("forge", "Issue", false), func() (sio.AskedIssue, error) { return g.Asker.Issue(repo, number) })
}
