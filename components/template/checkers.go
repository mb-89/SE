package template

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The adapters' checkers in Go: the port of each check an adapter names (`checker: <module>:<name>`)
// and of what reads the body for it (`extract`), called as the adapter says. A checker answers what its result is: a list of texts for `problems`, any value for
// `truth`, and for `raises` nothing, its refusal the error. A *fault means the adapter is written
// wrong for the checker, never that the text is: the check fails,
// naming it, as Python's raises its TemplateError.

// Checker is an adapter's check, called with the value the body gives and the keywords the adapter
// sets.
type Checker func(value any, keywords map[string]any) (any, error)

// Extractor reads an adapter's value from the body, with the adapter's `extract_with`.
type Extractor func(body string, keywords map[string]any) (any, error)

// Checkers are the adapters' checks the Go engine holds, by the name the template gives. It is
// filled at init: the field report's check checks its standing questions, which reads it again.
var Checkers = map[string]Checker{}

func init() {
	Checkers["deck:pugh_problems"] = func(v any, _ map[string]any) (any, error) { return pughProblems(str(v)), nil }
	Checkers["work_tickets:field_report_problems"] = fieldReportChecker
	Checkers["work_tickets:merge_release_kind"] = mergeReleaseKind
	Checkers["review:checked_report"] = checkedReport
}

// Extractors are the readings an adapter's `extract` names.
var Extractors = map[string]Extractor{
	"work_tickets:report_in": func(body string, kw map[string]any) (any, error) {
		return reportIn(body, str(kw["where"]))
	},
}

// refusal is a Python check's own refusal, such as a QueueError: its text is the finding's fix.
type refusal struct{ msg string }

func (r *refusal) Error() string { return r.msg }

func refuseWith(format string, args ...any) error { return &refusal{fmt.Sprintf(format, args...)} }

// fault is an adapter written wrong for its checker (Python's TypeError, AttributeError and their
// kin): its type and its text.
type fault struct{ kind, msg string }

func (f *fault) Error() string { return f.kind + ": " + f.msg }

// pyWords is review.py `words`: a text stripped, "" for anything else.
func pyWords(v any) string {
	if s, ok := v.(string); ok {
		return strip(s)
	}
	return ""
}

func isBool(v any) bool { _, ok := v.(bool); return ok }

// unknownKeys is sorted(set(given) - set(known)).
func unknownKeys(given Object, known ...string) []string {
	var extra []string
	for _, pair := range given {
		if !in(pair.Key, known) && !in(pair.Key, extra) {
			extra = append(extra, pair.Key)
		}
	}
	sort.Strings(extra)
	return extra
}

// The reading of an adapter's body.

// jsonAfter is the data of the last fenced block after the last line
// that is the marker; nil, false without the marker.
func jsonAfter(body, marker string) (any, bool, error) {
	lines := splitLines(body, true)
	at := -1
	for i, line := range lines {
		if strip(line) == marker {
			at = i
		}
	}
	if at < 0 {
		return nil, false, nil
	}
	rest := strings.Join(lines[at+1:], "")
	blocks := fencedBlocks(rest)
	if len(blocks) == 0 {
		return nil, true, refuseWith("the %s block has no fenced block under it", marker)
	}
	v, err := pyJSON(blocks[len(blocks)-1])
	if err != nil {
		// The parser's words and position differ between Python versions, so the finding
		// names none.
		return nil, true, refuseWith("the %s block is not JSON", marker)
	}
	return v, true, nil
}

