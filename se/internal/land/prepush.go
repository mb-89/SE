package land

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/checks/joinloss"
	"se/internal/checks/store"
	"se/internal/checks/takes"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
)

// `se pre-push` (PS3.3) says before a push by hand what se push would say: the findings that stop it, and what the private
// check finds in a push to a public host (WQ4.4). SE's hook of Git asks it, once a person switched it on in the clone.

// OnKey is the setting of Git that switches the check on in a clone; the hook of SE (state/githook/githook.sh) reads it.
const OnKey = "se.pre-push"

// MakeHooks makes SE's hooks of Git in the clone, with release as its release branch. It says what moved, and what nobody judges where a hook
// is missing (githook.StartHooks, which the caller hands in: a change of the hooks then reaches no other part of the push).
type MakeHooks func(x sio.IO, release string) (moved, missing string)

// PrePushUsage names the forms of se pre-push.
const PrePushUsage = "se pre-push [<remote>] [--refs -], or se pre-push --on"

// refsLimit is the size of the lines of Git that are read.
const refsLimit = 1 << 20

// PrePush is `se pre-push`. With --refs - the lines of Git's hook come on in: "<local ref> <commit> <remote ref> <commit>"
// each. Without it the commit that is checked out is judged against the default branch of the remote. --on switches the
// hook on in this clone. Only a refusal stops a push: a verdict that SE cannot give is a warning.
func PrePush(x sio.IO, schema state.Schema, args []string, in io.Reader, hooks MakeHooks, verify Verify) cli.Answer {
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
		return hookOn(x, releaseBranch(x, schema), hooks)
	}
	a := answered(func(end ender) cli.Answer { return asOne(end, x, schema, cmp.Or(remote, "origin"), refs, in, verify) })
	if err := state.Read(x, schema, "").Unread(); err != nil && a.Kind == cli.Done { // which branch is the release branch, and what is an error
		a = a.Warn("pre-push: the settings of the project do not read ("+err.Error()+"); the push was checked with the defaults", "repair the file that the line names, then push")
	}
	return a
}

// asOne gives the verdict on all that a push sends: the lines of Git's hook, or with no refs what is checked out.
func asOne(end ender, x sio.IO, schema state.Schema, remote string, refs bool, in io.Reader, verify Verify) cli.Answer {
	main, _, err := x.VCS.DefaultBranch()
	end.known(err)
	var lines []string
	if !refs {
		head, err := x.VCS.Head("HEAD")
		end.known(err)
		far, err := x.VCS.Head("refs/remotes/" + remote + "/" + main)
		end.known(found(err))
		lines = []string{"HEAD " + head.ID + " refs/heads/" + main + " " + cmp.Or(far.ID, none)}
	} else if in != nil {
		b, err := io.ReadAll(io.LimitReader(in, refsLimit))
		end.known(err)
		if text := strings.TrimSpace(string(b)); text != "" {
			lines = strings.Split(text, "\n")
		}
	}
	a := answered(func(end ender) cli.Answer {
		return judge(end, x, remote, main, releaseBranch(x, schema), lines, verify)
	})
	if !refs && a.Kind == cli.Done && a.Result == "" { // a person asked; Git's hook hears a refusal and a warning alone
		a.Result = "a push of this commit to " + main + " may go"
	}
	return a
}

// none is the commit that Git names for a branch that is not there.
const none = "0000000000000000000000000000000000000000"

// releaseBranch gives the release branch of the project.
func releaseBranch(x sio.IO, schema state.Schema) string {
	return state.Text(x, schema, "", "release.branch")
}

// known halts where SE has no verdict, with a warning alone: the push goes on, so a broken SE keeps nobody from it.
func (end ender) known(err error) {
	if err != nil {
		end.halt(cli.Result("").Warn("pre-push: no verdict ("+err.Error()+"); the push goes unchecked", "se push, which checks first"))
	}
}

