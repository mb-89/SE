package gate

import (
	"io"
	"time"

	sio "se/internal/io"
)

type git struct {
	sio.VersionControl
	may May
}

func (g git) Commit(message string, trailers sio.Trailers, paths []string) (r0 string, err error) {
	if err = g.may(Call{"vcs", "Commit", true}); err != nil {
		return
	}
	return g.VersionControl.Commit(message, trailers, paths)
}

func (g git) CommitEmpty(message string, trailers sio.Trailers) (r0 string, err error) {
	if err = g.may(Call{"vcs", "CommitEmpty", true}); err != nil {
		return
	}
	return g.VersionControl.CommitEmpty(message, trailers)
}

func (g git) Stash() (err error) {
	if err = g.may(Call{"vcs", "Stash", true}); err != nil {
		return
	}
	return g.VersionControl.Stash()
}

func (g git) Unstash() (err error) {
	if err = g.may(Call{"vcs", "Unstash", true}); err != nil {
		return
	}
	return g.VersionControl.Unstash()
}

func (g git) New(dir string) (r0 sio.VersionControl, err error) {
	if err = g.may(Call{"vcs", "New", true}); err != nil {
		return
	}
	v, err := g.VersionControl.New(dir)
	return git{v, g.may}, err
}

func (g git) Log(ref string) (r0 []sio.Commit, err error) {
	if err = g.may(Call{"history", "Log", false}); err != nil {
		return
	}
	return g.VersionControl.Log(ref)
}

func (g git) LogSince(ref string, since time.Time) (r0 []sio.Commit, err error) {
	if err = g.may(Call{"history", "LogSince", false}); err != nil {
		return
	}
	return g.VersionControl.LogSince(ref, since)
}

func (g git) Newest(ref string, n int) (r0 []sio.Commit, err error) {
	if err = g.may(Call{"history", "Newest", false}); err != nil {
		return
	}
	return g.VersionControl.Newest(ref, n)
}

func (g git) Upstream(b string) (r0 string, r1 string, err error) {
	if err = g.may(Call{"vcs", "Upstream", false}); err != nil {
		return
	}
	return g.VersionControl.Upstream(b)
}

func (g git) Search(ref string, line string, most int) (r0 []sio.Commit, err error) {
	if err = g.may(Call{"history", "Search", false}); err != nil {
		return
	}
	return g.VersionControl.Search(ref, line, most)
}

func (g git) Meet(a string, b string) (r0 string, err error) { // one commit: where two states part
	if err = g.may(Call{"vcs", "Meet", false}); err != nil {
		return
	}
	return g.VersionControl.Meet(a, b)
}

func (g git) Head(ref string) (r0 sio.Commit, err error) {
	if err = g.may(Call{"vcs", "Head", false}); err != nil {
		return
	}
	return g.VersionControl.Head(ref)
}

func (g git) Tip(ref string) (r0 string, err error) {
	if err = g.may(Call{"vcs", "Tip", false}); err != nil {
		return
	}
	return g.VersionControl.Tip(ref)
}

func (g git) RemoteTips(remote string) (r0 map[string]string, err error) {
	if err = g.may(Call{"vcs", "RemoteTips", false}); err != nil {
		return
	}
	return g.VersionControl.RemoteTips(remote)
}

func (g git) Joins(ref, remote string) (r0 []sio.Join, err error) {
	if err = g.may(Call{"history", "Joins", false}); err != nil {
		return
	}
	return g.VersionControl.Joins(ref, remote)
}

func (g git) Deepen(remote string, by int, cut []string) (err error) {
	if err = g.may(Call{"history", "Deepen", true}); err != nil {
		return
	}
	return g.VersionControl.Deepen(remote, by, cut)
}

func (g git) Outgoing(remote string, ref string, most int, wanted func(string) bool) (r0 []string, r1 []sio.Sent, err error) {
	if err = g.may(Call{"history", "Outgoing", false}); err != nil {
		return
	}
	return g.VersionControl.Outgoing(remote, ref, most, wanted)
}

func (g git) Trailed(ref string, key string) (r0 []sio.Commit, r1 []string, err error) {
	if err = g.may(Call{"history", "Trailed", false}); err != nil {
		return
	}
	return g.VersionControl.Trailed(ref, key)
}

