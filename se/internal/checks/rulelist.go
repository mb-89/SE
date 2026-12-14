package checks

// rulelist.go is CK1.3 M8: the one rule list of Checks. The monitors, `se check` and the release check run it.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"se/internal/checks/boundary"
	"se/internal/checks/designinput"
	"se/internal/checks/designoutput"
	sio "se/internal/io"
	"se/internal/msg"
)

// View is a read-only view of a tree: the committed tree with the changed items on top (the monitor), or the
// working tree (`se check`).
type View interface {
	// Read gives the bytes of the file p; sio.ErrNotFound when there is none.
	Read(p string) ([]byte, error)
	// Paths gives every file of the tree, sorted.
	Paths() ([]string, error)
}

// Doc is one file a rule reads: its path, its bytes, and its item when the hub gave one (no front matter in its
// body then).
type Doc struct {
	Path string
	Data []byte
	Item *msg.Item
}

// Ctx is what a rule reads besides its file.
type Ctx struct {
	View View
	// Stale tells whether the suite of an I/O module is stale; known false: no one can tell.
	Stale func(m Module) (stale, known bool)
}

// Hit is one break a rule found in a file.
type Hit struct {
	Line          int
	Part          string
	Cause, Remedy string
}

// Rule is one rule of Checks.
type Rule struct {
	ID          string
	Severity    string // the default; settings/effective finding.<rule> replaces it
	Expectation string
	Tree        bool                // runs at a new head over the committed tree; else on each changed item
	Reads       func(p string) bool // nil: the rule reads the whole tree, once per run
	Find        func(c Ctx, d Doc) []Hit
	// Full, when set in place of Find, gives whole findings (the checks of DI1.1, DI1.2 and VC1.3), with their
	// own rule ids, all of which start with ID.
	Full func(c Ctx, d Doc) ([]msg.Finding, error)
}

// Rules gives the rule list: the item rules first, then the tree rules (CK1.3 B1, M3).
func Rules() []Rule {
	md := func(p string) bool { return path.Ext(p) == ".md" }
	contracts := func(p string) bool { return path.Base(p) == "contracts.json" }
	return []Rule{
		{ID: "doc-001", Severity: "warning", Expectation: "every Markdown link resolves to a file of the repository",
			Reads: md, Find: brokenLinks},
		{ID: proseRule, Severity: "warning", Expectation: "prose has sentences of at most 25 words and no word of the blocked list",
			Reads: isProse, Find: func(_ Ctx, d Doc) []Hit { return Prose(d.Data) }},
		{ID: "tpl-001", Severity: "warning", Expectation: "each output of a step has every heading of the step's template",
			Reads: md, Find: templateGap},
		{ID: "design-input", Severity: "error", Reads: md, Full: designInput},
		{ID: "design-output", Severity: "error", Reads: md, Full: designOutput},

		{ID: "des-004", Severity: "error", Expectation: "every contract of the project is used by an element", Tree: true,
			Reads: contracts, Find: noUsers},
		{ID: "se-002", Severity: "error", Expectation: "every stored file starts with its format line", Tree: true,
			Reads: func(p string) bool { return formatOf(p) != "" }, Find: noFormat},
		{ID: "mod-001", Severity: "error", Expectation: "only a module's own folder holds the entries of its block list",
			Tree: true, Reads: isCode, Find: blockUse},
		{ID: "tst-002", Severity: "error", Expectation: "a test names each contract use and error of the project",
			Tree: true, Reads: contracts, Find: untested},
		{ID: "tst-003", Severity: "error",
			Expectation: "the suite of an I/O module ran after its code and its contract last changed",
			Tree:        true, Reads: isCode, Find: staleSuite},
		{ID: "trc-001", Severity: "warning", Expectation: "every item, code file and test traces to an item", Tree: true,
			Reads: func(p string) bool { return md(p) || isCode(p) }, Find: untraced},
		{ID: boundary.GitRule, Severity: "error", Tree: true, Full: gitBoundary},
	}
}

// fullReports gives the rule ids the whole checks report (Full).
func fullReports() map[string][]string {
	return map[string][]string{
		"design-input":   {designinput.RuleField, designinput.RuleSection, designinput.RuleGoalTest},
		"design-output":  {designoutput.RuleSection},
		boundary.GitRule: {boundary.GitRule},
	}
}

// reports gives the rule ids of the findings of r.
func (r Rule) reports() []string {
	if r.Full != nil {
		return fullReports()[r.ID]
	}
	return []string{r.ID}
}

// owns says whether r reports the findings of rule.
func (r Rule) owns(rule string) bool { return slices.Contains(r.reports(), rule) }

