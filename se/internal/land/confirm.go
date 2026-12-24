package land

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc/toperson"
	"se/internal/vc/trail"
	"se/internal/work/known"
	wstate "se/internal/work/state"
)

// Where the flow tool is, the person confirms a release as they bless every other work: on an issue (F15.e, F64). An agent
// runs se release; the checks pass, and SE writes the text of the issue. After the bless, se release on the same content
// releases with no other question. A person in a terminal gets the question there, always.
//
// The commits only name the issue. Whether the person said yes stands on GitHub, and SE reads it there (known.AskIssue): an agent
// can write each word of a commit, and each file here.

// question gives the lines of the issue on which the person decides, as SE writes them: which version, of which commit, and what the
// yes does.
func question(version, branch, dev string) toperson.Issue {
	step := trail.AskRelease + version
	return toperson.Issue{ID: step, Step: step, Name: "Release " + version, Event: "the release tree passed every check",
		Outcome: version + " is on the branch " + branch + " with its tag, and everybody who updates gets it.",
		Result:  "the content of " + dev + " passed every check and the release suite",
		Check:   "`se release` ended with no open finding and no failed test",
		Bottom: "bless this, and the next `se release` pushes and tags " + version + ". That cannot be taken back. A change of the content after this text brings a new question. " +
			"Only your own press on the page of the flow counts, with your own sign-in to GitHub. A yes in the chat, or one that Claude writes for you, releases nothing.",
	}
}

// askedLines gives the report as the question shows it: the lines of the run, and the places that the yes counts for too. How many
// tests ran and how many were reused differs between two runs on the same content, so it stands there as one number.
func askedLines(items, places []string) []string {
	var out []string
	for _, l := range items {
		if m := testCounts.FindStringSubmatch(l); m != nil {
			ran, _ := strconv.Atoi(m[1])
			reused, _ := strconv.Atoi(m[2])
			l = fmt.Sprintf("tests: %d passed", ran+reused)
		}
		out = append(out, l)
	}
	if len(places) > 0 {
		out = append(out, "after the tag, its files and pages go to: "+strings.Join(places, ", "))
	}
	for i, l := range out { // a setting can hold any text: a tag in it would fold or hide what comes after it
		out[i] = strings.ReplaceAll(l, "<", "&lt;")
	}
	return out
}

var testCounts = regexp.MustCompile(`^tests: (\d+) run, (\d+) reused`)

var (
	// aboutCommit is the commit whose content the issue of a release is about, askedID its ID and askedDay its day.
	aboutCommit = regexp.MustCompile(`the content of ([0-9a-f]{40}|[0-9a-f]{64}) passed every check`)
	askedID     = regexp.MustCompile(`\A---\ntemplate: step\nid: (\S+)\n`)
	askedDay    = regexp.MustCompile(`(?m)^\| v1 \| (\d{4}-\d{2}-\d{2}) \|`)
	askedReport = regexp.MustCompile(`\n### Report\n\n((?:- .*\n)+)\n`)
)

// questionOf gives the commit that the text of the issue asks about. whole says that the text is the question of the version as SE
// writes it, all of it: SE writes it anew and compares the two, so nothing that the person reads can say something else. now says
// that its report is the one of now too: lines.
func questionOf(body, version, branch string, lines []string) (from string, whole, now bool) {
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	about, id, day, report := aboutCommit.FindStringSubmatch(body), askedID.FindStringSubmatch(body), askedDay.FindStringSubmatch(body), askedReport.FindStringSubmatch(body+"\n")
	if about == nil || id == nil || day == nil || report == nil {
		return "", false, false
	}
	q := question(version, branch, about[1])
	at, err := time.Parse("2006-01-02", day[1])
	if err != nil || id[1] != q.Step && !strings.HasPrefix(id[1], q.Step+".") {
		return "", false, false
	}
	same := func(lines []string) bool {
		q.ID, q.Lines = id[1], lines
		return strings.TrimSpace(q.Text(at)) == body
	}
	if same(lines) {
		return about[1], true, true
	}
	var had []string
	for l := range strings.Lines(report[1]) {
		had = append(had, strings.TrimPrefix(strings.TrimSuffix(l, "\n"), "- "))
	}
	return about[1], same(had), false
}