// fencedBlocks are the contents of `^(`{3,})[^\n]*\n(.*?)^\1[ \t]*$` (MULTILINE, DOTALL), as
// re.findall gives them.
func fencedBlocks(text string) []string {
	var found []string
	lineStart := func(i int) bool { return i == 0 || text[i-1] == '\n' }
	for p := 0; p < len(text); {
		if !lineStart(p) || !strings.HasPrefix(text[p:], "```") {
			p++
			continue
		}
		run := 0
		for p+run < len(text) && text[p+run] == '`' {
			run++
		}
		newline := strings.IndexByte(text[p:], '\n')
		matched := false
		if newline >= 0 {
			start := p + newline + 1
			for n := run; n >= 3 && !matched; n-- {
				open := strings.Repeat("`", n)
				for q := start; q <= len(text); q++ {
					if !lineStart(q) && q != start {
						continue
					}
					if !strings.HasPrefix(text[q:], open) {
						continue
					}
					end := q + n
					for end < len(text) && (text[end] == ' ' || text[end] == '\t') {
						end++
					}
					if end == len(text) || text[end] == '\n' {
						found = append(found, text[start:q])
						p, matched = end, true
						break
					}
				}
			}
		}
		if !matched {
			p++
		}
	}
	return found
}

// dropped is the value without the keys drop names, "." its own, a key its
// list's items'.
func dropped(v any, drop Object) any {
	o, ok := v.(Object)
	if !ok {
		return v
	}
	o = o.Copy()
	for _, pair := range drop {
		names := stringsOf(pair.Value)
		if pair.Key == "." {
			var kept Object
			for _, item := range o {
				if !in(item.Key, names) {
					kept = append(kept, item)
				}
			}
			if kept == nil {
				kept = Object{}
			}
			o = kept
			continue
		}
		list, ok := o.Value(pair.Key).([]any)
		if !ok {
			continue
		}
		entries := make([]any, len(list))
		for i, entry := range list {
			if e, ok := entry.(Object); ok {
				kept := Object{}
				for _, item := range e {
					if !in(item.Key, names) {
						kept = append(kept, item)
					}
				}
				entries[i] = kept
			} else {
				entries[i] = entry
			}
		}
		o.Set(pair.Key, entries)
	}
	return o
}

// checkerFindings is the checker part of an adapter's findings, after the lines and the
// title rule: read the value as the adapter says, call the checker, and refuse with what it answers.
// An error is the adapter written wrong (Python's TemplateError), or a reading Go holds no port of.
func checkerFindings(t *Template, body string, title any, refuse func(rule, fix, severity string)) error {
	spec := t.Adapter
	noPort := func(name string) error {
		return fail("%s: the Go engine holds no port of %s; port it to components/template (checkers.go)", t.Path, name)
	}
	checker, held := Checkers[t.Checker]
	if !held {
		return noPort(t.Checker)
	}
	var value any
	var err error
	present := true
	marker := str(spec.Value("json_after"))
	switch {
	case truthy(spec.Value("extract")):
		name := str(spec.Value("extract"))
		extract, ok := Extractors[name]
		if !ok {
			return noPort(name)
		}
		kw := map[string]any{}
		if with, ok := spec.Value("extract_with").(Object); ok {
			for _, pair := range with {
				kw[pair.Key] = pair.Value
			}
		}
		value, err = extract(body, kw)
	case truthy(spec.Value("json_after")):
		value, present, err = jsonAfter(body, marker)
	case truthy(spec.Value("sections")):
		return noPort("adapter.sections")
	default:
		value = body
	}
	if f, ok := err.(*fault); ok {
		return fail("%s: its reading failed (%s); fix its adapter", t.Path, f)
	}
	if err != nil {
		refuse("checker", err.Error(), Refuse)
		return nil
	}
	if !present || value == nil {
		missing := Refuse
		if m, ok := spec.Value("missing").(string); ok {
			missing = m
		}
		if missing != "pass" {
			what := ""
			if truthy(spec.Value("json_after")) {
				what = " (no " + marker + " block)"
			}
			refuse("checker", fmt.Sprintf("the body holds nothing for %s to check%s", t.Checker, what), missing)
		}
		return nil
	}
	if drop, ok := spec.Value("drop").(Object); ok {
		value = dropped(value, drop)
	}
	if truthy(spec.Value("when")) {
		holds, ok := Whens[str(spec.Value("when"))]
		if !ok {
			return noPort(str(spec.Value("when")))
		}
		if !holds(value) {
			return nil
		}
	}
	kw := map[string]any{}
	if with, ok := spec.Value("with").(Object); ok {
		for _, pair := range with {
			kw[pair.Key] = pair.Value
		}
	}
	for _, name := range stringsOf(spec.Value("none")) {
		kw[name] = nil
	}
	if as := str(spec.Value("title_as")); truthy(spec.Value("title_as")) {
		if s, ok := title.(string); ok && s != "" {
			kw[as] = s
		} else {
			kw[as] = ""
		}
	}
	if as := str(spec.Value("text_as")); truthy(spec.Value("text_as")) {
		kw[as], value = value, nil
	}
	result := "problems"
	if r, ok := spec.Value("result").(string); ok {
		result = r
	}
	answer, err := checker(value, kw)
	if f, ok := err.(*fault); ok {
		return fail("%s: %s failed (%s); fix its adapter", t.Path, t.Checker, f)
	}
	if err != nil {
		if result != "raises" {
			return fail("%s: %s raised %s", t.Path, t.Checker, err)
		}
		refuse("checker", err.Error(), Refuse)
		return nil
	}
	switch result {
	case "problems":
		if list, ok := answer.([]string); ok {
			for _, problem := range list {
				refuse("checker", problem, Refuse)
			}
		}
	case "truth":
		if !truthy(answer) {
			refuse("checker", str(spec.Value("refusal")), Refuse)
		}
	}
	return nil
}

