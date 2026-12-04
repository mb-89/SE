package template

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"kern/v4/git"
)

// The field report's check against SE's pull request template (work_tickets.py
// `field_report_problems`): the engine's checker `field_report` asks it as the structure alone, and
// the delivery component's field-report --check with the work issue, whose evidence rows and owner
// steps it checks itself.

// fieldReportProblems is work_tickets.py `field_report_problems` as the template engine's checker
// asks it: without the work issue (the engine passes issue_body None) and without a version, the
// report's structure against the pull request template of the checkout the instance serves
// (PullTemplateHome) and the standing questions of the templates it reads.
func fieldReportProblems(body string) ([]string, error) {
	s.mu.Lock()
	root, templates := s.root, s.templates
	s.mu.Unlock()
	absolute, _ := filepath.Abs(root)
	return reportProblems(body, FieldReportCheck{SE: seCheckout(), Root: absolute, Templates: templates}, "")
}

// FieldReportCheck is what FieldReportProblems holds a field report to beside its template.
type FieldReportCheck struct {
	SE        string  // SE's folder, whose pull request template a project without its own follows, and whose standing questions are the report's
	Root      string  // the checkout the report is of, whose own pull request template wins where it keeps one; "" for SE's
	Templates string  // the folder --templates named, whose standing questions are read in place of SE's; "" for none
	Issue     bool    // the work issue's body was given: the report must name it, not an authorized fix
	Breaking  bool    // the given work issue's Package kind marks a breaking change (work_tickets.py `is_breaking`)
	Version   *[3]int // the project's version, which decides the kind a breaking change takes; nil for none
}

// FieldReportProblems is work_tickets.py `field_report_problems` but for the work issue's evidence
// rows and owner steps, which its caller, the reader of the work issue, appends: where the field
// report body departs from its pull request template (PullTemplateHome), the one owner of its
// template, judged by the template as it stood at the commit its **Tested against** names where
// that checkout holds it there (`frozen_at`), else as it stands.
func FieldReportProblems(body string, c FieldReportCheck) ([]string, error) {
	return reportProblems(body, c, frozenAt(c.pullHome(), body))
}

// pullHome is the folder whose pull request template the report follows: with --templates, the
// checkout holding that folder where it keeps one (SE's, where it names SE's templates), else SE's;
// without, PullTemplateHome of the report's checkout.
func (c FieldReportCheck) pullHome() string {
	if c.Templates != "" {
		return PullTemplateHome(filepath.Dir(filepath.Clean(c.Templates)), c.SE)
	}
	return PullTemplateHome(c.Root, c.SE)
}

// testedAgainst is work_tickets.py TESTED_AGAINST_PATTERN, its lookahead `(?=[ \t]|$)` read as a
// match of the character after the commit.
var testedAgainst = regexp.MustCompile("(?m)\\*\\*Tested against `[^`\\n]+`:\\*\\*[ \\t]*`?([0-9a-f]{7,40})`?(?:[ \\t]|$)")

var (
	templatesAtMu sync.Mutex
	templatesAt   = map[string]*string{}
)

// templateAt is work_tickets.py `template_at`: SE's pull request template at commit of its checkout
// se, nil where it holds none there.
func templateAt(se, commit string) *string {
	key := se + "\x00" + commit
	templatesAtMu.Lock()
	defer templatesAtMu.Unlock()
	if text, ok := templatesAt[key]; ok {
		return text
	}
	var found *string
	if text, err := git.Run(context.Background(), "", "-C", se, "show", commit+":"+fieldReportTemplate); err == nil &&
		strings.Contains(text, reportBegin) && strings.Contains(text, reportEnd) {
		found = &text
	}
	templatesAt[key] = found
	return found
}

// frozenAt is work_tickets.py `frozen_at`: the commit body names as **Tested against**, where SE's
// checkout se holds its pull request template there; "" otherwise.
func frozenAt(se, body string) string {
	m := testedAgainst.FindStringSubmatch(body)
	if m == nil || templateAt(se, m[1]) == nil {
		return ""
	}
	return m[1]
}

// standingQuestionsAt is the standing questions of c: those of the folder c.Templates names where
// it names one, else of SE's folder c.SE as they stood at commit at where it holds the block there,
// else as its working tree holds them (work_tickets.py `standing_questions`).
func standingQuestionsAt(c FieldReportCheck, at string) (*Template, error) {
	se, folder := c.SE, filepath.Join(c.SE, TemplatesFolder)
	if c.Templates != "" {
		folder, at = c.Templates, ""
	}
	if at != "" {
		if files := gitFilesAt(se, at); len(files) > 0 {
			own, err := Load(Layer{SERepository, files, func(name string) string { return TemplatesFolder + "/" + name }})
			if block, ok := own[standingQuestionsName]; err == nil && ok {
				return block, nil
			}
		}
	}
	own, err := LoadFolder(folder, SERepository)
	if err != nil {
		return nil, err
	}
	block, ok := own[standingQuestionsName]
	if !ok {
		return nil, fail("templates: %s has no template %s", folder, standingQuestionsName)
	}
	return block, nil
}

