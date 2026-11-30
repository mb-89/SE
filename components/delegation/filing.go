package delegation

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"se/components/template"
)

// What every filing shares: the name rule, the purpose that makes two issues twins, the part an issue
// touches, the checks of a work issue's body before it is filed, and the dedupe plan around the write
// (work_tickets.py filed_once): read the open issues just before, comment on a twin instead of filing,
// refuse a name already used, file, read again and close a raced twin as a duplicate.

const nameWords = 5

var (
	namePattern       = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+){0,4}$`)
	oldNamePattern    = regexp.MustCompile(`^[a-z]+/[a-z0-9]+(?:-[a-z0-9]+)*-\d{8}$`)
	dateSuffix        = regexp.MustCompile(`-\d{8}$`)
	leadingLabel      = regexp.MustCompile(`^\s*[\p{L}\p{N}_]+:\s*`)
	routedFromPattern = regexp.MustCompile(`(?m)^Routed from: (.+?)[ \t]*$`)
	markerLine        = regexp.MustCompile(`^[ \t]*<!-- se:template [\w.-]+(?:/[\w.-]+)*/([\w-]+) [\w.+-]+ sha256:[0-9a-f]+ -->[ \t]*$`)
	markerAnywhere    = regexp.MustCompile(`(?m)^[ \t]*<!-- se:template [\w.-]+(?:/[\w.-]+)*/([\w-]+) [\w.+-]+ sha256:[0-9a-f]+ -->[ \t]*$`)
	inputsPattern     = regexp.MustCompile(`(?m)^(?:<!-- se:inputs |se_inputs_)([\w-]+)(?: |: )(\{[^\n]*\})(?: -->)?\r?$\n?`)
	routedPattern     = regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(HandledMarker) + `[ \t]*\r?\n(?:[ \t]*<!-- se:template [^\n]*-->[ \t]*\r?\n)?## ` + RoutingSection + `[ \t]*$`)
	sectionHeading    = regexp.MustCompile(`^##\s+(.+?)\s*$`)
	foreignShort      = regexp.MustCompile(`([\p{L}\p{N}_.-]+/[\p{L}\p{N}_.-]+)#\d+\b`)
	foreignLinked     = regexp.MustCompile(`/([\p{L}\p{N}_.-]+/[\p{L}\p{N}_.-]+)/(?:issues|pull)/\d+\b`)
	releaseVersion    = regexp.MustCompile(`v?\d+\.\d+\.\d+\b`)
	premiseLine       = regexp.MustCompile(`(?i)^\s*(?:[-*]\s+)?\**premise\**\s*:`)
	premiseCheck      = regexp.MustCompile("(?i)\\bchecked\\s*:\\s*.*?(?:[\\w./-]+:\\d+|`[^`]+`)")
	partPath          = regexp.MustCompile(`((?:\.?[\p{L}\p{N}_*-]+/)+(?:[\p{L}\p{N}_*-]*\.[\p{L}\p{N}_*]+|))`)
	urlPattern        = regexp.MustCompile(`[\p{L}\p{N}_]+:/{2}\S+`)
)

// releaseKinds are the kinds of work route --type takes, in their order.
var releaseKinds = []string{"feature", "feat", "fix", "perf", "chore", "docs", "test"}

// shortName is the name derived from text: its first five words of lower-case letters and digits,
// without a leading label such as "Proposal:" or an old name's `<type>/` and `-<yyyymmdd>`.
func shortName(text string) string {
	topic := strings.TrimSpace(text)
	if loc := leadingLabel.FindStringIndex(topic); loc != nil && loc[1] < len(topic) {
		topic = topic[loc[1]:]
	}
	if oldNamePattern.MatchString(topic) {
		topic = dateSuffix.ReplaceAllString(strings.SplitN(topic, "/", 2)[1], "")
	}
	words := wordPattern.FindAllString(strings.ToLower(topic), -1)
	if len(words) > nameWords {
		words = words[:nameWords]
	}
	if len(words) == 0 {
		return "item"
	}
	return strings.Join(words, "-")
}

var (
	capital    = regexp.MustCompile(`[A-Z]`)
	otherChar  = regexp.MustCompile(`[^A-Za-z0-9-]`)
	badDashes  = regexp.MustCompile(`--|^-|-$`)
	dashSplits = regexp.MustCompile(`-+`)
)

