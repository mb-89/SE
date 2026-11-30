package delegation

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"se/components/template"
)

// The filing commands: file and file-drafts (work issues), backlog file, route (an outside issue
// made a work issue), stamp (an unmarked issue given its template's marker) and unhold (a held
// issue checked again).

func init() {
	handlers["file"] = runFile
	handlers["file-drafts"] = runFileDrafts
	handlers["backlog file"] = runBacklogFile
	handlers["route"] = runRoute
	handlers["stamp"] = runStamp
	handlers["unhold"] = runUnhold
}

// workFiling is one work issue to file, as file and each draft of file-drafts give it.
type workFiling struct {
	title, bodyFile, fields string
	blockers                []int
	explicit                string
	extra                   []string
	hold                    bool
	finding                 string
	attach                  int
	separate                string
	hasSeparate             bool
	// noGate and notReady file a run (a retro, an overhaul) as its own agent runs it: the filing
	// check does not hold it back, as it is what that check files first, and it carries no ready.
	noGate, notReady bool
}

func runFile(ctx context.Context, env Env, a Args) (int, error) {
	if a.Given("body-file") == a.Given("fields") {
		return 0, usageError{"issues file: error: one of the arguments --body-file --fields is required"}
	}
	if a.Given("attach") && a.Given("separate") {
		return 0, usageError{"issues file: error: argument --separate: not allowed with argument --attach"}
	}
	line, err := fileWorkIssue(ctx, env, workFiling{title: a.Str("title"), bodyFile: a.Str("body-file"), fields: a.Str("fields"),
		blockers: a.Ints("blocked-by"), explicit: a.Str("repo"), extra: a.All("label"), hold: a.On("hold"),
		finding: a.Str("finding"), attach: a.Int("attach"), separate: a.Str("separate"), hasSeparate: a.Given("separate"),
		noGate: a.On("no-gate"), notReady: a.On("not-ready")})
	return printed(env, line, err)
}

// printed is a command's answer where its one line is its output: the line printed, or err.
func printed(env Env, line string, err error) (int, error) {
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(env.Stdout, line)
	return 0, nil
}

