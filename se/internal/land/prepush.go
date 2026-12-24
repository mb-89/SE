package land

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
)

// `se pre-push` (PS3.3) says before a push by hand what se push would say: the findings that stop it, and what the private
// check finds in a push to a public host (WQ4.4). SE's hook of Git asks it before each push, whoever pushes.

// OnKey is the setting of Git with which a person switches the check off in a clone: false. The hook of SE (state/githook.sh) reads it.
const OnKey = "se.pre-push"

// PrePushUsage names the forms of se pre-push.
const PrePushUsage = "se pre-push [<remote>] [--refs - [--hook]], or se pre-push --on"

// HookRefusal is the exit code of a refusal for the hook of SE (--hook). A program of Go that breaks ends with 2, as a refusal does
// elsewhere, and a broken SE stops no push.
const HookRefusal = 4

// refsLimit is the size of the lines of Git that are read.
const refsLimit = 1 << 20

// PrePush is `se pre-push`. With --refs - the lines of Git's hook come on in: "<local ref> <commit> <remote ref> <commit>"
// each; with --hook too a refusal ends with HookRefusal. Without it the commit that is checked out is judged against the default branch of the remote. --on switches the
// hook on again in this clone. Only a refusal stops a push: a verdict that SE cannot give, also as it breaks, is a warning. A refusal names to a
// person the word that goes past it, and never to an agent (prc-017).
func PrePush(x sio.IO, schema state.Schema, args []string, in io.Reader) (a cli.Answer) {
	defer func() {
		if p := recover(); p != nil {
			a = unchecked(fmt.Errorf("SE broke: %v", p))
		}
	}()
	remote, refs, on, hook := "", false, false, false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--on":
			on = true
		case a == "--hook":
			hook = true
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
		return hookOn(x, releaseBranch(x, schema))
	}
	a = asOne(x, schema, cmp.Or(remote, "origin"), refs, in)
	if a.Kind == cli.Refusal && hook {
		a.Exit = HookRefusal
	}
	if a.Kind == cli.Refusal && state.ByPerson(x) {
		a.Note.Remedy += "; to push it all the same: git push --no-verify"
	}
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

// judge gives the verdict on the lines of a push to the remote: the first refusal, or nothing, with what the lines before it warn of. What
// each line sends is read for private data, and the findings count for the branches main and release. A line with no verdict ends nothing:
// the next one can hold what stops the push.
func judge(x sio.IO, remote, main, release string, lines []string) cli.Answer {
	said, chat := cli.Result(""), x.Harness.Caller(x.Env).Chat
	hear := func(a cli.Answer) (stops bool) { // takes the warnings of a, each once
		for _, w := range a.Warnings {
			if !slices.Contains(said.Warnings, w) {
				said.Warnings = append(said.Warnings, w)
			}
		}
		if stops = a.Kind != cli.Done; stops {
			a.Warnings = said.Warnings
			said = a
		}
		return stops
	}
	named := checks.RemoteName(x, remote)
	for _, l := range lines {
		f := strings.Fields(l)
		if len(f) != 4 {
			hear(cli.Refuse(errid.CliUsage, fmt.Sprintf("pre-push cannot read the line %q", l), `give the lines of Git's pre-push hook: "<local ref> <commit> <remote ref> <commit>"`))
			return said
		}
		if strings.Trim(f[1], "0") == "" { // a delete sends nothing
			continue
		}
		ref := f[1]
		if strings.HasPrefix(f[0], "refs/tags/") {
			ref = f[0] // a tag has a message of its own
		}
		if no := kept(x, remote, ref, "git push"); no != nil && hear(*no) {
			return said
		}
		branch, isBranch := strings.CutPrefix(f[2], "refs/heads/")
		if isBranch {
			a := cli.Result("")
			if sends, err := checks.PushTakes(x, remote, f[1], f[3], chat); err != nil {
				a = unchecked(err)
			} else if stop, warns := goesOut(x, sends, chat, "; then push again"); len(stop) > 0 {
				a = cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, then push again", stop)
			} else {
				for _, w := range warns {
					a = a.Warn(w.Cause, w.Remedy)
				}
			}
			if hear(a) || hear(losses(x, named, main, f[1], f[3], branch != main && branch != release)) {
				return said
			}
		}
		if !isBranch || branch != main && branch != release {
			continue
		}
		if hear(verdict(x, branch, branch == release && branch != main, f[1], f[3])) {
			return said
		}
	}
	return said
}

// losses refuses the push of the commit id to a branch, which the remote has at far, when what it deletes is still wanted there. What its
// joins lost it only tells, but where the project made that an error. Of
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
	span := checks.Span{Remote: remote, From: far, To: id, New: work}
	if work {
		span.Main = "refs/remotes/" + remote + "/" + main
	}
	fs, unseen, err := checks.Lost(x, span)
	if err != nil {
		return unchecked(err)
	}
	fs, told := losing(fs)
	if stop := blocking(fs); len(stop) > 0 {
		return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then push again", stop)
	}
	a := cli.Result("")
	for _, n := range told {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if unseen > 0 {
		a = a.Warn(checks.NotCompared(unseen, remote))
	}
	return a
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
	open, which := slices.DeleteFunc(slices.Clone(files), func(p string) bool { return !slices.Contains(dirty, p) }), "pushed files"
	if release { // its check reads every file from the disk, so a change of any file can hide an error that goes out
		if _, open, err = local(x.VCS); err != nil {
			return unchecked(err)
		}
		which = "files"
	}
	if len(open) > 0 {
		return cli.Refuse(errid.LandUncommitted, "the push to "+branch+" is not checked: "+which+" have changes that are not committed ("+strings.Join(open[:min(3, len(open))], ", ")+")",
			"commit them, or put them aside with git stash; then push again")
	}
	if err := Machinery(x); err != nil {
		return unchecked(err)
	}
	var stop []checks.Finding
	var run checks.Result
	if release {
		if run, err = checks.Release(x); err != nil {
			return unchecked(err)
		}
		o, err := checks.Open(x)
		if err != nil {
			return unchecked(err)
		}
		stop = slices.DeleteFunc(o.Findings, func(f checks.Finding) bool { return f.Severity == "info" })
		wrong, err := checks.WrongDocuments(x, files)
		if err != nil {
			return unchecked(err)
		}
		stop = append(stop, wrong...)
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

// hookOn switches the check on again in this clone. A clone with hooks of its own stays as it is.
func hookOn(x sio.IO, release string) cli.Answer {
	moved, missing := state.StartHooks(x, release)
	if missing != "" {
		return cli.Refuse(errid.LandHookOther, missing, `call SE from the hook pre-push there: se pre-push "$1" --refs -; exit code 2 stops the push`)
	}
	if err := x.VCS.SetConfig(OnKey, "true"); err != nil {
		return cli.Fail(errid.LandHookFailed, "cannot switch the check on ("+gitwords.Line(err)+")", "se pre-push --on again")
	}
	return cli.Result(strings.TrimPrefix(moved+"\n", "\n") + "SE checks each push by hand from this clone: one to the default branch or the release branch for open errors, and one to a public host for private data. " +
		"It does so by itself in each project that it leads. Past it once: git push --no-verify. Off: git config " + OnKey + " false")
}