// FieldReportTemplate is work_tickets.py `field_report_template`: the pull request template of c
// (PullTemplateHome), the field report's one template, markers included, its standing-questions
// placeholder replaced by the standing questions, each a `###` section.
func FieldReportTemplate(c FieldReportCheck) (string, error) {
	text, _, err := fieldReportTemplateAt(c, "")
	return text, err
}

// fieldReportTemplateAt is FieldReportTemplate as it stood at commit at ("": as it stands), with
// its standing questions.
func fieldReportTemplateAt(c FieldReportCheck, at string) (string, *Template, error) {
	home := c.pullHome()
	var found *string
	if at != "" {
		found = templateAt(home, at)
	}
	var text string
	if found != nil {
		text = *found
	} else {
		path := filepath.Join(home, filepath.FromSlash(fieldReportTemplate))
		data, err := os.ReadFile(path)
		if err != nil {
			return "", nil, refuseWith("Field-report template not found: %s: %v; pass --se <se> naming SE's folder, or keep the project's own %s", path, err, fieldReportTemplate)
		}
		text = string(data)
	}
	if home != c.SE {
		at = "" // a commit of the project's, which SE's folder does not hold
	}
	block, err := standingQuestionsAt(c, at)
	if err != nil {
		return "", nil, err
	}
	return strings.Replace(text, questionsPlaceholder, strings.TrimRight(sectionsOf(block, 3), "\n"), 1), block, nil
}

// reportProblems is the field report body's problems against the pull request template of c, as
// it stood at commit at ("": as it stands).
func reportProblems(body string, c FieldReportCheck, at string) ([]string, error) {
	text, block, err := fieldReportTemplateAt(c, at)
	if err != nil {
		return nil, err
	}
	template, err := reportIn(text, fieldReportTemplateN)
	if err != nil {
		return nil, err
	}
	report := map[string][]string{}
	for _, s := range orderedSections(body) {
		report[casefold(s.heading)] = s.lines
	}
	var problems []string
	authorizedFix, headerProblem := reportIssue(body)
	if c.Issue && authorizedFix && headerProblem == "" {
		headerProblem = "a numbered work issue body was supplied, but the header says this is an authorized fix without a work issue"
	}
	if headerProblem != "" {
		problems = append(problems, headerProblem)
	}
	for _, s := range orderedSections(template) {
		where := fmt.Sprintf("section \"## %s\"", s.heading)
		if s.heading == "" {
			where = "header (above the first section)"
		}
		lines, ok := report[casefold(s.heading)]
		if !ok {
			problems = append(problems, fmt.Sprintf("missing %s; the template has the heading \"## %s\"", where, s.heading))
			continue
		}
		text := htmlComment.ReplaceAllString(strings.Join(lines, "\n"), "")
		raw := strings.Join(s.lines, "\n")
		expected := splitLines(htmlComment.ReplaceAllString(raw, ""), false)
		if strings.Contains(raw, `"None"`) && casefold(strings.TrimRight(strip(text), ".")) == "none" {
			continue
		}
		for _, line := range expected {
			for _, m := range boldLabel.FindAllStringSubmatch(line, -1) {
				if !labelPattern(m[1]).MatchString(text) {
					problems = append(problems, fmt.Sprintf("%s: missing \"**%s**\"; the template's line: %s", where, m[1], strip(line)))
				}
			}
		}
		for _, line := range expected {
			if strings.HasPrefix(strip(line), "|") {
				problems = append(problems, tableProblems(where, strip(line), text)...)
				break
			}
		}
	}
	if lines, ok := report[casefold(questionsSection)]; ok {
		for _, f := range Check(block, Parse(block, strings.Join(lines, "\n"), nil), nil) {
			if f.Severity == Refuse {
				where := block.Path
				if where == "" {
					where = standingQuestionsName
				}
				problems = append(problems, fmt.Sprintf(`section "## %s": %s (one "### <question>" per standing question, %s; "None" answers one that does not apply)`, questionsSection, strings.ReplaceAll(f.Fix, "`## ", "`### "), where))
			}
		}
	}
	header := strings.Join(report[""], "\n")
	templateHeader := firstSection.Split(htmlComment.ReplaceAllString(template, ""), 2)[0]
	var seen []string
	for _, placeholder := range headerPlaceholder.FindAllString(templateHeader, -1) {
		if in(placeholder, seen) {
			continue
		}
		seen = append(seen, placeholder)
		if strings.Contains(header, placeholder) && placeholder != "<tip>" {
			problems = append(problems, fmt.Sprintf("header (above the first section): unfilled placeholder %s; replace it with its value", placeholder))
		}
	}
	if branchTip(header) == "" {
		problems = append(problems, "header (above the first section): Branch tip must be the branch's commit; field-report --check --worktree <worktree> fills it from the branch")
	}
	problems = append(problems, releaseKindProblems(body, c.Issue && c.Breaking, c.Version)...)
	problems = append(problems, kindsProblems(body)...)
	if m := resultLine.FindStringSubmatch(header); m == nil {
		problems = append(problems, `header (above the first section): Result must be exactly complete or partial, as "**Result:** complete" or "**Result:** partial"`)
	} else if authorizedFix && !c.Issue {
		notDelivered := casefold(strings.TrimRight(strip(htmlComment.ReplaceAllString(strings.Join(report["not delivered"], "\n"), "")), "."))
		if m[1] != "complete" || notDelivered != "none" {
			problems = append(problems, "an authorized fix without a work issue must be complete and have `None` under `## Not delivered`; use a work issue for partial work")
		}
	}
	return problems, nil
}