// work_tickets.py: the field report and the integration's squash commit.

const (
	fieldReportTemplate = ".github/pull_request_template.md"
	reportBegin         = "<!-- se:field-report -->"
	reportEnd           = "<!-- se:field-report:end -->"
	removedSection      = "Removed behaviour, deleted or weakened tests, and authored prose"
	releaseTrailer      = "Release-kind"
	releaseTrailerHelp  = "work_tickets.py release-trailer <branch> --issue-body <file> --pr-description <file> prints it from the field report in the pull request description"
	// pyS is Python's `\s` in a str pattern; pyNotS its `\S`.
	pyS    = `[\t-\r\x1c-\x20\x85\p{Z}]`
	pyNotS = `[^\t-\r\x1c-\x20\x85\p{Z}]`
)

var (
	releaseOrder         = []string{"patch", "minor", "major"}
	fieldReportTemplateN = "the se checkout's " + fieldReportTemplate
	htmlComment          = regexp.MustCompile(`(?s)<!--.*?-->`)
	sectionLine          = regexp.MustCompile(`^##` + pyS + `+(.+?)` + pyS + `*$`)
	resultLine           = regexp.MustCompile(`\*\*Result:\*\*` + pyS + `*(complete|partial)` + pyS + `*(?:\n|$)`)
	releaseKind          = regexp.MustCompile(`\*\*Release kind:\*\*[ \t]*([\p{L}\p{N}_]*)[ \t]*[—–:,-]*[ \t]*([^\n]*)`)
	componentKinds       = regexp.MustCompile(`\*\*Component kinds:\*\*[ \t]*([^\n<]*)`)
	breakingLine         = regexp.MustCompile(`^` + pyS + `*(?:[-*+]` + pyS + `+)?\*\*Breaking:\*\*`)
	boldLabel            = regexp.MustCompile(`\*\*([^*\n]+?:)\*\*`)
	angleName            = regexp.MustCompile(`<[^<>\n]+>`)
	headerPlaceholder    = regexp.MustCompile(`#?<[^<>\n]+>`)
	firstSection         = regexp.MustCompile(`(?m)^## `)
	workIssueLine        = regexp.MustCompile(`(?i)\bWork issue:\*{0,2}` + pyS + `*#(\d+)\b`)
	authorizedFixLine    = regexp.MustCompile(`(?m)^\*\*Work issue:\*\*[ \t]*none, authorized fix(?:[ \t]{2,}\*\*Branch:\*\*|$)`)
	trailerLine          = regexp.MustCompile(`(?m)^` + releaseTrailer + `:[ \t]*(` + pyNotS + `*)[ \t]*$`)
)

// The field report's Retro section nests the standing questions, SE's block template of that name,
// where the pull request template holds the placeholder (work_tickets.py `field_report_template`).
const (
	standingQuestionsName = "standing-questions"
	questionsPlaceholder  = "<!-- se:standing-questions -->"
	questionsSection      = "Retro"
)

