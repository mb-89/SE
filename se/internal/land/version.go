package land

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
)

// VersionKey is the setting that names the file with the project's version number, "" for none (F15.e).
const VersionKey = "release.version-file"

// bumps are the words of se push --bump, by the part of the number that each raises.
func bumps() []string { return []string{"major", "minor", "patch"} }

// versionFile gives the file that holds the version of the project, "" for none: the project's own value, never a chat's.
func versionFile(x sio.IO, schema state.Schema) (string, error) {
	return ofProject(state.Read(x, schema, ""), schema, VersionKey)
}

// versionAt reads the number that the file p holds at the commit ref.
func versionAt(g sio.VersionControl, ref, p string) ([3]int, error) {
	b, err := g.Show(ref, p)
	if err != nil {
		return [3]int{}, err
	}
	v, ok := semver(string(b))
	if !ok {
		return v, fmt.Errorf("it holds %.20q, no number such as 1.2.3", strings.TrimSpace(string(b)))
	}
	return v, nil
}

// raised gives v with its part raised by one, and the parts after it at 0.
func raised(v [3]int, part int) [3]int {
	v[part]++
	for i := part + 1; i < len(v); i++ {
		v[i] = 0
	}
	return v
}

// bumping gives the line that pushes with the word of --bump, "" for none.
func bumping(word string) string {
	if word == "" {
		return "se push"
	}
	return "se push --bump " + sio.Word(word)
}

// raise raises the version by the word of se push --bump and commits its file on the branch work, which is checked out. ""
// raises nothing. It counts from the commit where work left the default branch at base, not from the newest number: two
// branches from one commit get the same number, which Git merges with no conflict, and a second push of a branch raises
// nothing. It never lowers a number. p is the file with the number. It gives the number, for the answer.
func raise(x sio.IO, p, work, base, word string) (string, *cli.Answer) {
	stop := func(a cli.Answer) (string, *cli.Answer) { return "", &a }
	if word == "" {
		return "", nil
	}
	part := slices.Index(bumps(), word)
	if part < 0 {
		return stop(cli.Refuse(errid.CliUsage, "no raise is called "+word, "se push --bump patch, minor or major"))
	}
	again := bumping(word)
	if p == "" {
		return stop(cli.Refuse(errid.LandVersionNone, "no setting names the file with the version of the project",
			"the person sends /se:cfg set "+VersionKey+" <file> --project --why <reason> in the chat; or leave --bump out"))
	}
	from, err := versionStart(x.VCS, work, base, p)
	if err != nil {
		return stop(cli.Fail(errid.VcGit, "cannot read "+work+" ("+gitwords.Line(err)+")", again+" again"))
	}
	old, err := versionAt(x.VCS, from, p)
	if err != nil {
		return stop(unreadable(p, from, err, again))
	}
	next := raised(old, part)
	switch now, err := versionAt(x.VCS, work, p); {
	case err != nil:
		return stop(unreadable(p, work, err, bumping(word)))
	case !less(now, next):
		return format(now), nil
	}
	if _, dirty, err := local(x.VCS); err != nil {
		return stop(cli.Fail(errid.VcGit, "cannot list the local changes ("+gitwords.Line(err)+")", again+" again"))
	} else if b, _ := x.Files.Read(p); slices.Contains(dirty, p) && string(b) != format(next)+"\n" { // the raise would write over it; its own number is of a push that was ended
		return stop(cli.Refuse(errid.LandUncommitted, p+" has a change that is not committed", "commit it, or take it back, then "+again))
	}
	// by "": it is a file of the project, and the door refuses one that belongs to a module of SE
	if err := x.Files.Write(p, []byte(format(next)+"\n"), ""); err != nil {
		return stop(cli.Fail(errid.StateWrite, "cannot write "+p+" ("+err.Error()+")", again+" again"))
	}
	if _, err := x.VCS.Commit("raise the version to "+format(next), nil, []string{p}); err != nil {
		return stop(cli.Fail(errid.VcGit, "cannot commit "+p+" ("+gitwords.Line(err)+")", again+" again"))
	}
	return format(next), nil
}

// saysVersion adds the number of a raise to the answer of the push. A push that stops keeps the commit of the raise.
func saysVersion(number string, a cli.Answer) cli.Answer {
	switch {
	case number == "":
	case a.Kind == cli.Done:
		a.Result += "; the version is " + number
	default:
		a.Note.Cause += "; the version " + number + " is committed, and the next push does not raise it again"
	}
	return a
}

// versionStart gives the commit whose number a raise on work starts from: the one before the first change that work made to
// the file p, also when the default branch was merged into work since; else the one where work left base.
func versionStart(g sio.VersionControl, work, base, p string) (string, error) {
	own, err := g.Log(base + ".." + work)
	if err != nil {
		return "", err
	}
	for _, c := range slices.Backward(own) {
		if slices.Contains(c.Files, p) {
			_, err := g.Show(c.ID+"~1", p)
			if errors.Is(err, sio.ErrNotFound) { // the commit made the file
				return c.ID, nil
			}
			return c.ID + "~1", err
		}
	}
	at, err := g.Meet(base, work)
	if errors.Is(err, sio.ErrNotFound) { // a clone that holds only the newest commits
		return base, nil
	}
	return at, err
}

// unreadable refuses a version file with no number at the commit ref.
func unreadable(p, ref string, err error, again string) cli.Answer {
	why := err.Error()
	if errors.Is(err, sio.ErrNotFound) {
		why = "it is not there"
	}
	return cli.Refuse(errid.LandVersionUnreadable, fmt.Sprintf("cannot read the version in %s at the commit %.9s: %s", p, ref, why),
		"write the number, such as 0.1.0, into "+p+", commit and se push, then "+again)
}

// joinVersion is the remedy for two raises that differ, "" when the file is not in conflict: the higher number holds both.
func joinVersion(conflicts []string, p string) string {
	if p == "" || !slices.Contains(conflicts, p) {
		return ""
	}
	return ", keep the higher number in " + p
}

// tagged refuses a release whose number has a tag already.
func tagged(tags []sio.Tag, version string) *cli.Answer {
	for _, t := range tags {
		if t.Name == "v"+version || t.Name == version {
			a := cli.Refuse(errid.LandVersionTagged, "the tag "+t.Name+" is there already: this version was released",
				"se push --bump patch, then se release")
			return &a
		}
	}
	return nil
}
