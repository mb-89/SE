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

// reads, writes and past are calls of Git: of the state now, of a change, and of the history.
func reads(name string, of ...string) Call  { return Call{"vcs", name, false, of} }
func writes(name string, of ...string) Call { return Call{"vcs", name, true, of} }
func past(name string, of ...string) Call   { return Call{"history", name, false, of} }

// one, two and change make a call of Git that takes one text or two: change is a call that gives nothing back.
func one[T any](g git, kind func(string, ...string) Call, name string, call func(string) (T, error), a string) (T, error) {
	return ask(g.may, kind(name, a), func() (T, error) { return call(a) })
}

func two[T any](g git, kind func(string, ...string) Call, name string, call func(a, b string) (T, error), a, b string) (T, error) {
	return ask(g.may, kind(name, a, b), func() (T, error) { return call(a, b) })
}

func change(g git, name string, call func(a, b string) error, a, b string) error {
	return do(g.may, writes(name, a, b), func() error { return call(a, b) })
}

// git names its door, and does not embed it: a new method of the port has no way past the gate.
type git struct {
	v   sio.VersionControl
	may May
}

func (g git) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	return ask(g.may, writes("Commit", paths...), func() (string, error) { return g.v.Commit(message, trailers, paths) })
}
func (g git) CommitEmpty(message string, trailers sio.Trailers) (string, error) {
	return ask(g.may, writes("CommitEmpty"), func() (string, error) { return g.v.CommitEmpty(message, trailers) })
}
func (g git) Stash() error   { return do(g.may, writes("Stash"), g.v.Stash) }
func (g git) Unstash() error { return do(g.may, writes("Unstash"), g.v.Unstash) }
func (g git) Unstage(paths []string) error {
	return do(g.may, writes("Unstage", paths...), func() error { return g.v.Unstage(paths) })
}
func (g git) New(dir string) (sio.VersionControl, error) {
	v, err := ask(g.may, writes("New", dir), func() (sio.VersionControl, error) { return g.v.New(dir) })
	return git{v, g.may}, err
}
func (g git) Log(ref string) ([]sio.Commit, error) { return one(g, past, "Log", g.v.Log, ref) }
func (g git) LogSince(ref string, since time.Time) ([]sio.Commit, error) {
	return ask(g.may, past("LogSince", ref), func() ([]sio.Commit, error) { return g.v.LogSince(ref, since) })
}
func (g git) Newest(ref string, n int) ([]sio.Commit, error) {
	return ask(g.may, past("Newest", ref), func() ([]sio.Commit, error) { return g.v.Newest(ref, n) })
}
func (g git) Search(ref string, line string, most int) ([]sio.Commit, error) {
	return ask(g.may, past("Search", ref, line), func() ([]sio.Commit, error) { return g.v.Search(ref, line, most) })
}

