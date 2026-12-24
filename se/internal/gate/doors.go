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

// ask1, askPair, do1 and doPair make a call that takes just what it is of: one text, or two.
func ask1[T any](may May, c Call, call func(string) (T, error)) (T, error) {
	return ask(may, c, func() (T, error) { return call(c.Of[0]) })
}

func askPair[T any](may May, c Call, call func(a, b string) (T, error)) (T, error) {
	return ask(may, c, func() (T, error) { return call(c.Of[0], c.Of[1]) })
}

func do1(may May, c Call, call func(string) error) error {
	return do(may, c, func() error { return call(c.Of[0]) })
}

func doPair(may May, c Call, call func(a, b string) error) error {
	return do(may, c, func() error { return call(c.Of[0], c.Of[1]) })
}

// looks and changes are calls for the outside thing; reads, writes and past are those of Git: of the state now, of a change, and of the history.
func looks(thing, name string, of ...string) Call { return Call{Thing: thing, Name: name, Of: of} }
func changes(thing, name string, of ...string) Call {
	return Call{Thing: thing, Name: name, Changes: true, Of: of}
}
func reads(name string, of ...string) Call  { return looks("vcs", name, of...) }
func writes(name string, of ...string) Call { return changes("vcs", name, of...) }
func past(name string, of ...string) Call   { return looks("history", name, of...) }

// VC is the door of Git.
type VC = sio.VersionControl

// git embeds its gate, as system does: behind.As then finds the real door.
type git struct {
	VC
	May
}

func (g git) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	return ask(g.May, writes("Commit", paths...), func() (string, error) { return g.VC.Commit(message, trailers, paths) })
}
func (g git) CommitEmpty(message string, trailers sio.Trailers) (string, error) {
	return ask(g.May, writes("CommitEmpty"), func() (string, error) { return g.VC.CommitEmpty(message, trailers) })
}
func (g git) Stash() error   { return do(g.May, writes("Stash"), g.VC.Stash) }
func (g git) Unstash() error { return do(g.May, writes("Unstash"), g.VC.Unstash) }
func (g git) Unstage(paths []string) error {
	return do(g.May, writes("Unstage", paths...), func() error { return g.VC.Unstage(paths) })
}
func (g git) New(dir string) (sio.VersionControl, error) {
	v, err := ask(g.May, writes("New", dir), func() (sio.VersionControl, error) { return g.VC.New(dir) })
	return git{v, g.May}, err
}
func (g git) Log(ref string) ([]sio.Commit, error) { return ask1(g.May, past("Log", ref), g.VC.Log) }
func (g git) LogSince(ref string, since time.Time) ([]sio.Commit, error) {
	return ask(g.May, past("LogSince", ref), func() ([]sio.Commit, error) { return g.VC.LogSince(ref, since) })
}
func (g git) Newest(ref string, n int) ([]sio.Commit, error) {
	return ask(g.May, past("Newest", ref), func() ([]sio.Commit, error) { return g.VC.Newest(ref, n) })
}
func (g git) Search(ref string, line string, most int) ([]sio.Commit, error) {
	return ask(g.May, past("Search", ref, line), func() ([]sio.Commit, error) { return g.VC.Search(ref, line, most) })
}