// nameRefusal is why name breaks the name rule, with a shorter name to use; "" where it follows it.
func nameRefusal(name string) string {
	name = strings.TrimSpace(name)
	if namePattern.MatchString(name) || oldNamePattern.MatchString(name) {
		return ""
	}
	var words []string
	for _, w := range dashSplits.Split(name, -1) {
		if w != "" {
			words = append(words, w)
		}
	}
	var wrong []string
	if len(words) > nameWords {
		wrong = append(wrong, fmt.Sprintf("it has %d words", len(words)))
	}
	if capital.MatchString(name) {
		wrong = append(wrong, "it has a capital")
	}
	if c := otherChar.FindString(name); c != "" {
		wrong = append(wrong, "it has a character other than a letter, a digit or a dash, such as "+pyRepr(c))
	}
	if badDashes.MatchString(name) {
		wrong = append(wrong, "its dashes are not single dashes between words")
	}
	listed := ""
	if len(wrong) > 0 {
		listed = " (" + strings.Join(wrong, "; ") + ")"
	}
	return fmt.Sprintf("the name %s breaks the name rule%s: a name is 1 to %d words of lowercase letters and digits joined by single dashes, such as `branch-cleanup-on-pr-close`; keep the words that matter, for example `%s` (work model, Issues)",
		pyRepr(name), listed, nameWords, shortName(name))
}

// checkedName is name where it follows the name rule, else refused naming what is wrong.
func checkedName(command, name string) (string, error) {
	name = strings.TrimSpace(name)
	if refusal := nameRefusal(name); refusal != "" {
		return "", refuse("%s: %s", command, refusal)
	}
	return name, nil
}

// purpose is an issue's purpose, the one owner of sameness: its title without a trailing
// -yyyymmdd and, for a routed issue, its `Routed from:` line.
type purpose struct {
	stem, routed string
	isRouted     bool
}

func purposeKey(title, body string) purpose {
	p := purpose{stem: dateSuffix.ReplaceAllString(strings.TrimSpace(title), "")}
	if m := routedFromPattern.FindStringSubmatch(body); m != nil {
		p.routed, p.isRouted = m[1], true
	}
	return p
}

// twins are the numbers of issues with purpose key, lowest first, without exclude.
func twins(issues []*Obj, key purpose, exclude int) []int {
	var found []int
	for _, i := range issues {
		n := Int(i.Get("number"))
		if n != exclude && purposeKey(Str(i.Get("title")), Str(i.Get("body"))) == key {
			found = append(found, n)
		}
	}
	sort.Ints(found)
	return found
}

func twinRule(key purpose) string {
	routed := "no `Routed from:` line"
	if key.isRouted {
		routed = "the line `Routed from: " + key.routed + "`"
	}
	return "whose title without a trailing -yyyymmdd is `" + key.stem + "` and whose body has " + routed
}

// commentQuote is text as a Markdown quote, without the fleet marker, template markers and recorded
// template inputs.
func commentQuote(text string) string {
	cleaned := inputsPattern.ReplaceAllString(strings.ReplaceAll(text, FleetMarker, ""), "")
	var kept []string
	for _, line := range splitLines(cleaned) {
		if !markerLine.MatchString(line) {
			kept = append(kept, line)
		}
	}
	var quoted []string
	for _, line := range splitLines(strings.TrimSpace(strings.Join(kept, "\n"))) {
		quoted = append(quoted, strings.TrimRightFunc("> "+line, isSpace))
	}
	return strings.Join(quoted, "\n")
}

func fleetMarked(body string) string {
	if strings.Contains(body, FleetMarker) {
		return body
	}
	return FleetMarker + "\n" + body
}

// issueParts is the part an issue touches: the repository paths its Design owner names and the lines
// of an older body's File ownership.
func issueParts(body string) map[string]bool {
	sections := issueSections(body)
	owner := urlPattern.ReplaceAllString(section(sections, "design owner"), "")
	parts := map[string]bool{}
	runes := []rune(owner)
	for _, loc := range partPath.FindAllStringIndex(owner, -1) {
		start := len([]rune(owner[:loc[0]]))
		end := start + len([]rune(owner[loc[0]:loc[1]]))
		if start > 0 && (isWordRune(runes[start-1]) || strings.ContainsRune("/.<>-", runes[start-1])) {
			continue
		}
		if end < len(runes) && (isWordRune(runes[end]) || runes[end] == '/') {
			continue
		}
		parts[strings.TrimRight(owner[loc[0]:loc[1]], ".")] = true
	}
	for _, line := range splitLines(section(sections, "file ownership")) {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if trimmed != "" && lower != "none" && lower != "n/a" {
			parts[strings.Trim(trimmed, "` -")] = true
		}
	}
	return parts
}

