package template

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"kern/v4/git"

	"github.com/pelletier/go-toml/v2"
)

// The filing gate's shared pieces (docs/templating.md "Templates"), which SE's filing commands
// (work_tickets.py `template_check`, `stamp`, `unhold`) and the template gate on GitHub writes
// read alike: the refusal's text a filing prints (Report, the verb report), se.toml's
// `[templates]` as origin's integration branch holds it (ReadEnforcement, the verb enforcement),
// and the session's count of refusals that opens `--hold` (the verb refusals).

const (
	// RefusalLines is how many lines a refusal's text takes at most: lines beyond its room are
	// joined onto the last, so every finding is still named.
	RefusalLines = 10
	// Also leads the warnings a refusal names after its refusing findings.
	Also = "Also (does not block):"
	// DefaultRefusals is how many refusals of one issue in one session open `--hold`.
	DefaultRefusals = 2
)

// ReportOptions is how a refusal's text is written: Refused whether something refuses (else the
// findings are warnings, filed anyway); Hold the label `--hold` files with, where it is open;
// Gate the template gate's tail, which names the MCP door's templates tool; Scripts the folder of
// SE's scripts its commands name.
type ReportOptions struct {
	Refused bool
	Hold    string
	Gate    bool
	Scripts string
}

// findingLine is a finding as `<field>: <what is wrong>: <the fix> (why: <why the rule holds>)`.
func findingLine(t *Template, f Finding) string {
	heading := f.Field
	if item := t.Field(f.Field); item != nil {
		heading = item.Heading
		if heading == "" {
			heading = item.Name
		}
	}
	fix := f.Fix
	if strings.HasPrefix(fix, heading+" ") {
		fix = strings.TrimPrefix(fix[len(heading)+1:], "is ")
	}
	return fmt.Sprintf("%s: %s (why: %s)", heading, fix, f.Why())
}

// fitLines is head, lines and tail in at most RefusalLines lines.
func fitLines(head, lines, tail []string) []string {
	room := max(1, RefusalLines-len(head)-len(tail))
	if len(lines) > room {
		lines = append(append([]string{}, lines[:room-1]...), strings.Join(lines[room-1:], "; "))
	}
	return append(append(append([]string{}, head...), lines...), tail...)
}

// Report is the text a filing command prints for found against t (templates.py `report`): every
// refused finding with its fix, the warnings after Also, the `draft` command and, with a hold
// label, the `--hold` way out. It never counts tries.
func Report(t *Template, command string, found []Finding, o ReportOptions) string {
	var refusing, warning, all []string
	for _, f := range found {
		line := findingLine(t, f)
		all = append(all, "  "+line)
		if f.Severity == Refuse {
			refusing = append(refusing, "  "+line)
		} else {
			warning = append(warning, line)
		}
	}
	var head, lines, tail []string
	if o.Refused {
		head = []string{fmt.Sprintf("%s: the %s template refuses this text; fix every finding and run it again:", command, t.Name)}
		lines = refusing
		if len(warning) > 0 {
			tail = []string{Also + " " + strings.Join(warning, "; ")}
		}
	} else {
		head = []string{fmt.Sprintf("%s: the %s template finds this ([templates] enforce = warn); filed anyway:", command, t.Name)}
		lines = all
	}
	draft := filepath.Join(o.Scripts, "templates.py")
	if o.Gate {
		tail = append(tail, fmt.Sprintf("Get the template: the se server's templates tool, command \"se_templates.py draft\", args [\"%s\"] (or uv run --no-project python %s draft %s --json)", t.Name, draft, t.Name))
	} else {
		tail = append(tail, fmt.Sprintf("The empty template: uv run --no-project python %s draft %s", draft, t.Name))
	}
	switch {
	case o.Hold != "" && o.Gate:
		tail = append(tail, "Or file it with the filing command and --hold, or send the same issue write with the label "+o.Hold+" and without ready; then fix its text on the issue itself and run work_tickets.py unhold <issue>")
	case o.Hold != "":
		tail = append(tail, "Or run it again with --hold: it files the text as given, labelled "+o.Hold+" and not ready; then fix its text on the issue itself and run work_tickets.py unhold <issue>")
	}
	return strings.Join(fitLines(head, lines, tail), "\n")
}

// ReportRequest is what the verb report asks: the text for findings against a template.
type ReportRequest struct {
	Address
	Command  string    `json:"command"`
	Findings []Finding `json:"findings"`
	Refused  bool      `json:"refused"`
	Hold     string    `json:"hold,omitempty"`
	Gate     bool      `json:"gate,omitempty"`
	// Scripts is the folder of SE's scripts the text names; by default SE's checkout's.
	Scripts string `json:"scripts,omitempty"`
}

// Reported is what the verb report answers.
type Reported struct {
	Template string `json:"template"`
	Text     string `json:"text"`
}

func reportVerb(_ context.Context, req ReportRequest) (Reported, error) {
	t, err := addressed(req.Address)
	if err != nil {
		return Reported{}, err
	}
	scripts := req.Scripts
	if scripts == "" {
		scripts = filepath.Join(seCheckout(), "scripts")
	}
	text := Report(t, req.Command, req.Findings, ReportOptions{Refused: req.Refused, Hold: req.Hold, Gate: req.Gate, Scripts: scripts})
	return Reported{Template: t.Name, Text: text}, nil
}

