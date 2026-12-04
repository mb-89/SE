package template

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	publiccheck "se/components/public-check"
)

// The filing modes of `se templates` (commandline.go), as the package doc's "SE's commands and
// the gate" says: check --filing and fill --filing find everything SE's filing commands would refuse in a text (its
// template's checks, the private terms of the public check, the name rule and the dangling
// commands) and answer `passes` or `refused`; draft --guidance and fill --filing hand the template's
// guidance notes first, once per session and in pages.

// Passes opens the answer of a filing check that refuses nothing.
const Passes = "passes"

// IssueActions are the actions that file an issue.
var IssueActions = []string{"issue.create", "issue.edit"}

const (
	nameRule  = "name"
	nameShape = "work_tickets:name_refusal"
)

// privateFindings are the public check's refused findings of a private term in title or body, a
// text of t, each naming the field that holds it by the engine's parse spans, by the lists of the
// checkout lists (components/public-check `PrivateFindings`, in this process).
var privateFindings = func(se, lists string, t *Template, title, body string) ([]Finding, error) {
	var spans []publiccheck.Span
	if !t.IsAdapter() {
		titled := title
		doc := Parse(t, body, &titled)
		if doc.err != nil {
			return nil, doc.err
		}
		for _, span := range Spans(doc) {
			spans = append(spans, publiccheck.Span{Field: span.Field, First: span.First, Lines: span.Lines})
		}
	}
	return privateTerms(lists, title, body, spans)
}

// privateTerms are the public check's findings of a private term in title or body by the lists of
// the checkout lists, the body's fields by spans (none: the body as one field).
func privateTerms(lists, title, body string, spans []publiccheck.Span) ([]Finding, error) {
	local, err := publiccheck.LoadLocal(lists, "")
	if err != nil {
		return nil, fmt.Errorf("templates: %v", err)
	}
	var found []Finding
	for _, f := range publiccheck.PrivateFindings(title, body, local, spans) {
		found = append(found, Finding{f.Field, f.Rule, f.Severity, f.Fix})
	}
	return found, nil
}

// apiRepository is `<owner>/<repo>` of a repository named with or without its host, folded.
func apiRepository(repo string) string {
	parts := strings.Split(strings.Trim(repositoryName(repo), "/"), "/")
	if len(parts) < 2 {
		return repositoryName(repo)
	}
	return strings.Join(parts[len(parts)-2:], "/")
}

// ownScripts reports whether a bare `scripts/…` path in an issue of repo names SE's own scripts:
// only in an issue of SE's own repository (work_tickets.py `own_scripts`).
func ownScripts(se, repo string) bool {
	url, err := originURL(se)
	if err != nil || url == "" || repo == "" {
		return false
	}
	return apiRepository(url) == apiRepository(repo)
}

func originURL(root string) (string, error) {
	for _, repo := range homeRepositories(root) {
		return repo, nil
	}
	return "", nil
}

// filingRepository is the repository a text would be filed in: given, else the project's origin;
// empty where it has neither.
func filingRepository(root, given string) string {
	if given != "" {
		return given
	}
	repo, _ := originURL(root)
	return repo
}

// FilingFindings are every finding a filing command would refuse or warn of for title and body
// against t, refusals first: the private terms of root's
// lists, the template's own check, the name rule where its title takes it, and the commands of SE
// the body names that do not exist.
func FilingFindings(t *Template, se, root, repo string, title *string, body string) ([]Finding, error) {
	given := ""
	if title != nil {
		given = *title
	}
	doc := Parse(t, body, &given)
	if doc.err != nil {
		return nil, doc.err
	}
	chosen := t
	if doc.inputs != nil {
		chosen = doc.inputs
	}
	found, err := privateFindings(se, root, chosen, given, body)
	if err != nil {
		return nil, err
	}
	doc.foreignScripts = !ownScripts(se, repo)
	checked, err := CheckText(t, doc, nil)
	if err != nil {
		return nil, err
	}
	found = append(found, checked...)
	var titleField *Field
	for _, item := range t.Fields {
		if item.Source == "title" {
			titleField = item
			break
		}
	}
	if title == nil {
		kept := found[:0]
		for _, f := range found {
			if titleField == nil || f.Field != titleField.Name {
				kept = append(kept, f)
			}
		}
		found = kept
	} else if titleField != nil && titleField.Shape == nameShape {
		if refusal := nameRefusal(*title); refusal != "" {
			kept := []Finding{{titleField.Name, nameRule, Refuse, refusal}}
			for _, f := range found {
				if !(f.Field == titleField.Name && f.Fix == refusal) {
					kept = append(kept, f)
				}
			}
			found = kept
		}
	}
	issue := false
	for _, action := range t.Actions {
		issue = issue || in(action, IssueActions)
	}
	dangling := false
	for _, f := range found {
		dangling = dangling || f.Rule == "dangling"
	}
	if issue && !dangling {
		for _, f := range Dangling(body, se, ownScripts(se, repo)) {
			found = append(found, Finding{"body", "dangling", Refuse, f.String() + ": correct it, or say in Requirements that this issue adds it"})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Severity == Refuse && found[j].Severity != Refuse })
	return found, nil
}