func globMatch(pattern, name string) bool {
	ok, err := path.Match(pattern, name)
	return err == nil && ok
}

// partsOverlap is whether two parts are one: the same path, one a folder holding the other, or a
// glob that matches the other.
func partsOverlap(one, other string) bool {
	if one == other || fnmatch(one, other) || fnmatch(other, one) {
		return true
	}
	return (strings.HasSuffix(one, "/") && strings.HasPrefix(other, one)) || (strings.HasSuffix(other, "/") && strings.HasPrefix(one, other))
}

// fnmatch is Python's fnmatch.fnmatchcase: `*` and `?` match any characters, `/` among them.
func fnmatch(name, pattern string) bool {
	var re strings.Builder
	re.WriteString(`(?s)^`)
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '*':
			re.WriteString(`.*`)
		case '?':
			re.WriteString(`.`)
		case '[':
			j := strings.IndexByte(pattern[i+1:], ']')
			if j < 0 {
				re.WriteString(`\[`)
				continue
			}
			class := pattern[i+1 : i+1+j]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			re.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i += j + 1
		default:
			re.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	re.WriteString(`$`)
	matcher, err := regexp.Compile(re.String())
	return err == nil && matcher.MatchString(name)
}

type shared struct {
	number int
	title  string
	parts  []string
}

// sharedParts are the issues on the same part as body, lowest number first, without exclude.
func sharedParts(body string, issues []*Obj, exclude int) []shared {
	mine := issueParts(body)
	var found []shared
	for _, i := range issues {
		n := Int(i.Get("number"))
		if n == exclude {
			continue
		}
		theirs := issueParts(Str(i.Get("body")))
		var both []string
		for part := range mine {
			for other := range theirs {
				if partsOverlap(part, other) {
					both = append(both, part)
					break
				}
			}
		}
		sort.Strings(both)
		if len(both) > 0 {
			found = append(found, shared{n, Str(i.Get("title")), both})
		}
	}
	sort.Slice(found, func(a, b int) bool {
		if found[a].number != found[b].number {
			return found[a].number < found[b].number
		}
		return found[a].title < found[b].title
	})
	return found
}

func sharedLines(found []shared) string {
	var lines []string
	for _, s := range found {
		lines = append(lines, fmt.Sprintf("#%d %s (%s)", s.number, s.title, strings.Join(s.parts, ", ")))
	}
	return strings.Join(lines, "; ")
}

// unreleasedBlockers are the lines of the body's Blocked by that name another repository's issue
// and no release.
func unreleasedBlockers(repo Repo, body string) []string {
	own := strings.ToLower(repo.Slug())
	var found []string
	for _, line := range splitLines(section(markdownSections(body), "blocked by")) {
		var foreign []string
		runes := []rune(line)
		for _, loc := range foreignShort.FindAllStringSubmatchIndex(line, -1) {
			start := len([]rune(line[:loc[0]]))
			if start > 0 && (isWordRune(runes[start-1]) || strings.ContainsRune("./-", runes[start-1])) {
				continue
			}
			foreign = append(foreign, line[loc[2]:loc[3]])
		}
		for _, m := range foreignLinked.FindAllStringSubmatch(line, -1) {
			foreign = append(foreign, m[1])
		}
		other := false
		for _, name := range foreign {
			other = other || strings.ToLower(name) != own
		}
		released := false
		for _, loc := range releaseVersion.FindAllStringIndex(line, -1) {
			if loc[0] == 0 || !(isWordRune([]rune(line[:loc[0]])[len([]rune(line[:loc[0]]))-1]) || line[loc[0]-1] == '.') {
				released = true
			}
		}
		if other && !released {
			found = append(found, strings.TrimSpace(line))
		}
	}
	return found
}