// reportIssue is work_tickets.py `field_report_issue` as `field_report_problems` reads it: whether
// the header's first line declares an authorized fix, or the problem where it names no work issue.
func reportIssue(body string) (authorizedFix bool, problem string) {
	first := headerLine(body)
	if workIssueLine.MatchString(first) {
		return false, ""
	}
	if authorizedFixLine.MatchString(first) {
		return true, ""
	}
	return false, "Field report header must say `**Work issue:** #<n>` or exactly `**Work issue:** none, authorized fix`"
}

// headerLine is the first line of the field report's header with words, its comments aside.
func headerLine(body string) string {
	header := htmlComment.ReplaceAllString(ReportHeader(body), "")
	for _, line := range splitLines(header, false) {
		if strip(line) != "" {
			return line
		}
	}
	return ""
}

func fieldReportChecker(v any, kw map[string]any) (any, error) {
	if kw["issue_body"] != nil {
		return nil, &fault{"NotImplementedError", "the Go engine checks a field report without its work issue"}
	}
	return fieldReportProblems(str(v))
}

// branchTip is the commit work_tickets.py BRANCH_TIP_PATTERN finds,
// `\*\*Branch tip:\*\*[ \t]*`?([0-9a-f]{7,40})`?(?=[ \t\r]|$)` with MULTILINE.
func branchTip(text string) string {
	const label = "**Branch tip:**"
	for at := 0; ; {
		i := strings.Index(text[at:], label)
		if i < 0 {
			return ""
		}
		p := at + i + len(label)
		at = at + i + 1
		for p < len(text) && (text[p] == ' ' || text[p] == '\t') {
			p++
		}
		if p < len(text) && text[p] == '`' {
			p++
		}
		n := 0
		for p+n < len(text) && (text[p+n] >= '0' && text[p+n] <= '9' || text[p+n] >= 'a' && text[p+n] <= 'f') {
			n++
		}
		if n < 7 || n > 40 {
			continue
		}
		p += n
		ends := func(i int) bool {
			return i == len(text) || text[i] == ' ' || text[i] == '\t' || text[i] == '\r' || text[i] == '\n'
		}
		if ends(p) || text[p] == '`' && ends(p+1) {
			return text[p-n : p]
		}
	}
}