// standingQuestions is SE's own template, read from the
// working tree of SE's checkout.
func standingQuestions() (*Template, error) {
	own, err := LoadFolder(filepath.Join(seCheckout(), TemplatesFolder), SERepository)
	if err != nil {
		return nil, err
	}
	block, ok := own[standingQuestionsName]
	if !ok {
		return nil, fail("templates: the se checkout %s has no template %s", seCheckout(), standingQuestionsName)
	}
	return block, nil
}

// sectionsOf is a fielded template's sections at a heading level, each
// field's heading and its instruction comment.
func sectionsOf(t *Template, level int) string {
	var b strings.Builder
	for _, item := range t.Fields {
		if item.InBody() {
			fmt.Fprintf(&b, "%s %s\n\n<!-- %s: %s -->\n\n", strings.Repeat("#", level), item.Heading, item.Name, item.Says)
		}
	}
	return b.String()
}

// reportIn is work_tickets.py `report_in`: the field report between the markers.
func reportIn(text, where string) (string, error) {
	begin := strings.Index(text, reportBegin)
	end := -1
	if begin >= 0 {
		if at := strings.Index(text[begin+len(reportBegin):], reportEnd); at >= 0 {
			end = begin + len(reportBegin) + at
		}
	}
	if begin < 0 || end < 0 {
		return "", refuseWith("%s holds no field report: the report goes between the lines %s and %s of the pull request description, as %s has them; field-report --draft --worktree <worktree> writes them",
			where, reportBegin, reportEnd, fieldReportTemplateN)
	}
	return strings.Trim(text[begin+len(reportBegin):end], "\n") + "\n", nil
}

type section struct {
	heading string
	lines   []string
}

// orderedSections is work_tickets.py `ordered_sections`: the `## ` sections outside code fences.
func orderedSections(body string) []section {
	sections := []section{{"", nil}}
	fenced := false
	for _, line := range splitLines(body, false) {
		if strings.HasPrefix(lstrip(line), "```") {
			fenced = !fenced
		}
		var m []string
		if !fenced {
			m = sectionLine.FindStringSubmatch(line)
		}
		if m != nil {
			sections = append(sections, section{strip(m[1]), nil})
		} else {
			sections[len(sections)-1].lines = append(sections[len(sections)-1].lines, line)
		}
	}
	return sections
}

// tableCells is work_tickets.py `table_cells`: a row's cells, an escaped pipe inside its cell.
func tableCells(line string) []string {
	line = strings.Trim(strip(line), "|")
	var cells []string
	start := 0
	for i := 0; i < len(line); i++ {
		if line[i] == '|' && (i == 0 || line[i-1] != '\\') {
			cells = append(cells, strip(line[start:i]))
			start = i + 1
		}
	}
	return append(cells, strip(line[start:]))
}

func labelPattern(label string) *regexp.Regexp {
	parts := angleName.Split(label, -1)
	for i, part := range parts {
		parts[i] = regexp.QuoteMeta(part)
	}
	return regexp.MustCompile(`\*\*` + strings.Join(parts, `[^*\n]+?`) + `\*\*`)
}

func tableProblems(where, templateHeader, text string) []string {
	width := len(tableCells(templateHeader))
	var rows []string
	for _, line := range splitLines(text, false) {
		if strings.HasPrefix(strip(line), "|") {
			rows = append(rows, strip(line))
		}
	}
	if len(rows) == 0 {
		return []string{fmt.Sprintf("%s: missing its table; the template's header row: %s", where, templateHeader)}
	}
	var problems []string
	got, want := tableCells(rows[0]), tableCells(templateHeader)
	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = casefold(got[i]) == casefold(want[i])
	}
	if !same {
		problems = append(problems, fmt.Sprintf("%s: table header %s does not match the template's %s", where, rows[0], templateHeader))
	}
	for _, row := range rows[1:] {
		if n := len(tableCells(row)); n != width {
			problems = append(problems, fmt.Sprintf("%s: table row %s has %d columns; the template's table has %d: %s", where, row, n, width, templateHeader))
		}
	}
	return problems
}

