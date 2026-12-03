// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"kern/v4/git"
	"se/components/delegation"
	"se/components/template"
)

// field-report: draft the field report a pull request description carries, laid out as SE's pull
// request template lays it out, or check one against it (work_tickets.py `field-report`). The
// template's structure is the template engine's check (template.FieldReportProblems); what the work
// issue adds to it, its evidence rows and owner steps, is checked here, against the body read again
// at delivery; in a checkout of the report's own Branch the check fills its Branch tip and runs the
// landing's guard (guard.go), and it warns where the branch changes platform code without its legs
// (platform.go).

const (
	fieldReportTemplateName = "the se checkout's .github/pull_request_template.md"
	ownerStepSection        = "Owner step"
	removedSection          = "Removed behaviour, deleted or weakened tests, and authored prose"
	// componentKindsVariable is what kern's release guard reads on a work branch
	// (component_versions.py ENVIRONMENT).
	componentKindsVariable = "SE_COMPONENT_KINDS"
)

var (
	reportBranch    = regexp.MustCompile("\\*\\*Branch:\\*\\*[ \\t]*`([^`\\n]+)`")
	branchTipField  = regexp.MustCompile("(\\*\\*Branch tip:\\*\\*[ \\t]*)(`[^`\\n]*`|\\S*)")
	workIssueName   = regexp.MustCompile(`(?i)\bWork issue:\*{0,2}\s*#(\d+)\b`)
	checkbox        = regexp.MustCompile(`^\s*-\s+\[([ xX])\]\s+(.+?)\s*$`)
	openPoints      = regexp.MustCompile(`(?ms)^<!-- se:open-points ([0-9a-f]{40}) -->\n(.*?)^<!-- se:open-points:end -->[ \t]*(?:\n|\z)`)
	userRequirement = regexp.MustCompile(`(?ms)(^## User requirement[^\n]*\n(?:\s*<!--.*?-->)?\s*\n)>[ \t]*$`)
	versionForm     = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	breakingWord    = regexp.MustCompile(`(?i)\bbreaking\b`)
	kindWord        = regexp.MustCompile(`(?i)\b(patch|minor|feature|feat|fix|perf|chore|docs|test)\b`)
	// ownGitEnvironment removes what points git at another repository than the one -C names: a git
	// hook sets these for its own checkout (work_tickets.py GIT_LOCATION_VARIABLES).
	ownGitEnvironment = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR"}
)

// releaseKinds is the kind each kind of work releases (work_tickets.py RELEASE_KINDS).
var releaseKinds = map[string]string{"feature": "minor", "feat": "minor", "fix": "patch", "perf": "patch",
	"chore": "patch", "docs": "patch", "test": "patch"}

func init() {
	add("field-report", command{
		usage: "[--worktree WORKTREE] (--draft FILE | --check FILE) [--authorized-fix] [--issue-body FILE] " +
			"[--comment-count N --newest-comment ID] [--check-runs FILE] [--component-kinds-to FILE]",
		doc: "draft or check the field report a pull request description carries, laid out as " +
			".github/pull_request_template.md lays it out",
		flags: func(fs *flag.FlagSet) {
			fs.String("worktree", "", "path to the selected worktree; needed except by --check with --issue-body")
			fs.String("draft", "", "write the template, markers included, to FILE with branch, tested commit, branch tip and release kind filled in; reads the work issue unless --authorized-fix is set")
			fs.String("check", "", "only validate the report in FILE against the template, without writing GitHub; refuses a FILE without the markers")
			fs.Bool("authorized-fix", false, "with --draft and no work issue: write `Work issue: none, authorized fix` instead of reading intake's snapshot")
			fs.String("issue-body", "", "with --check: the work issue's body as your GitHub tools read it now (the body, or the issue's JSON); with --draft: the issue's JSON, in place of intake's snapshot")
			fs.String("comment-count", "", "with --check: the work issue's comment count as your GitHub tools read it now; default: read with gh")
			fs.String("newest-comment", "", "with --check: the id of the work issue's newest comment, as your GitHub tools read it now ('' for none)")
			fs.String("check-runs", "", "with --check in a worktree: the work pull request's check runs as pull_request_read get_check_runs answered them; default: read with gh, else from kern's relay")
			fs.String("component-kinds-to", "", "with --check: append the release guard's $SE_COMPONENT_KINDS line, the report's Component kinds, to FILE")
		},
		run: runFieldReport,
	})
}

