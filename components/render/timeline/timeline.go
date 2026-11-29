// Package timeline builds the Timeline: one obs table of the repositories in se.toml `[timeline]`,
// newest first.
//
// The page builds itself from GitHub, so nobody maintains it: one read, then pure, then obs.
//
//   - Read: for each repository, one batched pass on GitHub's GraphQL API, which needs a token
//     (GITHUB_TOKEN, in the workflow its own): each request carries a page of its issues (open and
//     closed), a page of its tags and a page of its open pull requests, 100 each, until all are
//     read; never a request per issue, tag or pull request. The first request also reads the
//     repository's se.toml at its default branch, for its integration branch (`[project]
//     integration_branch`, main where it names none). Of a pull request the snapshot keeps its
//     number, link and base, the issue its description's first line names (WorkIssue, the port of
//     pr_issues.py's one parser of how a pull request names its issue) and whether it carries a
//     field report (its se:field-report markers). The result is a snapshot (--save-snapshot
//     writes it, --snapshot builds from one without the network), the same JSON timeline.py
//     writes and reads.
//   - A repository GitHub refuses to the token (a private one the workflow's token cannot read, a
//     name that does not exist) is one gap, not a failed build: the snapshot keeps it under
//     `unreadable` with GitHub's answer, the page has no rows of it and names it, with that
//     answer, above the table, and the command warns on stderr. Only where no repository can be
//     read does the build fail.
//   - Compute: the rows come from the snapshot alone. Pull requests and field reports (label
//     field-report) are left out. An issue goes to exactly one place: closed as not planned or
//     duplicate, hidden; closed otherwise, Done, dated the day (UTC) it closed; open and
//     backlogged, Backlog; open and delivered, named by an open pull request to its repository's
//     integration branch that carries a field report, Waiting for integrator, its row keeping that
//     pull request's link (delivery); open and in-progress, Today; open and ready, Next; open and
//     se-person, Needs you; any other open issue, hidden. An open issue is dated the day it was
//     opened. A release is a tag v<major>.<minor>.<patch>, a Done row dated the day (UTC) it was
//     tagged.
//   - Status, from state, labels and delivery alone: done; waiting for your input (backlogged: a
//     backlog idea waits for the person before it is work); needs you (se-person); delivered,
//     waiting for the integrator; in progress; ready.
//   - Mark, what only the build knows: an open issue of Today, Next or Needs you whose body plans
//     it (a line `Planned: yyyy-mm-dd`) is marked `planned <day>`, or `late, planned <day>` once
//     the day has passed; it stays in its place. A delivered issue is marked with its pull
//     request, `pull request #<n>`.
//   - Ages, a setting off when absent: `[timeline] ages = true` in the --config file (se.toml by
//     default) also reads each issue's last label events in the same request and keeps
//     person_since, when it was last labelled se-person; the mark of an issue that needs you
//     (se-person, not backlogged) then says how long it has waited, in whole UTC calendar days to
//     the read (`needs you, 3 days`, `needs you, 1 day`, `needs you, today`). An issue with no such
//     event, or a snapshot saved without it, has no age. Absent or false, the query, the snapshot
//     and the rows are those without the setting; any other value is refused.
//   - Show: the rows are obs notes, one per row, under a manifest whose one `base` table lists
//     them in the scrolling layout (Vault); obs builds the page (Build). The table groups them by
//     place (Today, Waiting for integrator, Needs you, Next, Backlog, Done), newest first in each,
//     and pages them, PageSize a page; obs's table filter offers each column's values, the
//     repository and the place among them. Opening a row shows the first paragraph of its Goal and
//     its link. The text above the table names the day of the snapshot; obs refuses a time of day
//     in a page.
//   - Live: the table declares obs's live source (LiveSource): when the page opens, it asks
//     GitHub's public REST list of each repository's issues, with no token, for what changed since
//     an hour before the snapshot, and an issue that changed moves to the place and status its
//     state and labels give; obs's line under the table then says "Showing current data". Where
//     GitHub does not answer, the page shows the snapshot. The mark is never read live. Neither is
//     delivery: obs's live source lays an item only over its own row, so a pull request cannot
//     move the issue it names, and GitHub's issue list says nothing of pull requests. A delivered
//     row stays Waiting for integrator until a read returns its issue changed, which then takes
//     the place its state and labels give, until the next build.
//
// The notes and the snapshot are byte for byte those timeline.py writes: its JSON is written as
// Python's json module writes it (pyjson.go), and its text read with Python's character classes
// (pystr.go).
//
// Exit code 0: written, a gap included; 1: GitHub refused the read of every repository, or obs
// failed; 2: setup error. docs/documentation.md "Documentation" says where the page is published.
package timeline

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"se/components/render/obs"
)

// Options are the command's flags: --destination (required), --snapshot, --save-snapshot, and
// --config (default <se>/se.toml).
type Options struct {
	Destination, Snapshot, SaveSnapshot, Config string
}

// coreConfig is obs's core configuration for the build: issue text is data, so the long-paragraph
// lint reads it at its widest, and what obs still warns of is printed without failing the build.
var coreConfig = object(
	"input", object("manifestFilename", "manifest.md", "projectConfigFilename", "cfg.json",
		"longParagraphs", object("warningLines", 30, "lineCharacters", 200)),
	"execution", object("commandTimeoutSeconds", 15),
)

// notesName is what the build's output names the temporary folder of the notes by.
const notesName = "<timeline notes>"

