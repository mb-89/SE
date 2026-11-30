package delegation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The claim's heartbeat (docs/settings.md "Workers"): one beat of the worker's claim, as the Go
// session hook calls it in-process once intake's beat record is due (components/hook), and as
// `se issues beat` runs it. Nothing is read or written before the record's `due`; then the issue is
// read and, while it is open and in progress, its beat line set to now and the next due half the
// claim timeout later. A failed read or write is due again beatRetry later; an issue no longer
// claimed removes the record. The hook's claim on the beat (beatClaim) is removed in every case.

func init() {
	handlers["beat"] = runBeat
}

const (
	beatClaim = "beat.claim" // the hook's claim on a beat it runs, which a beat removes
	beatRetry = 15 * time.Minute
)

// beatRecordOf is the beat record intake wrote (recordClaim): its issue, repository, last beat
// ("none" where it knows none) and when the next is due; ok is false where there is none.
type beatRecordOf struct {
	issue int
	repo  string
	beat  string
	due   time.Time
}

var recordField = regexp.MustCompile(`(?m)^(\w+): (.*)$`)

func loadBeatRecord(root string) (beatRecordOf, bool, error) {
	path := filepath.Join(root, ".se", "work", beatRecord)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return beatRecordOf{}, false, nil
	}
	if err != nil {
		return beatRecordOf{}, false, err
	}
	fields := map[string]string{}
	for _, m := range recordField.FindAllStringSubmatch(string(data), -1) {
		fields[m[1]] = m[2]
	}
	var r beatRecordOf
	var problem error
	if r.issue, problem = strconv.Atoi(fields["issue"]); problem == nil {
		var repo any
		if repo, problem = Loads(fields["repo"]); problem == nil {
			r.repo = Str(repo)
			var due int64
			if due, problem = strconv.ParseInt(fields["due"], 10, 64); problem == nil {
				r.due = time.Unix(due, 0).UTC()
			}
		}
	}
	r.beat = fields["beat"]
	if problem == nil && r.beat != "none" {
		_, problem = time.Parse(beatFormat, r.beat)
	}
	if problem != nil || r.beat == "" {
		if problem == nil {
			problem = errors.New("'beat'")
		}
		return beatRecordOf{}, false, refuse("Cannot read the beat record %s: %v; run intake again", path, problem)
	}
	return r, true, nil
}

// writeBeatRecord writes the worker's beat record: its issue, the last beat it knows, when the next
// is due (`due`, Unix seconds, the line the hook reads) and why the last one failed.
func writeBeatRecord(root string, r beatRecordOf, failed string) error {
	lines := []string{
		"# The claim's heartbeat (work_tickets.py beat, docs/settings.md \"Workers\"): scripts/se_hook.sh",
		"# starts a beat on a tool call once the Unix time `due` has passed.",
		"issue: " + itoa(r.issue),
		"repo: " + Dumps(r.repo, false),
		"beat: " + r.beat,
		"due: " + strconv.FormatInt(r.due.Unix(), 10),
	}
	if failed != "" {
		lines = append(lines, "error: "+Dumps(failed, false))
	}
	return writeRecord(root, beatRecord, strings.Join(lines, "\n")+"\n")
}

// Beat is one beat of the worker's claim in the checkout root, reading and writing GitHub through
// door at now: the line it says, or a Refusal where the beat failed (its record then due again
// beatRetry later).
func Beat(ctx context.Context, root string, door Door, now time.Time) (string, error) {
	defer os.Remove(filepath.Join(root, ".se", "work", beatClaim))
	r, ok, err := loadBeatRecord(root)
	if err != nil {
		return "", err
	}
	if !ok {
		return "No claim to beat: intake recorded no work issue in progress in this worktree", nil
	}
	now = now.UTC()
	if now.Before(r.due) {
		return fmt.Sprintf("The beat of #%d is due at %s: nothing read or written", r.issue, r.due.Format(beatFormat)), nil
	}
	said, done, err := beatOnce(ctx, root, door, r, now)
	if err != nil {
		retry := r
		retry.due = now.Add(beatRetry)
		if werr := writeBeatRecord(root, retry, err.Error()); werr != nil {
			return "", werr
		}
		return "", refuse("The beat of #%d failed: %v; the next is due %s later", r.issue, err, hoursText(beatRetry))
	}
	if !done {
		return said, nil
	}
	timeout, err := claimTimeout(root)
	if err != nil {
		return "", err
	}
	next := r
	next.beat, next.due = now.Format(beatFormat), now.Add(timeout/2)
	if err := writeBeatRecord(root, next, ""); err != nil {
		return "", err
	}
	return fmt.Sprintf("Beat #%d: %s; the next is due at %s", r.issue, beatLine(now), next.due.Format(beatFormat)), nil
}

// beatOnce reads the claimed issue and, while it is open and in progress, writes its beat line: the
// line said where the claim is gone (done false, its record removed), else done.
func beatOnce(ctx context.Context, root string, door Door, r beatRecordOf, now time.Time) (string, bool, error) {
	if err := door.Usable(); err != nil {
		return "", false, err
	}
	g := gitHub{door, Repo(r.repo), ctx}
	item, err := g.obj("issues/" + itoa(r.issue))
	if err != nil {
		return "", false, err
	}
	body, isText := item.Get("body").(string)
	if !isText {
		return "", false, fmt.Errorf("the read of #%d holds no body, so no beat is written over it", r.issue)
	}
	body = strings.ReplaceAll(body, "\r\n", "\n")
	state := strings.ToLower(Str(item.Get("state")))
	labels := labelNames(item)
	sort.Strings(labels)
	if state != "open" || !contains(labels, InProgressLabel) {
		if err := os.Remove(filepath.Join(root, ".se", "work", beatRecord)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", false, err
		}
		if state == "" {
			state = "unread"
		}
		named := strings.Join(labels, ", ")
		if named == "" {
			named = "nothing"
		}
		return fmt.Sprintf("#%d is no longer claimed (it is %s, labelled %s): no beat written, its record removed", r.issue, state, named), false, nil
	}
	if _, err := g.write("PATCH", "issues/"+itoa(r.issue), O("body", withBeat(body, now))); err != nil {
		return "", false, err
	}
	return "", true, nil
}

func runBeat(ctx context.Context, env Env, _ Args) (int, error) {
	said, err := Beat(ctx, env.Root, env.Door, env.Now())
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(env.Stdout, said)
	return 0, nil
}