// fileWorkIssue files a work issue with its labels once; where open work issues touch the same part,
// files nothing until attach names the one the text joins or separate says why it stands alone; with
// blockers, links them first and adds ready last.
func fileWorkIssue(ctx context.Context, env Env, w workFiling) (string, error) {
	if strings.TrimSpace(w.title) == "" {
		return "", refuse("file needs a title, the ticket's name and its branch")
	}
	title, err := checkedName("file", w.title)
	if err != nil {
		return "", err
	}
	var text *string
	if w.fields == "" {
		read, err := readTextFile(w.bodyFile, "work issue body")
		if err != nil {
			return "", err
		}
		marked := fleetMarked(read + "\n")
		text = &marked
	}
	body, given, err := templateBody(ctx, env, "work", "file", w.fields, text)
	if err != nil {
		return "", err
	}
	var labels []string
	for _, l := range workLabels(ctx, env.Root, w.explicit) {
		if !w.notReady || l != "ready" {
			labels = append(labels, l)
		}
	}
	for _, l := range w.extra {
		if strings.TrimSpace(l) != "" {
			labels = append(labels, l)
		}
	}
	repo, err := ResolveRepo(ctx, env.Root, w.explicit)
	if err != nil {
		return "", err
	}
	if err := refuseUncheckedFiling(repo, "file", body); err != nil {
		return "", err
	}
	if w.finding != "" && w.hold {
		return "", refuse("file --finding cannot use --hold: a held issue is not a finding outcome")
	}
	if err := refuseDangling(ctx, env.SE, repo, "file", body); err != nil {
		return "", err
	}
	held, err := templateCheck(ctx, env, repo, "file", title, body, "work", 0, w.hold, &given)
	if err != nil {
		return "", err
	}
	if !w.noGate || w.finding != "" {
		if _, err := filingCheck(ctx, env, repo, "file", w.finding, &body); err != nil {
			return "", err
		}
	}
	var first []string
	for _, l := range labels {
		if len(w.blockers) == 0 || l != "ready" {
			first = append(first, l)
		}
	}
	if handOff(env.Door) && len(w.blockers) > 0 {
		return "", refuse("file --blocked-by links blockers through gh, which is not signed in here; file without --blocked-by and name the blockers as #<n> in the body's Blocked by, which holds the issue back from ready and start with no link, or run it where gh is signed in")
	}
	found, listed, err := samePart(ctx, env, repo, title, body, w.attach, w.separate)
	if err != nil {
		return "", err
	}
	if w.attach != 0 {
		return attachTo(ctx, env, repo, w.attach, title, body)
	}
	step := Step{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "create", "title", title, "body", body, "labels", toAnyList(first)),
		Gives: []string{"number"}}
	outcome, err := filedOnce(ctx, env, repo, "file", title, body, filing{step, first}, 0, "work", w.hold, &given, &held, listed)
	if err != nil {
		return "", err
	}
	g := gitHub{env.Door, repo, ctx}
	if len(found) > 0 && outcome.number != 0 && outcome.lower == 0 {
		if err := g.comment(outcome.number, "Stands alone although it touches the same part as "+sharedLines(found)+": "+w.separate+"\n"); err != nil {
			return "", err
		}
	}
	if w.finding != "" {
		number := outcome.twin
		if number == 0 {
			number = outcome.lower
		}
		if number == 0 {
			number = outcome.number
		}
		if number != 0 {
			if _, err := env.gate().Ask(ctx, "outcome", O("repo", string(repo), "finding", w.finding, "issue", itoa(number))); err != nil {
				return "", err
			}
		} else {
			fmt.Fprintf(env.Stdout, "After the issue_write create step returns its issue number, record the outcome with `retro.py outcome %s --issue <number>`.\n", w.finding)
		}
	}
	if outcome.number != 0 && outcome.lower == 0 && len(w.blockers) > 0 {
		for _, blocker := range w.blockers {
			if err := block(ctx, env.Door, repo, outcome.number, blocker); err != nil {
				return "", err
			}
		}
		if !outcome.held && !w.notReady {
			if err := g.editLabels(outcome.number, []string{"ready"}, nil); err != nil {
				return "", err
			}
		}
	}
	return outcome.line(repo, "work issue"), nil
}

// samePart are the open work issues on the part body touches, its title's twins aside, and the open
// issues read; refused where there are some and neither attach nor separate answers them. Without gh
// it names the read for the session and gives none.
func samePart(ctx context.Context, env Env, repo Repo, title, body string, attach int, separate string) ([]shared, []*Obj, error) {
	if handOff(env.Door) {
		fmt.Fprintln(env.Stdout, "file: before filing, read the open work issues with your GitHub tools (list_issues); where one's Design owner names a path this body's Design owner names, add the text to it as a comment instead (work model, Issues, \"Same part, one issue\")")
		return nil, nil, nil
	}
	issues, err := openIssues(gitHub{env.Door, repo, ctx})
	if err != nil {
		return nil, nil, err
	}
	key := purposeKey(title, body)
	var others []*Obj
	for _, i := range issues {
		if purposeKey(Str(i.Get("title")), Str(i.Get("body"))) != key {
			others = append(others, i)
		}
	}
	found := sharedParts(body, others, 0)
	if attach != 0 {
		on := false
		for _, s := range found {
			on = on || s.number == attach
		}
		if !on {
			lines := sharedLines(found)
			if lines == "" {
				lines = "none"
			}
			return nil, nil, refuse("file --attach %d: #%d is no open work issue on the part this body's Design owner names; on it: %s", attach, attach, lines)
		}
	}
	if len(found) > 0 && attach == 0 && separate == "" {
		return nil, nil, refuse("file %s: open work issues touch the same part, %s; add the text to one with --attach <n>, or file it alone with --separate \"<why it stands alone>\" (work model, Issues, \"Same part, one issue\")", title, sharedLines(found))
	}
	if issues == nil {
		issues = []*Obj{}
	}
	return found, issues, nil
}

