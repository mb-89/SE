// Package vale is CK4.1: SE's prose rules that a tool can decide (F32.b, F32.d, F32.g, DEC-8c). Vale checks the
// changed Markdown files with SE's style (styles/SE); one Go check finds a long sentence that two items repeat.
// Vale runs through programs/run (PR1); its alerts become findings in CK1.1's shape.
package vale

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// Module and Version name the Vale that SE uses: `go install Module@Version` builds it, with no C compiler
// (CGO_ENABLED=0 works). Go fetches the newer Go that this Vale needs by itself (GOTOOLCHAIN=auto, the default).
const (
	Module  = "github.com/vale-cli/vale/v3/cmd/vale"
	Version = "v3.31.0"
)

// The rules of the package that are not Vale's: the repeated sentence (Go) and a Vale that does not run.
const (
	OnceRule = "prose.once"
	ToolRule = "prose.vale"
)

// The names on the hub.
const (
	runName      = "programs/run"
	settingsName = "settings/effective"
)

// by is the element that writes the run's files (in the temp folder, which no element owns).
const by = "E6 Checks"

// Port is what the check needs of the hub: it reads settings/effective and calls programs/run.
type Port interface {
	Read(name string) (sio.Value, error)
	Call(name string, ask msg.Message) ([]msg.Message, error)
}

// Rule is one Vale rule of SE's style.
type Rule struct {
	Name        string // the finding's rule: prose.<name>
	Check       string // Vale's check: SE.<Name>
	Expectation string
	cause       string // what is wrong, with %q for Vale's match
}

// Rules gives the Vale rules of SE's style, one file each in styles/SE.
func Rules() []Rule {
	return []Rule{
		{"prose.sentence", "SE.Sentence", "a sentence has at most 25 words (ASD-STE100)",
			"the sentence that starts with %q has more than 25 words"},
		{"prose.paragraph", "SE.Paragraph", "a paragraph has at most 6 sentences",
			"the paragraph that starts with %q has more than 6 sentences"},
		{"prose.words", "SE.Words", "prose uses the common word, not a word of SE's word list (ASD-STE100)",
			"%q is a word of SE's word list"},
		{"prose.guess", "SE.Guess", "prose says what is known, and names what is not as an open point",
			"%q marks a guess"},
		{"prose.foreshadow", "SE.Foreshadow", "prose gives a fact where it is needed, or links to it (F32.g)",
			"%q points to text that comes later"},
		{"prose.enumeration", "SE.Enumeration", "four or more items stand in a list or a table, not in one sentence (F32.d)",
			"%q joins four or more items in one sentence"},
	}
}

// InstallArgs gives the arguments of `go` that install Vale.
func InstallArgs() []string { return []string{"install", Module + "@" + Version} }

// InstallLine gives the command line that installs Vale.
func InstallLine() string { return "go " + strings.Join(InstallArgs(), " ") }

// Levels maps a rule to its level in force (off, info, warn, error, critical).
type Levels map[string]string

// LevelsOf gives the levels of the prose rules from the value settings/effective (keys finding.prose.*).
func LevelsOf(v sio.Value) Levels {
	l := Levels{}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || !strings.HasPrefix(s.Key, "finding.prose.") {
			continue
		}
		if v, ok := s.Value.(string); ok {
			l[strings.TrimPrefix(s.Key, "finding.")] = v
		}
	}
	return l
}

// severity gives the severity of rule under the levels, or "" when the rule is off. No level: def.
func (l Levels) severity(rule, def string) string {
	switch v := l[rule]; v {
	case "":
		return def
	case "off":
		return ""
	case "warn":
		return "warning"
	default:
		return v
	}
}

// finding gives a finding in CK1.1's shape (K2 id, K3 link), built here so that the package does not pull in the
// old checks package (CK1.1 K6).
func finding(rule, severity, p string, line int, part, cause, expectation, remedy string) msg.Finding {
	id := rule
	switch {
	case p == "":
	case part != "":
		id += "@" + p + "#" + part
	case line > 0:
		id += fmt.Sprintf("@%s:%d", p, line)
	default:
		id += "@" + p
	}
	return msg.Finding{Stamp: msg.Stamp{Type: "finding", V: msg.Version("finding")}, ID: id, Rule: rule,
		Severity: severity, Path: p, Line: line, Cause: cause, Expectation: expectation, Remedy: remedy,
		Link: "se help " + rule}
}

