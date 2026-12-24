package land

import (
	"cmp"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/process"
	"se/internal/state"
	"se/internal/work"
)

// `se pre-push` (PS3.3) says before a push by hand what se push would say: the findings that stop it, and what the private
// check finds in a push to a public host (WQ4.4). Git asks it through a small script that the project holds. The hook is off
// until a person switches it on in the clone.

// The script and its folder in the project.
const (
	hooksDir = ".githooks"
	hookPath = hooksDir + "/pre-push"
)

// olderHook says whether the script b is one that an older SE wrote, by its sha256 with LF line ends. Who changes
// pre-push.sh adds the sum of the text of before.
func olderHook(b string) bool {
	return slices.Contains([]string{
		"6ab9b6358f14fb3a2d1baa6c9be52ea7a561acb35f15996e9c8254230e2cd612",
		"897cd645d2e4e0c00ce85d689772da0d2b942f6c1a985dc747e6f872205a3f7a",
	}, fmt.Sprintf("%x", sha256.Sum256([]byte(b))))
}

//go:embed pre-push.sh
var hookScript string

// PrePushUsage names the forms of se pre-push.
const PrePushUsage = "se pre-push [<remote>] [--refs -], or se pre-push --on"

// refsLimit is the size of the lines of Git that are read.
const refsLimit = 1 << 20

// PrePush is `se pre-push`. With --refs - the lines of Git's hook come on in: "<local ref> <commit> <remote ref> <commit>"
// each. Without it the commit that is checked out is judged against the default branch of the remote. --on switches the
// hook on in this clone. Only a refusal stops a push: a verdict that SE cannot give is a warning.
func PrePush(x sio.IO, schema state.Schema, args []string, in io.Reader) cli.Answer {
	remote, refs, on := "", false, false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--on":
			on = true
		case a == "--refs" && i+1 < len(args) && args[i+1] == "-":
			refs, i = true, i+1
		case strings.HasPrefix(a, "-") || remote != "":
			return cli.Refuse(errid.CliUsage, "unknown argument "+a, PrePushUsage)
		default:
			remote = a
		}
	}
	if state.Mode(x) != "SE" {
		return cli.Result("")
	}
	if on {
		return hookOn(x)
	}
	a := asOne(x, schema, cmp.Or(remote, "origin"), refs, in)
	if err := state.Read(x, schema, "").Unread(); err != nil && a.Kind == cli.Done { // which branch is the release branch, and what is an error
		a = a.Warn("pre-push: the settings of the project do not read ("+err.Error()+"); the push was checked with the defaults", "repair the file that the line names, then push")
	}
	return a
}

// asOne gives the verdict on all that a push sends: the lines of Git's hook, or with no refs what is checked out.
func asOne(x sio.IO, schema state.Schema, remote string, refs bool, in io.Reader) cli.Answer {
	main, _, err := x.VCS.DefaultBranch()
	if err != nil {
		return unchecked(err)
	}
	var lines []string
	if !refs {
		head, err := x.VCS.Head("HEAD")
		if err != nil {
			return unchecked(err)
		}
		far := none
		c, err := x.VCS.Head("refs/remotes/" + remote + "/" + main)
		if err == nil {
			far = c.ID
		} else if !errors.Is(err, sio.ErrNotFound) {
			return unchecked(err)
		}
		lines = []string{"HEAD " + head.ID + " refs/heads/" + main + " " + far}
	} else if in != nil {
		b, err := io.ReadAll(io.LimitReader(in, refsLimit))
		if err != nil {
			return unchecked(err)
		}
		if text := strings.TrimSpace(string(b)); text != "" {
			lines = strings.Split(text, "\n")
		}
	}
	a := judge(x, remote, main, releaseBranch(x, schema), lines)
	if !refs && a.Kind == cli.Done && a.Result == "" { // a person asked; Git's hook hears a refusal and a warning alone
		a.Result = "a push of this commit to " + main + " may go"
	}
	return a
}

// none is the commit that Git names for a branch that is not there.
const none = "0000000000000000000000000000000000000000"

// releaseBranch gives the release branch of the project.
func releaseBranch(x sio.IO, schema state.Schema) string {
	v, _ := state.Read(x, schema, "").Get("release.branch")
	name, _ := v.Value.(string)
	return name
}

// unchecked answers that SE has no verdict: the push goes on, so a broken SE keeps nobody from it.
func unchecked(err error) cli.Answer {
	return cli.Result("").Warn("pre-push: no verdict ("+err.Error()+"); the push goes unchecked", "se push, which checks first")
}