// uncheckedPremises are the `Premise:` lines of the body's Approach that name no check.
func uncheckedPremises(body string) []string {
	var found []string
	fenced := false
	for _, line := range splitLines(section(markdownSections(body), "approach")) {
		if strings.HasPrefix(strings.TrimLeftFunc(line, isSpace), "```") {
			fenced = !fenced
		} else if !fenced && premiseLine.MatchString(line) && !premiseCheck.MatchString(line) {
			found = append(found, strings.TrimSpace(line))
		}
	}
	return found
}

// refuseUncheckedFiling refuses a work issue whose Blocked by names another repository's issue
// without its release, or whose Approach states a premise without its check.
func refuseUncheckedFiling(repo Repo, command, body string) error {
	var problems []string
	for _, line := range unreleasedBlockers(repo, body) {
		problems = append(problems, "  Blocked by: "+line+": another repository's issue blocks only through its release; name the release at a version the pin admits, `<owner>/<repository>#<n>, released in v<x.y.z>`, or split the requirement off as that repository's issue")
	}
	for _, line := range uncheckedPremises(body) {
		problems = append(problems, "  Approach: "+line+": name how the premise was checked, `(checked: <file>:<line> read)` or `(checked: `<command>` run)`")
	}
	if len(problems) > 0 {
		return refuse("%s: the work issue is not ready to file:\n%s", command, strings.Join(problems, "\n"))
	}
	return nil
}

// ownScripts is whether a bare `scripts/…` path in an issue of repo names SE's own scripts: only in
// an issue of SE's own repository.
func ownScripts(ctx context.Context, se string, repo Repo) bool {
	own := RemoteRepo(ctx, se)
	return own != "" && strings.EqualFold(Repo(own).Slug(), repo.Slug())
}

// refuseDangling refuses a body that names a missing se command or subcommand, unless its
// Requirements say it is new work of that issue (template.Dangling, the port of references.dangling).
func refuseDangling(ctx context.Context, se string, repo Repo, command, body string) error {
	found := template.Dangling(body, se, ownScripts(ctx, se, repo))
	if len(found) == 0 {
		return nil
	}
	var lines []string
	for _, f := range found {
		lines = append(lines, "  "+f.String())
	}
	return refuse("%s: the body names what se does not have; correct it, or say in its Requirements that it is new work of this issue (\"new\", \"add\" or \"create\"):\n%s", command, strings.Join(lines, "\n"))
}

// workLabels are the work labels and the `repo:` label of the repository the issue is for.
func workLabels(ctx context.Context, root, explicit string) []string {
	name := RepositoryName(ctx, root)
	if explicit != "" {
		trimmed := strings.TrimRight(explicit, "/")
		name = trimmed[strings.LastIndex(trimmed, "/")+1:]
	}
	return append(append([]string{}, WorkLabels...), "repo:"+strings.TrimSuffix(name, ".git"))
}

func heldLabels(labels []string) []string {
	var out []string
	for _, l := range labels {
		if l != "ready" {
			out = append(out, l)
		}
	}
	return append(out, OffTemplateLabel)
}

func unholdHint(number int) string {
	n := "<its number>"
	if number != 0 {
		n = itoa(number)
	}
	return "fix its title or body on the issue itself, then run work_tickets.py unhold " + n
}

// filed is what a dedupe plan did: the twin it answered, or the issue it filed and the lower twin it
// then closed it as a duplicate of; nothing where it was handed off. held: filed off its template.
type filed struct {
	twin, number, lower int
	url                 string
	held                bool
}

func (f filed) line(repo Repo, what string) string {
	if f.twin != 0 {
		return fmt.Sprintf("Not filed: #%d %s has the same purpose; commented on it instead", f.twin, repo.IssueURL(f.twin))
	}
	if f.number == 0 {
		line := "Run the GitHub plan above to file the " + what + " once"
		if f.held {
			line += "; it is held: " + unholdHint(0)
		}
		return line
	}
	url := f.url
	if url == "" {
		url = repo.IssueURL(f.number)
	}
	line := "Filed " + what + " " + url
	if f.lower != 0 {
		line += fmt.Sprintf(", closed as a duplicate of #%d", f.lower)
	}
	if f.held {
		line += ", held: labelled " + OffTemplateLabel + " and not ready; " + unholdHint(f.number)
	}
	return line
}

// later is an argument a step takes from what an earlier step gave.
func later(name string, step int) string { return fmt.Sprintf("<%s from step %d>", name, step) }