// releaseKindProblems is work_tickets.py `release_kind_problems`: issueBreaking says whether a
// work issue was given that marks a breaking change, version is the project's (nil for none, and
// a breaking change then takes minor).
func releaseKindProblems(body string, issueBreaking bool, version *[3]int) []string {
	header := htmlComment.ReplaceAllString(strings.Join(orderedSections(body)[0].lines, "\n"), "")
	where := "header (above the first section): Release kind"
	m := releaseKind.FindStringSubmatch(header)
	if m == nil {
		return []string{where + " is missing; write **Release kind:** patch|minor|major — <reason>, what changed decides it (work model, Release kind)"}
	}
	kind, reason := m[1], strip(m[2])
	var problems []string
	if !in(kind, releaseOrder) {
		problems = append(problems, fmt.Sprintf("%s %s must be one of %s", where, repr(kind), joinStrings(releaseOrder)))
	}
	if reason == "" {
		problems = append(problems, where+" needs a one-line reason after the kind")
	}
	least := BreakingKind(version)
	if at := indexOf(kind, releaseOrder); at >= 0 && at < indexOf(least, releaseOrder) {
		takes := least
		if least != "major" {
			takes = least + " below 1.0.0"
		}
		removed := htmlComment.ReplaceAllString(strings.Join(sectionContent(body, removedSection), "\n"), "")
		for _, line := range splitLines(removed, false) {
			if breakingLine.MatchString(line) {
				problems = append(problems, fmt.Sprintf("%s is %s, but section \"## %s\" lists a breaking change, which is %s: %s", where, kind, removedSection, takes, strip(line)))
			}
		}
		if issueBreaking {
			problems = append(problems, fmt.Sprintf("%s is %s, but the work issue's Package kind marks a breaking change, which is %s", where, kind, takes))
		}
	}
	return problems
}

// BreakingKind is work_tickets.py `breaking_kind`: the release kind a breaking change takes at
// the project's version, major from 1.0.0 on, minor below it and where no version is read.
func BreakingKind(version *[3]int) string {
	if version != nil && version[0] >= 1 {
		return "major"
	}
	return "minor"
}

// indexOf is item's place in items, -1 where it is none of them.
func indexOf(item string, items []string) int {
	for i, x := range items {
		if x == item {
			return i
		}
	}
	return -1
}

// sectionContent is work_tickets.py `section_content`: the lines under each heading that starts
// with the name.
func sectionContent(content, name string) []string {
	var selected []string
	active := false
	for _, line := range splitLines(content, false) {
		if m := sectionLine.FindStringSubmatch(line); m != nil {
			active = strings.HasPrefix(casefold(strip(m[1])), casefold(name))
			continue
		}
		if active {
			selected = append(selected, line)
		}
	}
	return selected
}

// kindsProblems is component_versions.py `kinds_problems`.
func kindsProblems(body string) []string {
	if _, err := ComponentKinds(body); err != nil {
		return []string{fmt.Sprintf("header (above the first section): %s; write **Component kinds:** <component> patch|minor|major, comma-separated, as se patch", err)}
	}
	return nil
}

// ComponentKinds is component_versions.py `stated_kinds`: the release kind of each component the
// field report's header (above its first section) states on its Component kinds line, none where
// it has none; refused, naming the entry, where one is no `<component> patch|minor|major`.
func ComponentKinds(body string) (map[string]string, error) {
	kinds := map[string]string{}
	header := firstSection.Split(htmlComment.ReplaceAllString(body, ""), 2)[0]
	m := componentKinds.FindStringSubmatch(header)
	if m == nil {
		return kinds, nil
	}
	value, _, _ := strings.Cut(m[1], " — ")
	for _, part := range strings.Split(value, ",") {
		entry := strip(part)
		if entry == "" {
			continue
		}
		parts := words(entry)
		if len(parts) != 2 || !in(parts[1], releaseOrder) {
			return nil, fmt.Errorf("Component kinds entry %s is no <component> patch|minor|major", repr(entry))
		}
		kinds[parts[0]] = parts[1]
	}
	return kinds, nil
}

// ReportIn is the field report a pull request description, or a file holding one, carries between
// its markers; refused, naming where, where it carries none (work_tickets.py `report_in`).
func ReportIn(text, where string) (string, error) { return reportIn(text, where) }

// ReportIssue says whether a field report's header declares an authorized fix, and why it is
// refused where it names neither a work issue nor one (work_tickets.py `field_report_issue`).
func ReportIssue(body string) (authorizedFix bool, problem string) { return reportIssue(body) }

// ReportIssueNumber is the work issue a field report's header names on its first line, 0 where it
// names none (work_tickets.py `field_report_issue`).
func ReportIssueNumber(body string) int {
	m := workIssueLine.FindStringSubmatch(headerLine(body))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// ReportHeader is a field report's header, the lines above its first `## ` section outside code
// fences (work_tickets.py `ordered_sections(body)[0]`).
func ReportHeader(body string) string { return strings.Join(orderedSections(body)[0].lines, "\n") }

// BranchTip is the commit a field report's **Branch tip:** names, "" where it names none
// (work_tickets.py BRANCH_TIP_PATTERN).
func BranchTip(text string) string { return branchTip(text) }

// SectionContent are the lines under each `## ` heading of content that starts with name
// (work_tickets.py `section_content`).
func SectionContent(content, name string) []string { return sectionContent(content, name) }