// judge gives the verdict on the lines of a push to the remote: the first refusal, or nothing. What each line sends is read for
// private data, and the findings count for the branches main and release.
func judge(x sio.IO, remote, main, release string, lines []string) cli.Answer {
	said := cli.Result("")
	for _, l := range lines {
		f := strings.Fields(l)
		if len(f) != 4 {
			return cli.Refuse(errid.CliUsage, fmt.Sprintf("pre-push cannot read the line %q", l), `give the lines of Git's pre-push hook: "<local ref> <commit> <remote ref> <commit>"`)
		}
		if strings.Trim(f[1], "0") == "" { // a delete sends nothing
			continue
		}
		ref := f[1]
		if strings.HasPrefix(f[0], "refs/tags/") {
			ref = f[0] // a tag has a message of its own
		}
		if no := kept(x, remote, ref, "git push"); no != nil {
			return *no
		}
		branch, isBranch := strings.CutPrefix(f[2], "refs/heads/")
		if isBranch {
			a := losses(x, remote, main, f[1], f[3], branch != main && branch != release)
			if a.Kind != cli.Done {
				return a
			}
			said.Warnings = append(said.Warnings, a.Warnings...)
		}
		if !isBranch || branch != main && branch != release {
			continue
		}
		a := verdict(x, branch, branch == release && branch != main, f[1], f[3])
		if a.Kind != cli.Done {
			return a
		}
		said.Warnings = append(said.Warnings, a.Warnings...) // a warning ends nothing: the next line can hold what stops the push
	}
	return said
}

// losses refuses the push of the commit id to a branch, which the remote has at far, when one of its joins lost something. Of
// a branch that the remote does not have, the commits count that its default branch main lacks. On a branch of work those count that
// no branch of the remote has.
func losses(x sio.IO, remote, main, id, far string, work bool) cli.Answer {
	err := sio.ErrNotFound
	if strings.Trim(far, "0") != "" {
		_, err = x.VCS.Head(far)
	}
	if errors.Is(err, sio.ErrNotFound) {
		var c sio.Commit
		if c, err = x.VCS.Head("refs/remotes/" + remote + "/" + main); errors.Is(err, sio.ErrNotFound) { // nothing to compare with
			return cli.Result("")
		}
		far = c.ID
	}
	if err != nil {
		return unchecked(err)
	}
	fs, unseen, err := checks.LostInJoins(x, checks.Span{Remote: remote, From: far, To: id, New: work})
	if err != nil {
		return unchecked(err)
	}
	if fs = slices.DeleteFunc(fs, func(f checks.Finding) bool { return f.Severity != "error" }); len(fs) == 0 {
		if unseen > 0 {
			return cli.Result("").Warn(checks.NotCompared(unseen, remote))
		}
		return cli.Result("")
	}
	return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then push again", blocking(fs))
}

// verdict judges the push of the commit id to the branch, which the remote has at far. SE looks at the files in the folder,
// so they must be those of the commit.
func verdict(x sio.IO, branch string, release bool, id, far string) cli.Answer {
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		return unchecked(err)
	}
	if head.ID != id {
		return cli.Refuse(errid.LandCheckout, fmt.Sprintf("the push of %.7s to %s is not checked: another commit is checked out", id, branch),
			"check that commit out, then push again; or se push")
	}
	files, err := x.VCS.Changed(far + ".." + id)
	if err != nil { // the remote has no such branch, or a commit that this clone does not know: each file counts
		if files, err = x.VCS.Files("HEAD"); err != nil {
			return unchecked(err)
		}
	}
	dirty, err := x.VCS.Changed("HEAD")
	if err != nil {
		return unchecked(err)
	}
	if open := slices.DeleteFunc(slices.Clone(files), func(p string) bool { return !slices.Contains(dirty, p) }); len(open) > 0 {
		return cli.Refuse(errid.LandUncommitted, "the push to "+branch+" is not checked: pushed files have changes that are not committed ("+strings.Join(open[:min(3, len(open))], ", ")+")",
			"commit them, or put them aside with git stash; then push again")
	}
	if err := Machinery(x); err != nil {
		return unchecked(err)
	}
	var stop []checks.Finding
	var run checks.Result
	if release {
		if run, err = checks.Whole(x, "", files); err != nil {
			return unchecked(err)
		}
		o, err := checks.Open(x)
		if err != nil {
			return unchecked(err)
		}
		stop = slices.DeleteFunc(o.Findings, func(f checks.Finding) bool { return f.Severity == "info" })
	} else {
		r, err := checks.Blocking(x, files)
		if err != nil {
			return unchecked(err)
		}
		stop, run = r.Blocking, r.Result
	}
	// what se push kept of its own failure does not stop the push that repairs it
	stop = slices.DeleteFunc(stop, func(f checks.Finding) bool { return f.Rule == checks.FailRule })
	if len(stop) == 0 {
		return run.Tell(cli.Result(""))
	}
	each := blocking(stop)
	for _, f := range stop {
		if f.Severity == "warning" {
			each = append(each, cli.Note{Cause: "warning " + f.Rule + " in " + at(f) + ": " + f.Cause, Remedy: f.Remedy})
		}
	}
	a := cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then push again", each)
	a.Note.Cause = "the push to " + branch + " stops: " + counts(stop) + "; " + a.Note.Cause
	return a
}