// filingRefusal is a filing check's refusal: the report's lines, its last naming the command that
// gives the empty template (word: draft, or fill for a fill).
func filingRefusal(t *Template, found []Finding, command, word, se string) []string {
	if t == nil {
		var lines []string
		for _, f := range found {
			if f.Severity == Refuse {
				lines = append(lines, fmt.Sprintf("  %s: %s", f.Field, f.Fix))
			}
		}
		return lines
	}
	lines := strings.Split(Report(t, command, found, ReportOptions{Refused: true, Scripts: filepath.Join(se, "scripts")}), "\n")
	lines[len(lines)-1] = fmt.Sprintf("The empty template: se templates %s %s", word, t.Name)
	return lines
}

// guidanceSlot is the value a fill's instructions hold for their guidance notes until the guided
// run that prints those notes fills in their names and paths (se_guidance.py --tail-guidance), so
// the notes are resolved once per call.
const guidanceSlot = "se:guidance-notes"

// guided is text handed over as the template t: its guidance notes first, once per session and
// in pages, the template under `## The template <name>` on the last page, the JSON string slot in
// it (where not "") replaced by the notes' names and paths; Go has no guidance reader yet, so it
// asks SE's (scripts/se_guidance.py collect --tail-file).
func (c *command) guided(t *Template, text, slot string) (string, error) {
	se := seCheckout()
	tail, err := os.CreateTemp("", "se-template-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(tail.Name())
	if _, err := fmt.Fprintf(tail, "\n## The template %s\n\n%s", t.Name, text); err != nil {
		tail.Close()
		return "", err
	}
	tail.Close()
	worktree := c.str("worktree")
	if worktree == "" {
		worktree = "."
	}
	worktree, _ = filepath.Abs(worktree)
	args := []string{"collect", "--template", t.Name, "--root", worktree}
	if slot != "" {
		args = append(args, "--tail-guidance", slot)
	}
	args = append(args, "--tail-file", tail.Name())
	if c.set("session") {
		args = append(args, "--session", c.str("session"))
	}
	if c.set("page") {
		args = append(args, "--page", fmt.Sprint(c.call.Int("page")))
	}
	out, err := runPython(se, worktree, filepath.Join(se, "scripts", "se_guidance.py"), args...)
	if err != nil {
		return "", c.fail("%v", err)
	}
	return out, nil
}

// filed is the body and the title as a filing command files them: fields rendered through the
// template, a body read and rendered again.
func filed(t *Template, body *string, values Object, title *string) (string, *string, error) {
	if values == nil {
		if t.IsAdapter() {
			return *body, title, nil
		}
		doc := Parse(t, *body, nil)
		if doc.err != nil {
			return "", nil, doc.err
		}
		rendered, err := Render(t, doc)
		return rendered, title, err
	}
	values = Answer(t, values)
	for _, item := range t.Fields {
		if item.Source != "title" {
			continue
		}
		if title != nil {
			values.Set(item.Name, *title)
		} else if value, ok := values.Value(item.Name).(string); ok {
			title = &value
		}
		break
	}
	rendered, err := RenderFields(t, values)
	return rendered, title, err
}

// filingAnswer prints a filing check's answer: `refused: <n> findings` and the refusal, else
// `passes` and its warnings, or with render the Markdown to file; always exit code 0.
func (c *command) filingAnswer(t *Template, found []Finding, rendered, word string, after []string) (int, error) {
	refused := 0
	for _, f := range found {
		if f.Severity == Refuse {
			refused++
		}
	}
	if refused > 0 {
		lines := append([]string{fmt.Sprintf("refused: %d findings", refused)}, filingRefusal(t, found, "se templates "+c.name, word, seCheckout())...)
		fmt.Fprintln(c.stdout, strings.Join(append(lines, after...), "\n"))
		return 0, nil
	}
	var warnings []string
	for _, f := range found {
		warnings = append(warnings, f.String())
	}
	if len(warnings) > RefusalLines {
		warnings = append(warnings[:RefusalLines-1], fmt.Sprintf("... and %d more findings", len(warnings)-RefusalLines+1))
	}
	if t == nil {
		warnings = append([]string{fmt.Sprintf("free: no template applies (%s)", c.str("action"))}, warnings...)
	}
	if c.call.Bool("render") || c.name == "fill" {
		if lines := append(warnings, after...); len(lines) > 0 {
			fmt.Fprintln(c.stderr, strings.Join(lines, "\n"))
		}
		fmt.Fprintln(c.stdout, Passes)
		fmt.Fprint(c.stdout, rendered)
		return 0, nil
	}
	fmt.Fprintln(c.stdout, strings.Join(append([]string{Passes}, warnings...), "\n"))
	return 0, nil
}

// filingCheck is check --filing: the text checked as a filing command would file it.
func (c *command) filingCheck(t *Template, met []Finding, body *string, values Object) (int, error) {
	var title *string
	if c.set("title") {
		value := c.str("title")
		title = &value
	}
	found := append([]Finding{}, met...)
	rendered := ""
	if t == nil {
		if body != nil {
			rendered = *body
		} else {
			data, _ := json.Marshal(values)
			rendered = string(data)
		}
		return c.filingAnswer(nil, found, rendered, "draft", nil)
	}
	rendered, title, err := filed(t, body, values, title)
	if err != nil {
		return 0, err
	}
	root := c.worktree()
	more, err := FilingFindings(t, seCheckout(), root, filingRepository(root, c.str("repo")), title, rendered)
	if err != nil {
		return 0, err
	}
	return c.filingAnswer(t, append(found, more...), rendered, "draft", nil)
}

func (c *command) worktree() string {
	worktree := c.str("worktree")
	if worktree == "" {
		worktree = "."
	}
	absolute, _ := filepath.Abs(worktree)
	return absolute
}

// filingFill is fill --filing: without fields the instructions, guided; with them the document
// against the raw input with a filing's findings.
func (c *command) filingFill(t *Template, prompt, raw string, body *string, values Object) (int, error) {
	if body == nil && values == nil {
		answer := Instructions(t, prompt, []any{})
		answer.Set("guidance", guidanceSlot) // the guided run fills in its notes' names and paths
		text, err := c.guided(t, pyDumps(answer, 2)+"\n", guidanceSlot)
		if err != nil {
			return 0, err
		}
		fmt.Fprint(c.stdout, text)
		return 0, nil
	}
	var title *string
	if c.set("title") {
		value := c.str("title")
		title = &value
	}
	var rendered string
	var own []Finding
	var corrections []Correction
	var err error
	if body != nil {
		if rendered, own, corrections, err = FillBodyDocument(t, *body, raw, title); err != nil {
			return 0, err
		}
		values = Parse(t, rendered, nil).Read
	} else if rendered, own, corrections, err = FillDocument(t, values, raw, title, ""); err != nil {
		return 0, err
	}
	if t.IsAdapter() {
		// An adapter files its body as it stands, under the title given.
	} else if _, title, err = filed(t, nil, values, title); err != nil {
		return 0, err
	}
	root := c.worktree()
	found, err := FilingFindings(t, seCheckout(), root, filingRepository(root, c.str("repo")), title, rendered)
	if err != nil {
		return 0, err
	}
	for _, f := range own {
		if f.Rule == "quote" && !containsFinding(found, f) {
			found = append(found, f)
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Severity == Refuse && found[j].Severity != Refuse })
	var after []string
	for _, correction := range corrections {
		after = append(after, correction.String())
	}
	return c.filingAnswer(t, found, rendered, "fill", after)
}

func containsFinding(found []Finding, f Finding) bool {
	for _, g := range found {
		if g == f {
			return true
		}
	}
	return false
}

// fillForFiling reads fill --filing's input and hands it to filingFill (fillChecked). With --repo
// this call runs without kern, which alone files (its GitHub component is SE's door to GitHub): it
// checks the document as kern's fill would and says it was not filed and which SE command files it.
func (c *command) fillForFiling(t *Template, prompt string) (int, error) {
	if !c.set("repo") {
		if c.set("number") || c.set("label") || c.set("head") || c.set("pull") {
			return 0, c.fail("--number, --label, --head and --pull file the document: give --repo OWNER/REPO with them")
		}
		return c.fillChecked(t, prompt)
	}
	action, err := c.filingAction(t)
	if err != nil {
		return 0, err
	}
	code, err := c.fillChecked(t, prompt)
	if err == nil && code == 0 && (c.set("fields") || c.set("fields-json") || c.set("body-file")) {
		fmt.Fprintln(c.stdout, notFiled(action, c.worktree()))
	}
	return code, err
}

// notFiled is the line a checked fill ends with where no kern files it: nothing was filed, and the
// supported way to file it.
func notFiled(action, root string) string {
	how := map[string]string{
		"issue.create": "a work issue files with work_tickets.py file",
		"pr.create":    "a field report is delivered with work_tickets.py deliver",
		"pr.edit":      "a field report is delivered again with work_tickets.py deliver",
	}[action]
	if how != "" {
		how += ", or "
	}
	return fmt.Sprintf("Not filed: no kern serves %s, and only kern's GitHub component files a fill (%s); "+
		"the document above is checked: %srun this call again where kern serves the checkout (SE's start starts it)",
		root, action, how)
}

// fillChecked is fill --filing's check: without fields the instructions; else the raw input
// (--input or --input-text) and the fields or the whole document.
func (c *command) fillChecked(t *Template, prompt string) (int, error) {
	if !c.set("fields") && !c.set("fields-json") && !c.set("body-file") {
		return c.filingFill(t, prompt, "", nil, nil)
	}
	var raw string
	switch {
	case c.set("input"):
		text, err := RawInput(c.str("input"))
		if err != nil {
			return 0, c.fail("%v", err)
		}
		raw = text
	case c.set("input-text"):
		raw = c.str("input-text")
	default:
		return 0, c.fail("give the raw input the fields come from: --input FILE or --input-text TEXT")
	}
	if c.set("body-file") {
		body, _, err := c.text("body-file", "body-file")
		if err != nil {
			return 0, err
		}
		return c.filingFill(t, prompt, raw, &body, nil)
	}
	source, given := c.str("fields-json"), "--fields-json"
	if c.set("fields") {
		data, err := os.ReadFile(c.str("fields"))
		if err != nil {
			return 0, c.fail("--fields %s is no JSON file (%v)", c.str("fields"), err)
		}
		source, given = string(data), "--fields "+c.str("fields")
	}
	values, err := c.fieldValues(source, given)
	if err != nil {
		return 0, err
	}
	return c.filingFill(t, prompt, raw, nil, values)
}

// filingAction is the action a fill with --repo files: issue.create, comment.create with
// --number, pr.create with --head and --base (--pull naming the one it updates where no open one
// is listed), or pr.edit with --pull alone; refused where the flags do
// not go together, the template serves no such action, or kern files no whole issue, comment or
// pull request description of it (an adapter's body is one only as a pull request's description).
func (c *command) filingAction(t *Template) (string, error) {
	owner, name, _ := strings.Cut(c.str("repo"), "/")
	if owner == "" || name == "" || strings.Contains(name, "/") {
		return "", c.fail("--repo is OWNER/REPO, not %s", repr(c.str("repo")))
	}
	pull := c.set("head") || c.set("base") || c.set("pull")
	switch {
	case c.set("number") && c.set("label"):
		return "", c.fail("a comment carries no label: give --label without --number")
	case pull && (c.set("number") || c.set("label")):
		return "", c.fail("a pull request takes neither --number nor --label: give --head and --base to open one, or --pull N to update N")
	case c.set("head") != c.set("base"):
		return "", c.fail("a pull request opens from --head into --base: give both")
	}
	action, other, remedy := "issue.create", "comment.create", "give --number N to comment on N"
	switch {
	case c.set("number"):
		action, other, remedy = "comment.create", "issue.create", "leave out --number to file an issue"
	case c.set("head"):
		action, other, remedy = "pr.create", "pr.edit", "give --pull N to update N"
	case c.set("pull"):
		action, other, remedy = "pr.edit", "pr.create", "give --head and --base to open one"
	}
	if !in(action, t.Actions) {
		served := joinStrings(t.Actions)
		if served == "" {
			served = "no action"
		}
		if in(other, t.Actions) {
			return "", c.fail("%s serves %s, not %s: %s", t.Name, served, action, remedy)
		}
		return "", c.fail("%s serves %s, not %s", t.Name, served, action)
	}
	what := ""
	switch {
	case t.IsAdapter() && !pull:
		what = "an adapter"
	case t.writesFile():
		what = "a file's"
	case t.Message != "":
		what = "a message"
	case len(t.Scope) > 0:
		what = "scoped"
	}
	if what != "" {
		return "", c.fail("kern cannot file %s: %s is %s template, and kern files a whole issue, comment or pull request description", t.Name, t.Name, what)
	}
	return action, nil
}
