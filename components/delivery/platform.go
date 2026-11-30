// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"kern/v4/git"
)

// Platform code waits for its own platform legs (guidance note platform-code-legs): a branch that
// changes code only Windows or macOS runs differently is delivered once its work pull request's
// kern-platforms legs passed and its field report links them; field-report --check warns
// otherwise, and never refuses, so a GitHub outage stops no delivery.

const platformJob = "kern-platforms"

var (
	// platformFile are files platform-specific by name: Go files built for one platform, PowerShell
	// scripts.
	platformFile = regexp.MustCompile(`_(?:windows|darwin)(?:_test)?\.go$|\.ps1$`)
	// platformBranch is code that branches on the platform, in a changed hunk.
	platformBranch = regexp.MustCompile(`//go:build|// \+build|runtime\.GOOS|sys\.platform|\bos\.name\b|platform\.system\(`)
	// jobLink is a GitHub Actions job's page, as a field report links it: its run's and job's id.
	jobLink      = regexp.MustCompile(`/actions/runs/(\d+)/job/(\d+)\b`)
	platformJobs = regexp.MustCompile(`(?m)^  ` + platformJob + `:\n((?:\n|    .*\n|      .*\n)*)`)
	matrixOS     = regexp.MustCompile(`(?m)^\s+os:\s*\[([^\]]*)\]`)
)

// platformScripts are SE's start and hook scripts with their tests, which kern-platforms runs on
// each platform (.github/workflows/check.yml, its step "SE's start and hook scripts on this
// platform").
var platformScripts = []string{"scripts/bootstrap.sh", "scripts/se_bootstrap.py", "scripts/se_hook.sh", "tests/test_bootstrap.py",
	"tests/test_se_hook.py", "RUNME.sh", "RUNME.ps1", "tests/test_runme.py"}

// platformCode are the code files platformBranch is looked for in.
var platformCode = []string{".go", ".py", ".sh", ".ps1"}

// platformLegs are the kern-platforms legs the checkout's CI runs, its matrix's `os` list; none where
// it has no such job, and nothing is warned (work_tickets.py `platform_legs`).
func platformLegs(root string) []string {
	data, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "check.yml"))
	if err != nil {
		return nil
	}
	job := platformJobs.FindStringSubmatch(string(data))
	if job == nil {
		return nil
	}
	found := matrixOS.FindStringSubmatch(job[1])
	if found == nil {
		return nil
	}
	var legs []string
	for _, leg := range strings.Split(found[1], ",") {
		if leg = strings.TrimSpace(leg); leg != "" {
			legs = append(legs, leg)
		}
	}
	return legs
}

// platformChanges are the files the branch changes since the integration branch that are
// platform-specific: by name or where a changed hunk of a code file, its context lines included,
// branches on the platform; none where git cannot tell (work_tickets.py `platform_changes`).
func platformChanges(ctx context.Context, root string) []string {
	base, err := integrationRef(ctx, root)
	if err != nil {
		return nil
	}
	diff, err := git.Run(ctx, root, "diff", "--unified=3", base+"...HEAD")
	if err != nil {
		return nil
	}
	var found []string
	add := func(path string) {
		for _, f := range found {
			if f == path {
				return
			}
		}
		found = append(found, path)
	}
	path := ""
	for _, line := range pySplitLines(diff) {
		if strings.HasPrefix(line, "diff --git ") {
			path = line
			if at := strings.LastIndex(line, " b/"); at >= 0 {
				path = line[at+3:]
			}
			if platformFile.MatchString(path) || contains(platformScripts, path) {
				add(path)
			}
			continue
		}
		code := false
		for _, ext := range platformCode {
			code = code || strings.HasSuffix(path, ext)
		}
		if code && (line == "" || strings.ContainsAny(line[:1], "+- ")) && !strings.HasPrefix(line, "+++") &&
			!strings.HasPrefix(line, "---") && platformBranch.MatchString(line) {
			add(path)
		}
	}
	return found
}

func contains(items []string, item string) bool {
	for _, x := range items {
		if x == item {
			return true
		}
	}
	return false
}

// jobID is the job id of a check run or job as GitHub answers it: the id its page names, else `id`
// (an Actions job's check run carries the job's id) (work_tickets.py `job_id`).
func jobID(run map[string]any) string {
	for _, key := range []string{"html_url", "details_url"} {
		if m := jobLink.FindStringSubmatch(text(run[key])); m != nil {
			return m[2]
		}
	}
	return jsonText(run["id"])
}

// jsonText is a JSON value as Python's str() writes it, an integral number without a fraction.
func jsonText(v any) string {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return fmt.Sprintf("%d", int64(f))
	}
	return text(v)
}

// toolItems are the items of a GitHub tool's list answer: the list itself, or its key list
// (work_tickets.py `tool_items`).
func toolItems(data any, key string) []map[string]any {
	if o, ok := data.(map[string]any); ok {
		data = o[key]
	}
	list, _ := data.([]any)
	var items []map[string]any
	for _, item := range list {
		if o, ok := item.(map[string]any); ok {
			items = append(items, o)
		}
	}
	return items
}

// recordedPullNumber is the number of the branch's pull request as `stop-check --pull` recorded it;
// 0 without (work_tickets.py `recorded_pull_number`).
func recordedPullNumber(root, branch string) int {
	data, err := os.ReadFile(filepath.Join(root, ".se", "work", "pull-request.json"))
	if err != nil {
		return 0
	}
	var recorded map[string]any
	if json.Unmarshal(data, &recorded) != nil || recorded["branch"] != branch {
		return 0
	}
	n, _ := recorded["number"].(float64)
	return int(n)
}