func runFieldReport(ctx context.Context, c *call) error {
	draft, check := c.set("draft"), c.set("check")
	switch {
	case draft && check:
		return usage(c, "field-report: argument --check: not allowed with argument --draft")
	case !draft && !check:
		return usage(c, "field-report: one of the arguments --draft --check is required")
	}
	var count *int
	if c.set("comment-count") {
		n, err := strconv.Atoi(strings.TrimSpace(c.str("comment-count")))
		if err != nil {
			return usage(c, "field-report: argument --comment-count: invalid int value: %s", pyRepr(c.str("comment-count")))
		}
		count = &n
	}
	root := ""
	if c.set("worktree") {
		r, err := worktree(c.str("worktree"))
		if err != nil {
			return err
		}
		root = r
	}
	out := NewFeedback(c.stderr)
	if check {
		if err := landingsSE(ctx, c.stderr, root, "field-report --check"); err != nil {
			return err
		}
		if c.set("comment-count") != c.set("newest-comment") {
			return refuse("field-report --check: --comment-count and --newest-comment go together")
		}
		var comments *commentState
		if count != nil {
			comments = &commentState{Count: *count, Newest: c.str("newest-comment")}
		}
		file := c.str("check")
		issueBody := ""
		if c.set("issue-body") {
			issueBody = c.str("issue-body")
		}
		checkRuns := ""
		if c.set("check-runs") {
			checkRuns = c.str("check-runs")
		}
		if err := checkFieldReport(ctx, c, out, root, file, issueBody, comments, checkRuns); err != nil {
			return err
		}
		text, err := readFile(file, "field report")
		if err != nil {
			return err
		}
		report, err := template.ReportIn(text, file)
		if err != nil {
			return err
		}
		if authorized, _ := template.ReportIssue(report); authorized {
			fmt.Fprintf(c.stdout, "Field report %s declares an authorized fix without a work issue and follows the template\n", filepath.Base(file))
		} else {
			fmt.Fprintf(c.stdout, "Field report %s follows the template\n", filepath.Base(file))
		}
		if c.set("component-kinds-to") {
			kinds, err := template.ComponentKinds(text)
			if err != nil {
				return refuse("%s", err.Error())
			}
			line := componentKindsVariable + "=" + kindsValue(kinds)
			stream, err := os.OpenFile(c.str("component-kinds-to"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err != nil {
				return err
			}
			_, err = stream.WriteString(line + "\n")
			if closed := stream.Close(); err == nil {
				err = closed
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(c.stdout, "Component kinds for the release guard: %s\n", line)
		}
		return nil
	}
	if root == "" {
		return refuse("field-report --draft needs --worktree <worktree>, the worker's checkout")
	}
	if c.boolean("authorized-fix") && c.set("issue-body") {
		return refuse("field-report --authorized-fix cannot be combined with --issue-body")
	}
	issueFile := ""
	if c.set("issue-body") {
		issueFile = c.str("issue-body")
	}
	if err := draftFieldReport(ctx, root, c.str("draft"), issueFile, c.boolean("authorized-fix")); err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "Drafted %s\n", filepath.Clean(c.str("draft")))
	return nil
}

// kindsValue is the kinds as the release guard reads them: `app=minor,se=patch`
// (component_versions.py `environment_value`).
func kindsValue(kinds map[string]string) string {
	names := make([]string, 0, len(kinds))
	for name := range kinds {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = name + "=" + kinds[name]
	}
	return strings.Join(parts, ",")
}

// checkFieldReport validates the field report in file against the template without writing
// GitHub or, given the issue body, without a worktree; in a worktree with a comments-read or
// body-read record it also refuses comments that arrived after it and a body changed since (read
// with gh, unless comments and the issue body file give them). In a worktree its Branch tip is
// first set to the branch's commit, and the report is held to the branch's platform code, with a
// warning, never a refusal (work_tickets.py `check_field_report`).
func checkFieldReport(ctx context.Context, c *call, out *Feedback, root, file, issueBodyFile string, comments *commentState, checkRuns string) error {
	var issueBody *string
	if issueBodyFile != "" {
		body, err := delegation.IssueBodyText(issueBodyFile)
		if err != nil {
			return err
		}
		issueBody = &body
	} else if root != "" {
		snapshot, err := delegation.LoadSnapshot(root)
		if err != nil {
			return err
		}
		if snapshot != nil {
			body := delegation.Str(snapshot.Get("body"))
			issueBody = &body
		}
	}
	if issueBody == nil {
		text, err := readFile(file, "field report")
		if err != nil {
			return err
		}
		report, err := template.ReportIn(text, file)
		if err != nil {
			return err
		}
		if number := template.ReportIssueNumber(report); number != 0 {
			if root == "" {
				return refuse("field-report --check: the report names work issue #%d; pass --issue-body <file>, or --worktree <worktree> to read intake's snapshot", number)
			}
			return refuse("field-report --check: the report names work issue #%d; run intake, or save the work issue's body to a file and pass --issue-body", number)
		}
	}
	if root != "" && issueBody != nil {
		recorded, err := loadCommentsRead(root)
		if err != nil {
			return err
		}
		bodyRead, err := loadBodyRead(root)
		if err != nil {
			return err
		}
		if comments != nil || recorded != nil || bodyRead != nil {
			// Read the issue again at delivery: the evidence gate checks against the body as it is
			// now, not as intake saved it (bodyAtDelivery).
			snapshot, err := delegation.LoadSnapshot(root)
			if err != nil {
				return err
			}
			text, err := readFile(file, "field report")
			if err != nil {
				return err
			}
			issue := "named in the field report"
			if snapshot != nil {
				issue = delegation.Str(snapshot.Get("url"))
			} else if m := workIssueName.FindStringSubmatch(text); m != nil {
				issue = "#" + m[1]
			}
			var given *string
			if issueBodyFile != "" {
				given = issueBody
			}
			body, err := checkIssueRead(ctx, ghDoor(root, out), root, comments, given, issue)
			if err != nil {
				return err
			}
			if err := bodyAtDelivery(c, root, body); err != nil {
				return err
			}
			issueBody = &body
		}
	}
	report, err := checkedReport(ctx, root, file, issueBody)
	if err != nil {
		return err
	}
	if root != "" {
		if warning := platformWarning(ctx, out, root, report, checkRuns); warning != "" {
			fmt.Fprintln(c.stdout, warning)
		}
	}
	return nil
}

// checkedReport is the field report file carries between its markers (a worker's draft or a whole
// pull request description), refused where it departs from its template or misses evidence against
// issueBody. In a checkout of the report's own Branch, the pull request's head branch, its Branch tip
// is first set to that branch's commit and written back, and the landing's guard runs against it,
// so a delivery shows the refusal the landing would. Any other checkout (the main checkout an
// integrator reads a pull request in) leaves the file and its Branch tip as they are
// (work_tickets.py `checked_report`).
func checkedReport(ctx context.Context, root, file string, issueBody *string) (string, error) {
	text, err := readFile(file, "field report")
	if err != nil {
		return "", err
	}
	branch := ""
	if root != "" {
		branch = ownBranch(ctx, root, text)
		text = withBranchTip(ctx, root, text)
	}
	report, err := template.ReportIn(text, "Field report "+filepath.Base(file))
	if err != nil {
		return "", err
	}
	versionRoot := root
	if versionRoot == "" {
		versionRoot, _ = os.Getwd()
	}
	version, err := projectVersion(versionRoot)
	if err != nil {
		return "", err
	}
	problems, err := fieldReportProblems(versionRoot, report, issueBody, version)
	if err != nil {
		return "", err
	}
	if len(problems) > 0 {
		return "", fieldReportError(filepath.Base(file), problems)
	}
	if branch != "" {
		if _, err := guard(ctx, root, branch, report); err != nil {
			return "", err
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			return "", err
		}
	}
	return report, nil
}

// fieldReportError is the refusal of the field report name for its problems.
func fieldReportError(name string, problems []string) error {
	lines := make([]string, len(problems))
	for i, p := range problems {
		lines[i] = "- " + p
	}
	return refuse("Field report %s does not follow the template %s:\n%s", name, fieldReportTemplateName, strings.Join(lines, "\n"))
}

// fieldReportProblems is work_tickets.py `field_report_problems`: where the field report body
// departs from SE's pull request template (the template engine's check) and, given the work issue's
// body, from its evidence gate and its owner steps; the open points a review left on the report's
// Branch tip are no requirement it delivers.
func fieldReportProblems(root, body string, issueBody *string, version *[3]int) ([]string, error) {
	check := template.FieldReportCheck{SE: SE(), Root: root, Version: version}
	issue := ""
	if issueBody != nil {
		issue = withoutOpenPoints(*issueBody, template.BranchTip(template.ReportHeader(body)))
		check.Issue, check.Breaking = true, isBreaking(issue)
	}
	problems, err := template.FieldReportProblems(body, check)
	if err != nil {
		return nil, err
	}
	if issueBody != nil {
		problems = append(problems, evidenceErrors(issue, body)...)
		problems = append(problems, ownerStepProblems(body, issue)...)
	}
	return problems, nil
}

// withoutOpenPoints is body without the open points a review left on commit tip: that commit lands
// without them, as work for after it (work_tickets.py `without_open_points`).
func withoutOpenPoints(body, tip string) string {
	if tip == "" {
		return body
	}
	return openPoints.ReplaceAllStringFunc(body, func(block string) string {
		if sameCommit(openPoints.FindStringSubmatch(block)[1], tip) {
			return ""
		}
		return block
	})
}

// evidenceItem is an item a field report needs a row for, with the issue section that lists it.
type evidenceItem struct{ item, where string }

// evidenceItems are the items a field report needs a row for: each numbered requirement, then each
// acceptance item (work_tickets.py `field_report_evidence_items`).
func evidenceItems(body string) []evidenceItem {
	var items []evidenceItem
	for _, r := range delegation.Requirements(body) {
		items = append(items, evidenceItem{fmt.Sprintf("Requirement %d", r.Number), r.Section})
	}
	n := 0
	for _, line := range strings.Split(delegation.IssueSection(body, "acceptance"), "\n") {
		if checkbox.MatchString(line) {
			n++
			items = append(items, evidenceItem{fmt.Sprintf("Acceptance %d", n), "Acceptance"})
		}
	}
	return items
}

// evidenceErrors is the evidence gate: each requirement and acceptance item of the work issue with
// no evidence row under the report's Delivered and not named under its Not delivered
// (work_tickets.py `field_report_evidence_errors`).
func evidenceErrors(issueBody, report string) []string {
	var rows [][]string
	for _, line := range template.SectionContent(report, "delivered") {
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			var row []string
			for _, cell := range strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|") {
				row = append(row, strings.TrimSpace(cell))
			}
			rows = append(rows, row)
		}
	}
	notDelivered := strings.Join(template.SectionContent(report, "not delivered"), "\n")
	var missing []string
	for _, e := range evidenceItems(issueBody) {
		item := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(e.item) + `(?:\b|:)`)
		evidence := false
		for _, row := range rows {
			evidence = evidence || len(row) >= 4 && item.MatchString(row[0]) && row[len(row)-1] != ""
		}
		named := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(e.item) + `\b`).MatchString(notDelivered)
		if evidence || named {
			continue
		}
		if e.where == "Requirements" || e.where == "Acceptance" {
			missing = append(missing, e.item)
		} else {
			missing = append(missing, fmt.Sprintf("%s (under \"%s\")", e.item, e.where))
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return []string{"missing evidence for: " + strings.Join(missing, "; ")}
}