// attachTo adds what file would have filed to issue number as a comment.
func attachTo(ctx context.Context, env Env, repo Repo, number int, title, body string) (string, error) {
	text := "Added by `work_tickets.py file`: on the same part as this issue, so it joins it instead of being filed apart.\n\n**" + title + "**\n\n" + commentQuote(body) + "\n"
	if err := (gitHub{env.Door, repo, ctx}).comment(number, text); err != nil {
		return "", err
	}
	return fmt.Sprintf("Attached to #%d: %s", number, repo.IssueURL(number)), nil
}

var filedNumber = regexp.MustCompile(`/issues/(\d+)\b`)

func runFileDrafts(ctx context.Context, env Env, a Args) (int, error) {
	listing := a.Pos("drafts")
	drafts, err := readDrafts(listing)
	if err != nil {
		return 0, err
	}
	target, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	total := len(drafts)
	for index, d := range drafts {
		said := fmt.Sprintf("draft %d of %d (%s)", index+1, total, d.title)
		d.explicit = a.Str("repo")
		line, err := fileWorkIssue(ctx, env, d)
		if err == nil && strings.HasPrefix(line, "Filed ") && !handOff(env.Door) {
			if m := filedNumber.FindStringSubmatch(line); m != nil {
				var missing []string
				missing, err = missingLabels(ctx, env, target, Int(m[1]), d.extra)
				if err == nil && len(missing) > 0 {
					err = refuse("#%s was filed without the labels %s", m[1], strings.Join(missing, ", "))
				}
			}
		}
		if err != nil {
			if _, usage := err.(usageError); usage {
				return 0, err
			}
			fmt.Fprintf(env.Stdout, "%s: stopped: %s\n", said, errorText(err))
			fmt.Fprintf(env.Stdout, "file-drafts: stopped at %s; %d draft(s) after it not filed\n", said, total-index-1)
			return 1, nil
		}
		fmt.Fprintf(env.Stdout, "%s: %s\n", said, line)
	}
	fmt.Fprintf(env.Stdout, "file-drafts: %d draft(s) filed\n", total)
	return 0, nil
}

func errorText(err error) string {
	if m, ok := err.(*MissingGh); ok {
		return m.Text
	}
	return err.Error()
}

// missingLabels are the labels a filed work issue lacks, read back.
func missingLabels(ctx context.Context, env Env, repo Repo, number int, extra []string) ([]string, error) {
	var wanted []string
	for _, l := range workLabels(ctx, env.Root, string(repo)) {
		if l != "ready" {
			wanted = append(wanted, l)
		}
	}
	wanted = append(wanted, extra...)
	have, err := (gitHub{env.Door, repo, ctx}).labels(number)
	if err != nil {
		return nil, err
	}
	held := map[string]bool{}
	for _, l := range have {
		held[strings.ToLower(l)] = true
	}
	var missing []string
	for _, l := range wanted {
		if !held[strings.ToLower(l)] {
			missing = append(missing, l)
		}
	}
	return missing, nil
}