// toolFinding is the one critical finding of a Vale that does not run or answers an error.
func toolFinding(cause string) msg.Finding {
	return finding(ToolRule, "critical", "", 0, "", cause, "Vale "+Version+" runs on the changed prose",
		"install Vale with: "+InstallLine()+" (Go puts it in its bin folder; put that folder on the PATH), then "+
			"check again")
}

// alert is one alert of Vale's JSON output.
type alert struct {
	Check   string
	Message string
	Match   string
	Line    int
	Span    []int
}

// Map gives the findings of Vale's JSON output, sorted by id; prefix is cut from each path. Vale's error object
// is one critical finding. An alert of a check outside SE's style is left out.
func Map(text, prefix string, levels Levels) ([]msg.Finding, error) {
	var e struct{ Code, Text string }
	if json.Unmarshal([]byte(text), &e) == nil && e.Code != "" {
		return []msg.Finding{toolFinding("Vale answered " + e.Code + ": " + e.Text)}, nil
	}
	var out map[string][]alert
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return nil, fmt.Errorf("Vale's output is not its JSON: %w: %.200s", err, text)
	}
	rules := map[string]Rule{}
	for _, r := range Rules() {
		rules[r.Check] = r
	}
	prefix = strings.ReplaceAll(prefix, `\`, "/")
	var fs []msg.Finding
	for file, as := range out {
		p := strings.TrimPrefix(strings.ReplaceAll(file, `\`, "/"), prefix)
		perLine := map[string]int{}
		for _, a := range as {
			perLine[fmt.Sprintf("%s:%d", a.Check, a.Line)]++
		}
		for _, a := range as {
			r, ok := rules[a.Check]
			sev := levels.severity(r.Name, "warning")
			if !ok || sev == "" {
				continue
			}
			part := ""
			if perLine[fmt.Sprintf("%s:%d", a.Check, a.Line)] > 1 && len(a.Span) > 0 {
				part = fmt.Sprintf("%d.%d", a.Line, a.Span[0])
			}
			fs = append(fs, finding(r.Name, sev, p, a.Line, part, fmt.Sprintf(r.cause, a.Match), r.Expectation,
				a.Message))
		}
	}
	sortByID(fs)
	return fs, nil
}

func sortByID(fs []msg.Finding) {
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].ID < fs[j].ID })
}

var (
	tableLine = regexp.MustCompile(`^\s*\|`)
	brTag     = regexp.MustCompile(`(?i)<br\s*/?>`)
)

// Prepare gives the text Vale reads, with the same lines, so that Vale's line numbers stay right. Front matter
// holds data fields, not prose: its lines between the two "---" become empty. A <br> in a table row ends a
// sentence, as a cell does (V4, probe P4): the tag becomes a full stop and spaces, so the columns stay right too.
func Prepare(text []byte) []byte {
	lines := strings.Split(string(text), "\n")
	inFront := len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	for i, l := range lines {
		if inFront {
			if i > 0 && strings.TrimSpace(l) == "---" {
				inFront = false
			} else if i > 0 {
				lines[i] = ""
			}
			continue
		}
		if tableLine.MatchString(l) {
			lines[i] = brTag.ReplaceAllStringFunc(l, func(m string) string { return "." + strings.Repeat(" ", len(m)-1) })
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

//go:embed styles/SE/*.yml
var styles embed.FS

// ini is Vale's settings file of a run: SE's style on Markdown, block quotes skipped beside Vale's default scopes.
const ini = `StylesPath = styles
MinAlertLevel = suggestion
SkippedScopes = script, style, pre, figure, blockquote

[*.md]
BasedOnStyles = SE
`

// Style gives the files Vale reads, by path in the run's folder: .vale.ini and styles/SE/<Rule>.yml.
func Style() map[string][]byte {
	out := map[string][]byte{".vale.ini": []byte(ini)}
	_ = fs.WalkDir(styles, "styles", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out[p], _ = styles.ReadFile(p)
		}
		return nil
	})
	return out
}

// Check is the prose check of the instance checks.
type Check struct {
	Port    Port
	Files   sio.Files
	Temp    string // the absolute temp folder (sio.IO's Temp)
	Session string
	Folder  string // the run's folder in Temp; "" names it by a hash of what it holds
}

// Run checks the changed Markdown files with Vale and finds repeated sentences in all items. The findings are
// sorted by id. A Vale that does not run is one critical finding; the Go check runs all the same.
func (c Check) Run(changed, all []string) ([]msg.Finding, error) {
	v, err := c.Port.Read(settingsName)
	if err != nil {
		return nil, err
	}
	levels := LevelsOf(v)
	var fs []msg.Finding
	var md []string
	for _, p := range changed {
		if strings.EqualFold(path.Ext(p), ".md") {
			md = append(md, p)
		}
	}
	if len(md) > 0 {
		vf, err := c.vale(md, levels)
		if err != nil {
			return nil, err
		}
		fs = append(fs, vf...)
	}
	texts := map[string][]byte{}
	for _, p := range all {
		b, err := c.Files.Read(p)
		if err != nil {
			return nil, fmt.Errorf("the prose check reads %s: %w", p, err)
		}
		texts[p] = b
	}
	fs = append(fs, Repeats(texts, levels)...)
	sortByID(fs)
	return fs, nil
}

// vale writes the style and the prepared copies into the run's folder, runs Vale on the copies through
// programs/run, and removes the files again.
func (c Check) vale(md []string, levels Levels) ([]msg.Finding, error) {
	put := Style()
	for _, p := range md {
		b, err := c.Files.Read(p)
		if err != nil {
			return nil, fmt.Errorf("the prose check reads %s: %w", p, err)
		}
		put["files/"+p] = Prepare(b)
	}
	dir := path.Join(strings.ReplaceAll(c.Temp, `\`, "/"), c.folder(put))
	var written []string
	defer func() {
		for _, p := range written {
			_ = c.Files.Remove(p, by)
		}
	}()
	keys := make([]string, 0, len(put))
	for k := range put {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		p := path.Join(dir, k)
		if err := c.Files.Write(p, put[k], by); err != nil {
			return nil, fmt.Errorf("the prose check writes %s: %w", p, err)
		}
		written = append(written, p)
	}
	args := []string{"--config=" + dir + "/.vale.ini", "--output=JSON"}
	for _, p := range md {
		args = append(args, dir+"/files/"+p)
	}
	ask := &msg.Request{Stamp: msg.Stamp{Type: "request", V: msg.Version("request")}, Kind: runName,
		Args: map[string]any{"program": "vale", "args": args}, Actor: "agent", Session: c.Session}
	ans, err := c.Port.Call(runName, ask)
	if err != nil {
		var ref *msg.Refusal
		if !errors.As(err, &ref) {
			return nil, err
		}
		if levels.severity(ToolRule, "critical") == "" {
			return nil, nil
		}
		f := toolFinding(ref.Cause)
		f.Severity = levels.severity(ToolRule, "critical")
		return []msg.Finding{f}, nil
	}
	if len(ans) != 1 {
		return nil, fmt.Errorf("programs/run gave %d messages; want one answer", len(ans))
	}
	a, ok := ans[0].(*msg.Answer)
	if !ok {
		return nil, fmt.Errorf("programs/run gave a %s; want an answer", msg.NameOf(ans[0]))
	}
	return Map(a.Text, dir+"/files/", levels)
}

// folder names the run's folder: Folder, or se-vale- and a hash of the session and the files, so that two runs at
// the same time with other files never share a folder.
func (c Check) folder(put map[string][]byte) string {
	if c.Folder != "" {
		return c.Folder
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00", c.Session)
	keys := make([]string, 0, len(put))
	for k := range put {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintf(h, "%s\x00%d\x00", k, len(put[k]))
		h.Write(put[k])
	}
	return "se-vale-" + hex.EncodeToString(h.Sum(nil)[:6])
}