func twinComment(command, title, body string, existing int) string {
	what := "would have filed"
	if existing != 0 {
		what = fmt.Sprintf("would have routed #%d as", existing)
	}
	return fmt.Sprintf("Not filed again: `work_tickets.py %s` %s a twin of this issue, answered here instead.\n\n**%s**\n\n%s\n", command, what, title, commentQuote(body))
}

func openIssuesStep(repo Repo, key purpose, note, gives string) Step {
	return Step{Tool: "list_issues", Arguments: with(ownerRepo(repo), "state", "OPEN", "perPage", 100, "fields", []any{"number", "title", "body"}),
		Note:  "Read every open issue (page with `after` until none is left); a twin is one " + twinRule(key) + ". " + note,
		Gives: []string{gives}}
}

func closeDuplicateSteps(repo Repo, number any, of, why, condition, last string) []Step {
	return []Step{
		{Tool: "add_issue_comment", Arguments: with(ownerRepo(repo), "issue_number", number, "body", "Duplicate of #"+of+": "+why+".\n"), Note: condition},
		{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "update", "issue_number", number, "state", "closed", "state_reason", "duplicate", "duplicate_of", of), Note: condition + last},
	}
}

func titleSearch(repo Repo, name string) *Obj {
	return O("query", `repo:`+repo.Slug()+` is:issue in:title "`+name+`"`, "perPage", 100)
}

func usedSteps(repo Repo, name string, existing int) []Step {
	other := ""
	if existing != 0 {
		other = fmt.Sprintf(" other than #%d", existing)
	}
	stop := " Where one is `" + name + "`, stop: the name is used, nothing is filed; choose another name."
	return []Step{
		{Tool: "search_issues", Arguments: titleSearch(repo, name),
			Note: "Only where step 1 found no twin. One search, open and closed issues alike (without the tool: `gh api -X GET search/issues -f q=<query>`); compare each title found, and each open issue's" + other + " from step 1, with the name exactly." + stop},
		{Tool: "list_branches", Arguments: with(ownerRepo(repo), "perPage", 100),
			Note: "Only where step 1 found no twin. Read every branch (page with `page` until none is left), or ask git once: `git ls-remote <the repository> refs/heads/" + name + "`." + stop},
	}
}

// filingPlan is the dedupe plan around filing, the step that files the issue (or, for route, turns
// existing into a work issue).
func filingPlan(repo Repo, command, title, body string, filing Step, existing int) Plan {
	key := purposeKey(title, body)
	twin := later("twin", 1)
	stop := " Then stop: nothing is filed."
	note := "Only where step 1 found a twin."
	if existing == 0 {
		note += stop
	}
	onTwin := []Step{{Tool: "add_issue_comment", Arguments: with(ownerRepo(repo), "issue_number", twin, "body", twinComment(command, title, body, existing)), Note: note}}
	if existing != 0 {
		onTwin = append(onTwin, closeDuplicateSteps(repo, existing, twin, "routed as a twin of it", "Only where step 1 found a twin.", stop)...)
	}
	used := usedSteps(repo, title, existing)
	at := len(onTwin) + len(used) + 2
	var number any = existing
	numberText := "#" + itoa(existing)
	if existing == 0 {
		number = later("number", at)
		numberText = "#" + later("number", at)
	}
	lower := later("lower", at+1)
	filedNote := "Only where step 1 found no twin."
	if filing.Note != "" {
		filedNote += " " + filing.Note
	}
	other := ""
	if existing != 0 {
		other = fmt.Sprintf(" other than #%d", existing)
	}
	steps := []Step{openIssuesStep(repo, key, "Gives the lowest-numbered twin"+other+", or none.", "twin")}
	steps = append(steps, onTwin...)
	steps = append(steps, used...)
	steps = append(steps, Step{Tool: filing.Tool, Arguments: filing.Arguments, Note: filedNote, Gives: filing.Gives})
	steps = append(steps, openIssuesStep(repo, key, fmt.Sprintf("Only where step %d ran: gives the lowest-numbered twin with a lower number than %s, or none: two creators raced.", at, numberText), "lower"))
	steps = append(steps, closeDuplicateSteps(repo, number, lower, "filed in a race with it", fmt.Sprintf("Only where step %d found a lower twin.", at+1), "")...)
	return Plan{Title: command + " " + title, Steps: steps}
}