// readDrafts are the drafts of the JSON list listing; refused naming the first wrong one.
func readDrafts(listing string) ([]workFiling, error) {
	text, err := readTextFile(listing, "draft list")
	if err != nil {
		return nil, err
	}
	v, err := Loads(text)
	if err != nil {
		return nil, refuse("file-drafts: %s is no JSON (%v)", listing, err)
	}
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		return nil, refuse("file-drafts: %s must hold a non-empty JSON list of drafts", listing)
	}
	isInt := func(v any) bool {
		n, ok := v.(interface{ Int64() (int64, error) })
		if !ok {
			return false
		}
		_, err := n.Int64()
		return err == nil
	}
	var drafts []workFiling
	for i, item := range list {
		where := fmt.Sprintf("file-drafts: draft %d of %s", i+1, listing)
		o, ok := item.(*Obj)
		title, isText := o.Get("title").(string)
		if !ok || !isText || strings.TrimSpace(title) == "" {
			return nil, refuse("%s needs a title", where)
		}
		var unknown []string
		allowed := map[string]bool{"title": true, "body_file": true, "fields": true, "labels": true, "blocked_by": true, "attach": true, "separate": true}
		for _, k := range o.Keys() {
			if !allowed[k] {
				unknown = append(unknown, k)
			}
		}
		sort.Strings(unknown)
		if len(unknown) > 0 {
			return nil, refuse("%s: unknown key %s", where, template.ReprString(unknown[0]))
		}
		if o.Has("body_file") == o.Has("fields") {
			return nil, refuse("%s needs exactly one of body_file and fields", where)
		}
		d := workFiling{title: title}
		if labels := o.Get("labels"); o.Has("labels") {
			l, ok := labels.([]any)
			for _, x := range l {
				s, isText := x.(string)
				ok = ok && isText
				d.extra = append(d.extra, s)
			}
			if !ok {
				return nil, refuse("%s: labels must be a list of strings", where)
			}
		}
		if blocked := o.Get("blocked_by"); o.Has("blocked_by") {
			l, ok := blocked.([]any)
			for _, x := range l {
				ok = ok && isInt(x)
				d.blockers = append(d.blockers, Int(x))
			}
			if !ok {
				return nil, refuse("%s: blocked_by must be a list of issue numbers", where)
			}
		}
		folder := filepath.Dir(listing)
		beside := func(name string) string {
			if filepath.IsAbs(name) {
				return name
			}
			return filepath.Join(folder, name)
		}
		if o.Has("body_file") {
			d.bodyFile = beside(Str(o.Get("body_file")))
		} else {
			d.fields = beside(Str(o.Get("fields")))
		}
		attach, separate := o.Get("attach"), o.Get("separate")
		if attach != nil && !isInt(attach) {
			return nil, refuse("%s: attach must be an issue number", where)
		}
		if separate != nil {
			s, ok := separate.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return nil, refuse("%s: separate must be the reason it stands alone", where)
			}
		}
		if attach != nil && separate != nil {
			return nil, refuse("%s: give attach or separate, not both", where)
		}
		d.attach = Int(attach)
		if separate != nil {
			d.separate, d.hasSeparate = separate.(string), true
		}
		drafts = append(drafts, d)
	}
	return drafts, nil
}

func runBacklogFile(ctx context.Context, env Env, a Args) (int, error) {
	if a.Given("body-file") == a.Given("fields") {
		return 0, usageError{"issues backlog file: error: one of the arguments --body-file --fields is required"}
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(a.Str("title")) == "" {
		return 0, refuse("backlog file needs a title and a body")
	}
	var text *string
	if !a.Given("fields") {
		read, err := readFile(a.Str("body-file"), "backlog body")
		if err != nil {
			return 0, err
		}
		read = strings.TrimSpace(read)
		if read == "" {
			return 0, refuse("backlog file needs a title and a body")
		}
		marked := fleetMarked(read + "\n")
		text = &marked
	}
	body, given, err := templateBody(ctx, env, "ticket", "backlog file", a.Str("fields"), text)
	if err != nil {
		return 0, err
	}
	title, err := checkedName("backlog file", a.Str("title"))
	if err != nil {
		return 0, err
	}
	if _, err := filingCheck(ctx, env, repo, "backlog file", "", nil); err != nil {
		return 0, err
	}
	labels := []string{BacklogLabel, PersonLabel}
	step := Step{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "create", "title", title, "body", body, "labels", toAnyList(labels)),
		Gives: []string{"number"}}
	outcome, err := filedOnce(ctx, env, repo, "backlog file", title, body, filing{step, labels}, 0, "ticket", a.On("hold"), &given, nil, nil)
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(env.Stdout, outcome.line(repo, "backlog issue"))
	return 0, nil
}

// checkedKind is kind where it names a kind of work, else refused.
func checkedKind(kind string) (string, error) {
	if !contains(releaseKinds, kind) {
		return "", refuse("route --type %s names no package kind; use one of %s", template.ReprString(kind), strings.Join(releaseKinds, ", "))
	}
	return kind, nil
}

// routedBody is the body unchanged, then the handled record and the routing section: the original
// title as "Routed from" and the routing file's sections, each one heading level down; where the
// routing names no Package kind, one stating kind.
func routedBody(body, title, routing, kind string) string {
	fenced := false
	var lines []string
	for _, line := range splitLines(strings.TrimSpace(routing)) {
		if strings.HasPrefix(strings.TrimLeftFunc(line, isSpace), "```") {
			fenced = !fenced
		}
		if !fenced && sectionHeading.MatchString(line) {
			line = "#" + line
		}
		lines = append(lines, line)
	}
	if section(markdownSections(routing), "Package kind") == "" {
		lines = append(lines, "", "### Package kind", "", kind)
	}
	return strings.TrimRightFunc(body, isSpace) + "\n\n" + HandledMarker + "\n## " + RoutingSection + "\n\nRouted from: " +
		strings.TrimSpace(title) + "\n\n" + strings.Join(lines, "\n") + "\n"
}