// one commit: where two states part
func (g git) Meet(a, b string) (string, error)    { return askPair(g.May, reads("Meet", a, b), g.VC.Meet) }
func (g git) Head(ref string) (sio.Commit, error) { return ask1(g.May, reads("Head", ref), g.VC.Head) }
func (g git) Tip(ref string) (string, error)      { return ask1(g.May, reads("Tip", ref), g.VC.Tip) }
func (g git) Joins(from, to, remote string, names sio.Names) ([]sio.Join, error) {
	return ask(g.May, past("Joins", from, to, remote), func() ([]sio.Join, error) { return g.VC.Joins(from, to, remote, names) })
}
func (g git) Deepen(remote string, by int, cut []string) error {
	return do(g.May, past("Deepen", remote), func() error { return g.VC.Deepen(remote, by, cut) })
}
func (g git) Carries(remote, id, far string, most int) (sio.Cargo, error) {
	return ask(g.May, past("Carries", remote), func() (sio.Cargo, error) { return g.VC.Carries(remote, id, far, most) })
}
func (g git) Outgoing(remote string, ref string, most int, wanted func(string) bool) ([]string, []sio.Sent, error) {
	return ask2(g.May, past("Outgoing", remote, ref), func() ([]string, []sio.Sent, error) { return g.VC.Outgoing(remote, ref, most, wanted) })
}
func (g git) Trailed(ref, key string) ([]sio.Commit, []string, error) {
	return ask2(g.May, past("Trailed", ref, key), func() ([]sio.Commit, []string, error) { return g.VC.Trailed(ref, key) })
}
func (g git) Show(ref, path string) ([]byte, error) {
	return askPair(g.May, reads("Show", ref, path), g.VC.Show)
}
func (g git) PushRemote(b string) (string, error) {
	return ask1(g.May, reads("PushRemote", b), g.VC.PushRemote)
}
func (g git) Object(name string, most int) (int64, []byte, error) {
	return ask2(g.May, reads("Object", name), func() (int64, []byte, error) { return g.VC.Object(name, most) })
}
func (g git) Files(ref string) ([]string, error) { return ask1(g.May, reads("Files", ref), g.VC.Files) }
func (g git) Changed(base string) ([]string, error) {
	return ask1(g.May, reads("Changed", base), g.VC.Changed)
}
func (g git) Untracked() ([]string, error) {
	return ask(g.May, reads("Untracked"), g.VC.Untracked)
}
func (g git) Staged() ([]string, error) { return ask(g.May, reads("Staged"), g.VC.Staged) }
func (g git) Unmerged() ([]string, error) {
	return ask(g.May, reads("Unmerged"), g.VC.Unmerged)
}
func (g git) Uncommitted() ([]string, []string, error) {
	return ask2(g.May, reads("Uncommitted"), g.VC.Uncommitted)
}
func (g git) Unpushed(base, branch string) ([]string, error) {
	return askPair(g.May, past("Unpushed", base, branch), g.VC.Unpushed)
}
func (g git) Branch() (string, error) { return ask(g.May, reads("Branch"), g.VC.Branch) }
func (g git) Branches() ([]string, error) {
	return ask(g.May, reads("Branches"), g.VC.Branches)
}
func (g git) Tips() (map[string]string, error) {
	return ask(g.May, reads("Tips"), g.VC.Tips)
}
func (g git) DefaultBranch() (string, string, error) {
	return ask2(g.May, reads("DefaultBranch"), g.VC.DefaultBranch)
}
func (g git) Shallow() (bool, error)    { return ask(g.May, reads("Shallow"), g.VC.Shallow) }
func (g git) Cut() (string, error)      { return ask(g.May, reads("Cut"), g.VC.Cut) }
func (g git) Checkout(ref string) error { return do1(g.May, writes("Checkout", ref), g.VC.Checkout) }
func (g git) CheckoutNew(branch string) error {
	return do1(g.May, writes("CheckoutNew", branch), g.VC.CheckoutNew)
}
func (g git) BranchDelete(name string) error {
	return do1(g.May, writes("BranchDelete", name), g.VC.BranchDelete)
}
func (g git) Merge(ref string, message string, trailers sio.Trailers) (string, []string, error) {
	return ask2(g.May, writes("Merge", ref), func() (string, []string, error) { return g.VC.Merge(ref, message, trailers) })
}

func (g git) SameContent(base, branch string) (bool, error) {
	return askPair(g.May, reads("SameContent", base, branch), g.VC.SameContent)
}
func (g git) FastForward(branch, id string) error {
	return doPair(g.May, writes("FastForward", branch, id), g.VC.FastForward)
}
func (g git) Remotes() ([]sio.Remote, error) {
	return ask(g.May, reads("Remotes"), g.VC.Remotes)
}
func (g git) Fetch(remote, branch string) error {
	return doPair(g.May, writes("Fetch", remote, branch), g.VC.Fetch)
}
func (g git) Push(remote, ref string) error {
	return doPair(g.May, writes("Push", remote, ref), g.VC.Push)
}
func (g git) PushWithLease(remote string, branch string, expect string) error {
	return do(g.May, writes("PushWithLease", remote, branch, expect), func() error { return g.VC.PushWithLease(remote, branch, expect) })
}
func (g git) Tags() ([]sio.Tag, error) { return ask(g.May, reads("Tags"), g.VC.Tags) }
func (g git) Tag(name, message string) error {
	return do(g.May, writes("Tag", name), func() error { return g.VC.Tag(name, message) })
}
func (g git) RemoteTags(url string) ([]sio.Tag, error) {
	return ask1(g.May, reads("RemoteTags", url), g.VC.RemoteTags)
}
func (g git) ShowRemote(url string, tag string, path string) ([]byte, error) {
	return ask(g.May, reads("ShowRemote", url, tag, path), func() ([]byte, error) { return g.VC.ShowRemote(url, tag, path) })
}
func (g git) Tracked(path string) (bool, error) {
	return ask1(g.May, reads("Tracked", path), g.VC.Tracked)
}
func (g git) Init(branch string) error { return do1(g.May, writes("Init", branch), g.VC.Init) }
func (g git) SetHooks(script string, names ...string) (map[string]string, error) {
	return ask(g.May, writes("SetHooks"), func() (map[string]string, error) { return g.VC.SetHooks(script, names...) })
}
func (g git) Setting(key string) (string, error) {
	return ask1(g.May, reads("Setting", key), g.VC.Setting)
}
func (g git) SetConfig(key, value string) error {
	return do(g.May, writes("SetConfig", key), func() error { return g.VC.SetConfig(key, value) })
}
func (g git) AddRemote(name, url string) error {
	return doPair(g.May, writes("AddRemote", name, url), g.VC.AddRemote)
}