// ownerStepProblems are the work issue's owner steps its field report's "## Owner step" section
// does not carry, compared without case and spacing (work_tickets.py `owner_step_problems`).
func ownerStepProblems(report, issueBody string) []string {
	plain := func(text string) string { return strings.ToLower(strings.Join(strings.Fields(text), " ")) }
	carried := plain(htmlComment.ReplaceAllString(delegation.BodySection(report, ownerStepSection), ""))
	var problems []string
	for _, step := range delegation.OwnerSteps(issueBody) {
		if !strings.Contains(carried, plain(step)) {
			problems = append(problems, fmt.Sprintf("section \"## %s\" does not carry the work issue's owner step: %s", ownerStepSection, step))
		}
	}
	return problems
}

// isBreaking says whether a work issue marks a breaking change: the word in its Package kind
// section (work_tickets.py `is_breaking`).
func isBreaking(issueBody string) bool {
	return breakingWord.MatchString(htmlComment.ReplaceAllString(delegation.IssueSection(issueBody, "Package kind"), ""))
}

// defaultReleaseKind is the kind field-report --draft proposes: where the work issue marks a
// breaking change, the kind one takes at version; else by an old name's `<type>/` prefix, else by
// the first release kind (patch, minor) or kind of work its Package kind names; "" where none names
// one (work_tickets.py `default_release_kind`).
func defaultReleaseKind(branch, issueBody string, version *[3]int) string {
	if isBreaking(issueBody) {
		return template.BreakingKind(version)
	}
	if prefix, _, found := strings.Cut(branch, "/"); found {
		return releaseKinds[prefix]
	}
	kind := htmlComment.ReplaceAllString(delegation.IssueSection(issueBody, "Package kind"), "")
	m := kindWord.FindStringSubmatch(kind)
	if m == nil {
		return ""
	}
	word := strings.ToLower(m[1])
	if mapped, ok := releaseKinds[word]; ok {
		return mapped
	}
	return word
}