func runRoute(ctx context.Context, env Env, a Args) (int, error) {
	if a.Given("routing-file") == a.Given("fields") {
		return 0, usageError{"issues route: error: one of the arguments --routing-file --fields is required"}
	}
	if a.Given("issue-title") != a.Given("issue-body") {
		return 0, refuse("route takes --issue-title and --issue-body together")
	}
	if a.Given("issue-association") && !a.Given("issue-body") {
		return 0, refuse("route: --issue-association goes with --issue-title and --issue-body")
	}
	number, err := positiveInt(a.Pos("issue"), "issue")
	if err != nil {
		return 0, err
	}
	kind := a.Str("type")
	if !a.Given("type") {
		kind = "feat"
	}
	line, err := routeOutsideIssue(ctx, env, number, a, kind)
	return printed(env, line, err)
}

// routeOutsideIssue routes a checked outside issue as a work issue in one edit, once: its title
// becomes its branch name, it gets the work labels, and its body the routing section.
func routeOutsideIssue(ctx context.Context, env Env, number int, a Args, kind string) (string, error) {
	routing := ""
	if a.Given("routing-file") {
		var err error
		if routing, err = readTextFile(a.Str("routing-file"), "routing sections"); err != nil {
			return "", err
		}
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return "", err
	}
	handing := handOff(env.Door)
	read := a.Given("issue-body")
	if !read && handing {
		return "", refuse("route reads #%d through gh, which is not signed in here; read the issue with the GitHub tools and pass --issue-title <title> --issue-body <file with its body>", number)
	}
	g := gitHub{env.Door, repo, ctx}
	if handing {
		fmt.Fprintln(env.Stdout, Plan{"paused? " + PauseLabel + " issues of " + string(repo), []Step{pauseStep(repo)}, "no issue listed: run the plan below"}.Text())
	} else {
		found, err := pauseIssues(g)
		if err != nil {
			return "", err
		}
		if err := refuseWhilePaused("route", found); err != nil {
			return "", err
		}
	}
	inside, err := outsideSwitch(env.Root)
	if err != nil {
		return "", err
	}
	var title, text, association string
	hasAssociation := a.Given("issue-association")
	association = a.Str("issue-association")
	switch {
	case read:
		title = a.Str("issue-title")
		if text, err = readFile(a.Str("issue-body"), "issue body"); err != nil {
			return "", err
		}
	case inside != nil:
		o, err := g.obj("issues/" + itoa(number))
		if err != nil {
			return "", err
		}
		title, text = Str(o.Get("title")), Str(o.Get("body"))
		association, hasAssociation = associationOf(o), true
	default:
		issue, err := fetchIssue(g, number, false)
		if err != nil {
			return "", err
		}
		title, text = issue.Title, issue.Body
	}
	if section(markdownSections(text), RoutingSection) != "" {
		return "", refuse("route: #%d is routed already; edit its %s section", number, RoutingSection)
	}
	branch := shortName(title)
	if a.Given("title") {
		branch = strings.TrimSpace(a.Str("title"))
	} else if _, err := checkedKind(kind); err != nil {
		return "", err
	}
	if branch == "" {
		return "", refuse("route needs a title, the ticket's name and its branch, or none to derive it")
	}
	if branch, err = checkedName("route", branch); err != nil {
		return "", err
	}
	if inside != nil && !(hasAssociation && Inside(association, inside)) {
		text, _ = Envelope(text, fmt.Sprintf("the body of issue #%d", number), association)
	}
	if _, err := checkedKind(kind); err != nil {
		return "", err
	}
	var body, given string
	if !a.Given("fields") {
		routed := routedBody(text, title, routing, kind)
		if body, _, err = templateBody(ctx, env, "routed", "route", "", &routed); err != nil {
			return "", err
		}
		given = routed
	} else {
		answer, err := env.gate().Ask(ctx, "routed", O("text", text, "title", title, "fields", a.Str("fields"), "kind", kind))
		if err != nil {
			return "", err
		}
		body = Str(answer.Get("body"))
		given = body
	}
	step := Step{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "update", "issue_number", number, "title", branch,
		"body", body, "labels", "<the issue's labels with "+strings.Join(workLabels(ctx, env.Root, string(repo)), ", ")+">"),
		Note: "issue_read get_labels reads the issue's labels; issue_write sets the whole list"}
	outcome, err := filedOnce(ctx, env, repo, "route", branch, body, filing{step, nil}, number, "routed", a.On("hold"), &given, nil, nil)
	if err != nil {
		return "", err
	}
	if outcome.twin != 0 {
		return outcome.line(repo, branch), nil
	}
	if outcome.number == 0 {
		line := fmt.Sprintf("Run the GitHub plan above to route #%d as %s once", number, branch)
		if outcome.held {
			line += "; it is held: " + unholdHint(number)
		}
		return line, nil
	}
	line := fmt.Sprintf("Routed issue #%d as %s", number, branch)
	if outcome.lower != 0 {
		line += fmt.Sprintf("; closed as a duplicate of #%d", outcome.lower)
	}
	if outcome.held {
		line += "; held: labelled " + OffTemplateLabel + " and not ready; " + unholdHint(number)
	}
	return line, nil
}