// counts gives the findings by severity: "1 critical, 2 errors".
func counts(fs []checks.Finding) string {
	var out []string
	for _, s := range []string{"critical", "error", "warning"} {
		n := 0
		for _, f := range fs {
			if f.Severity == s {
				n++
			}
		}
		switch {
		case n > 1 && s != "critical":
			s += "s"
			fallthrough
		case n > 0:
			out = append(out, fmt.Sprintf("%d %s", n, s))
		}
	}
	return strings.Join(out, ", ")
}

// Machinery looks at the installed SE now, not only at the start of a session, and keeps what it finds (F10.b): a push
// stops while a file of SE was changed or is gone.
func Machinery(x sio.IO) error {
	_, f := state.Machinery(x)
	return checks.Apply(x, []checks.Finding{f})
}

// hookOn puts the script into the project when it lacks it, and names its folder to Git in this clone. A clone with hooks
// of its own stays as it is.
func hookOn(x sio.IO) cli.Answer {
	folder, own, err := x.VCS.Hooks()
	if err != nil {
		return cli.Fail(errid.LandHookFailed, "cannot read the hooks of this clone ("+err.Error()+")", "se pre-push --on again")
	}
	if folder != hooksDir && (folder != "" || own) {
		where := folder
		if where == "" {
			where = ".git/hooks"
		}
		return cli.Refuse(errid.LandHookOther, "this clone has hooks of its own in "+where+": SE changes nothing there",
			`call SE from the hook pre-push there: se pre-push "$1" --refs -; exit code 2 stops the push`)
	}
	var wrote []string
	put := func(p, text, owner string) error {
		if err := x.Files.Write(p, []byte(text), owner); err != nil {
			return err
		}
		wrote = append(wrote, p)
		return nil
	}
	b, err := x.Files.Read(hookPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.LandHookFailed, "cannot read "+hookPath+" ("+err.Error()+")", "se pre-push --on again")
	}
	if now := keep.LF(string(b)); now != "" && now != hookScript && !olderHook(now) {
		return cli.Refuse(errid.LandHookOther, hookPath+" is not the script of SE: SE changes nothing there",
			`call SE from it: se pre-push "$1" --refs -; exit code 2 stops the push. Then git config core.hooksPath `+hooksDir)
	}
	if string(b) != hookScript {
		if err := put(hookPath, hookScript, process.ModuleName); err != nil {
			return cli.Fail(errid.LandHookFailed, "cannot write "+hookPath+" ("+err.Error()+")", "se pre-push --on again")
		}
	}
	attr, err := x.Files.Read(attributes)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.LandHookFailed, "cannot read "+attributes+" ("+err.Error()+")", "se pre-push --on again")
	}
	if !strings.Contains(string(attr), hookLine) {
		text := string(attr)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		if err := put(attributes, text+"# sh breaks on a CR\n"+hookLine+"\n", work.ModuleName); err != nil {
			return cli.Fail(errid.LandHookFailed, "cannot write "+attributes+" ("+err.Error()+")", "se pre-push --on again")
		}
	}
	if err := x.VCS.SetHooks(hooksDir); err != nil {
		return cli.Fail(errid.LandHookFailed, "cannot switch the hook on ("+err.Error()+")", "se pre-push --on again")
	}
	said := "SE switched on " + hooksDir + " in this clone: a push by hand to the default branch or the release branch is checked, and each push to a public host is read for private data. Off again: git config --unset core.hooksPath"
	if len(wrote) > 0 {
		said += "\nwrote " + strings.Join(wrote, ", ") + "; commit them, and each other clone needs only se pre-push --on"
	}
	return cli.Result(said)
}

// attributes is Git's file of the attributes of files, and hookLine keeps the script with LF line ends.
const (
	attributes = ".gitattributes"
	hookLine   = hooksDir + "/* text eol=lf"
)
