package land

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/process"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// Where the flow tool is, the person confirms a release as they bless every other work: on an issue (F15.e, F64). An agent
// runs se release; the checks pass, and SE writes the text of the issue. After the bless, se release on the same content
// releases with no other question. A person can still answer y in a terminal.

// confirmed says whether the person blessed the release of the version, for the content that the dev branch has at the commit dev.
// The merge of the issue is a commit of its own, so the content counts and not the commit.
func confirmed(g sio.VersionControl, version, dev string) (bool, error) {
	cs, _, err := g.Trailed(dev, vc.TrailerBlessed)
	if err != nil {
		return false, err
	}
	b, ok := vc.Blessed(cs, vc.AskRelease+version)
	from := b.Trailers.Get(vc.TrailerInputs)
	if !ok || from == "" {
		return false, nil
	}
	if _, err := g.Head(from); err != nil { // a commit that is not here: nobody knows what the person saw
		return false, nil
	}
	changed, err := g.Changed(from + ".." + dev)
	return err == nil && len(changed) == 0, err
}

// ask brings the release to the person: it writes the text of the issue, and makes the commit that its branch holds. The
// commit has no file: its lines say which content was checked. Nothing is pushed. tip is the release tree, which stays checked
// out.
func ask(x sio.IO, version, branch, dev, tip string, items []string) cli.Answer {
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
		"when it is not handed in yet: git push origin " + c + ":refs/heads/work/" + id + ", then new step " + vc.AskPath(id) + " with the flow tool\n" +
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

// asks says whether the project takes the yes of the person from an issue.
func asks(x sio.IO) bool { return wstate.HasFlow(x.Files) }