// issueRead is issue number as command reads it: through gh, or without gh from issueFile, the
// GitHub tools' issue_read answer.
func issueRead(ctx context.Context, env Env, repo Repo, number int, issueFile string, command string, handing bool) (*Obj, error) {
	var issue *Obj
	var err error
	switch {
	case !handing:
		issue, err = (gitHub{env.Door, repo, ctx}).obj("issues/" + itoa(number))
	case issueFile != "":
		issue, err = issueAnswer(issueFile)
	default:
		return nil, refuse("%s: gh is not usable, so it cannot read #%d: save your GitHub tools' issue_read (method get) answer of it to a file and pass --issue-body <file> (%s)", command, number, WithoutGh)
	}
	if err != nil {
		return nil, err
	}
	if Int(issue.Get("number")) != number {
		return nil, refuse("%s: the issue read is not #%d: give issue_read's answer of it", command, number)
	}
	return issue, nil
}

func runStamp(ctx context.Context, env Env, a Args) (int, error) {
	number, repo, err := issueOf(ctx, env, a, issueArgument)
	if err != nil {
		return 0, err
	}
	handing := handOff(env.Door)
	issue, err := issueRead(ctx, env, repo, number, a.Str("issue-body"), "stamp", handing)
	if err != nil {
		return 0, err
	}
	labels := labelNames(issue)
	sort.Strings(labels)
	request := O("repo", string(repo), "number", number, "title", Str(issue.Get("title")), "body", Str(issue.Get("body")),
		"labels", toAnyList(dedupe(labels)), "template", nil)
	if a.Given("template") {
		request.Set("template", a.Str("template"))
	}
	answer, err := env.gate().Ask(ctx, "stamp", request)
	if err != nil {
		return 0, err
	}
	if answer.Has("named") {
		fmt.Fprintf(env.Stdout, "#%d names its template already, nothing stamped: %s\n", number, Str(answer.Get("named")))
		return 0, nil
	}
	stamped, marker := Str(answer.Get("stamped")), Str(answer.Get("marker"))
	step := Step{Tool: "issue_write", Arguments: with(ownerRepo(repo), "method", "update", "issue_number", number, "body", stamped),
		Note: "the body as it stands with the template's marker line added; nothing else changes"}
	if handing {
		fmt.Fprintln(env.Stdout, Plan{fmt.Sprintf("stamp #%d", number), []Step{step}, fmt.Sprintf("#%d is stamped: %s", number, marker)}.Text())
		fmt.Fprintf(env.Stdout, "Run the GitHub plan above to stamp #%d\n", number)
		return 0, nil
	}
	if _, err := (gitHub{env.Door, repo, ctx}).write("PATCH", "issues/"+itoa(number), O("body", stamped)); err != nil {
		return 0, err
	}
	url := webURL(issue)
	if url == "" {
		url = repo.IssueURL(number)
	}
	fmt.Fprintf(env.Stdout, "Stamped #%d %s: %s\n", number, url, marker)
	return 0, nil
}