func (g git) Show(ref string, path string) (r0 []byte, err error) {
	if err = g.may(Call{"vcs", "Show", false}); err != nil {
		return
	}
	return g.VersionControl.Show(ref, path)
}

func (g git) Files(ref string) (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Files", false}); err != nil {
		return
	}
	return g.VersionControl.Files(ref)
}

func (g git) Changed(base string) (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Changed", false}); err != nil {
		return
	}
	return g.VersionControl.Changed(base)
}

func (g git) Untracked() (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Untracked", false}); err != nil {
		return
	}
	return g.VersionControl.Untracked()
}

func (g git) Staged() (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Staged", false}); err != nil {
		return
	}
	return g.VersionControl.Staged()
}

func (g git) Unmerged() (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Unmerged", false}); err != nil {
		return
	}
	return g.VersionControl.Unmerged()
}

func (g git) Uncommitted() (r0 []string, r1 []string, err error) {
	if err = g.may(Call{"vcs", "Uncommitted", false}); err != nil {
		return
	}
	return g.VersionControl.Uncommitted()
}

func (g git) Unpushed(base string, branch string) (r0 []string, err error) {
	if err = g.may(Call{"history", "Unpushed", false}); err != nil {
		return
	}
	return g.VersionControl.Unpushed(base, branch)
}

func (g git) Branch() (r0 string, err error) {
	if err = g.may(Call{"vcs", "Branch", false}); err != nil {
		return
	}
	return g.VersionControl.Branch()
}

func (g git) Branches() (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Branches", false}); err != nil {
		return
	}
	return g.VersionControl.Branches()
}

func (g git) Tips() (r0 map[string]string, err error) {
	if err = g.may(Call{"vcs", "Tips", false}); err != nil {
		return
	}
	return g.VersionControl.Tips()
}

func (g git) DefaultBranch() (r0 string, r1 string, err error) {
	if err = g.may(Call{"vcs", "DefaultBranch", false}); err != nil {
		return
	}
	return g.VersionControl.DefaultBranch()
}

func (g git) Shallow() (r0 bool, err error) {
	if err = g.may(Call{"vcs", "Shallow", false}); err != nil {
		return
	}
	return g.VersionControl.Shallow()
}

func (g git) Cut() (r0 string, err error) {
	if err = g.may(Call{"vcs", "Cut", false}); err != nil {
		return
	}
	return g.VersionControl.Cut()
}

func (g git) Checkout(ref string) (err error) {
	if err = g.may(Call{"vcs", "Checkout", true}); err != nil {
		return
	}
	return g.VersionControl.Checkout(ref)
}

func (g git) CheckoutNew(branch string) (err error) {
	if err = g.may(Call{"vcs", "CheckoutNew", true}); err != nil {
		return
	}
	return g.VersionControl.CheckoutNew(branch)
}

func (g git) BranchDelete(name string) (err error) {
	if err = g.may(Call{"vcs", "BranchDelete", true}); err != nil {
		return
	}
	return g.VersionControl.BranchDelete(name)
}

func (g git) Merge(ref string, message string, trailers sio.Trailers) (r0 string, r1 []string, err error) {
	if err = g.may(Call{"vcs", "Merge", true}); err != nil {
		return
	}
	return g.VersionControl.Merge(ref, message, trailers)
}

func (g git) MergeInto(branch string, into string, message string, trailers sio.Trailers) (r0 string, r1 []string, err error) {
	if err = g.may(Call{"vcs", "MergeInto", true}); err != nil {
		return
	}
	return g.VersionControl.MergeInto(branch, into, message, trailers)
}

func (g git) SameContent(base string, branch string) (r0 bool, err error) {
	if err = g.may(Call{"vcs", "SameContent", false}); err != nil {
		return
	}
	return g.VersionControl.SameContent(base, branch)
}

func (g git) FastForward(branch string, id string) (err error) {
	if err = g.may(Call{"vcs", "FastForward", true}); err != nil {
		return
	}
	return g.VersionControl.FastForward(branch, id)
}

