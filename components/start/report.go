package start

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"se/components/template"
)

// The start report (docs/boot.md "The start report"): rendered from its template,
// templates/boot-report.md, and nothing else; what the session alone acts on comes below it.

// reportTemplate is the template SE's start report is rendered from, detailsTemplate the one of
// its details, which the report shows where they are asked for (--full).
const (
	reportTemplate  = "boot-report"
	detailsTemplate = "boot-details"
)

// forSession heads what the start hands the session alone, below the start report.
const forSession = "For the session, not part of the report:"

// rootName names SE's root in the hook's context.
const rootName = "SE root"

// handover is the handover file in the project's checkout that SE's catch-up writes.
const handover = ".se/handover.md"

// upgradeGuide is SE's upgrade guide (scripts/upgrade_guide.py GUIDE).
const upgradeGuide = "docs/upgrading.md"

var pageOf = [][2]string{{"skills_page", "docs/skills.md"}, {"rules_page", "docs/rules.md"}, {"subagents_page", "docs/sub-agents.md"}}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

// pageLink is the link to one page of the documentation: its chapter in obs's one HTML file.
func pageLink(docs, page string) string {
	anchor := strings.Trim(nonWord.ReplaceAllString(strings.ToLower(strings.TrimSuffix(page, ".md")), "-"), "-")
	if docs == "" {
		docs = "."
	}
	return docs + "#" + anchor
}

// Row is one row of the report's table.
type Row struct{ Name, Loaded, Newest string }

func reportRow(s State) Row {
	item := s.Item
	newest := vtext(s.Latest)
	switch {
	case item.Kind == "local":
		newest = "local"
	case s.Error != "" || s.Unchecked || s.Latest == nil:
		newest = "unknown"
	}
	return Row{item.Name, vtext(item.Version), newest}
}

