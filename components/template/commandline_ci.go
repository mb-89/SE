package template

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The commands of `se templates` CI runs (commandline.go): check-files checks the files a
// template claims, given or changed since a ref (CI's check job), and backstop plans the label
// or the failure a GitHub event's off-template text gets (.github/workflows/templates.yml), as
// scripts/se_templates.py's commands of those names did.

const (
	// BackstopCommand names the backstop in its lines.
	BackstopCommand = "se templates backstop"
	// OffTemplateLabel marks an issue filed or written off its template, until it is unheld.
	OffTemplateLabel = "off-template"
	fleetMarker      = "<!-- se:fleet -->"
)

// backstopEvents are each event's types the backstop reads, and the action of each.
var backstopEvents = map[string]map[string]string{
	"issues":        {"opened": "issue.create", "edited": "issue.edit", "reopened": "issue.edit", "labeled": "issue.edit"},
	"issue_comment": {"created": "comment.create", "edited": "comment.edit"},
}

// checkFiles is check-files: the files given, or with --changed those changed since a ref.
func (c *command) checkFiles(paths []string) (int, error) {
	if (len(paths) > 0) == c.set("changed") {
		return 0, commandError(CheckFiles + ": give the files to check, or --changed REF, not both")
	}
	root := c.str("root")
	if root == "" {
		wd, _ := os.Getwd()
		root = rootOf(filepath.Join(wd, "x"), "")
	}
	root, _ = filepath.Abs(root)
	var absolute []string
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			wd, _ := os.Getwd()
			path = filepath.Join(wd, path)
		}
		absolute = append(absolute, path)
	}
	se := c.str("se")
	if se == "" {
		se = root
	}
	s.mu.Lock()
	s.root, s.repository, s.se, s.tree = root, SERepository, se, false
	s.mu.Unlock()
	answer, err := filesVerb(context.Background(), FilesRequest{Paths: absolute, Changed: c.str("changed"), Templates: c.str("templates"), SE: se})
	if err != nil {
		return 0, err
	}
	if c.set("changed") && !answer.Carried {
		fmt.Fprintf(c.stdout, "%s: no template claims a path outside %s; nothing checked\n", CheckFiles, LocalState)
		return 0, nil
	}
	if answer.Unbased != "" {
		return 0, commandError(answer.Unbased)
	}
	fmt.Fprintln(c.stdout, strings.Join(answer.Lines, "\n"))
	return answer.Code, nil
}

// GateWrite is what the gate and the backstop read of one write: its action, body, title, labels
// (nil where the write names none) and a pull request's base.
type GateWrite struct {
	Action string
	Body   string
	Title  *string
	Labels []string
	Base   *string
}

// GateTemplate is the template that shapes the write (nil: free) and the refused markers selection
// met: a template whose marker the body carries and whose action, labels and base it takes, else
// the one the action selects (scripts/se_templates.py `gate_template`).
func GateTemplate(templates Catalog, w GateWrite, root string) (*Template, []Finding, error) {
	integration := integrationBranch(root)
	if w.Labels == nil || w.Base == nil {
		have := map[string]bool{}
		for _, label := range w.Labels {
			have[casefold(label)] = true
		}
		seen := map[string]bool{}
		for _, m := range templateMarkerLine.FindAllStringSubmatch(w.Body, -1) {
			name := m[1]
			if seen[name] {
				continue
			}
			seen[name] = true
			t := templates[name]
			if t == nil || !in(w.Action, t.Actions) {
				continue
			}
			if w.Labels != nil {
				missing := false
				for _, label := range t.Labels {
					missing = missing || !have[casefold(label)]
				}
				if missing {
					continue
				}
			}
			if w.Base != nil && t.Base != "" && *w.Base != integration {
				continue
			}
			return t, nil, nil
		}
	}
	where := Where{Labels: w.Labels, Base: w.Base, Integration: integration}
	chosen, err := Select(templates, w.Action, w.Body, w.Title, where)
	return chosen.Template, chosen.Findings, err
}

// backstopSwitch is se.toml `[templates] backstop` of the checkout root: off (the default) or on.
func backstopSwitch(root string) (string, error) {
	path := filepath.Join(root, "se.toml")
	if !isFile(path) {
		return "off", nil
	}
	data, err := readTOML(path)
	if err != nil {
		return "", commandError(fmt.Sprintf("%s: cannot read %s (%v); fix it", BackstopCommand, path, err))
	}
	value := any("off")
	if table, ok := data["templates"].(map[string]any); ok {
		if given, ok := table["backstop"]; ok {
			value = given
		}
	}
	if word, ok := value.(string); ok && (word == "off" || word == "on") {
		return word, nil
	}
	return "", commandError(fmt.Sprintf("%s: [templates] backstop = %s in %s is none of off, on; set one of them (docs/templating.md \"Templates\")", BackstopCommand, repr(value), path))
}