// confirmed gives who blessed on GitHub the release of the version, for the content that the dev branch has at the commit dev: the
// answer of the owner. The merge of the issue is a commit of its own, so the content counts and not the commit. no is why a
// named issue is no yes; both nil: no issue is named, or the content or the report (lines) is another one now, so the person is asked.
func confirmed(x sio.IO, version, branch, dev, repo string, lines []string) (yes *known.SavedComment, no *cli.Answer) {
	refuse := func(id errid.ID, cause, remedy string) (*known.SavedComment, *cli.Answer) {
		a := cli.Refuse(id, "no tag: "+cause, remedy)
		return nil, &a
	}
	const terminal = "a person runs se release in a terminal"
	step := trail.AskRelease + version
	cs, _, err := x.VCS.Trailed(dev, trail.TrailerIssue)
	if err != nil {
		return refuse(errid.VcGit, "cannot read the issue of "+step+" ("+gitwords.Line(err)+")", "se release again")
	}
	marks := trail.Marks(cs)
	i := slices.IndexFunc(marks, func(c sio.Commit) bool {
		return c.Trailers.Get(trail.TrailerStep) == step && c.Trailers.Get(trail.TrailerIssue) != ""
	})
	if i < 0 {
		return nil, nil
	}
	issue, err := known.AskIssue(x, repo, marks[i].Trailers.Get(trail.TrailerIssue))
	if err != nil {
		return refuse(errid.LandRemoteSilent, "GitHub did not say who blessed "+version+" ("+err.Error()+")", "se release again when it answers, or "+terminal)
	}
	from, whole, now := questionOf(issue.Body, version, branch, lines)
	if !whole {
		return refuse(errid.ProcessPersonOnly, fmt.Sprintf("the text of issue #%d is not the question of %s as SE writes it", issue.Number, step), terminal)
	}
	said, err := issue.Blessed()
	if err != nil {
		return refuse(errid.ProcessPersonOnly, err.Error(), "the owner blesses the issue on its page, or runs se release in a terminal")
	}
	if _, err := x.VCS.Head(from); err != nil { // a commit that is not here: nobody knows what the person saw
		return refuse(errid.ProcessPersonOnly, fmt.Sprintf("issue #%d is about the commit %.7s, which is not here (%s)", issue.Number, from, gitwords.Line(err)), "git fetch, then se release")
	}
	changed, err := x.VCS.Changed(from + ".." + dev)
	if err != nil {
		return refuse(errid.VcGit, "cannot compare "+dev+" with what the person saw ("+gitwords.Line(err)+")", "se release again")
	}
	if len(changed) > 0 || !now {
		return nil, nil
	}
	return &said, nil
}

// ask brings the release to the person: it writes the text of the issue, and makes the commit that its branch holds. The
// commit has no file: its lines say which content was checked. Nothing is pushed. way is the record of the release under way: it names
// the commit, which belongs to no branch here, so that putBack does not take it for work that is lost.
func ask(x sio.IO, version, branch, dev, remote string, items []string, way state.UnderWay) cli.Answer {
	step := trail.AskRelease + version
	id, err := askID(x.Files, step, dev)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the issues of "+step+" ("+err.Error()+")", "se release again")
	}
	q := question(version, branch, dev)
	q.ID, q.Lines = id, items
	text := q.Text(x.Clock.Now())
	if err := x.Files.Write(toperson.Path(id), []byte(text), process.ModuleName); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+toperson.Path(id)+" ("+err.Error()+")", "se release again")
	}
	way.At = dev
	unwritten := func(err error) cli.Answer {
		return cli.Fail(errid.StateWrite, "cannot write "+state.UnderWayPath+" ("+err.Error()+")", "se release again")
	}
	if err := mark(x, way); err != nil {
		return unwritten(err)
	}
	if err := x.VCS.Checkout(dev); err != nil {
		return cli.Fail(errid.VcGit, "cannot check out "+dev+" ("+gitwords.Line(err)+")", "se release again")
	}
	way.Making = "release " + version + ": every check passed"
	if err := mark(x, way); err != nil {
		return unwritten(err)
	}
	sum := sha256.Sum256([]byte(strings.Join(items, "\n")))
	c, err := x.VCS.CommitEmpty(way.Making, sio.Trailers{{Key: trail.TrailerStep, Value: step},
		{Key: trail.TrailerInputs, Value: dev}, {Key: trail.TrailerOutput, Value: hex.EncodeToString(sum[:])[:12]}})
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot commit the question of "+step+" ("+gitwords.Line(err)+")", "se release again")
	}
	return cli.Result("no push, no tag: " + version + " waits for the bless of the person, as an issue; its text is in " + toperson.Path(id) + "\n" +
		"when it is not handed in yet: git push " + cmp.Or(remote, "origin") + " " + c + ":refs/heads/work/" + id + ", then new step " + toperson.Path(id) + " with the flow tool\n" +
		"after the bless: git pull, then se release")
}

// askID gives the ID of the issue of the step for the commit dev: the one that was written for it, else a new one. The flow tool
// gives each ID to one issue only.
func askID(f sio.Files, step, dev string) (string, error) {
	for n, id := 2, step; ; n, id = n+1, fmt.Sprintf("%s.%d", step, n) {
		b, err := f.Read(toperson.Path(id))
		if err != nil || strings.Contains(string(b), dev) {
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return "", err
			}
			return id, nil
		}
	}
}

// asks says whether the project can take the yes of the person from an issue of the repository.
func asks(x sio.IO, repo string) bool { return wstate.HasFlow(x.Files) && known.CanAsk(x, repo) }

// repoOf gives owner/name on GitHub of the remote that a release goes to; "" for none.
func repoOf(x sio.IO, remote string) string {
	rs, err := x.VCS.Remotes()
	if err != nil {
		return ""
	}
	for _, r := range rs {
		if repo, ok := sio.RepoOf(r.URL); ok && r.Name == remote {
			return repo
		}
	}
	return ""
}