// and is `a`, `a and b`, `a, b and c`.
func and(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// behind says whether a row's newest release is newer than its loaded version, from its text.
func behind(r Row) bool {
	newest, ok := ParseVersion(r.Newest)
	if !ok {
		return false
	}
	if r.Loaded == "none" {
		return true
	}
	loaded, ok := ParseVersion(r.Loaded)
	return ok && loaded.less(newest)
}

// LockedRow is a table row with whether SE locks it (one of SE's required rows).
type LockedRow struct {
	Row    Row
	Locked bool
}

// UpdateLine is the report's last line from the table's rows alone: the template's `update`
// case and the names it names.
func UpdateLine(rows []LockedRow) (string, string) {
	var stopped, arriving []string
	due := false
	for _, r := range rows {
		if r.Locked && r.Row.Loaded == "none" {
			stopped = append(stopped, r.Row.Name)
		}
	}
	if len(stopped) > 0 {
		return "stopped", and(stopped)
	}
	unknown := false
	for _, r := range rows {
		if behind(r.Row) {
			if r.Locked {
				arriving = append(arriving, r.Row.Name+" "+r.Row.Newest)
			} else {
				due = true
			}
		}
		unknown = unknown || r.Row.Newest == "unknown"
	}
	switch {
	case len(arriving) > 0 && due:
		return "due_next", and(arriving)
	case len(arriving) > 0:
		return "next", and(arriving)
	case due:
		return "due", ""
	case unknown:
		return "unknown", ""
	}
	return "current", ""
}

func requiredRow(l Loaded, states []State) Row {
	newest := "unknown"
	for _, s := range states {
		if s.Item.Name == l.Name {
			newest = reportRow(s).Newest
			break
		}
	}
	loaded := l.Version
	if loaded == "" {
		loaded = "none"
	}
	return Row{l.Name, loaded, newest}
}

// reportValues are the fields of the start report.
func reportValues(r Report) template.Object {
	var states []State
	for _, s := range r.States {
		if s.Item.Name != "se" {
			states = append(states, s)
		}
	}
	required := map[string]bool{}
	for _, l := range r.Required {
		required[strings.ToLower(l.Name)] = true
	}
	rows := []LockedRow{{reportRow(states[0]), false}}
	for _, l := range r.Required {
		rows = append(rows, LockedRow{requiredRow(l, r.RequiredStates), true})
	}
	for _, s := range states[1:] {
		if !required[strings.ToLower(s.Item.Name)] {
			rows = append(rows, LockedRow{reportRow(s), false})
		}
	}
	c := r.Local.Counts
	docs := r.Local.DocsURL
	if docs == "" {
		docs = "."
	}
	values := template.Object{{Key: "skills", Value: fmt.Sprint(c.Skills)}, {Key: "rules", Value: fmt.Sprint(c.Rules)},
		{Key: "subagents", Value: fmt.Sprint(c.Subagents)}, {Key: "docs", Value: docs}}
	for _, p := range pageOf {
		values = append(values, template.Pair{Key: p[0], Value: pageLink(r.Local.DocsURL, p[1])})
	}
	var table []any
	for _, row := range rows {
		table = append(table, template.Object{{Key: "name", Value: row.Row.Name},
			{Key: "loaded", Value: row.Row.Loaded}, {Key: "newest", Value: row.Row.Newest}})
	}
	update, names := UpdateLine(rows)
	values = append(values, template.Pair{Key: "components", Value: table},
		template.Pair{Key: "update", Value: update}, template.Pair{Key: "names", Value: names})
	return append(values, versionPairs(r)...)
}

// Greeting is SE's start report, rendered from its template in SE's templates/: its header and
// what the battery found to do (r.Capabilities), nothing more where everything is fine.
func Greeting(r Report, se string) ([]string, error) {
	var findings []any
	for _, c := range r.Capabilities {
		if said := Finding(c); said != "" {
			findings = append(findings, template.Object{{Key: "capability", Value: c.Capability}, {Key: "finding", Value: said}})
		}
	}
	return render(se, reportTemplate, template.Object{{Key: "version", Value: vtext(r.Local.SEVersion)}, {Key: "findings", Value: findings}})
}

// Details are the start's details below the report's header: the documentation's links, each
// component's loaded and newest version, the update line, the versions and the self-tests.
func Details(r Report, se string) ([]string, error) {
	return render(se, detailsTemplate, reportValues(r))
}

func render(se, name string, values template.Object) ([]string, error) {
	catalog, err := template.LoadFolder(filepath.Join(se, template.TemplatesFolder), template.SERepository)
	if err != nil {
		return nil, err
	}
	t, ok := catalog[name]
	if !ok {
		return nil, fmt.Errorf("templates: no template %s in %s", name, filepath.Join(se, template.TemplatesFolder))
	}
	text, err := template.RenderFields(t, values)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(text, "\n"), "\n"), nil
}

// SessionLines is what the start found for the session, never shown to the person in the report.
func SessionLines(r Report, se string, env func(string) string) []string {
	var out []string
	out = append(out, requiredLines(r)...)
	out = append(out, checkLines(r, se)...)
	out = append(out, componentLines(r, se)...)
	out = append(out, skillLines(r.Local, env)...)
	out = append(out, workLines(r, se)...)
	return append(out, handoverLines(r.Root)...)
}

// handoverLines names the handover where the project's checkout holds one.
func handoverLines(root string) []string {
	if root == "" || !isFile(filepath.Join(root, filepath.FromSlash(handover))) {
		return nil
	}
	return []string{"Handover: " + filepath.ToSlash(filepath.Join(root, filepath.FromSlash(handover))) +
		", written by the previous SE session on this machine; read it first: where the work stands and how to resume"}
}

// requiredLines is what the session alone is told of SE's required components.
func requiredLines(r Report) []string {
	var out []string
	answered := map[string]string{}
	for _, l := range r.Required {
		if l.Note != "" {
			out = append(out, l.Note)
		}
		if l.Version != "" {
			answered[strings.ToLower(l.Name)] = l.Version
		}
	}
	for _, s := range r.States {
		loaded := answered[strings.ToLower(s.Item.Name)]
		v, ok := ParseVersion(loaded)
		if loaded != "" && s.Item.Version != nil && ok && v != *s.Item.Version {
			out = append(out, fmt.Sprintf("%s: the project locks %s; SE loaded %s for itself", s.Item.Name, vtext(s.Item.Version), loaded))
		}
	}
	return out
}