// currentBranch is the branch checked out in root, "" where it is detached or no checkout.
func currentBranch(ctx context.Context, root string) string {
	out, err := git.RunEnv(ctx, root, ownGitEnvironment, "branch", "--show-current")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// branchTip is the commit the branch checked out in root is at, read from root itself whatever
// repository the environment's GIT_DIR names; "" without one (work_tickets.py `branch_tip`).
func branchTip(ctx context.Context, root string) string {
	out, err := git.RunEnv(ctx, root, ownGitEnvironment, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// ownBranch is the branch checked out in root where it is the one the field report in body names as
// its Branch, the pull request's head branch; "" anywhere else, the main checkout among it
// (work_tickets.py `own_branch`).
func ownBranch(ctx context.Context, root, body string) string {
	named := reportBranch.FindStringSubmatch(body)
	branch := currentBranch(ctx, root)
	if named == nil || branch == "" || named[1] != branch {
		return ""
	}
	return branch
}

// withBranchTip is body with its Branch tip set to the branch's commit in root, the one value it
// records; unchanged where root has no commit, or has another branch checked out than the report's
// Branch: the tip comes only from the pull request's head branch (work_tickets.py `with_branch_tip`).
func withBranchTip(ctx context.Context, root, body string) string {
	if ownBranch(ctx, root, body) == "" {
		return body
	}
	tip := branchTip(ctx, root)
	at := branchTipField.FindStringSubmatchIndex(body)
	if tip == "" || at == nil {
		return body
	}
	return body[:at[0]] + body[at[2]:at[3]] + "`" + tip + "`" + body[at[1]:]
}

// testedMain is the newest integration-branch commit merged into the branch, local or remote alike
// (work_tickets.py `tested_main`).
func testedMain(ctx context.Context, root string) (string, error) {
	target, err := IntegrationBranch(root)
	if err != nil {
		return "", err
	}
	var refs []string
	for _, ref := range []string{target, "origin/" + target} {
		if _, err := git.Run(ctx, root, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
			refs = append(refs, ref)
		}
	}
	var base string
	if len(refs) > 0 {
		out, err := git.Run(ctx, root, append([]string{"merge-base", "HEAD"}, refs...)...)
		if err == nil {
			base = strings.TrimSpace(out)
		}
	}
	if base == "" {
		return "", refuse("work_tickets.py: cannot find the %s commit merged into this branch; run work_tickets.py sync first", target)
	}
	out, _ := git.Run(ctx, root, "rev-parse", "--short", base)
	return strings.TrimSpace(out), nil
}

// versionFile is the one file that owns the project's version (docs/settings.md "Project
// settings"): release.toml at the root where the repository keeps one, else se.toml; a release.toml
// se.toml `[binary] release` names is that binary's. Refused where release.toml owns it and se.toml
// sets project.version too (work_tickets.py `version_file`).
func versionFile(root string) (string, error) {
	release := filepath.Join(root, "release.toml")
	binary, err := seTable(root, "binary")
	if err != nil {
		return "", err
	}
	named, isText := binary["release"].(string)
	if !isFile(release) || isText && filepath.Clean(named) == "release.toml" {
		return filepath.Join(root, "se.toml"), nil
	}
	project, err := seTable(root, "project")
	if err != nil {
		return "", err
	}
	if _, set := project["version"]; set {
		return "", refuse("%s and project.version in %s both name the project's version; release.toml owns it, so remove version from [project] in se.toml", release, filepath.Join(root, "se.toml"))
	}
	return release, nil
}

// projectVersion is the project's version, from the file that owns it; nil where it names none
// (work_tickets.py `project_version`).
func projectVersion(root string) (*[3]int, error) {
	path, err := versionFile(root)
	if err != nil {
		return nil, err
	}
	var configured any
	var where, remedy string
	if filepath.Base(path) == "release.toml" {
		doc, _, err := readTOML(path)
		if err != nil {
			return nil, refuse("Cannot read %s: %v", path, err)
		}
		configured, where, remedy = doc["version"], "version in "+path, `write it as version = "MAJOR.MINOR.PATCH" on a line of its own`
	} else {
		project, err := seTable(root, "project")
		if err != nil {
			return nil, err
		}
		configured, where, remedy = project["version"], "project.version in "+path, `write it as version = "MAJOR.MINOR.PATCH" under [project], for example "1.0.0"`
	}
	if configured == nil {
		return nil, nil
	}
	text, _ := configured.(string)
	m := versionForm.FindStringSubmatch(text)
	if m == nil {
		return nil, refuse("%s is %s, not MAJOR.MINOR.PATCH; %s", where, pyRepr(configured), remedy)
	}
	var version [3]int
	for i := range version {
		version[i], _ = strconv.Atoi(m[i+1])
	}
	return &version, nil
}

// quoted is text as a Markdown quote, unchanged where every line with words is one already.
func quoted(text string) string {
	lines := strings.Split(text, "\n")
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	all := true
	for _, line := range lines {
		all = all && (strings.HasPrefix(line, ">") || strings.TrimSpace(line) == "")
	}
	if all {
		return text
	}
	for i, line := range lines {
		lines[i] = strings.TrimRight("> "+line, " \t")
	}
	return strings.Join(lines, "\n")
}

// discoveryIndex is the discovery's evidence index in root where intake's --discovery configured
// one (.se/work/discovery.json), relative to root; "" where none is (work_tickets.py
// `discovery_index`).
func discoveryIndex(root string) (string, error) {
	config := filepath.Join(root, ".se", "work", "discovery.json")
	if !isFile(config) {
		return "", nil
	}
	data, err := os.ReadFile(config)
	if err != nil {
		return "", refuse("Cannot read discovery configuration %s: %v", config, err)
	}
	v, err := delegation.Loads(string(data))
	o, isObject := v.(*delegation.Obj)
	if err != nil || !isObject || !o.Has("root") {
		why := "'root'"
		if err != nil {
			why = err.Error()
		}
		return "", refuse("Cannot read discovery configuration %s: %s", config, why)
	}
	configured, isText := o.Get("root").(string)
	if !isText {
		return "", refuse("Discovery configuration %s has an invalid root", config)
	}
	directory := filepath.Join(".se", "work", "probe")
	if configured != "" {
		directory = filepath.FromSlash(configured)
	}
	if filepath.IsAbs(directory) {
		return "", refuse("Discovery output root must be relative to the selected worktree")
	}
	path := filepath.Join(root, directory)
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", refuse("Path escapes the selected worktree: %s", path)
	}
	return filepath.ToSlash(filepath.Join(relative, "evidence.md")), nil
}

// workIssue is the work issue a draft names: from intake's snapshot or the GitHub tools' answer.
func draftIssue(root, issueFile string) (delegation.Issue, error) {
	if issueFile == "" {
		snapshot, err := delegation.RequiredSnapshot(root)
		if err != nil {
			return delegation.Issue{}, err
		}
		return delegation.IssueFromRecord(snapshot), nil
	}
	text, err := readFile(issueFile, "work issue")
	if err != nil {
		return delegation.Issue{}, err
	}
	v, err := delegation.Loads(text)
	if err != nil {
		return delegation.Issue{}, refuse("The work issue %s is no JSON: %v; save the GitHub tool's answer to the file as it came (work-model skill, \"Without gh\")", issueFile, err)
	}
	data, isObject := v.(*delegation.Obj)
	if !isObject || !data.Has("number") || !data.Has("title") {
		return delegation.Issue{}, refuse("The work issue file %s holds no issue: save the answer of your GitHub tools' issue read (number, title, body, html_url) to it", issueFile)
	}
	return delegation.IssueOf(data, []*delegation.Obj{}, false)
}

// draftFieldReport writes the field-report template, markers included, to file with the work
// issue, branch, integration-branch commit, branch tip, proposed release kind and user requirement
// filled in; the work issue from intake's snapshot, or from issueFile, as the session's GitHub
// tools read it. authorizedFix writes the explicit issue-free declaration and never reads a
// snapshot (work_tickets.py `draft_field_report`).
func draftFieldReport(ctx context.Context, root, file, issueFile string, authorizedFix bool) error {
	text, err := template.FieldReportTemplate(template.FieldReportCheck{SE: SE(), Root: root})
	if err != nil {
		return err
	}
	var issue *delegation.Issue
	var branch string
	if authorizedFix {
		snapshot, err := delegation.LoadSnapshot(root)
		if err != nil {
			return err
		}
		if issueFile != "" || snapshot != nil {
			return refuse("field-report --draft --authorized-fix cannot be used with a work issue; draft the report from that issue instead")
		}
		if branch = currentBranch(ctx, root); branch == "" {
			return refuse("field-report --draft --authorized-fix needs a named delivery branch")
		}
		text = strings.Replace(text, "**Work issue:** #<n>", "**Work issue:** none, authorized fix", 1)
	} else {
		read, err := draftIssue(root, issueFile)
		if err != nil {
			return err
		}
		issue = &read
		claimed, err := delegation.ClaimedBranch(SE(), read.Comments)
		if err != nil {
			return err
		}
		if claimed == "" {
			claimed = read.Title
		}
		if branch = currentBranch(ctx, root); branch != claimed {
			return refuse("Branch %s does not match the work issue's claimed branch %s", pyRepr(branch), pyRepr(claimed))
		}
		text = strings.Replace(text, "#<n>", fmt.Sprintf("#%d", read.Number), 1)
	}
	issueBody := ""
	if issue != nil {
		issueBody = issue.Body
	}
	version, err := projectVersion(root)
	if err != nil {
		return err
	}
	if kind := defaultReleaseKind(branch, issueBody, version); kind != "" {
		text = strings.Replace(text, "**Release kind:** <kind>", "**Release kind:** "+kind, 1)
	}
	integration, err := IntegrationBranch(root)
	if err != nil {
		return err
	}
	tested, err := testedMain(ctx, root)
	if err != nil {
		return err
	}
	text = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(text, "<integration branch>", integration), "<branch>", branch), "<commit>", tested)
	if issue != nil {
		if requirement := delegation.IssueSection(issueBody, "user requirement"); requirement != "" {
			if at := userRequirement.FindStringSubmatchIndex(text); at != nil {
				text = text[:at[0]] + text[at[2]:at[3]] + quoted(requirement) + text[at[1]:]
			}
		}
		if steps := delegation.OwnerSteps(issueBody); len(steps) > 0 {
			var b strings.Builder
			b.WriteString("## " + ownerStepSection + "\n\n")
			for _, step := range steps {
				b.WriteString("- " + step + "\n")
			}
			text = strings.Replace(text, FieldReportEnd, b.String()+"\n"+FieldReportEnd, 1)
		}
	}
	index, err := discoveryIndex(root)
	if err != nil {
		return err
	}
	if index != "" {
		text = strings.Replace(text, "## Delivered\n\n", "## Delivered\n\n[Discovery evidence index]("+index+")\n\n", 1)
	}
	stream, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return refuse("[Errno 17] File exists: %s", pyRepr(file))
		}
		return refuse("%v", err)
	}
	_, err = stream.WriteString(withBranchTip(ctx, root, strings.TrimLeft(text, "\n")))
	if closed := stream.Close(); err == nil {
		err = closed
	}
	return err
}