// openIssues are every open issue of the repository, read now, with its title and body.
func openIssues(g gitHub) ([]*Obj, error) { return g.issueList("open", nil, 5000, "") }

// filing is the step that files: its tool and arguments, and the labels it files with.
type filing struct {
	step   Step
	labels []string // nil for route, which adds the work labels to the issue's
}

// filedOnce runs the dedupe plan around the filing through gh, or prints it where gh is not usable;
// a body naming a missing se command is refused first, then the title and the body are checked
// against the template (the gate), unless prechecked says how.
func filedOnce(ctx context.Context, env Env, repo Repo, command, title, body string, f filing, existing int,
	templateName string, hold bool, given *string, prechecked *bool, listed []*Obj) (filed, error) {
	if err := refuseDangling(ctx, env.SE, repo, command, body); err != nil {
		return filed{}, err
	}
	held := false
	if prechecked != nil {
		held = *prechecked
	} else {
		var err error
		held, err = templateCheck(ctx, env, repo, command, title, body, templateName, existing, hold, given)
		if err != nil {
			return filed{}, err
		}
	}
	if held && given != nil && *given != body {
		if err := refuseDangling(ctx, env.SE, repo, command, *given); err != nil {
			return filed{}, err
		}
		body = *given
	}
	labels := f.labels
	if held {
		args := f.step.Arguments
		if f.labels != nil {
			labels = heldLabels(f.labels)
			args = with(args, "body", body, "labels", toAnyList(labels))
		} else {
			args = with(args, "body", body, "labels", "<the issue's labels with "+strings.Join(heldLabels(workLabels(ctx, env.Root, string(repo))), ", ")+">")
		}
		f.step = Step{Tool: f.step.Tool, Arguments: args, Note: f.step.Note, Gives: f.step.Gives}
	}
	if handOff(env.Door) {
		fmt.Fprintln(env.Stdout, filingPlan(repo, command, title, body, f.step, existing).Text())
		return filed{held: held}, nil
	}
	g := gitHub{env.Door, repo, ctx}
	key := purposeKey(title, body)
	open := listed
	if open == nil {
		var err error
		if open, err = openIssues(g); err != nil {
			return filed{}, err
		}
	}
	if found := twins(open, key, existing); len(found) > 0 {
		twin := found[0]
		if err := g.comment(twin, twinComment(command, title, body, existing)); err != nil {
			return filed{}, err
		}
		if existing != 0 {
			if err := g.comment(existing, fmt.Sprintf("Duplicate of #%d: routed as a twin of it.\n", twin)); err != nil {
				return filed{}, err
			}
			if err := closeDuplicate(g, existing); err != nil {
				return filed{}, err
			}
		}
		return filed{twin: twin, held: held}, nil
	}
	titled, err := g.issueList("all", nil, 100, `"`+title+`" in:title`)
	if err != nil {
		return filed{}, err
	}
	if clashes := usedByIssues(title, titled, existing); len(clashes) > 0 {
		return filed{}, usedRefusal(command, title, clashes)
	}
	refs, err := g.get("git/matching-refs/heads/" + title)
	if err != nil {
		return filed{}, err
	}
	if list, ok := refs.([]any); ok {
		for _, r := range list {
			if o, ok := r.(*Obj); ok && Str(o.Get("ref")) == "refs/heads/"+title {
				return filed{}, usedRefusal(command, title, []string{"the branch `" + title + "`"})
			}
		}
	}
	result := filed{held: held}
	if existing == 0 {
		spelled, err := ensureLabels(g, labels)
		if err != nil {
			return filed{}, err
		}
		payload := O("title", Str(f.step.Arguments.Get("title")), "body", body)
		if len(spelled) > 0 {
			payload.Set("labels", toAnyList(spelled))
		}
		answer, err := g.write("POST", "issues", payload)
		if err != nil {
			return filed{}, err
		}
		o, _ := answer.(*Obj)
		url := Str(o.Get("html_url"))
		m := regexp.MustCompile(`/issues/(\d+)$`).FindStringSubmatch(url)
		if m == nil {
			return filed{}, refuse("%s: gh issue create printed no issue URL: %s", command, pyRepr(url))
		}
		result.number, result.url = Int(m[1]), url
	} else {
		routeLabels := workLabels(ctx, env.Root, string(repo))
		if held {
			routeLabels = heldLabels(routeLabels)
		}
		spelled, err := ensureLabels(g, routeLabels)
		if err != nil {
			return filed{}, err
		}
		have, err := g.labels(existing)
		if err != nil {
			return filed{}, err
		}
		list := toAnyList(have)
		for _, l := range spelled {
			if !contains(have, l) {
				list = append(list, l)
			}
		}
		if _, err := g.write("PATCH", "issues/"+itoa(existing), O("title", Str(f.step.Arguments.Get("title")), "body", body, "labels", list)); err != nil {
			return filed{}, err
		}
		result.number = existing
	}
	again, err := openIssues(g)
	if err != nil {
		return filed{}, err
	}
	for _, twin := range twins(again, key, result.number) {
		if twin < result.number {
			result.lower = twin
			break
		}
	}
	if result.lower != 0 {
		if err := g.comment(result.number, fmt.Sprintf("Duplicate of #%d: filed in a race with it.\n", result.lower)); err != nil {
			return filed{}, err
		}
		if err := closeDuplicate(g, result.number); err != nil {
			return filed{}, err
		}
	}
	return result, nil
}