// fieldReportProblems is work_tickets.py `field_report_problems` without the work issue (the
// template engine passes issue_body None) and without a version: the report's structure against
// SE's pull request template, the one owner of its template.
func fieldReportProblems(body string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(seCheckout(), filepath.FromSlash(fieldReportTemplate)))
	if err != nil {
		return nil, refuseWith("Field-report template not found: %s: %v", fieldReportTemplateN, err)
	}
	block, err := standingQuestions()
	if err != nil {
		return nil, err
	}
	text := strings.Replace(string(data), questionsPlaceholder, strings.TrimRight(sectionsOf(block, 3), "\n"), 1)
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
	if !hasBranchTip(header) {
		problems = append(problems, "header (above the first section): Branch tip must be the branch's commit; field-report --check --worktree <worktree> fills it from the branch")
	}
	problems = append(problems, releaseKindProblems(body)...)
	problems = append(problems, kindsProblems(body)...)
	if m := resultLine.FindStringSubmatch(header); m == nil {
		problems = append(problems, `header (above the first section): Result must be exactly complete or partial, as "**Result:** complete" or "**Result:** partial"`)
	} else if authorizedFix {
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
	header := htmlComment.ReplaceAllString(strings.Join(orderedSections(body)[0].lines, "\n"), "")
	first := ""
	for _, line := range splitLines(header, false) {
		if strip(line) != "" {
			first = line
			break
		}
	}
	if workIssueLine.MatchString(first) {
		return false, ""
	}
	if authorizedFixLine.MatchString(first) {
		return true, ""
	}
	return false, "Field report header must say `**Work issue:** #<n>` or exactly `**Work issue:** none, authorized fix`"
}

func fieldReportChecker(v any, kw map[string]any) (any, error) {
	if kw["issue_body"] != nil {
		return nil, &fault{"NotImplementedError", "the Go engine checks a field report without its work issue"}
	}
	return fieldReportProblems(str(v))
}