// Close ends the Git behind, where it has something to end.
func (g git) Close() error {
	if c, ok := g.VC.(io.Closer); ok {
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
func (g files) Read(p string) ([]byte, error) {
	return ask(g.may, looks(g.thing(p), "Read", p), func() ([]byte, error) { return g.Files.Read(p) })
}
func (g files) Write(p string, data []byte, by string) error {
	return do(g.may, changes(g.thing(p), "Write", p), func() error { return g.Files.Write(p, data, by) })
}
func (g files) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	return do(g.may, changes(g.thing(p), "Update", p), func() error { return g.Files.Update(p, by, change) })
}
func (g files) Append(p string, line string, by string) error {
	return do(g.may, changes(g.thing(p), "Append", p), func() error { return g.Files.Append(p, line, by) })
}
func (g files) Head(p string, first string, by string) (string, error) {
	return ask(g.may, changes(g.thing(p), "Head", p), func() (string, error) { return g.Files.Head(p, first, by) })
}
func (g files) List(p string) ([]string, error) {
	return ask(g.may, looks(g.thing(p), "List", p), func() ([]string, error) { return g.Files.List(p) })
}
func (g files) Remove(p, by string) error {
	return do(g.may, changes(g.thing(p), "Remove", p), func() error { return g.Files.Remove(p, by) })
}
func (g files) Look(p string, most int) (int64, []byte, error) {
	return ask2(g.may, looks(g.thing(p), "Look", p), func() (int64, []byte, error) { return g.Files.Look(p, most) })
}
func (g files) RemoveAll(dir, by string) error {
	return do(g.may, changes(g.thing(dir), "RemoveAll", dir), func() error { return g.Files.RemoveAll(dir, by) })
}

// In gives the folder behind the same gate.
func (g files) In(dir string) (sio.Files, error) {
	f, err := g.Files.In(dir)
	return files{f, g.may, g.at}, err
}

// system is the operating system: the calls that change the machine or read its packages.
type system struct {
	sio.OS
	May
}

func (g system) Mode(path string, mode uint32) error {
	return do(g.May, changes(installation, "Mode"), func() error { return g.OS.Mode(path, mode) })
}
func (g system) Install(pkg string) error {
	return do(g.May, changes(installation, "Install"), func() error { return g.OS.Install(pkg) })
}
func (g system) Remove(pkg string) error {
	return do(g.May, changes(installation, "Remove of a package"), func() error { return g.OS.Remove(pkg) })
}
func (g system) Packages() (map[string]string, error) {
	return ask(g.May, looks(installation, "Packages"), g.OS.Packages)
}

// programs is the door of the programs.
type programs struct {
	sio.Programs
	may May
}

func (g programs) Run(name string, args []string, stdin string) (sio.Result, error) {
	return ask(g.may, changes(program(name), "Run of "+name), func() (sio.Result, error) { return g.Programs.Run(name, args, stdin) })
}
func (g programs) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	return ask(g.may, changes(program(name), "Run of "+name), func() (sio.Result, error) { return g.Programs.Sealed(name, args, stdin) })
}
func (g programs) Interactive(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return ask(g.may, changes(program(name), "Run of "+name), func() (int, error) { return g.Programs.Interactive(name, args, stdin, stdout, stderr) })
}
func (g programs) Script(file string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return ask(g.may, changes("programs", "Script"), func() (int, error) { return g.Programs.Script(file, args, stdin, stdout, stderr) })
}

// chats is the harness: the texts of the chats of the person, which it keeps outside the project.
type chats struct {
	sio.Harness
	may May
}

func (g chats) Transcript(chat string) ([]string, error) {
	return ask(g.may, looks("harness", "Transcript"), func() ([]string, error) { return g.Harness.Transcript(chat) })
}
func (g chats) Transcripts(since time.Time, at string) (map[string][]string, error) {
	return ask(g.may, looks("harness", "Transcripts"), func() (map[string][]string, error) { return g.Harness.Transcripts(since, at) })
}
func (g chats) Export(env map[string]string) (string, error) {
	return ask(g.may, looks("harness", "Export"), func() (string, error) { return g.Harness.Export(env) })
}

// forge is the code host, which is on the network.
type forge struct {
	sio.Asker
	may May
}

func (g forge) Open(repo string) error {
	return do(g.may, looks("forge", "Open"), func() error { return g.Asker.Open(repo) })
}
func (g forge) Issue(repo string, number int) (sio.AskedIssue, error) {
	return ask(g.may, looks("forge", "Issue"), func() (sio.AskedIssue, error) { return g.Asker.Issue(repo, number) })
}