func closeDuplicate(g gitHub, number int) error {
	_, err := g.write("PATCH", "issues/"+itoa(number), O("state", "closed", "state_reason", "duplicate"))
	return err
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func toAnyList(list []string) []any {
	out := []any{}
	for _, s := range list {
		out = append(out, s)
	}
	return out
}

// usedByIssues are each issue titled name, other than exclude, as a clash.
func usedByIssues(name string, issues []*Obj, exclude int) []string {
	once := map[int]*Obj{}
	for i := len(issues) - 1; i >= 0; i-- {
		once[Int(issues[i].Get("number"))] = issues[i]
	}
	var numbers []int
	for n := range once {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	var clashes []string
	for _, n := range numbers {
		issue := once[n]
		if strings.TrimSpace(Str(issue.Get("title"))) == name && n != exclude {
			state := strings.ToLower(Str(issue.Get("state")))
			if state == "" {
				state = "open"
			}
			clashes = append(clashes, fmt.Sprintf("#%d (%s)", n, state))
		}
	}
	return clashes
}

func usedRefusal(command, name string, clashes []string) error {
	return refuse("%s: the name `%s` is used already by %s; a name is used once, by one ticket and its branch, so choose another (work model, Issues); nothing was filed", command, name, strings.Join(clashes, "; "))
}

// templateBody is the body a filing files and the body as given, from the gate: fields rendered
// through the template, or text as read, checked against it as `[templates] enforce` says.
func templateBody(ctx context.Context, env Env, templateName, command, fields string, text *string) (string, string, error) {
	request := O("template", templateName, "command", command, "fields", nil, "text", nil)
	if text != nil {
		request.Set("text", *text)
	} else {
		request.Set("fields", fields)
	}
	answer, err := env.gate().Ask(ctx, "body", request)
	if err != nil {
		return "", "", err
	}
	return Str(answer.Get("body")), Str(answer.Get("given")), nil
}

// templateCheck is a filing's template check, from the gate: whether the issue is filed held.
func templateCheck(ctx context.Context, env Env, repo Repo, command, title, body, templateName string, existing int, hold bool, given *string) (bool, error) {
	request := O("repo", string(repo), "command", command, "title", title, "body", body, "template", templateName,
		"existing", nil, "hold", hold, "given", nil)
	if existing != 0 {
		request.Set("existing", existing)
	}
	if given != nil {
		request.Set("given", *given)
	}
	answer, err := env.gate().Ask(ctx, "check", request)
	if err != nil {
		return false, err
	}
	held, _ := answer.Get("held").(bool)
	return held, nil
}

// filingCheck is the filing check every issue SE files passes first, from the gate: the run kind of
// finding where it was checked.
func filingCheck(ctx context.Context, env Env, repo Repo, command, finding string, body *string) (string, error) {
	request := O("repo", string(repo), "command", command, "finding", nil, "body", nil)
	if finding != "" {
		request.Set("finding", finding)
	}
	if body != nil {
		request.Set("body", *body)
	}
	answer, err := env.gate().Ask(ctx, "due", request)
	if err != nil {
		return "", err
	}
	return Str(answer.Get("kind")), nil
}