// judge gives the verdict on the lines of a push to the remote: it halts with the first refusal. What each line sends is read for
// private data, and the findings count for the branches main and release.
func judge(end ender, x sio.IO, remote, main, release string, lines []string, verify Verify) cli.Answer {
	said := cli.Result("")
	look := func(do func(end ender) cli.Answer) {
		a := answered(do)
		end.when(a.Kind != cli.Done, a)
		said.Warnings = append(said.Warnings, a.Warnings...) // a warning ends nothing: the next look can hold what stops the push
	}
	for _, l := range lines {
		f := strings.Fields(l)
		end.when(len(f) != 4, cli.Refuse(errid.CliUsage, fmt.Sprintf("pre-push cannot read the line %q", l),
			`give the lines of Git's pre-push hook: "<local ref> <commit> <remote ref> <commit>"`))
		id, far := f[1], f[3]
		if strings.Trim(id, "0") == "" { // a delete sends nothing
			continue
		}
		ref := id
		if strings.HasPrefix(f[0], "refs/tags/") {
			ref = f[0] // a tag has a message of its own
		}
		kept(end, x, remote, ref, "git push")
		branch, isBranch := strings.CutPrefix(f[2], "refs/heads/")
		if !isBranch {
			continue
		}
		sends, err := takes.PushTakes(x, remote, id, far, "")
		end.known(err)
		stop, warns := goesOut(x, sends, "", "; then push again")
		end.when(len(stop) > 0, cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, then push again", stop))
		said = tell(said, warns)
		ofWork := branch != main && branch != release
		look(func(end ender) cli.Answer { return losses(end, x, remote, main, id, far, ofWork) })
		if !ofWork {
			look(func(end ender) cli.Answer { return verdict(end, x, branch, branch != main, id, far, verify) })
		}
	}
	return said
}

// losses refuses the push of the commit id to a branch, which the remote has at far, when it loses something: in one of its joins, or by what it deletes. Of
// a branch that the remote does not have, the commits count that its default branch main lacks. On a branch of work those count that
// no branch of the remote has.
func losses(end ender, x sio.IO, remote, main, id, far string, work bool) cli.Answer {
	var err error = sio.ErrNotFound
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
	end.known(err)
	span := joinloss.Span{Remote: remote, From: far, To: id, New: work}
	if work {
		span.Main = "refs/remotes/" + remote + "/" + main
	}
	stop, warns, err := lost(x, span)
	end.known(err)
	if len(stop) > 0 {
		return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then push again", stop)
	}
	return tell(cli.Result(""), warns)
}

// verdict judges the push of the commit id to the branch, which the remote has at far. SE looks at the files in the folder,
// so they must be those of the commit.
func verdict(end ender, x sio.IO, branch string, release bool, id, far string, verify Verify) cli.Answer {
	head, err := x.VCS.Head("HEAD")
	end.known(err)
	end.when(head.ID != id, cli.Refuse(errid.LandCheckout, fmt.Sprintf("the push of %.7s to %s is not checked: another commit is checked out", id, branch),
		"check that commit out, then push again; or se push"))
	files, err := x.VCS.Changed(far + ".." + id)
	if err != nil { // the remote has no such branch, or a commit that this clone does not know: each file counts
		files, err = x.VCS.Files("HEAD")
		end.known(err)
	}
	dirty, err := x.VCS.Changed("HEAD")
	end.known(err)
	open, which := slices.DeleteFunc(slices.Clone(files), func(p string) bool { return !slices.Contains(dirty, p) }), "pushed files"
	if release { // its check reads every file from the disk, so a change of any file can hide an error that goes out
		_, open, err = local(x.VCS)
		end.known(err)
		which = "files"
	}
	end.when(len(open) > 0, cli.Refuse(errid.LandUncommitted, "the push to "+branch+" is not checked: "+which+" have changes that are not committed ("+strings.Join(open[:min(3, len(open))], ", ")+")",
		"commit them, or put them aside with git stash; then push again"))
	end.known(Machinery(x, verify))
	var stop []store.Finding
	var run checks.Result
	if release {
		run, err = checks.Release(x)
		end.known(err)
		o, err := store.Open(x)
		end.known(err)
		stop = slices.DeleteFunc(o.Findings, func(f store.Finding) bool { return f.Severity == "info" })
	} else {
		r, err := checks.Blocking(x, files)
		end.known(err)
		stop, run = r.Blocking, r.Result
	}
	// what se push kept of its own failure does not stop the push that repairs it
	stop = slices.DeleteFunc(stop, func(f store.Finding) bool { return f.Rule == store.FailRule })
	if len(stop) == 0 {
		return run.Tell(cli.Result(""))
	}
	a := cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then push again", append(blocking(stop), of(stop, "warning")...))
	a.Note.Cause = "the push to " + branch + " stops: " + counts(stop) + "; " + a.Note.Cause
	return a
}

// counts gives the findings by severity: "1 critical, 2 errors".
func counts(fs []store.Finding) string {
	var out []string
	for _, s := range [][2]string{{"critical", "critical"}, {"error", "errors"}, {"warning", "warnings"}} {
		if n := len(of(fs, s[0])); n > 0 {
			out = append(out, counted(n, s[0], s[1]))
		}
	}
	return strings.Join(out, ", ")
}

// Verify says what of the installed SE is not in force (install.Verify, which the caller hands in: a push needs nothing else of the setup).
type Verify func(x sio.IO) []string

// Machinery looks at the installed SE now, not only at the start of a session, and keeps what it finds (F10.b): a push
// stops while a file of SE was changed or is gone.
func Machinery(x sio.IO, verify Verify) error {
	_, f := state.Machinery(verify(x))
	return store.Apply(x, []store.Finding{f})
}

// hookOn switches the check on in this clone. A clone with hooks of its own stays as it is.
func hookOn(x sio.IO, release string, hooks MakeHooks) cli.Answer {
	moved, missing := hooks(x, release)
	if missing != "" {
		return cli.Refuse(errid.LandHookOther, missing, `call SE from the hook pre-push there: se pre-push "$1" --refs -; exit code 2 stops the push`)
	}
	if err := x.VCS.SetConfig(OnKey, "true"); err != nil {
		return cli.Fail(errid.LandHookFailed, "cannot switch the check on ("+gitwords.Line(err)+")", "se pre-push --on again")
	}
	return cli.Result(strings.TrimPrefix(moved+"\n", "\n") + "SE checks each push by hand from this clone: one to the default branch or the release branch for open errors, and one to a public host for private data. " +
		"Off again: git config --unset " + OnKey)
}