// one commit: where two states part
func (g git) Meet(a, b string) (string, error)    { return two(g, reads, "Meet", g.v.Meet, a, b) }
func (g git) Head(ref string) (sio.Commit, error) { return one(g, reads, "Head", g.v.Head, ref) }
func (g git) Tip(ref string) (string, error)      { return one(g, reads, "Tip", g.v.Tip, ref) }
func (g git) Joins(from, to, remote string, names sio.Names) ([]sio.Join, error) {
	return ask(g.may, past("Joins", from, to, remote), func() ([]sio.Join, error) { return g.v.Joins(from, to, remote, names) })
}
func (g git) Deepen(remote string, by int, cut []string) error {
	return do(g.may, past("Deepen", remote), func() error { return g.v.Deepen(remote, by, cut) })
}
func (g git) Carries(remote, id, far string, most int) (sio.Cargo, error) {
	return ask(g.may, past("Carries", remote), func() (sio.Cargo, error) { return g.v.Carries(remote, id, far, most) })
}
func (g git) Outgoing(remote string, ref string, most int, wanted func(string) bool) ([]string, []sio.Sent, error) {
	return ask2(g.may, past("Outgoing", remote, ref), func() ([]string, []sio.Sent, error) { return g.v.Outgoing(remote, ref, most, wanted) })
}
func (g git) Trailed(ref string, key string) ([]sio.Commit, []string, error) {
	return ask2(g.may, past("Trailed", ref, key), func() ([]sio.Commit, []string, error) { return g.v.Trailed(ref, key) })
}
func (g git) Show(ref, path string) ([]byte, error) {
	return two(g, reads, "Show", g.v.Show, ref, path)
}
func (g git) PushRemote(b string) (string, error) {
	return one(g, reads, "PushRemote", g.v.PushRemote, b)
}
func (g git) Object(name string, most int) (int64, []byte, error) {
	return ask2(g.may, reads("Object", name), func() (int64, []byte, error) { return g.v.Object(name, most) })
}
func (g git) Files(ref string) ([]string, error) { return one(g, reads, "Files", g.v.Files, ref) }
func (g git) Changed(base string) ([]string, error) {
	return one(g, reads, "Changed", g.v.Changed, base)
}
func (g git) Untracked() ([]string, error) { return ask(g.may, reads("Untracked"), g.v.Untracked) }
func (g git) Staged() ([]string, error)    { return ask(g.may, reads("Staged"), g.v.Staged) }
func (g git) Unmerged() ([]string, error)  { return ask(g.may, reads("Unmerged"), g.v.Unmerged) }
func (g git) Uncommitted() ([]string, []string, error) {
	return ask2(g.may, reads("Uncommitted"), g.v.Uncommitted)
}
func (g git) Unpushed(base, branch string) ([]string, error) {
	return two(g, past, "Unpushed", g.v.Unpushed, base, branch)
}
func (g git) Branch() (string, error)          { return ask(g.may, reads("Branch"), g.v.Branch) }
func (g git) Branches() ([]string, error)      { return ask(g.may, reads("Branches"), g.v.Branches) }
func (g git) Tips() (map[string]string, error) { return ask(g.may, reads("Tips"), g.v.Tips) }
func (g git) DefaultBranch() (string, string, error) {
	return ask2(g.may, reads("DefaultBranch"), g.v.DefaultBranch)
}
func (g git) Shallow() (bool, error) { return ask(g.may, reads("Shallow"), g.v.Shallow) }
func (g git) Cut() (string, error)   { return ask(g.may, reads("Cut"), g.v.Cut) }
func (g git) Checkout(ref string) error {
	return do(g.may, writes("Checkout", ref), func() error { return g.v.Checkout(ref) })
}
func (g git) CheckoutNew(branch string) error {
	return do(g.may, writes("CheckoutNew", branch), func() error { return g.v.CheckoutNew(branch) })
}
func (g git) BranchDelete(name string) error {
	return do(g.may, writes("BranchDelete", name), func() error { return g.v.BranchDelete(name) })
}
func (g git) Merge(ref string, message string, trailers sio.Trailers) (string, []string, error) {
	return ask2(g.may, writes("Merge", ref), func() (string, []string, error) { return g.v.Merge(ref, message, trailers) })
}