// run gives the findings of r on d, each in the one shape, with one id each. A panic of the rule is an error.
func (r Rule) run(c Ctx, d Doc) (out []msg.Finding, err error) {
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	if r.Full != nil {
		out, err = r.Full(c, d)
	} else {
		for _, h := range r.Find(c, d) {
			out = append(out, New(r.ID, r.Severity, d.Path, h.Line, h.Part, h.Cause, r.Expectation, h.Remedy))
		}
	}
	return unique(out), err
}

// unique gives each finding its own id: a second finding at the same place gets the part of a hash of its cause.
func unique(fs []msg.Finding) []msg.Finding {
	seen := map[string]bool{}
	for i := range fs {
		if seen[fs[i].ID] {
			sum := sha256.Sum256([]byte(fs[i].Cause))
			fs[i].ID = ID(fs[i].Rule, fs[i].Path, 0, hex.EncodeToString(sum[:4]))
		}
		seen[fs[i].ID] = true
	}
	return fs
}

// leveled gives the findings at the levels of settings; a rule that is off gives none.
func leveled(settings []msg.Settings, fs []msg.Finding) []msg.Finding {
	var out []msg.Finding
	for _, f := range fs {
		if s, on := Level(settings, f.Rule, f.Severity); on {
			f.Severity = s
			out = append(out, f)
		}
	}
	return out
}

// Level gives the severity of rule in force: the value finding.<rule> of settings/effective, or reported when no
// setting names the rule. false: the rule is off. The setting's warn is the severity warning (CK1.1 K5).
func Level(settings []msg.Settings, rule, reported string) (string, bool) {
	for _, s := range settings {
		if s.Key != "finding."+rule {
			continue
		}
		switch v := fmt.Sprint(s.Value); v {
		case "off":
			return "", false
		case "warn":
			return "warning", true
		case "info", "warning", "error", "critical":
			return v, true
		}
	}
	return reported, true
}

// designInput is DI1.1 on a Markdown file or an item of the hub.
func designInput(_ Ctx, d Doc) ([]msg.Finding, error) {
	if d.Item != nil {
		return designinput.Check(d.Item), nil
	}
	return designinput.CheckFile(d.Path, d.Data), nil
}

// designOutput is DI1.2 on a Markdown file or an item of the hub.
func designOutput(_ Ctx, d Doc) ([]msg.Finding, error) {
	if d.Item != nil {
		return designoutput.Check(d.Item), nil
	}
	return designoutput.CheckFile(d.Path, d.Data), nil
}

// seTop is the folder of SE's Go module in a tree that holds SE (M11).
const seTop = "se/"

// gitBoundary is VC1.3 over the tree: it runs only in a tree that holds SE's Git port (M11).
func gitBoundary(c Ctx, _ Doc) ([]msg.Finding, error) {
	ps, err := c.View.Paths()
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(ps, func(p string) bool { return strings.HasPrefix(p, seTop+boundary.GitPort) }) {
		return nil, nil
	}
	tree := fstest.MapFS{}
	for _, p := range ps {
		rel, ok := strings.CutPrefix(p, seTop)
		if !ok || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			continue
		}
		b, err := c.View.Read(p)
		if err != nil {
			return nil, err
		}
		tree[rel] = &fstest.MapFile{Data: b}
	}
	found, err := boundary.Git(fs.FS(tree), boundary.GitDoors())
	for i, f := range found { // the paths of the tree, not of SE's module
		_, part, _ := strings.Cut(f.ID, "#")
		found[i].Path = seTop + f.Path
		found[i].ID = ID(f.Rule, found[i].Path, f.Line, part)
	}
	return found, err
}

// viewFiles gives a View the reads of sio.Files, for the readers that take one (the process model, modules.toml).
// Its writes are refused.
type viewFiles struct{ v View }

var errReadOnly = errors.New("checks: a view is read only")

func (f viewFiles) Read(p string) ([]byte, error) { return f.v.Read(p) }
func (f viewFiles) List(dir string) ([]string, error) {
	ps, err := f.v.Paths()
	var out []string
	for _, p := range ps {
		if rest, ok := strings.CutPrefix(p, strings.TrimSuffix(dir, "/")+"/"); ok {
			name, _, _ := strings.Cut(rest, "/")
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out, err
}
func (viewFiles) Write(string, []byte, string) error                        { return errReadOnly }
func (viewFiles) Update(string, string, func([]byte) ([]byte, error)) error { return errReadOnly }
func (viewFiles) Append(string, string, string) error                       { return errReadOnly }
func (viewFiles) Head(string, string, string) (string, error)               { return "", errReadOnly }
func (viewFiles) Remove(string, string) error                               { return errReadOnly }
func (viewFiles) In(string) (sio.Files, error)                              { return nil, errReadOnly }
func (viewFiles) Rel(p string) (string, error)                              { return p, nil }
func (viewFiles) Within(string, []string) bool                              { return false }