func (g git) Remotes() (r0 []sio.Remote, err error) {
	if err = g.may(Call{"vcs", "Remotes", false}); err != nil {
		return
	}
	return g.VersionControl.Remotes()
}

func (g git) Fetch(remote string, branch string) (err error) {
	if err = g.may(Call{"vcs", "Fetch", true}); err != nil {
		return
	}
	return g.VersionControl.Fetch(remote, branch)
}

func (g git) Push(remote string, ref string) (err error) {
	if err = g.may(Call{"vcs", "Push", true}); err != nil {
		return
	}
	return g.VersionControl.Push(remote, ref)
}

func (g git) PushWithLease(remote string, branch string, expect string) (err error) {
	if err = g.may(Call{"vcs", "PushWithLease", true}); err != nil {
		return
	}
	return g.VersionControl.PushWithLease(remote, branch, expect)
}

func (g git) Annotations(remote string, name string, ref string, n int) (r0 []string, err error) {
	if err = g.may(Call{"vcs", "Annotations", false}); err != nil {
		return
	}
	return g.VersionControl.Annotations(remote, name, ref, n)
}

func (g git) Annotate(remote string, name string, id string, text string) (err error) {
	if err = g.may(Call{"vcs", "Annotate", true}); err != nil {
		return
	}
	return g.VersionControl.Annotate(remote, name, id, text)
}

func (g git) Tags() (r0 []sio.Tag, err error) {
	if err = g.may(Call{"vcs", "Tags", false}); err != nil {
		return
	}
	return g.VersionControl.Tags()
}

func (g git) Tag(name string, message string) (err error) {
	if err = g.may(Call{"vcs", "Tag", true}); err != nil {
		return
	}
	return g.VersionControl.Tag(name, message)
}

func (g git) RemoteTags(url string) (r0 []sio.Tag, err error) {
	if err = g.may(Call{"vcs", "RemoteTags", false}); err != nil {
		return
	}
	return g.VersionControl.RemoteTags(url)
}

func (g git) ShowRemote(url string, tag string, path string) (r0 []byte, err error) {
	if err = g.may(Call{"vcs", "ShowRemote", false}); err != nil {
		return
	}
	return g.VersionControl.ShowRemote(url, tag, path)
}

func (g git) Tracked(path string) (r0 bool, err error) {
	if err = g.may(Call{"vcs", "Tracked", false}); err != nil {
		return
	}
	return g.VersionControl.Tracked(path)
}

func (g git) Init(branch string) (err error) {
	if err = g.may(Call{"vcs", "Init", true}); err != nil {
		return
	}
	return g.VersionControl.Init(branch)
}

func (g git) AddRemote(name string, url string) (err error) {
	if err = g.may(Call{"vcs", "AddRemote", true}); err != nil {
		return
	}
	return g.VersionControl.AddRemote(name, url)
}

func (g git) Hooks() (r0 string, r1 bool, err error) {
	if err = g.may(Call{"vcs", "Hooks", false}); err != nil {
		return
	}
	return g.VersionControl.Hooks()
}

func (g git) SetHooks(dir string) (err error) {
	if err = g.may(Call{"vcs", "SetHooks", true}); err != nil {
		return
	}
	return g.VersionControl.SetHooks(dir)
}

type files struct {
	sio.Files
	may May
	at  place
}

func (g files) Read(path string) (r0 []byte, err error) {
	if err = g.may(Call{g.at.thing(path), "Read", false}); err != nil {
		return
	}
	return g.Files.Read(path)
}

func (g files) Write(path string, data []byte, by string) (err error) {
	if err = g.may(Call{g.at.thing(path), "Write", true}); err != nil {
		return
	}
	return g.Files.Write(path, data, by)
}

func (g files) Update(path, by string, change func(old []byte) ([]byte, error)) (err error) {
	if err = g.may(Call{g.at.thing(path), "Update", true}); err != nil {
		return
	}
	return g.Files.Update(path, by, change)
}

func (g files) Append(path string, line string, by string) (err error) {
	if err = g.may(Call{g.at.thing(path), "Append", true}); err != nil {
		return
	}
	return g.Files.Append(path, line, by)
}

