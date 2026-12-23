package land

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/process"
	"se/internal/vc"
	"se/internal/work"
)

// Where the flow tool is, the person confirms a release as they bless every other work: on an issue (F15.e, F64). An agent
// runs se release; the checks pass, and SE writes the text of the issue. After the bless, se release on the same content
// releases with no other question. A person in a terminal gets the question there, always.
//
// The commits only name the issue. Whether the person said yes stands on GitHub, and SE asks there (work.AskIssue): an agent can
// write each word of a commit.

// aboutCommit is the commit whose content the issue of a release is about, in the text that ask writes.
var aboutCommit = regexp.MustCompile(`the content of ([0-9a-f]{40}|[0-9a-f]{64}) passed every check`)

// confirmed says whether the owner blessed on GitHub the release of the version, for the content that the dev branch has at the
// commit dev. The merge of the issue is a commit of its own, so the content counts and not the commit. no is why a named issue
// is no yes; both empty: no issue is named, or the content is another one now, so the person is asked.
func confirmed(x sio.IO, version, dev string) (yes bool, no *cli.Answer) {
	refuse := func(id errid.ID, cause, remedy string) (bool, *cli.Answer) {
		a := cli.Refuse(id, "no tag: "+cause, remedy)
		return false, &a
	}
	step := vc.AskRelease + version
	cs, _, err := x.VCS.Trailed(dev, vc.TrailerIssue)
	if err != nil {
		return refuse(errid.VcGit, "cannot read the issue of "+step+" ("+vcs.Line(err)+")", "se release again")
	}
	marks := vc.Marks(cs)
	i := slices.IndexFunc(marks, func(c sio.Commit) bool {
		return c.Trailers.Get(vc.TrailerStep) == step && c.Trailers.Get(vc.TrailerIssue) != ""
	})
	if i < 0 {
		return false, nil
	}
	issue, err := work.AskIssue(x, marks[i].Trailers.Get(vc.TrailerIssue))
	if err != nil {
		return refuse(errid.LandRemoteSilent, "GitHub did not say who blessed "+version+" ("+err.Error()+")", "se release again when it answers, or a person runs se release in a terminal")
	}
	front, _, _ := strings.Cut(strings.TrimPrefix(strings.ReplaceAll(issue.Body, "\r\n", "\n"), "---\n"), "\n---\n")
	about := aboutCommit.FindAllStringSubmatch(issue.Body, -1)
	if !slices.Contains(strings.Split(front, "\n"), "step: "+step) || len(about) != 1 {
		return refuse(errid.ProcessPersonOnly, fmt.Sprintf("issue #%d is not the question of %s", issue.Number, step), "a person runs se release in a terminal")
	}
	if err := issue.Blessed(); err != nil {
		return refuse(errid.ProcessPersonOnly, err.Error(), "the owner blesses the issue on its page, or runs se release in a terminal")
	}
	from := about[0][1]
	if _, err := x.VCS.Head(from); err != nil { // a commit that is not here: nobody knows what the person saw
		return refuse(errid.ProcessPersonOnly, fmt.Sprintf("issue #%d is about the commit %.7s, which is not here", issue.Number, from), "git fetch, then se release")
	}
	changed, err := x.VCS.Changed(from + ".." + dev)
	if err != nil {
		return refuse(errid.VcGit, "cannot compare "+dev+" with what the person saw ("+vcs.Line(err)+")", "se release again")
	}
	return len(changed) == 0, nil
}

// ask brings the release to the person: it writes the text of the issue, and makes the commit that its branch holds. The
// commit has no file: its lines say which content was checked. Nothing is pushed. tip is the release tree, which stays checked
// out.
func ask(x sio.IO, version, branch, dev, tip, remote string, items []string) cli.Answer {
	step := vc.AskRelease + version
	id, err := askID(x.Files, step, dev)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the issues of "+step+" ("+err.Error()+")", "se release again")
	}
	text := vc.Ask{ID: id, Step: step, Name: "Release " + version, Event: "the release tree passed every check",
		Outcome: version + " is on the branch " + branch + " with its tag, and everybody who updates gets it.",
		Result:  "the content of " + dev + " passed every check and the release suite",
		Check:   "`se release` ended with no open finding and no failed test",
		Lines:   items,
		Bottom:  "bless this, and the next `se release` pushes and tags " + version + ". That cannot be taken back. A change of the content after this text brings a new question.",
	}.Text(x.Clock.Now())
	if err := x.Files.Write(vc.AskPath(id), []byte(text), process.ModuleName); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+vc.AskPath(id)+" ("+err.Error()+")", "se release again")
	}
	if err := x.VCS.Checkout(dev); err != nil {
		return cli.Fail(errid.VcGit, "cannot check out "+dev+" ("+vcs.Line(err)+")", "se release again")
	}
	sum := sha256.Sum256([]byte(strings.Join(items, "\n")))
	c, err := x.VCS.CommitEmpty("release "+version+": every check passed", sio.Trailers{{Key: vc.TrailerStep, Value: step},
		{Key: vc.TrailerInputs, Value: dev}, {Key: vc.TrailerOutput, Value: hex.EncodeToString(sum[:])[:12]}})
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot commit the question of "+step+" ("+vcs.Line(err)+")", "se release again")
	}
	if err := x.VCS.Checkout(tip); err != nil { // the commit belongs to no branch here: putBack would take it for work that is lost
		return cli.Fail(errid.VcGit, "cannot check out "+tip+" ("+vcs.Line(err)+")", "se release again")
	}
	return cli.Result("no push, no tag: " + version + " waits for the bless of the person, as an issue; its text is in " + vc.AskPath(id) + "\n" +
		"when it is not handed in yet: git push " + cmp.Or(remote, "origin") + " " + c + ":refs/heads/work/" + id + ", then new step " + vc.AskPath(id) + " with the flow tool\n" +
		"after the bless: git pull, then se release")
}

// askID gives the ID of the issue of the step for the commit dev: the one that was written for it, else a new one. The flow tool
// gives each ID to one issue only.
func askID(f sio.Files, step, dev string) (string, error) {
	for n, id := 2, step; ; n, id = n+1, fmt.Sprintf("%s.%d", step, n) {
		b, err := f.Read(vc.AskPath(id))
		if err != nil || strings.Contains(string(b), dev) {
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return "", err
			}
			return id, nil
		}
	}
}

// asks says whether the project can take the yes of the person from an issue.
func asks(x sio.IO) bool { return work.GivesComments(x) }