func dedupe(sortedList []string) []string {
	var out []string
	for i, s := range sortedList {
		if i == 0 || s != sortedList[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// heldTemplate is the template the command that filed held issue number checked, by its labels.
func heldTemplate(number int, issue *Obj) (string, error) {
	labels := map[string]bool{}
	for _, l := range labelNames(issue) {
		labels[l] = true
	}
	if labels[BacklogLabel] {
		return "ticket", nil
	}
	if labels["work"] {
		if routedPattern.MatchString(Str(issue.Get("body"))) {
			return "routed", nil
		}
		return "work", nil
	}
	names := sortedKeys(labels)
	listed := strings.Join(names, ", ")
	if listed == "" {
		listed = "nothing"
	}
	return "", refuse("unhold: #%d is labelled %s, neither %s nor work, so no filing command's template fits it", number, listed, BacklogLabel)
}

func runUnhold(ctx context.Context, env Env, a Args) (int, error) {
	number, repo, err := issueOf(ctx, env, a, issueArgument)
	if err != nil {
		return 0, err
	}
	handing := handOff(env.Door)
	issue, err := issueRead(ctx, env, repo, number, a.Str("issue-body"), "unhold", handing)
	if err != nil {
		return 0, err
	}
	state := strings.ToLower(Str(issue.Get("state")))
	if state == "" {
		state = "open"
	}
	if state != "open" {
		return 0, refuse("unhold: #%d is closed: nothing to unhold", number)
	}
	labels := map[string]bool{}
	for _, l := range labelNames(issue) {
		labels[l] = true
	}
	if !labels[OffTemplateLabel] {
		return 0, refuse("unhold: #%d is not held (%s): nothing to unhold", number, OffTemplateLabel)
	}
	templateName, err := heldTemplate(number, issue)
	if err != nil {
		return 0, err
	}
	title, body := Str(issue.Get("title")), Str(issue.Get("body"))
	if _, err := checkedName("unhold", title); err != nil {
		return 0, err
	}
	if err := refuseDangling(ctx, env.SE, repo, "unhold", body); err != nil {
		return 0, err
	}
	if _, err := env.gate().Ask(ctx, "unhold", O("repo", string(repo), "template", templateName, "title", title, "body", body)); err != nil {
		return 0, err
	}
	work := labels["work"]
	done := OffTemplateLabel + " removed"
	var steps []Step
	if work {
		done += ", ready added"
		steps = append(steps, labelStep(repo, number, "ready", true))
	}
	steps = append(steps, labelStep(repo, number, OffTemplateLabel, false))
	if handing {
		fmt.Fprintln(env.Stdout, Plan{fmt.Sprintf("unhold #%d", number), steps, fmt.Sprintf("#%d is unheld: %s", number, done)}.Text())
		fmt.Fprintf(env.Stdout, "Run the GitHub plan above to unhold #%d\n", number)
		return 0, nil
	}
	g := gitHub{env.Door, repo, ctx}
	if work {
		if _, err := ensureLabels(g, []string{"ready"}); err != nil {
			return 0, err
		}
		if err := g.editLabels(number, []string{"ready"}, nil); err != nil {
			return 0, err
		}
	}
	if err := g.editLabels(number, nil, []string{OffTemplateLabel}); err != nil {
		return 0, err
	}
	blocked := false
	if summary, ok := issue.Get("issue_dependencies_summary").(*Obj); ok {
		blocked = Int(summary.Get("blocked_by")) > 0
	}
	url := webURL(issue)
	if url == "" {
		url = repo.IssueURL(number)
	}
	line := fmt.Sprintf("Unheld #%d %s: %s", number, url, done)
	if blocked && work {
		line += "; ready and start skip it while its open blockers stay open"
	}
	fmt.Fprintln(env.Stdout, line)
	return 0, nil
}