// readPlatformRuns are the work pull request's check runs and the jobs the report links, as GitHub
// answers them: the hand-off file checkRuns (the answer of pull_request_read get_check_runs), else
// gh, else kern's relay; with why they could not be read, where they could not (work_tickets.py
// `read_platform_runs`).
func readPlatformRuns(ctx context.Context, out *Feedback, root, branch string, linked []string, checkRuns string) ([]map[string]any, string) {
	if checkRuns != "" {
		data, err := os.ReadFile(checkRuns)
		var answer any
		if err == nil {
			err = json.Unmarshal(data, &answer)
		}
		if err != nil {
			return nil, fmt.Sprintf("%s is no check-run answer (%v)", checkRuns, err)
		}
		return toolItems(answer, "check_runs"), ""
	}
	remote := RemoteRepo(ctx, root, "origin")
	if remote == "" {
		return nil, "the checkout has no origin remote"
	}
	if GhUsable(ctx, out) {
		door := GitHub{Root: root, Repo: remote}
		head := branch
		if published, err := publishedRef(ctx, root, branch); err == nil {
			if sha, err := git.Run(ctx, root, "rev-parse", "--verify", "--quiet", published); err == nil && strings.TrimSpace(sha) != "" {
				head = strings.TrimSpace(sha)
			}
		}
		answer, err := door.API(ctx, out, "GET", "commits/"+head+"/check-runs?per_page=100", nil)
		if err != nil {
			return nil, fmt.Sprintf("gh could not read them (%s)", err)
		}
		runs := toolItems(answer, "check_runs")
		var jobs []map[string]any
		for _, job := range linked {
			seen := false
			for _, run := range runs {
				seen = seen || jobID(run) == job
			}
			if seen {
				continue
			}
			answer, err := door.API(ctx, out, "GET", "actions/jobs/"+job, nil)
			if err != nil {
				return nil, fmt.Sprintf("gh could not read them (%s)", err)
			}
			o, _ := answer.(map[string]any)
			jobs = append(jobs, o)
		}
		return append(runs, jobs...), ""
	}
	pull := recordedPullNumber(root, branch)
	relay := relayFor(ctx, root)
	if relay == nil || pull == 0 {
		why := "gh is not usable"
		if relay == nil {
			why += " and kern's relay does not serve the checkout"
		}
		if pull == 0 {
			why += "; no pull request is recorded for the branch (stop-check --pull)"
		}
		return nil, why
	}
	owner, name, _ := strings.Cut(slug(remote), "/")
	path, err := relay.AnswerFile("checks", owner, name, pull, "check runs")
	if err != nil {
		return nil, err.Error()
	}
	data, err := os.ReadFile(path)
	var answer any
	if err == nil {
		err = json.Unmarshal(data, &answer)
	}
	if err != nil {
		return nil, err.Error()
	}
	return toolItems(answer, "check_runs"), ""
}

// platformWarning is the warning field-report --check prints where the branch changes
// platform-specific code and the field report links no green kern-platforms job of each leg; ""
// otherwise. It names the files, the legs and their jobs as read; it never refuses
// (work_tickets.py `platform_warning`).
func platformWarning(ctx context.Context, out *Feedback, root, report, checkRuns string) string {
	legs := platformLegs(root)
	if len(legs) == 0 {
		return ""
	}
	changed := platformChanges(ctx, root)
	if len(changed) == 0 {
		return ""
	}
	var linked []string
	for _, m := range jobLink.FindAllStringSubmatch(report, -1) {
		if !contains(linked, m[2]) {
			linked = append(linked, m[2])
		}
	}
	runs, unread := readPlatformRuns(ctx, out, root, currentBranch(ctx, root), linked, checkRuns)
	names := map[string]bool{}
	var missing []string
	for _, leg := range legs {
		name := platformJob + " (" + leg + ")"
		names[name] = true
		green := false
		for _, run := range runs {
			green = green || run["name"] == name && run["conclusion"] == "success" && contains(linked, jobID(run))
		}
		if !green {
			missing = append(missing, leg)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	var seen []string
	for _, run := range runs {
		if !names[text(run["name"])] {
			continue
		}
		state := firstText(run["conclusion"], run["status"], "unknown")
		seen = append(seen, strings.TrimRight(fmt.Sprintf("%s %s %s", pyStr(run["name"]), state, firstText(run["html_url"], run["details_url"], "")), " "))
	}
	tail := "The work pull request has no such leg yet."
	switch {
	case len(seen) > 0:
		tail = "The legs as read: " + strings.Join(seen, "; ") + "."
	case unread != "":
		tail = "No leg could be read: " + unread + "; read them with pull_request_read get_check_runs and pass its answer as field-report --check --check-runs <file>."
	}
	return fmt.Sprintf("Warning: this branch changes platform-specific code (%s), and its field report links no green %s job for %s. Wait until the work pull request's own %s legs pass, link their jobs in the report, check it again and deliver (guidance note platform-code-legs). %s",
		strings.Join(changed, ", "), platformJob, strings.Join(missing, ", "), platformJob, tail)
}

// firstText is the first of values that is a non-empty text, as Python's `a or b or c` reads them.
func firstText(values ...any) string {
	for _, v := range values {
		if s := text(v); s != "" {
			return s
		}
	}
	return ""
}