// hasBranchTip is work_tickets.py BRANCH_TIP_PATTERN's search,
// `\*\*Branch tip:\*\*[ \t]*`?([0-9a-f]{7,40})`?(?=[ \t]|$)` with MULTILINE.
func hasBranchTip(text string) bool {
	const label = "**Branch tip:**"
	for at := 0; ; {
		i := strings.Index(text[at:], label)
		if i < 0 {
			return false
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
		ends := func(i int) bool { return i == len(text) || text[i] == ' ' || text[i] == '\t' || text[i] == '\n' }
		if ends(p) || text[p] == '`' && ends(p+1) {
			return true
		}
	}
}

// releaseKindProblems is work_tickets.py `release_kind_problems` without the work issue and
// without a version, where a breaking change takes minor.
func releaseKindProblems(body string) []string {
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
	if kind == "patch" {
		removed := htmlComment.ReplaceAllString(strings.Join(sectionContent(body, removedSection), "\n"), "")
		for _, line := range splitLines(removed, false) {
			if breakingLine.MatchString(line) {
				problems = append(problems, fmt.Sprintf("%s is %s, but section \"## %s\" lists a breaking change, which is minor below 1.0.0: %s", where, kind, removedSection, strip(line)))
			}
		}
	}
	return problems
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
	header := firstSection.Split(htmlComment.ReplaceAllString(body, ""), 2)[0]
	m := componentKinds.FindStringSubmatch(header)
	if m == nil {
		return nil
	}
	value, _, _ := strings.Cut(m[1], " — ")
	for _, part := range strings.Split(value, ",") {
		entry := strip(part)
		if entry == "" {
			continue
		}
		parts := words(entry)
		if len(parts) != 2 || !in(parts[1], releaseOrder) {
			return []string{fmt.Sprintf("header (above the first section): Component kinds entry %s is no <component> patch|minor|major; write **Component kinds:** <component> patch|minor|major, comma-separated, as se patch", repr(entry))}
		}
	}
	return nil
}

// oneLine is work_tickets.py `one_line`.
func oneLine(text string) string {
	line := strings.ReplaceAll(strings.Join(words(text), " "), "**", "")
	runes := []rune(line)
	if len(runes) <= 90 {
		return line
	}
	cut := string(runes[:87])
	if i := strings.LastIndex(cut, " "); i >= 0 {
		cut = cut[:i]
	}
	return cut + "..."
}

// StatedReleaseKinds is work_tickets.py `stated_release_kinds`, the one reader of a stated release
// kind for every way into the integration branch (a merge's message, CI's release-kind gate on a
// pull request's description, `se delivery pr-issues --release-kind`): each Release-kind trailer
// line, else the kind of a field report's **Release kind:**; HTML comments are no statement.
func StatedReleaseKinds(text string) []string {
	text = htmlComment.ReplaceAllString(text, "")
	var kinds []string
	for _, m := range trailerLine.FindAllStringSubmatch(text, -1) {
		kinds = append(kinds, m[1])
	}
	if len(kinds) > 0 {
		return kinds
	}
	if m := releaseKind.FindStringSubmatch(text); m != nil && m[1] != "" {
		return []string{m[1]}
	}
	return nil
}

// StatedReleaseKind is work_tickets.py `stated_release_kind`: the one known release kind text
// states (StatedReleaseKinds), "" where it states none, two, or one that is none of patch, minor
// and major.
func StatedReleaseKind(text string) string {
	if kinds := StatedReleaseKinds(text); len(kinds) == 1 && in(kinds[0], releaseOrder) {
		return kinds[0]
	}
	return ""
}

// ReleaseKindLine is work_tickets.py `RELEASE_KIND_LINE`, the line that states a release kind.
const ReleaseKindLine = releaseTrailer + ": major|minor|patch"

// mergeReleaseKind is work_tickets.py `merge_release_kind`: the merge states one release kind, its
// trailer or a field report's Release kind (StatedReleaseKind), or it is refused.
func mergeReleaseKind(_ any, kw map[string]any) (any, error) {
	commit, subject, message := str(kw["commit"]), str(kw["subject"]), str(kw["message"])
	if kind := StatedReleaseKind(message); kind != "" {
		return kind, nil
	}
	kinds := StatedReleaseKinds(message)
	stated := "states no kind"
	if len(kinds) > 0 {
		shown := make([]string, len(kinds))
		for i, kind := range kinds {
			shown[i] = repr(kind)
		}
		stated = "states " + strings.Join(shown, ", ")
	}
	which := "this merge"
	if r := []rune(commit); len(r) > 0 {
		if len(r) > 7 {
			r = r[:7]
		}
		which = "merge " + string(r)
	}
	return nil, refuseWith("Cannot release %s (%s): it %s; nothing was written. Before it lands, reword the merge to end with one trailer %s, as %s; one already on the integration branch stays as it is: set project.version by hand in a pull request, which the release then tags as it is",
		which, oneLine(subject), stated, ReleaseKindLine, releaseTrailerHelp)
}

// review.py: the review report.

var (
	reviewVerdicts    = []string{"pass", "pass with open points", "decline"}
	reportFields      = []string{"verdict", "head", "acceptance", "findings", "clean"}
	acceptanceFields  = []string{"item", "evidence"}
	reviewFindingKeys = []string{"title", "evidence", "place", "blocking", "why"}
	fullCommit        = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

func unknownField(given Object, known []string, where string) error {
	if extra := unknownKeys(given, known...); len(extra) > 0 {
		return refuseWith("%s has the unknown field %s; it holds only %s", where, extra[0], joinStrings(known))
	}
	return nil
}

// checkedReport is review.py `checked_report`: every refusal of the report, the first one raised.
func checkedReport(given any, _ map[string]any) (any, error) {
	report, ok := given.(Object)
	if !ok {
		return nil, refuseWith("The report is a JSON object with the fields %s", joinStrings(reportFields))
	}
	if err := unknownField(report, reportFields, "The report"); err != nil {
		return nil, err
	}
	verdict := report.Value("verdict")
	v, _ := verdict.(string)
	if !in(v, reviewVerdicts) || !isString(verdict) {
		return nil, refuseWith("The report's verdict is pass, pass with open points or decline, not %s", repr(verdict))
	}
	if !fullCommit.MatchString(pyWords(report.Value("head"))) {
		return nil, refuseWith("The report names no head: the full commit the brief named, which the review checked")
	}
	clean, ok := report.Value("clean").([]any)
	allWords := ok && len(clean) > 0
	for _, entry := range clean {
		allWords = allWords && pyWords(entry) != ""
	}
	if !allWords {
		return nil, refuseWith(`The report has no "checked and clean" list, or an empty entry in it: name what was examined and found sound, the evidence for the verdict`)
	}
	acceptance, ok := report.Value("acceptance").([]any)
	if !ok || len(acceptance) == 0 {
		return nil, refuseWith("The report names no acceptance item: give each acceptance item of the work issue with its evidence")
	}
	var lacking []string
	for _, e := range acceptance {
		entry, ok := e.(Object)
		if !ok {
			return nil, refuseWith("An acceptance item is an object with item and evidence")
		}
		if err := unknownField(entry, acceptanceFields, "An acceptance item"); err != nil {
			return nil, err
		}
		item := pyWords(entry.Value("item"))
		if item == "" {
			return nil, refuseWith("An acceptance item needs its item")
		}
		if pyWords(entry.Value("evidence")) == "" {
			lacking = append(lacking, item)
		}
	}
	findings, ok := report.Value("findings").([]any)
	if !ok {
		return nil, refuseWith("The report's findings are a list (empty where none was found)")
	}
	blocking := 0
	for _, e := range findings {
		entry, ok := e.(Object)
		if !ok {
			return nil, refuseWith("A finding is an object with %s", joinStrings(reviewFindingKeys))
		}
		if err := unknownField(entry, reviewFindingKeys, "A finding"); err != nil {
			return nil, err
		}
		title := pyWords(entry.Value("title"))
		if title == "" {
			return nil, refuseWith("A finding needs its title")
		}
		if pyWords(entry.Value("evidence")) == "" {
			return nil, refuseWith(`The finding "%s" has no evidence: a verified finding has a file and line, or a command and its output; drop what is unproven`, title)
		}
		if pyWords(entry.Value("place")) == "" {
			return nil, refuseWith(`The finding "%s" names no place: the file and line, or the command, where it shows`, title)
		}
		block, isBlock := entry.Value("blocking").(bool)
		if !isBlock || pyWords(entry.Value("why")) == "" {
			return nil, refuseWith(`The finding "%s" has no judgment: blocking true or false, and why (only damage blocks: the product made worse, or against what it is about)`, title)
		}
		if block {
			blocking++
		}
	}
	if v == "decline" {
		if blocking == 0 {
			return nil, refuseWith("A decline needs the evidence that the change is fundamentally wrong: a verified blocking finding; this report has none")
		}
		return nil, nil
	}
	if len(lacking) > 0 {
		return nil, refuseWith(`A %s lands the change, so every acceptance item needs its evidence, and "%s" has none`, v, lacking[0])
	}
	if blocking > 0 {
		return nil, refuseWith("A blocking finding means the change does not land: this report has %d, so its verdict is decline", blocking)
	}
	if v == "pass" && len(findings) > 0 {
		return nil, refuseWith("A pass lands the change as is, and this report has %d finding(s) to address: its verdict is pass with open points", len(findings))
	}
	if v == "pass with open points" && len(findings) == 0 {
		return nil, refuseWith("A pass with open points lists its open points as findings, and this report has none: its verdict is pass")
	}
	return nil, nil
}

func isString(v any) bool { _, ok := v.(string); return ok }

// ReportIn is the field report a pull request description, or a file holding one, carries between
// its markers; refused, naming where, where it carries none (work_tickets.py `report_in`).
func ReportIn(text, where string) (string, error) { return reportIn(text, where) }

// ReportIssue says whether a field report's header declares an authorized fix, and why it is
// refused where it names neither a work issue nor one (work_tickets.py `field_report_issue`).
func ReportIssue(body string) (authorizedFix bool, problem string) { return reportIssue(body) }