// Build builds the notes files into destination with obs, as made at readAt (its generation time,
// so a live read asks for what changed since the snapshot): 0 built, 1 obs failed, 2 obs could not
// be placed. What it says goes to stderr.
func Build(ctx context.Context, door *obs.Door, files map[string]string, destination, readAt string, stderr io.Writer) int {
	folder, err := door.Dir(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "timeline: %v\n", err)
		return 2
	}
	if _, refusal := door.Ready(ctx, folder); refusal != "" {
		fmt.Fprintf(stderr, "timeline: %s\n", refusal)
		return 1
	}
	when, ok := parseTime(readAt)
	if !ok {
		fmt.Fprintf(stderr, "timeline: the snapshot's read_at %q is no ISO time\n", readAt)
		return 2
	}
	scratch, err := os.MkdirTemp("", "timeline-")
	if err != nil {
		fmt.Fprintf(stderr, "timeline: %v\n", err)
		return 2
	}
	defer os.RemoveAll(scratch)
	notes := filepath.Join(scratch, "timeline")
	for path, content := range files {
		target := filepath.Join(notes, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err == nil {
			err = os.WriteFile(target, []byte(content), 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "timeline: %v\n", err)
			return 2
		}
	}
	config := filepath.Join(scratch, "obs-config.json")
	if err := os.WriteFile(config, []byte(dumps(coreConfig, compactASCII)), 0o644); err != nil {
		fmt.Fprintf(stderr, "timeline: %v\n", err)
		return 2
	}
	target, err := resolve(destination)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(target), 0o755)
	}
	if err != nil {
		fmt.Fprintf(stderr, "timeline: %v\n", err)
		return 2
	}
	output, code := door.Output(ctx, folder, []string{"--config", config, "--source", filepath.Join(notes, "manifest.md"),
		"--destination", target}, true, "SOURCE_DATE_EPOCH="+strconv.FormatInt(when.Unix(), 10))
	output = strings.ReplaceAll(output, notes, notesName)
	for _, line := range obs.Warnings(output) {
		fmt.Fprintf(stderr, "timeline: obs %s\n", line)
	}
	if code != 0 {
		fmt.Fprintf(stderr, "timeline: obs-document failed with exit code %d:\n%s\n", code, output)
		return 1
	}
	return 0
}

// resolve is the destination as Python's Path.resolve answers it: absolute, the links of its
// folder resolved where it exists.
func resolve(destination string) (string, error) {
	absolute, err := filepath.Abs(destination)
	if err != nil {
		return "", err
	}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(absolute)); err == nil {
		return filepath.Join(dir, filepath.Base(absolute)), nil
	}
	return absolute, nil
}

// pathName is a path as Python's pathlib writes it back: its repeated and trailing slashes and its
// `.` parts dropped, its `..` parts kept.
func pathName(path string) string {
	if path == "" {
		return "."
	}
	slash := string(filepath.Separator)
	lead := ""
	if strings.HasPrefix(path, slash+slash) && !strings.HasPrefix(path, slash+slash+slash) {
		lead = slash + slash
	} else if strings.HasPrefix(path, slash) {
		lead = slash
	}
	var parts []string
	for _, part := range strings.Split(path, slash) {
		if part != "" && part != "." {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 && lead == "" {
		return "."
	}
	return lead + strings.Join(parts, slash)
}

// Main is timeline.py's main: exit 0 written (a gap included), 1 GitHub refused every repository
// or obs failed, 2 a setup error. env is the caller's environment lookup (GITHUB_TOKEN, then
// GH_TOKEN); post nil means HTTPPoster(token); now is the read's time (zero: the clock's).
func Main(ctx context.Context, o Options, door *obs.Door, env func(string) string, post Poster, now time.Time, stdout, stderr io.Writer) int {
	if o.Destination == "" {
		fmt.Fprintln(stderr, "timeline.py: error: the following arguments are required: --destination")
		return 2
	}
	config := o.Config
	if config == "" {
		config = filepath.Join(door.SE, "se.toml")
	}
	ages, err := AgesSetting(config)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	var snapshot *Snapshot
	if o.Snapshot != "" {
		data, err := os.ReadFile(o.Snapshot)
		if err == nil {
			snapshot, err = LoadSnapshot(data)
		}
		if err != nil {
			fmt.Fprintf(stderr, "timeline: cannot read the snapshot %s: %v\n", pathName(o.Snapshot), err)
			return 2
		}
	} else {
		names, err := Repositories(ctx, config, nil)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		token := env("GITHUB_TOKEN")
		if token == "" {
			token = env("GH_TOKEN")
		}
		if post == nil && token == "" {
			fmt.Fprintln(stderr, "timeline: GitHub's GraphQL API needs a token; set GITHUB_TOKEN (or build from --snapshot)")
			return 2
		}
		if post == nil {
			post = HTTPPoster(token)
		}
		if now.IsZero() {
			now = time.Now()
		}
		snapshot, err = Read(ctx, names, post, now, ages)
		if err != nil {
			fmt.Fprintf(stderr, "timeline: %v\n", err)
			return 1
		}
	}
	if o.SaveSnapshot != "" {
		if err := os.WriteFile(o.SaveSnapshot, snapshot.JSON(), 0o644); err != nil {
			fmt.Fprintf(stderr, "timeline: cannot write the snapshot %s: %v\n", pathName(o.SaveSnapshot), err)
			return 2
		}
	}
	if code := Build(ctx, door, Vault(snapshot, ages), o.Destination, snapshot.ReadAt, stderr); code != 0 {
		return code
	}
	for _, g := range snapshot.Unreadable {
		fmt.Fprintf(stderr, "timeline: warning: %s could not be read, so the page names it as a gap: %s\n", g.Name, g.Reason)
	}
	fmt.Fprintf(stdout, "timeline: wrote %s (%d rows)\n", pathName(o.Destination), len(Rows(snapshot, ages)))
	return 0
}