// SECheckout is root where it is a checkout of the SE at se (its plugin manifest names the same
// plugin) other than se itself, else "": a start there uses the checkout as SE's root for every
// call it makes, so it never mixes the checkout's code with the installed SE's scripts (SE#1835).
func SECheckout(se, root string) string {
	if root == "" || same(root, se) {
		return ""
	}
	name := pluginField(se, "name")
	if name == "" || pluginField(root, "name") != name || !isDir(filepath.Join(root, "scripts")) ||
		!isFile(filepath.Join(root, template.TemplatesFolder, reportTemplate+".md")) {
		return ""
	}
	return root
}

// checkoutLines name the switch to the checkout of SE as SE's root, and where the installed SE the
// host loaded is older, why that can be.
func checkoutLines(installed, checkout string) []string {
	running, at := parseVersion(project(installed)["version"]), parseVersion(project(checkout)["version"])
	line := fmt.Sprintf("SE root: this checkout of SE (%s), not the installed SE %s the host loaded: every call of the start goes to the checkout, and SE's scripts run from it",
		vtext(at), vtext(running))
	if running != nil && at != nil && running.less(*at) {
		line += `; the host's plugin is older: in the cloud, a container restored from a cached snapshot, which the environment rebuilds only when its setup script changes (docs/install.md "Cloud sessions")`
	}
	return []string{line}
}

func skillLines(l Local, env func(string) string) []string {
	if l.SkillsError != "" {
		return []string{"Skills check not done: " + l.SkillsError}
	}
	if len(l.Lacking) == 0 {
		return nil
	}
	var named, installs []string
	for _, lack := range l.Lacking {
		named = append(named, lack.Skill.Name()+" ("+strings.Join(lack.Roles, ", ")+")")
		if !contains(installs, lack.Skill.install()) {
			installs = append(installs, lack.Skill.install())
		}
	}
	if strings.ToLower(env(cloudEnv)) == "true" {
		return []string{"Missing for SE's agents: " + strings.Join(named, "; ") +
			". This cloud session lacks them; the cloud environment provides plugins (" + cloudPlugins + ")"}
	}
	return []string{"Missing for SE's agents: " + strings.Join(named, "; ") + ". Install: " + strings.Join(installs, " && ")}
}

func runningReason(r Report) string {
	if r.Running {
		return "running in the background"
	}
	return "not run yet"
}

func anyUnchecked(r Report) bool {
	for _, s := range r.States {
		if s.Unchecked {
			return true
		}
	}
	return false
}

func checkLines(r Report, se string) []string {
	var out []string
	for _, e := range r.Errors() {
		out = append(out, "Update check not done: "+e+"; "+checkRemedy(se))
	}
	if anyUnchecked(r) {
		out = append(out, "Update check not done: "+runningReason(r)+"; the next start shows its result")
	}
	return out
}