func (g files) Head(path string, first string, by string) (r0 string, err error) {
	if err = g.may(Call{g.at.thing(path), "Head", true}); err != nil {
		return
	}
	return g.Files.Head(path, first, by)
}

func (g files) List(path string) (r0 []string, err error) {
	if err = g.may(Call{g.at.thing(path), "List", false}); err != nil {
		return
	}
	return g.Files.List(path)
}

func (g files) Remove(path string, by string) (err error) {
	if err = g.may(Call{g.at.thing(path), "Remove", true}); err != nil {
		return
	}
	return g.Files.Remove(path, by)
}

func (g files) Look(path string, most int) (int64, []byte, error) {
	if err := g.may(Call{g.at.thing(path), "Look", false}); err != nil {
		return 0, nil, err
	}
	return g.Files.Look(path, most)
}

func (g files) RemoveAll(dir, by string) error {
	if err := g.may(Call{g.at.thing(dir), "RemoveAll", true}); err != nil {
		return err
	}
	return g.Files.RemoveAll(dir, by)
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
	if err := g.may(Call{installation, "Mode", true}); err != nil {
		return err
	}
	return g.OS.Mode(path, mode)
}

func (g system) Install(pkg string) error {
	if err := g.may(Call{installation, "Install", true}); err != nil {
		return err
	}
	return g.OS.Install(pkg)
}

func (g system) Remove(pkg string) error {
	if err := g.may(Call{installation, "Remove of a package", true}); err != nil {
		return err
	}
	return g.OS.Remove(pkg)
}

func (g system) Packages() (map[string]string, error) {
	if err := g.may(Call{installation, "Packages", false}); err != nil {
		return nil, err
	}
	return g.OS.Packages()
}

// programs is the door of the programs: one that starts and then breaks ends with exit 2 and its error on stderr.
type programs struct {
	sio.Programs
	may May
}

func (g programs) Run(name string, args []string, stdin string) (sio.Result, error) {
	if err := g.may(Call{program(name), "Run of " + name, true}); err != nil {
		return sio.Result{Exit: 2, Stderr: name + ": " + err.Error() + "\n"}, nil
	}
	return g.Programs.Run(name, args, stdin)
}

func (g programs) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	if err := g.may(Call{program(name), "Run of " + name, true}); err != nil {
		return sio.Result{Exit: 2, Stderr: name + ": " + err.Error() + "\n"}, nil
	}
	return g.Programs.Sealed(name, args, stdin)
}

func (g programs) Interactive(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := g.may(Call{program(name), "Run of " + name, true}); err != nil {
		return 0, err
	}
	return g.Programs.Interactive(name, args, stdin, stdout, stderr)
}

func (g programs) Script(file string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := g.may(Call{"programs", "Script", true}); err != nil {
		return 0, err
	}
	return g.Programs.Script(file, args, stdin, stdout, stderr)
}

// chats is the harness: the texts of the chats of the person, which it keeps outside the project.
type chats struct {
	sio.Harness
	may May
}

func (g chats) Transcript(chat string) ([]string, error) {
	if err := g.may(Call{"harness", "Transcript", false}); err != nil {
		return nil, err
	}
	return g.Harness.Transcript(chat)
}

func (g chats) Transcripts(since time.Time, at string) (map[string][]string, error) {
	if err := g.may(Call{"harness", "Transcripts", false}); err != nil {
		return nil, err
	}
	return g.Harness.Transcripts(since, at)
}

func (g chats) Export(env map[string]string) (string, error) {
	if err := g.may(Call{"harness", "Export", false}); err != nil {
		return "", err
	}
	return g.Harness.Export(env)
}

// forge is the code host, which is on the network.
type forge struct {
	sio.Asker
	may May
}

func (g forge) Open(repo string) error {
	if err := g.may(Call{"forge", "Open", false}); err != nil {
		return err
	}
	return g.Asker.Open(repo)
}

func (g forge) Issue(repo string, number int) (sio.AskedIssue, error) {
	if err := g.may(Call{"forge", "Issue", false}); err != nil {
		return sio.AskedIssue{}, err
	}
	return g.Asker.Issue(repo, number)
}