// BackstopPlan is the backstop's plan for one GitHub event: the repository and the issue, the
// labels to add, the summary of the findings, whether the run fails (a comment off its template)
// and the template a reopened issue's inputs are renewed with.
func (c *command) backstopPlan(name string, event Object, root, switched string) (Object, error) {
	repository, _ := event.Value("repository").(Object)
	issue, _ := event.Value("issue").(Object)
	repo := str(repository.Value("full_name"))
	number, isNumber := issue.Value("number").(int)
	plan := Object{{"repo", repo}, {"number", nil}, {"add_labels", []any{}}, {"summary", ""}, {"failed", false}}
	if isNumber {
		plan.Set("number", number)
	}
	action := backstopEvents[name][str(event.Value("action"))]
	if switched == "off" || action == "" || !isNumber || repo == "" {
		return plan, nil
	}
	var labels []string
	if listed, ok := issue.Value("labels").([]any); ok {
		for _, label := range listed {
			if object, ok := label.(Object); ok {
				labels = append(labels, str(object.Value("name")))
			} else {
				labels = append(labels, str(label))
			}
		}
	}
	comment := name == "issue_comment"
	w := GateWrite{Action: action}
	if comment {
		given, _ := event.Value("comment").(Object)
		w.Body = str(given.Value("body"))
	} else {
		w.Body = str(issue.Value("body"))
		if !strings.Contains(w.Body, fleetMarker) && !in("work", labels) {
			return plan, nil
		}
		title := str(issue.Value("title"))
		w.Title, w.Labels = &title, append([]string{}, labels...)
	}
	se := seCheckout()
	templates, err := CatalogAt(se, SERepository, se)
	if err != nil {
		return nil, err
	}
	t, met, err := GateTemplate(templates, w, root)
	if err != nil || t == nil {
		return plan, err
	}
	body := w.Body
	if name == "issues" && str(event.Value("action")) == "reopened" {
		if body, err = Renew(t, body); err != nil {
			return nil, err
		}
		plan.Set("renew_template", t.Name)
	}
	rendered, title, err := filed(t, &body, nil, w.Title)
	if err != nil {
		return nil, err
	}
	more, err := FilingFindings(t, se, root, repo, title, rendered)
	if err != nil {
		return nil, err
	}
	found := append(append([]Finding{}, met...), more...)
	if !Refused(found) {
		return plan, nil
	}
	where := fmt.Sprintf("issue #%d in %s", number, repo)
	if comment {
		where = fmt.Sprintf("a comment on #%d in %s", number, repo)
	}
	lines := filingRefusal(t, found, "se templates check", "draft", se)
	lines[0] = strings.Replace(strings.Replace(lines[0], "se templates check", BackstopCommand+", "+where, 1), "and run it again:", "on GitHub:", 1)
	if comment {
		plan.Set("failed", true)
	} else {
		if !in(OffTemplateLabel, labels) {
			plan.Set("add_labels", []any{OffTemplateLabel})
		}
		lines = append(lines, fmt.Sprintf("Fix its title or body on the issue itself, then run work_tickets.py unhold %d", number))
	}
	plan.Set("summary", strings.Join(lines, "\n"))
	return plan, nil
}

// backstop is the backstop's plan for one event file, printed as JSON.
func (c *command) backstop() (int, error) {
	data, err := os.ReadFile(c.str("event"))
	if err != nil {
		return 0, commandError(fmt.Sprintf("%s: cannot read the event %s (%v)", BackstopCommand, c.str("event"), err))
	}
	decoded, err := pyJSON(string(data))
	event, ok := decoded.(Object)
	if err != nil || !ok {
		return 0, commandError(fmt.Sprintf("%s: the event %s is no JSON object", BackstopCommand, c.str("event")))
	}
	root := c.worktree()
	switched := c.str("backstop")
	if switched == "" {
		if switched, err = backstopSwitch(root); err != nil {
			return 0, err
		}
	} else if switched != "off" && switched != "on" {
		return 0, commandError(fmt.Sprintf("%s: --backstop is off or on, not %s", BackstopCommand, repr(switched)))
	}
	plan, err := c.backstopPlan(c.str("event-name"), event, root, switched)
	if err != nil {
		return 0, commandError(fmt.Sprintf("%s: %v", BackstopCommand, err))
	}
	fmt.Fprintln(c.stdout, pyDumps(plan, 2))
	return 0, nil
}