func componentLines(r Report, se string) []string {
	command, problem := componentsCommand(r.Root)
	if problem != "" {
		return []string{"Component check not done: " + problem}
	}
	if command == nil {
		return nil
	}
	found := r.Components
	if found == nil {
		if anyUnchecked(r) {
			return nil // the update check's line already says it runs
		}
		return []string{"Component check not done: " + runningReason(r) + "; the next start shows its result"}
	}
	if e, has := found["error"]; has {
		return []string{"Component check not done: " + pyStr(e) + "; " + checkRemedy(se)}
	}
	run := strings.Join(command, " ")
	var out []string
	offers, _ := found["offers"].([]any)
	for _, o := range offers {
		offer, _ := o.(map[string]any)
		name, kind := pyStr(offer["name"]), pyStr(offer["kind"])
		installed, newest := offer["installed"], offer["newest"]
		have, latest := parseVersion(installed), parseVersion(newest)
		if latest == nil {
			continue // installed, and no source offers it any more
		}
		if installed == "not installed" {
			out = append(out, fmt.Sprintf("Component %s (%s): not installed, newest %s; install it: %s install %s", name, kind, pyStr(newest), run, name))
		} else if have != nil && have.less(*latest) {
			out = append(out, fmt.Sprintf("Component %s (%s): %s -> %s; update it: %s update %s", name, kind, pyStr(installed), pyStr(newest), run, name))
		}
	}
	return out
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, _ := x.Float64()
		return f != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

func plural(count any, word string) string {
	text := pyStr(count)
	if text == "1" {
		return text + " " + word
	}
	return text + " " + word + "s"
}

func workLines(r Report, se string) []string {
	work := r.Work
	s := filepath.ToSlash(se)
	var out []string
	for _, kind := range [][2]string{
		{"retro", "uv run python " + s + "/scripts/retro.py collect <retro issue> --out <draft>"},
		{"overhaul", "uv run python " + s + "/scripts/overhaul.py read <overhaul issue> --out <draft>"}} {
		part, _ := work[kind[0]].(map[string]any)
		name := strings.ToUpper(kind[0][:1]) + kind[0][1:]
		live := ""
		if part["from"] == "kern" {
			live = ", live from kern"
		}
		if e, has := part["error"]; has {
			out = append(out, name+" check not done: "+pyStr(e)+"; "+checkRemedy(se))
		} else if truthy(part["open"]) {
			var runs []string
			list, _ := part["open"].([]any)
			for _, n := range list {
				runs = append(runs, "#"+pyStr(n))
			}
			out = append(out, name+" open: "+strings.Join(runs, ", ")+live+"; SE files no new issue until the person has decided its findings in an SE session; a retro agent runs it in its own session: "+kind[1])
		} else if part["due"] == true {
			out = append(out, name+" due: "+pyStr(part["reason"])+live+"; the next issue SE files (work_tickets.py file) files it first, and a retro agent runs it in its own session: "+kind[1])
		}
	}
	fleet, _ := work["fleet"].(map[string]any)
	findings, _ := fleet["findings"].([]any)
	if e, has := fleet["error"]; has {
		out = append(out, "Fleet check not done: "+pyStr(e)+"; "+checkRemedy(se))
	} else if len(findings) > 0 {
		var kinds []string
		issues := map[string][]string{}
		for _, f := range findings {
			finding, _ := f.(map[string]any)
			kind := pyStr(finding["kind"])
			if _, seen := issues[kind]; !seen {
				kinds = append(kinds, kind)
			}
			issues[kind] = append(issues[kind], "#"+pyStr(finding["issue"]))
		}
		where := ""
		if r.Root != "" {
			where = " --worktree " + filepath.ToSlash(r.Root)
		}
		live := ""
		if fleet["from"] == "kern" {
			live = ", live from kern over " + plural(fleet["issues"], "issue") + " read"
		}
		var parts []string
		for _, kind := range kinds {
			parts = append(parts, kind+" "+strings.Join(issues[kind], ", "))
		}
		out = append(out, "Fleet: "+plural(json.Number(fmt.Sprint(len(findings))), "finding")+" ("+strings.Join(parts, "; ")+")"+live+
			"; see each with its remedy: uv run python "+s+"/scripts/work_tickets.py fleet-check"+where)
	}
	if head, _ := work["queue"].(map[string]any); head != nil && head["place"] != "Nothing" {
		what := pyStr(head["title"])
		if truthy(head["number"]) {
			what = pyStr(head["repo"]) + "#" + pyStr(head["number"]) + " " + what
		}
		out = append(out, "Next for SE: "+pyStr(head["place"])+": "+what+", live from kern; "+pyStr(head["step"])+
			"; the queue: se work-queue --role se")
	}
	leftovers, _ := work["leftovers"].(map[string]any)
	found, _ := leftovers["found"].([]any)
	if e, has := leftovers["error"]; has {
		out = append(out, "Leftovers not read: "+pyStr(e)+"; "+checkRemedy(se))
	} else if summary := leftoverSummary(found); summary != "" {
		where := ""
		if r.Root != "" {
			where = " --worktree " + filepath.ToSlash(r.Root)
		}
		out = append(out, "Leftovers: "+summary+"; see each with its last commit and age, and the one "+
			"ref-maintenance run that deletes the branches: uv run python "+s+"/scripts/work_tickets.py leftovers"+where)
	}
	return out
}

// LeftoverKinds is each kind of leftover the work check names, singular to plural, as
// scripts/work_tickets.py `LEFTOVER_KINDS` owns them (TestTheLeftoverKindsAreWorkTicketsOwn holds
// the two equal).
var LeftoverKinds = map[string]string{
	"unmerged branch":                 "unmerged branches",
	"branch of a closed pull request": "branches of closed pull requests",
	"merged branch":                   "merged branches",
	"session branch":                  "session branches",
	"integrated worktree":             "integrated worktrees",
	"finished session":                "finished sessions",
}

// leftoverSummary is the leftovers in one line, by kind in the order first found, as
// work_tickets.py `leftover_summary` writes it; a kind it does not know is left out.
func leftoverSummary(found []any) string {
	var kinds []string
	names := map[string][]string{}
	for _, f := range found {
		item, _ := f.(map[string]any)
		kind := pyStr(item["kind"])
		if _, known := LeftoverKinds[kind]; !known {
			continue
		}
		if _, seen := names[kind]; !seen {
			kinds = append(kinds, kind)
		}
		names[kind] = append(names[kind], pyStr(item["name"]))
	}
	var parts []string
	for _, kind := range kinds {
		word := kind
		if len(names[kind]) != 1 {
			word = LeftoverKinds[kind]
		}
		parts = append(parts, strconv.Itoa(len(names[kind]))+" "+word+" ("+strings.Join(names[kind], ", ")+")")
	}
	return strings.Join(parts, "; ")
}

func upgradeSections(inUse, newest int) string {
	if first := inUse + 1; first < newest {
		return fmt.Sprintf(`then follow SE's %s, sections "SE %d" to "SE %d", in order`, upgradeGuide, first, newest)
	}
	return fmt.Sprintf(`then follow SE's %s, section "SE %d"`, upgradeGuide, newest)
}

// takeOutside is the remedy for a version outside the range.
func takeOutside(s State, root, se string) string {
	item, outside := s.Item, s.Outside
	if item.Kind == "se" {
		return fmt.Sprintf(`to take it, install SE %s again as docs/install.md "Install" says, `, outside) + upgradeSections(item.Version[0], outside[0])
	}
	where := "se.toml"
	if root != "" {
		where = filepath.ToSlash(filepath.Join(root, "se.toml"))
	}
	return fmt.Sprintf(`to take it, set version = "^%d.%d" in [components.%s] of %s, then run: uv run python %s/scripts/se_modules.py update %s`,
		outside[0], outside[1], item.Name, where, filepath.ToSlash(se), item.Name)
}

func rangeOf(item Item) string {
	if item.Kind == "range" {
		return item.Range
	}
	return fmt.Sprintf("SE's major %d", item.Version[0])
}

// Full is the status: the greeting's first line, then every item with its version in use, the
// latest version and whether an update is due.
func Full(r Report, se string, env func(string) string) ([]string, error) {
	greeting, err := Greeting(r, se)
	if err != nil {
		return nil, err
	}
	lines := greeting[:1]
	if r.CheckedAt != nil {
		lines = append(lines, fmt.Sprintf("Update check: %d min ago", int64(r.Now-*r.CheckedAt)/60))
	}
	due := false
	for _, s := range r.States {
		item := s.Item
		use := vtext(item.Version)
		if item.Note != "" {
			use += " (" + item.Note + ")"
		}
		switch {
		case item.Kind == "local":
			lines = append(lines, item.Name+": in use "+use+"; local, refresh never touches it")
			continue
		case item.URL == "":
			lines = append(lines, item.Name+": in use "+use+"; not checked")
			continue
		case s.Error != "" || s.Unchecked:
			lines = append(lines, item.Name+": in use "+use+"; latest unknown")
			continue
		}
		verdict := "up to date"
		if s.Due != nil {
			verdict = "update due to " + s.Due.String()
			due = true
		} else if item.Kind == "commit" {
			verdict = "pinned by commit, refresh leaves it (se_modules.py update moves it)"
		}
		if s.Outside != nil {
			verdict += fmt.Sprintf("; %s is outside %s, never applied by refresh; %s", s.Outside, rangeOf(item), takeOutside(s, r.Root, se))
		}
		lines = append(lines, item.Name+": in use "+use+"; latest "+vtext(s.Latest)+"; "+verdict)
	}
	if due {
		lines = append(lines, "Refresh: "+command(se, "refresh"))
	}
	lines = append(lines, checkLines(r, se)...)
	lines = append(lines, componentLines(r, se)...)
	lines = append(lines, skillLines(r.Local, env)...)
	return append(lines, workLines(r, se)...), nil
}

// defaultAgentEnv names the agent a session starts as (docs/install.md "Claude Code cloud").
const defaultAgentEnv = "SE_DEFAULT_AGENT"

// DefaultAgent is what SE_DEFAULT_AGENT hands the session: the sentence where it is `se` and SE's
// agent file exists; the note line where it is set to anything else; neither where unset or empty.
func DefaultAgent(se string, env func(string) string) (sentence, note string) {
	value := env(defaultAgentEnv)
	if value == "" {
		return "", ""
	}
	if value != "se" || !isFile(filepath.Join(se, "agents", "se.md")) {
		return "", "SE: " + defaultAgentEnv + " names no agent a session starts as: " + value
	}
	return "This session acts as the se agent unless it was started as another agent (--agent, an agent " +
		"picker) or its first message names another agent file, also where a compaction summarized " +
		"that message: read " + se + "/agents/se.md first and act as it defines.", ""
}

// Handed is the start report, then, where the start found any, what it found for the session.
func Handed(lines, session []string) string {
	if len(session) > 0 {
		lines = append(append(append([]string(nil), lines...), "", forSession), session...)
	}
	return strings.Join(lines, "\n")
}

// ShownNotes are the notes of the start the person sees above the report: a stop alone.
func ShownNotes(notes []string) []string {
	var out []string
	for _, n := range notes {
		if strings.HasPrefix(n, Stop) {
			out = append(out, n)
		}
	}
	return out
}

// ReportRequest is what the hand-over asks of the session: the person sees no hook output on
// some hosts (a Claude Code cloud session), so on every start, restart and compaction the session
// opens its first message with the report it runs live, never this copy or an earlier one. self
// is the se binary, se SE's root.
func ReportRequest(self, se string) string {
	return "SE's start report as this start wrote it; the person may not see it here. As SE, open your " +
		"first message after every start, restart and compaction with the live report: run " +
		"`" + filepath.ToSlash(self) + " start-status --se " + filepath.ToSlash(se) + " --greeting` and show its lines " +
		"above `" + forSession + "` as it prints them, never this copy or a report of an earlier start, " +
		"and add nothing to it. Act on what the start found for the session, and tell the person " +
		"only what needs their decision."
}

// RootLine is the one named value that tells a session where SE is: `<se>` in its skills.
func RootLine(se string) string { return rootName + ": " + se }

// HookOutput is the SessionStart hook output of host: the start report handed to the session
// with the request to open its first message with the live report, what the start found for the
// session alone, and SE's root. Claude Code also shows the person the report, a stop above it
// (systemMessage); Copilot's sessionStart reads only additionalContext.
func HookOutput(lines, notes []string, self, se, host string, env func(string) string, session []string) string {
	sentence, note := DefaultAgent(se, env)
	shown := append(ShownNotes(notes), lines...)
	var found []string
	if note != "" {
		found = append(found, note)
	}
	for _, n := range notes {
		if !contains(shown, n) {
			found = append(found, n)
		}
	}
	found = append(found, session...)
	context := Handed(shown, found) + "\n\n" + ReportRequest(self, se) + "\n\n" + RootLine(se) +
		"\n`<se>` in SE's skills and agents is this path: run SE's scripts as " +
		"`uv run python <se>/scripts/<name>.py`, never relative to the working directory."
	if sentence != "" {
		context += "\n\n" + sentence
	}
	if host == "copilot" {
		return `{"additionalContext": ` + pyString(context) + `}`
	}
	return `{"systemMessage": ` + pyString(strings.Join(shown, "\n")) + `, "hookSpecificOutput": {"hookEventName": "SessionStart", "additionalContext": ` + pyString(context) + `}}`
}

// pyString is a string as Python's json.dumps writes it: ASCII only.
func pyString(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range text {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r < 0x20 || (r > 0x7e && r < 0x10000):
			fmt.Fprintf(&b, `\u%04x`, r)
		case r >= 0x10000:
			hi, lo := utf16.EncodeRune(r)
			fmt.Fprintf(&b, `\u%04x\u%04x`, hi, lo)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