// Enforcement is se.toml `[templates]` as the filing commands and the gate read it, and where it
// was read: enforce and gate each off, warn or refuse, off where unset; refusals the count that
// opens `--hold`.
type Enforcement struct {
	Enforce  string `json:"enforce"`
	Refusals int    `json:"refusals"`
	Gate     string `json:"gate"`
	Where    string `json:"where"`
}

var severities = []string{Off, Warn, Refuse}

// ReadEnforcement is `[templates]` of root's se.toml at `origin/<integration branch>`, so a branch
// cannot switch its own check off; the working tree's only where that ref does not exist. A value
// outside its set is an error naming the file.
func ReadEnforcement(ctx context.Context, root string) (Enforcement, error) {
	ref := "origin/" + integrationBranch(root)
	where, text := "se.toml", ""
	if _, err := git.Run(ctx, "", "-C", root, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
		where = ref + ":se.toml"
		if shown, err := git.Run(ctx, "", "-C", root, "show", where); err == nil {
			text = shown
		}
	} else if data, err := os.ReadFile(filepath.Join(root, "se.toml")); err == nil {
		text = string(data)
	}
	var data map[string]any
	if err := toml.Unmarshal([]byte(text), &data); err != nil {
		return Enforcement{}, fail("templates: %s is no TOML (%v); fix it", where, err)
	}
	table := map[string]any{}
	if value, ok := data["templates"]; ok {
		if table, ok = value.(map[string]any); !ok {
			return Enforcement{}, fail("templates: [templates] in %s must be a table", where)
		}
	}
	found := Enforcement{Enforce: Off, Refusals: DefaultRefusals, Gate: Off, Where: where}
	for _, key := range []string{"enforce", "gate"} {
		value, given := table[key]
		if !given {
			continue
		}
		word, ok := value.(string)
		if !ok || !in(word, severities) {
			return Enforcement{}, fail("templates: [templates] %s = %s in %s is none of %s; set one of them (docs/templating.md)", key, repr(value), where, strings.Join(severities, ", "))
		}
		if key == "enforce" {
			found.Enforce = word
		} else {
			found.Gate = word
		}
	}
	if value, given := table["refusals"]; given {
		count, ok := value.(int64)
		if !ok || count < 1 {
			return Enforcement{}, fail("templates: [templates] refusals = %s in %s must be a whole number of at least 1", repr(value), where)
		}
		found.Refusals = int(count)
	}
	return found, nil
}

func enforcementVerb(ctx context.Context, _ struct{}) (Enforcement, error) {
	s.mu.Lock()
	root := s.root
	s.mu.Unlock()
	return ReadEnforcement(ctx, root)
}

// SessionVariables name the session a count of refusals belongs to, the first set winning
// (scripts/ci_trust.py SESSION_VARIABLES).
var SessionVariables = []string{"SE_SESSION", "CLAUDE_CODE_SESSION_ID"}

// RefusalsRequest is what the verb refusals asks: the count of one filing's refusals in this
// session, of the template, the repository and the action, then the issue's number, or a new
// issue's title; with Count, one more refusal is counted first.
type RefusalsRequest struct {
	Template string `json:"template"`
	Repo     string `json:"repo"`
	Action   string `json:"action"`
	Number   *int   `json:"number,omitempty"`
	Title    string `json:"title,omitempty"`
	Count    bool   `json:"count,omitempty"`
}

// Refusals is what the verb refusals answers: the filing's key and its count now.
type Refusals struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

// RefusalKey is what one count of refusals is about (templates.py `target`).
func RefusalKey(req RefusalsRequest) string {
	what := joinWords(casefold(req.Title))
	if req.Number != nil {
		what = "#" + strconv.Itoa(*req.Number)
	}
	return req.Template + "|" + casefold(req.Repo) + "|" + req.Action + "|" + what
}

// countsFile is the session's count of refusals, `~/.se/templates/<digest>.json`, never inside a
// checkout.
func countsFile(session string) (string, error) {
	for _, name := range SessionVariables {
		if value := os.Getenv(name); session == "" && value != "" {
			session = value
		}
	}
	if session == "" {
		session = "unknown"
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fail("templates refusals: no home folder: %v", err)
	}
	digest := sha256.Sum256([]byte(session))
	return filepath.Join(home, ".se", "templates", hex.EncodeToString(digest[:])[:16]+".json"), nil
}

func refusalsVerb(_ context.Context, req RefusalsRequest) (Refusals, error) {
	return countedRefusals("", req)
}

// countedRefusals is the verb refusals' answer for the session named (empty: SessionVariables').
func countedRefusals(session string, req RefusalsRequest) (Refusals, error) {
	path, err := countsFile(session)
	if err != nil {
		return Refusals{}, err
	}
	counts := map[string]any{}
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &counts) != nil {
		counts = map[string]any{}
	}
	key := RefusalKey(req)
	count := 0
	if value, ok := counts[key].(float64); ok && value == float64(int(value)) {
		count = int(value)
	}
	if req.Count {
		count++
		counts[key] = count
		data, _ := json.MarshalIndent(counts, "", " ")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return Refusals{}, fail("templates refusals: %v", err)
		}
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			return Refusals{}, fail("templates refusals: %v", err)
		}
	}
	return Refusals{Key: key, Count: count}, nil
}