func (g git) SameContent(base, branch string) (bool, error) {
	return two(g, reads, "SameContent", g.v.SameContent, base, branch)
}
func (g git) FastForward(branch, id string) error {
	return change(g, "FastForward", g.v.FastForward, branch, id)
}
func (g git) Remotes() ([]sio.Remote, error)    { return ask(g.may, reads("Remotes"), g.v.Remotes) }
func (g git) Fetch(remote, branch string) error { return change(g, "Fetch", g.v.Fetch, remote, branch) }
func (g git) Push(remote, ref string) error     { return change(g, "Push", g.v.Push, remote, ref) }
func (g git) PushWithLease(remote string, branch string, expect string) error {
	return do(g.may, writes("PushWithLease", remote, branch, expect), func() error { return g.v.PushWithLease(remote, branch, expect) })
}
func (g git) Tags() ([]sio.Tag, error) { return ask(g.may, reads("Tags"), g.v.Tags) }
func (g git) Tag(name string, message string) error {
	return do(g.may, writes("Tag", name), func() error { return g.v.Tag(name, message) })
}
func (g git) RemoteTags(url string) ([]sio.Tag, error) {
	return one(g, reads, "RemoteTags", g.v.RemoteTags, url)
}
func (g git) ShowRemote(url string, tag string, path string) ([]byte, error) {
	return ask(g.may, reads("ShowRemote", url, tag, path), func() ([]byte, error) { return g.v.ShowRemote(url, tag, path) })
}
func (g git) Tracked(path string) (bool, error) { return one(g, reads, "Tracked", g.v.Tracked, path) }
func (g git) Init(branch string) error {
	return do(g.may, writes("Init", branch), func() error { return g.v.Init(branch) })
}
func (g git) SetHooks(script string, names ...string) (map[string]string, error) {
	return ask(g.may, writes("SetHooks"), func() (map[string]string, error) { return g.v.SetHooks(script, names...) })
}
func (g git) Setting(key string) (string, error) { return one(g, reads, "Setting", g.v.Setting, key) }
func (g git) SetConfig(key, value string) error {
	return do(g.may, writes("SetConfig", key), func() error { return g.v.SetConfig(key, value) })
}
func (g git) AddRemote(name, url string) error {
	return change(g, "AddRemote", g.v.AddRemote, name, url)
}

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
func (g files) Read(p string) ([]byte, error) {
	return ask(g.may, Call{g.thing(p), "Read", false, []string{p}}, func() ([]byte, error) { return g.Files.Read(p) })
}
func (g files) Write(p string, data []byte, by string) error {
	return do(g.may, Call{g.thing(p), "Write", true, []string{p}}, func() error { return g.Files.Write(p, data, by) })
}
func (g files) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	return do(g.may, Call{g.thing(p), "Update", true, []string{p}}, func() error { return g.Files.Update(p, by, change) })
}
func (g files) Append(p string, line string, by string) error {
	return do(g.may, Call{g.thing(p), "Append", true, []string{p}}, func() error { return g.Files.Append(p, line, by) })
}
func (g files) Head(p string, first string, by string) (string, error) {
	return ask(g.may, Call{g.thing(p), "Head", true, []string{p}}, func() (string, error) { return g.Files.Head(p, first, by) })
}
func (g files) List(p string) ([]string, error) {
	return ask(g.may, Call{g.thing(p), "List", false, []string{p}}, func() ([]string, error) { return g.Files.List(p) })
}
func (g files) Remove(p string, by string) error {
	return do(g.may, Call{g.thing(p), "Remove", true, []string{p}}, func() error { return g.Files.Remove(p, by) })
}
func (g files) Look(p string, most int) (int64, []byte, error) {
	return ask2(g.may, Call{g.thing(p), "Look", false, []string{p}}, func() (int64, []byte, error) { return g.Files.Look(p, most) })
}
func (g files) RemoveAll(dir, by string) error {
	return do(g.may, Call{g.thing(dir), "RemoveAll", true, []string{dir}}, func() error { return g.Files.RemoveAll(dir, by) })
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
	return do(g.may, Call{installation, "Mode", true, nil}, func() error { return g.OS.Mode(path, mode) })
}
func (g system) Install(pkg string) error {
	return do(g.may, Call{installation, "Install", true, nil}, func() error { return g.OS.Install(pkg) })
}
func (g system) Remove(pkg string) error {
	return do(g.may, Call{installation, "Remove of a package", true, nil}, func() error { return g.OS.Remove(pkg) })
}
func (g system) Packages() (map[string]string, error) {
	return ask(g.may, Call{installation, "Packages", false, nil}, g.OS.Packages)
}

// programs is the door of the programs.
type programs struct {
	sio.Programs
	may May
}

func (g programs) Run(name string, args []string, stdin string) (sio.Result, error) {
	return ask(g.may, Call{program(name), "Run of " + name, true, nil}, func() (sio.Result, error) { return g.Programs.Run(name, args, stdin) })
}
func (g programs) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	return ask(g.may, Call{program(name), "Run of " + name, true, nil}, func() (sio.Result, error) { return g.Programs.Sealed(name, args, stdin) })
}
func (g programs) Interactive(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return ask(g.may, Call{program(name), "Run of " + name, true, nil}, func() (int, error) { return g.Programs.Interactive(name, args, stdin, stdout, stderr) })
}
func (g programs) Script(file string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return ask(g.may, Call{"programs", "Script", true, nil}, func() (int, error) { return g.Programs.Script(file, args, stdin, stdout, stderr) })
}

// chats is the harness: the texts of the chats of the person, which it keeps outside the project.
type chats struct {
	sio.Harness
	may May
}

func (g chats) Transcript(chat string) ([]string, error) {
	return ask(g.may, Call{"harness", "Transcript", false, nil}, func() ([]string, error) { return g.Harness.Transcript(chat) })
}
func (g chats) Transcripts(since time.Time, at string) (map[string][]string, error) {
	return ask(g.may, Call{"harness", "Transcripts", false, nil}, func() (map[string][]string, error) { return g.Harness.Transcripts(since, at) })
}
func (g chats) Export(env map[string]string) (string, error) {
	return ask(g.may, Call{"harness", "Export", false, nil}, func() (string, error) { return g.Harness.Export(env) })
}

// forge is the code host, which is on the network.
type forge struct {
	sio.Asker
	may May
}

func (g forge) Open(repo string) error {
	return do(g.may, Call{"forge", "Open", false, nil}, func() error { return g.Asker.Open(repo) })
}
func (g forge) Issue(repo string, number int) (sio.AskedIssue, error) {
	return ask(g.may, Call{"forge", "Issue", false, nil}, func() (sio.AskedIssue, error) { return g.Asker.Issue(repo, number) })
}
