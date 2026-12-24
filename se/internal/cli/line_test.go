package cli_test

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/wild"
)

// The tests of RG1.2: the se commands generated from the registry.

func tools(t *testing.T) *resolve.Registry {
	t.Helper()
	r, err := resolve.Default()
	if err != nil {
		t.Fatalf("the built-in registry does not build: %v", err)
	}
	return r
}

// run runs the line with the words and gives the exit code, stdout and stderr.
func run(l cli.Line, words ...string) (int, string, string) {
	var out, errs strings.Builder
	code, _ := l.Run(words, &out, &errs)
	return code, out.String(), errs.String()
}

// shellLines gives the words after se of each `se ...` line of the stories' usage blocks (as MF1.2 reads them).
func shellLines(t *testing.T) [][]string {
	t.Helper()
	files, err := filepath.Glob("../../../stories/story-*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no stories: %v", err)
	}
	fence := regexp.MustCompile("(?s)```(\\w*)\n(.*?)```")
	var out [][]string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		if head, _, _ := strings.Cut(strings.TrimPrefix(text, "---"), "\n---"); regexp.MustCompile(`(?m)^backlogged:`).MatchString(head) {
			continue
		}
		_, usage, ok := strings.Cut(text, "\n## Usage")
		if !ok {
			continue
		}
		usage, _, _ = strings.Cut(usage, "\n## ")
		for _, m := range fence.FindAllStringSubmatch(usage, -1) {
			for _, line := range strings.Split(m[2], "\n") {
				if w := words(strings.TrimSpace(line)); m[1] == "shell" && len(w) > 0 && w[0] == "se" {
					out = append(out, w[1:])
				}
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("the stories have no se line")
	}
	return out
}

// words splits a line into words; double quotes hold a word with spaces.
func words(line string) []string {
	var out []string
	var w strings.Builder
	quoted, in := false, false
	for _, r := range line {
		switch {
		case r == '"':
			quoted, in = !quoted, true
		case r == ' ' && !quoted:
			if in {
				out = append(out, w.String())
				w.Reset()
				in = false
			}
		default:
			w.WriteRune(r)
			in = true
		}
	}
	if in {
		out = append(out, w.String())
	}
	return out
}

// L1 (card): every story command is registered, and prints its help with -h. That each one answers is the smoke test of
// the installed program.
func TestStoryCommandsRunWithHelp(t *testing.T) {
	reg := tools(t)
	// Story 9 names the commands of the benchmark, which no program runs yet (BM1.3 #2632).
	waits := func(w []string) bool { return w[0] == "benchmark" }
	for _, w := range shellLines(t) {
		if waits(w) {
			continue
		}
		l := cli.Line{Tools: reg}
		if len(w) == 1 && w[0] == "-h" {
			continue
		}
		name, ok := l.Find(w)
		if !ok {
			t.Errorf("se %s: no registered command", strings.Join(w, " "))
			continue
		}
		tool, _ := reg.Get(name)
		code, out, errs := run(l, append(strings.Fields(name), "-h")...)
		if code != 0 || errs != "" || !strings.HasPrefix(out, "usage: se "+name) || !strings.Contains(out, tool.Purpose) {
			t.Errorf("se %s -h: exit %d, %q %q; want the usage and the purpose", name, code, out, errs)
		}
	}
}

// L2 (card): a command appears only where it declares a place. se -h lists exactly the shell tools; the shell
// refuses each other tool and names its places.
func TestCommandAppearsOnlyInItsPlaces(t *testing.T) {
	reg := tools(t)
	l := cli.Line{Tools: reg}
	for _, h := range []string{"-h", "--help"} {
		code, list, errs := run(l, h)
		if code != 0 || errs != "" || !strings.HasPrefix(list, "usage: se <command>") {
			t.Fatalf("se %s: %d %q %q", h, code, list, errs)
		}
		for _, tool := range reg.Tools() {
			listed := regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(tool.Name) + `  +` + regexp.QuoteMeta(tool.Purpose) + `$`).MatchString(list)
			if listed != tool.In(resolve.PlaceShell) {
				t.Errorf("se %s: %s listed %v, declares shell %v\n%s", h, tool.Name, listed, tool.In(resolve.PlaceShell), list)
			}
		}
	}
	// Each command of SE has the shell today, so the refusal is asked of a manifest made for the test.
	reg, err := resolve.New([]*resolve.Manifest{{Element: "shell", Commands: []resolve.Command{
		{Name: "only tool", Purpose: "for the agent", Places: map[string]string{resolve.PlaceTool: "does it"}},
		{Name: "only chat", Purpose: "for a chat", Places: map[string]string{resolve.PlaceSession: "does it"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	l = cli.Line{Tools: reg}
	refused := 0
	for _, tool := range reg.Tools() {
		if tool.In(resolve.PlaceShell) {
			t.Errorf("%s declares the shell; the test wants commands that do not", tool.Name)
		}
		refused++
		for _, w := range [][]string{strings.Fields(tool.Name), append(strings.Fields(tool.Name), "-h")} {
			code, out, errs := run(l, w...)
			if code != 2 || out != "" || !strings.HasPrefix(errs, "se: refused: cli-007: "+tool.Name+" is not a shell command") ||
				!strings.Contains(errs, "; expected: ") || !strings.Contains(errs, "; remedy: ") {
				t.Errorf("se %s: %d %q %q; want a refusal with Q5", strings.Join(w, " "), code, out, errs)
			}
			if tool.In(resolve.PlaceSession) && !strings.Contains(errs, "/se:"+tool.Name) {
				t.Errorf("se %s: the refusal does not name /se:%s: %q", tool.Name, tool.Name, errs)
			}
			if tool.In(resolve.PlaceTool) && !strings.Contains(errs, tool.AgentName()) {
				t.Errorf("se %s: the refusal does not name the tool %s: %q", tool.Name, tool.AgentName(), errs)
			}
		}
	}
	if refused != 2 {
		t.Fatalf("%d refusals checked, want 2", refused)
	}
}

// L3: a command whose manifest names no request prints its help, then a refusal with Q5, exit 3.
func TestNotBuiltPrintsHelpAndRefuses(t *testing.T) {
	reg, err := resolve.New([]*resolve.Manifest{{Element: "shell", Commands: []resolve.Command{
		{Name: "later", Purpose: "comes later", Places: map[string]string{resolve.PlaceShell: "does it"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	l := cli.Line{Tools: reg}
	code, out, errs := run(l, "later")
	_, help, _ := run(l, "later", "-h")
	if code != 3 || out != help || !strings.HasPrefix(errs, "se: not implemented: later: ") ||
		!strings.Contains(errs, "not built yet") || !strings.Contains(errs, "; expected: ") || !strings.Contains(errs, "; remedy: ") {
		t.Errorf("se later: %d %q %q; want its help, then the refusal, exit 3", code, out, errs)
	}
}

// L4: the generated parser gives the args of the contract examples, and refuses bad input with Q5.
func TestParserIsGenerated(t *testing.T) {
	reg := tools(t)
	l := cli.Line{Tools: reg}
	n := 0
	for _, ex := range shellExamples(t) {
		name, ok := l.Find(ex.words)
		if !ok {
			t.Errorf("%s: no command", ex.line)
			continue
		}
		tool, _ := reg.Get(name)
		args, _, err := cli.ParseCorrected(tool, ex.words[len(strings.Fields(name)):])
		if err != nil {
			t.Errorf("%s: %v", ex.line, err)
			continue
		}
		if a, b := asJSON(t, args), asJSON(t, ex.ask.Args); a != b {
			t.Errorf("%s: args %s, the example has %s", ex.line, a, b)
		}
		n++
	}
	if n == 0 {
		t.Fatal("no example of a shell line")
	}
	for _, c := range []struct{ line, cause string }{
		{"cfg set rule.chk-001.level", "value"},
		{"cfg set a b --color red", "--color"},
		{"id RSK three", "<n> takes"},
		{"id RSK --for", "--for"},
		{"note", "text"},
		{"cfg set a b --why", "--why"},
		{"cfg set a b --why we use it", "in quotes"}, // story 3.1, played: "use it" became a part of the value
	} {
		w := strings.Fields(c.line)
		name, _ := l.Find(w)
		tool, _ := reg.Get(name)
		_, _, err := cli.ParseCorrected(tool, w[len(strings.Fields(name)):])
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, c.cause) {
			t.Errorf("se %s: the cause %q does not name %s", c.line, r.Cause, c.cause)
		}
		if code, _, errs := run(l, w...); code != 2 || !strings.HasPrefix(errs, "se: refused: ") || !strings.Contains(errs, "se "+name+" -h") {
			t.Errorf("se %s: %d %q; want a refusal that names se %s -h", c.line, code, errs, name)
		}
	}
}

// example is one example of contracts.cue whose line is a shell line.
type example struct {
	request, name, line string
	words               []string
	ask                 msg.Request
	answers             string
}

func shellExamples(t *testing.T) []example {
	t.Helper()
	var doc struct {
		Requests map[string]struct {
			Answers  string
			Examples map[string]struct {
				From struct{ Line string }
				Ask  json.RawMessage
			}
		}
	}
	c := hubkit.Contracts(t)
	if err := json.Unmarshal(hubkit.ContractsJSON(t), &doc); err != nil {
		t.Fatal(err)
	}
	names, err := c.Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	_ = names
	offered := map[string]bool{}
	for _, tool := range tools(t).Tools() {
		offered[tool.Request] = true
	}
	w := c.Wiring
	var out []example
	for req, r := range doc.Requests {
		if !slices.ContainsFunc(w.Followers(req), func(p msg.PortRef) bool { return p.Instance == "shell" }) {
			continue // the shell does not call it: the line is another place's
		}
		if !offered[req] {
			continue // a port of a part that is not started yet: SE offers no command for it
		}
		for name, ex := range r.Examples {
			w := words(ex.From.Line)
			if len(w) < 1 || w[0] != "se" {
				continue
			}
			var ask msg.Request
			if err := json.Unmarshal(ex.Ask, &ask); err != nil {
				t.Fatalf("%s %s: %v", req, name, err)
			}
			if ask.Actor != "person" {
				continue // an agent's ask, which its tool sends
			}
			out = append(out, example{req, name, ex.From.Line, w[1:], ask, r.Answers})
		}
	}
	slices.SortFunc(out, func(a, b example) int { return strings.Compare(a.request+a.name, b.request+b.name) })
	return out
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	if m, ok := v.(map[string]any); ok && len(m) == 0 {
		v = nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// samples names the recorded example whose reply each answer type takes: one that shows something, so the test
// proves that the answer is printed.
func samples() map[string]string {
	return map[string]string{
		"answer":   "answer/what-is-dsm.yaml",
		"settings": "settings/a-session-setting.yaml",
	}
}

// sample gives the reply of the example that samples names for the type, as the reply's answer.
func sample(t *testing.T, typ string) (json.RawMessage, msg.Message) {
	t.Helper()
	f, ok := samples()[typ]
	if !ok {
		t.Fatalf("no example named for a reply of %s; add one to samples", typ)
	}
	m := kit.Load(t, f)[0]
	b, err := msg.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	return json.RawMessage(`{"answer":` + string(b) + `}`), m
}

// offered gives the examples of a person's line for the commands that SE offers in the shell now.
func offered(t *testing.T) []example {
	t.Helper()
	l := cli.Line{Tools: tools(t)}
	return slices.DeleteFunc(shellExamples(t), func(ex example) bool {
		name, _ := l.Find(ex.words)
		tool, _ := l.Tools.Get(name)
		return !tool.In(resolve.PlaceShell) || ex.ask.Actor != "person"
	})
}

// An answer that is a verdict: an allowed act says what it did; a refusing one is a refusal, exit 2.
func TestShellShowsAVerdict(t *testing.T) {
	for _, c := range []struct {
		v         *msg.Verdict
		code      int
		out, errs string
	}{
		{&msg.Verdict{Allow: true, Reason: "pushed 1a2b3c4 to origin/main"}, 0, "pushed 1a2b3c4 to origin/main\n", ""},
		{&msg.Verdict{Cause: "outside", Expectation: "inside", Remedy: "move it", Rule: "files.outside"}, 2, "", // ER1.5: the rule is the ID
			"se: refused: chk-122: outside; expected: inside; remedy: move it\n"},
		{&msg.Verdict{Cause: "one open error", Expectation: "no open error", Remedy: "fix it"}, 2, "",
			"se: refused: prc-009: one open error; expected: no open error; remedy: fix it\n"},
	} {
		code, out, errs := run(cli.Line{Tools: tools(t), Hub: warnHub{answer: c.v}}, "push")
		if code != c.code || out != c.out || errs != c.errs {
			t.Errorf("se push: %d %q %q; want %d %q %q", code, out, errs, c.code, c.out, c.errs)
		}
	}
}

// L5 (contracts.md, shell): for each example of a shell line, the fake responder answers; the command sends the
// example's ask, and prints the answer.
func TestShellTakesTheAnswer(t *testing.T) {
	reg := tools(t)
	for _, ex := range offered(t) {
		t.Run(ex.request+"/"+ex.name, func(t *testing.T) {
			h := hubkit.New(t, "shell")
			reply, answer := sample(t, ex.answers)
			h.Script(hubkit.Call{Name: ex.request, Reply: reply})
			// RG1.6: a reserved act asks y/N on a terminal, and the person answers y.
			l := cli.Line{Tools: reg, Hub: h.Hub(),
				Stdin: strings.NewReader("y\n"), Terminal: func(io.Reader) bool { return true }}
			name, _ := l.Find(ex.words)
			tool, _ := reg.Get(name)
			proof := "typed command"
			if tool.ReservedFor(ex.ask.Args) {
				proof = "shell prompt"
			}
			code, out, errs := run(l, ex.words...)
			h.Done()
			if code != 0 || (proof == "typed command") != (errs == "") {
				t.Fatalf("%s: %d %q %q", ex.line, code, out, errs)
			}
			made := h.Made()
			if len(made) != 1 {
				t.Fatalf("%s: %d calls, want 1", ex.line, len(made))
			}
			var sent msg.Request
			if err := json.Unmarshal(made[0].Ask, &sent); err != nil {
				t.Fatal(err)
			}
			kit.Sends(t, &sent, "request/se-next.yaml")
			if sent.Kind != ex.request || asJSON(t, sent.Args) != asJSON(t, ex.ask.Args) || sent.Actor != "person" ||
				sent.Proof != proof || sent.Session != "" {
				t.Errorf("%s: sent %s", ex.line, made[0].Ask)
			}
			want := ""
			switch a := answer.(type) {
			case *msg.Answer:
				want = a.Text
			case *msg.Settings:
				want = a.Key + " = "
			}
			if want == "" || !strings.Contains(out, want) {
				t.Errorf("%s: the output %q does not show the answer", ex.line, out)
			}
		})
	}
}

// The refusal of a responder reaches the output unchanged (Q5), exit 2.
func TestShellPassesOnTheRefusal(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.Script(hubkit.Call{Name: "cfg/set", Reply: json.RawMessage(`{"refused":{"cause":"a chat setting from the shell",` +
		`"expectation":"the shell sets project settings","remedy":"add --project and --why"}}`)})
	l := cli.Line{Tools: tools(t), Hub: h.Hub()}
	code, out, errs := run(l, "cfg", "set", "rule.chk-001.level", "warn")
	h.Done()
	if code != 2 || out != "" || errs != "se: refused: a chat setting from the shell; expected: the shell sets project "+
		"settings; remedy: add --project and --why\n" {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

// L6 (contracts.md, work/state): se status reads the default, marked as not provided, and the example.
func TestStatusReadsWorkState(t *testing.T) {
	reg := tools(t)
	h := hubkit.New(t, "shell")
	l := cli.Line{Tools: reg, Hub: h.Hub()}
	code, out, errs := run(l, "status")
	if code != 0 || out != "Q ? N ? S ? I ? W ? E ? C ?\n" || !strings.Contains(errs, "not checked: work/state is missing") {
		t.Errorf("the default: %d %q %q", code, out, errs)
	}
	h = hubkit.New(t, "shell")
	h.Given("work/state", "state/se-status.yaml")
	code, out, errs = run(cli.Line{Tools: reg, Hub: h.Hub()}, "status")
	if code != 0 || errs != "" || out != "brake-test-rig, step 6.3: Q 0 N 2 S 0 I 1 W 1 E 0 C 0\n" {
		t.Errorf("se status: %d %q %q", code, out, errs)
	}
	code, out, errs = run(cli.Line{Tools: reg}, "status")
	if code != 2 || !strings.Contains(errs, "no hub") {
		t.Errorf("no hub: %d %q %q", code, out, errs)
	}
}

// L6.1 (AB5.2): se status <filter> lists the counts the filter matches, one line each, with what each is and where
// to look. The filter is DEC-U5's language (IT3.2: the short form or Bases); one letter is short for kind: <letter>.
// Under I, W, E and C come their findings (CK3.4): the rule, the place, the cause and the remedy.
func TestStatusFilter(t *testing.T) {
	reg := tools(t)
	h := hubkit.New(t, "shell")
	h.Given("work/state", "state/se-status.yaml") // Q 0 N 2 S 0 I 1 W 1 E 0 C 0
	h.GivenMessages("findings/sentinel", &msg.Finding{ID: "f-1", Rule: "chk-002", Severity: "warning",
		Path: "docs/plan.md", Line: 14, Cause: "a link has no target", Expectation: "each link has a target",
		Remedy: "fix the link", Link: "se help chk-002"})
	l := cli.Line{Tools: reg, Hub: h.Hub()}
	const (
		s = "S00  specification issues: trace errors, suspects, unneeded items; more: /se:cockpit (the trace)\n"
		w = "W01  open findings: warnings; more: the findings below\n" +
			"     chk-002  docs/plan.md:14: a link has no target; remedy: fix the link\n"
		e = "E00  open findings: errors; more: the findings below\n" +
			"     no findings\n"
	)
	for _, c := range []struct {
		words []string
		out   string
	}{
		{[]string{"S"}, s},
		{[]string{"s"}, s},
		{[]string{"kind:", "S"}, s},
		{[]string{"kind: S"}, s},
		{[]string{"W", "or", "E"}, w + e},
		{[]string{"findings and not I and not C"}, w + e},
		{[]string{"/^[WE]$/"}, "no count matches the filter /^[WE]$/\n"}, // a pattern reads the text, not the kind
		{[]string{"kind: /^[WE]$/"}, w + e},
		{[]string{"notes"}, "N02  open notes; more: se retro (the next retro reads them)\n"},
		{[]string{"X"}, "no count matches the filter X\n"},
		{[]string{`kind == "S"`}, s}, // IT3.2: Bases too
		{[]string{"count >= 2"}, "N02  open notes; more: se retro (the next retro reads them)\n"},
	} {
		code, out, errs := run(l, append([]string{"status"}, c.words...)...)
		if code != 0 || errs != "" || out != c.out {
			t.Errorf("se status %v: %d %q %q; want %q", c.words, code, out, errs, c.out)
		}
	}
	code, out, errs := run(l, "status")
	if code != 0 || out != "brake-test-rig, step 6.3: Q 0 N 2 S 0 I 1 W 1 E 0 C 0\n" {
		t.Errorf("se status without a filter keeps its line: %d %q %q", code, out, errs)
	}
	code, out, errs = run(l, "status", "(kind: S")
	if code != 2 || out != "" || !strings.Contains(errs, "se: refused: itm-022: the filter (kind: S cannot be read: column 1: this bracket is not closed") ||
		!strings.Contains(errs, "DEC-U5") {
		t.Errorf("a filter that is not complete: %d %q %q", code, out, errs)
	}
	h = hubkit.New(t, "shell") // the default: every count is not known
	code, out, errs = run(cli.Line{Tools: reg, Hub: h.Hub()}, "status", "C")
	_, q, _ := run(cli.Line{Tools: reg, Hub: h.Hub()}, "status", "Q")
	if q != "Q??  items wait for you; more: /se:cockpit (the queue)\n"+unknownQ {
		t.Errorf("Q is not known: %q", q)
	}
	if code != 0 || out != "C??  open findings: critical; more: the findings below\n"+
		"     not known: no check of the whole tree ran; se check --all runs it\n" ||
		!strings.Contains(errs, "not checked: work/state is missing") {
		t.Errorf("the default: %d %q %q", code, out, errs)
	}
}

// CK3.4 T1 and T2: with the port taken, se status C lists hub.port.taken with its place, cause and remedy; with no
// findings, it says there are none.
func TestStatusListsTheFindings(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"C": 0}}) // its writer can be down
	h.GivenMessages("findings/hub", &msg.Finding{ID: "hub.port.taken", Rule: "hub.port.taken", Severity: "critical",
		Cause: "port 4222 is taken", Expectation: "the local door has its port",
		Remedy: "stop the other program on port 4222, or set SE_LOCAL_PORT", Link: "se help hub.port.taken"})
	code, out, errs := run(cli.Line{Tools: tools(t), Hub: h.Hub()}, "status", "C")
	want := "C01  open findings: critical; more: the findings below\n" +
		"     hub.port.taken  hub: port 4222 is taken; remedy: stop the other program on port 4222, or set SE_LOCAL_PORT\n"
	if code != 0 || out != want || errs != "" {
		t.Errorf("a taken port: %d %q %q; want %q", code, out, errs, want)
	}
	h = hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"C": 0}})
	h.GivenMessages("findings/hub")
	if code, out, _ := run(cli.Line{Tools: tools(t), Hub: h.Hub()}, "status", "C"); code != 0 ||
		out != "C00  open findings: critical; more: the findings below\n     no findings\n" {
		t.Errorf("no findings: %d %q", code, out)
	}
}

// A count that is not whole says so beside the numbers: work/state gives the words.
func TestStatusSaysThatItsCountIsNotWhole(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"I": 0, "W": 3, "E": 0, "C": 0, "part": "2 rules not checked"}})
	if _, out, _ := run(cli.Line{Tools: tools(t), Hub: h.Hub()}, "status"); out != "Q ? N ? S ? I 0 W 3 E 0 C 0 (2 rules not checked)\n" {
		t.Errorf("%q", out)
	}
}

// unknownQ is true for each cause: no read yet, an se-flow that saves none or a newer form, no GitHub origin.
const unknownQ = "     not known: SE found no saved queue of se-flow for the GitHub origin of this project; run se-flow's command waiting; if that does not help, update se-flow and SE\n"

// In a foreign project SE counts no queue, whatever se-flow saved: no command helps, and the line names none.
func TestStatusQInAForeignProject(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"Q": "?", "foreign": "other"}})
	if _, out, _ := run(cli.Line{Tools: tools(t), Hub: h.Hub()}, "status", "Q"); !strings.HasSuffix(out, "\n     not known: this is a foreign project: SE counts no queue there\n") {
		t.Errorf("%q", out)
	}
}

// SE does not read Q itself: se status says how old it is, and who reads it.
func TestStatusSaysHowOldQIs(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 12, 0, 0, time.UTC))
	for _, w := range []struct {
		queued, line, q string
	}{
		{"2026-12-14T09:00:00Z", "Q 2 N ? S ? I ? W ? E ? C ? (Q is 12 min old)\n", "     Q is 12 min old: se-flow read the cards then\n"},
		{"2026-12-14T04:10:00Z", "Q 2 N ? S ? I ? W ? E ? C ? (Q is 5 h old)\n", ""},
		{"2026-12-10T09:00:00Z", "Q 2 N ? S ? I ? W ? E ? C ? (Q is 4 days old)\n", ""},
		{"", "Q ? N ? S ? I ? W ? E ? C ?\n", unknownQ},
	} {
		vs := map[string]any{}
		if w.queued != "" {
			vs = map[string]any{"Q": 2, "queued": w.queued}
		}
		h := hubkit.New(t, "shell")
		h.GivenMessages("work/state", &msg.State{Kind: "status", Values: vs})
		l := cli.Line{Tools: tools(t), Hub: h.Hub(), Clock: c}
		if _, out, _ := run(l, "status"); out != w.line {
			t.Errorf("%s: %q; want %q", w.queued, out, w.line)
		}
		if _, out, _ := run(l, "status", "Q"); !strings.HasSuffix(out, w.q) {
			t.Errorf("%s: se status Q: %q; want %q", w.queued, out, w.q)
		}
	}
}

// L6.2 (AB5.2): the status command is a slash command too, and its help names the filter and the short form.
func TestStatusIsASlashCommand(t *testing.T) {
	st, ok := tools(t).Get("status")
	if !ok || !st.In(resolve.PlaceSession) || !st.In(resolve.PlaceShell) {
		t.Fatalf("status declares the session and the shell: %v", st.Places)
	}
	help := cli.Help(st)
	for _, want := range []string{"usage: se status [<filter>]", "kind: S", "/se:status"} {
		if !strings.Contains(help, want) {
			t.Errorf("the help of status names %q:\n%s", want, help)
		}
	}
}

// L7: a group word lists its commands with -h and is refused alone; an unknown word is no command of the line.
func TestGroupsAndUnknownWords(t *testing.T) {
	l := cli.Line{Tools: tools(t)}
	code, out, errs := run(l, "cfg", "-h")
	if code != 0 || errs != "" || !strings.Contains(out, "\n  cfg get  ") || !strings.Contains(out, "\n  cfg set  ") {
		t.Errorf("se cfg -h: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(l, "cfg"); code != 2 || !strings.Contains(errs, "se cfg get") {
		t.Errorf("se cfg: %d %q", code, errs)
	}
	for _, w := range [][]string{{"checkpoint", "--step", "3"}, {"6.1"}, {"cfgx"}} {
		var o, e strings.Builder
		if _, ok := l.Run(w, &o, &e); ok || o.Len() > 0 || e.Len() > 0 {
			t.Errorf("se %v: taken by the line: %q %q", w, o.String(), e.String())
		}
	}
	if names := l.Names(); !slices.Contains(names, "cfg") || !slices.Contains(names, "push") || slices.Contains(names, "plan") {
		t.Errorf("the first words of the shell commands: %v", names)
	}
}

// E-5 (TL1.2, DEC-U81): the refusal line gives the refusal's ID first.
func TestRefusedLineWithID(t *testing.T) {
	got := cli.RefusedLine(msg.Refuse(errid.ToolsNoGo, "c", "e", "r"))
	if got != "se: refused: cli-003: c; expected: e; remedy: r" {
		t.Errorf("%q; want the ID after se: refused:", got)
	}
}

// ER1.0 T5, new 6.5 sentence: a bare Go error at the command line prints se: refused: cli-001: ... with its remedy.
func TestUnexpectedAtTheBoundary(t *testing.T) {
	got := cli.RefusedLine(errors.New("a bare error\nwith more"))
	if got != "se: refused: cli-001: a bare error; expected: the command runs; remedy: report it with this line" {
		t.Errorf("%q", got)
	}
}

// UN1 T4 (DEC-U83): undo is plain Git. se tool undo is no command, and no help names undo or jj.
func TestNoToolUndo(t *testing.T) {
	reg := tools(t)
	if _, ok := reg.Get("tool undo"); ok {
		t.Error("tool undo is a command; want none (DEC-U83)")
	}
	for _, tool := range reg.Tools() {
		for _, need := range tool.Needs {
			if need == "jj" {
				t.Errorf("%s needs jj; want no jj (DEC-U83)", tool.Name)
			}
		}
	}
	l := cli.Line{Tools: reg}
	_, out, _ := run(l, "tool", "-h")
	if strings.Contains(out, "undo") || strings.Contains(out, "jj") {
		t.Errorf("se tool -h names undo or jj: %q", out)
	}
}

// MOD1.2 (the card): a refused start shows every error of the wiring, one refusal line each, with its ID.
func TestRefusedStartShowsEveryError(t *testing.T) {
	err := &resolve.Refused{Errors: []*msg.Refusal{
		msg.Refuse(errid.ResolveWriterTwo, "work/state: two writers", "one writer", "remove one"),
		msg.Refuse(errid.ResolveNameMissing, "release/status: no writer", "one writer", "add one"),
	}}
	got := strings.Split(cli.RefusedLine(err), "\n")
	if len(got) != 2 || !strings.HasPrefix(got[0], "se: refused: "+errid.ResolveWriterTwo.String()+": work/state") ||
		!strings.HasPrefix(got[1], "se: refused: "+errid.ResolveNameMissing.String()+": release/status") {
		t.Errorf("the refusal lines: %q", got)
	}
}

// warn is a verdict that lets the action through with a cause: a sentinel rule at warn (PS3.1 R10).
func warn() *msg.Verdict {
	return &msg.Verdict{Type: "verdict", V: 1, Allow: true, Rule: "git.no-verify", Cause: "--no-verify skips the pre-push checks",
		Expectation: "every push runs the pre-push checks", Remedy: "call se push", Reason: "sentinel rule git.no-verify warns"}
}

// T1 (PS3.6): a verdict that allows with a cause gives the warning line; a refusal and a plain allow give "".
func TestWarningLine(t *testing.T) {
	if got, want := cli.Warning(warn()), "warning: git.no-verify: --no-verify skips the pre-push checks"; got != want {
		t.Errorf("a warn verdict gives %q, want %q", got, want)
	}
	if got, want := cli.Warning(&msg.Verdict{Allow: true, Cause: "a cause"}), "warning: a cause"; got != want {
		t.Errorf("a warn verdict with no rule gives %q, want %q", got, want)
	}
	for name, v := range map[string]*msg.Verdict{
		"a refusal":     {Allow: false, Rule: "git.force-push", Cause: "no"},
		"a plain allow": {Allow: true, Reason: "no rule objects"},
		"nil":           nil,
	} {
		if got := cli.Warning(v); got != "" {
			t.Errorf("%s gives %q, want none", name, got)
		}
	}
}

// warnHub is a hub whose every call answers one message. No contract has a shell command answer with a verdict yet, so
// the test hub, which holds the wiring to the contracts, cannot give this answer (PS3.6 F4).
type warnHub struct {
	sio.HubPort
	answer msg.Message
}

func (h warnHub) Port(string) (sio.HubPort, error) { return h, nil }
func (warnHub) Close()                             {}
func (h warnHub) Call(string, msg.Message) ([]msg.Message, error) {
	return []msg.Message{h.answer}, nil
}

// T3 (PS3.6, card): an answer with a warn verdict prints the warning on standard error and exits 0.
func TestShellShowsAWarning(t *testing.T) {
	reg := tools(t)
	ex := offered(t)[0]
	l := cli.Line{Tools: reg, Hub: warnHub{answer: warn()},
		Stdin: strings.NewReader("y\n"), Terminal: func(io.Reader) bool { return true }}
	code, out, errs := run(l, ex.words...)
	if want := "se: warning: git.no-verify: --no-verify skips the pre-push checks"; code != 0 || !strings.Contains(errs, want) ||
		strings.Contains(out, "no-verify") {
		t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 0 and %q on standard error only", ex.line, code, out, errs, want)
	}
}

// F11.f: a setting shows who set it only when its file says so: a program can write se.yaml too.
func TestShowNamesTheSetterItKnows(t *testing.T) {
	for want, n := range map[string]*msg.Note{"n-1: buy a pump": {ID: "n-1", Text: "buy\n a pump"}, "n-2: its text is not on this machine": {ID: "n-2"}} {
		if got := cli.Show(n); got != want { // se note list
			t.Errorf("%q, want %q", got, want)
		}
	}
	for want, s := range map[string]*msg.Settings{
		"sentinel.a = off (project, person: why)": {Key: "sentinel.a", Value: "off", Source: "project", By: "person", Why: "why"},
		"sentinel.a = off (project: why)":         {Key: "sentinel.a", Value: "off", Source: "project", By: "project", Why: "why"},
		"sentinel.a = block (default, se)":        {Key: "sentinel.a", Value: "block", Source: "default", By: "se"},
	} {
		if got := cli.Show(s); got != want {
			t.Errorf("%q; want %q", got, want)
		}
	}
}

// Each command says what it is for and which steps by hand nobody has to do any more, and its help shows both, the same at
// each call.
// serves: C5
func TestEachCommandSaysWhatItReplaces(t *testing.T) {
	r := tools(t)
	n := 0
	for _, place := range []string{resolve.PlaceShell, resolve.PlaceSession, resolve.PlaceTool} {
		for _, tl := range r.In(place) {
			n++
			if tl.Purpose == "" || len(tl.Replaces) == 0 {
				t.Errorf("%s: the purpose %q, it replaces %q; write both in its manifest", tl.Name, tl.Purpose, tl.Replaces)
				continue
			}
			if h := cli.Help(tl); !strings.Contains(h, "so nobody has to: "+tl.Replaces[0]) || !strings.Contains(h, tl.Purpose) || h != cli.Help(tl) {
				t.Errorf("the help of %s:\n%s", tl.Name, h)
			}
		}
	}
	if n == 0 {
		t.Fatal("no command")
	}
}

// IF4.b: a command with words of its own gets them as they are, a flag and @ too, and writes its answer. Its -h shows them,
// and it is no command of a session or of the agent.
func TestWordsCommandTakesItsWords(t *testing.T) {
	reg, err := resolve.New([]*resolve.Manifest{{Element: "work", Commands: []resolve.Command{{Name: "step",
		Purpose: "mark a step done", Words: "done <id> --reason <why>", Places: map[string]string{resolve.PlaceShell: "makes the checkpoint"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	l := cli.Line{Tools: reg, Stdin: strings.NewReader("in"), Own: map[string]cli.Own{"step": func(words []string, at cli.Term) cli.Answer {
		b, _ := io.ReadAll(at.In)
		got = append(words, string(b))
		return cli.Refuse(errid.CliUsage, "no", "try again")
	}}}
	code, out, errs := run(l, "step", "done", "3.2", "--reason", "@why it is so", "--resaon")
	if want := []string{"done", "3.2", "--reason", "@why it is so", "--resaon", "in"}; !slices.Equal(got, want) {
		t.Errorf("it got %q; want %q", got, want)
	}
	if code != 2 || out != "" || !strings.HasPrefix(errs, "se: refused: cli-005: no; remedy: try again") {
		t.Errorf("%d %q %q", code, out, errs)
	}
	got = nil
	if code, out, _ := run(l, "step", "done", "-h"); code != 0 || got != nil ||
		!strings.HasPrefix(out, "usage: se step done <id> --reason <why>\nmark a step done\nin the shell: makes the checkpoint\n") {
		t.Errorf("-h: %d %q, it ran with %q", code, out, got)
	}
}

// Words after a command that takes none are the text of the shorter command: se note list shows the notes, and se note list the
// pumps is a note. A shell that a session started proves no person, so it reads no note; it still takes one.
func TestWordsAfterAListAreANote(t *testing.T) {
	for line, want := range map[string]string{"note list": "notes/list", "note list the pumps": "notes/add list the pumps", "note a pump": "notes/add a pump"} {
		h := &heardHub{}
		if code, _, errs := run(cli.Line{Tools: tools(t), Hub: h}, strings.Fields(line)...); code != 0 {
			t.Errorf("se %s: %d %q", line, code, errs)
		}
		text, _ := h.ask.Args["text"].(string)
		if got := strings.TrimSpace(h.ask.Kind + " " + text); got != want || h.ask.Actor != "person" {
			t.Errorf("se %s asks %q as %s; want %q", line, got, h.ask.Actor, want)
		}
	}
	h := &heardHub{}
	run(cli.Line{Tools: tools(t), Hub: h, Caller: func() sio.Caller { return sio.Caller{By: "person", Within: true} }}, "note", "list")
	if h.ask.Proof != "" {
		t.Errorf("a shell within a session proves a person: %q", h.ask.Proof)
	}
}

// heardHub keeps the request that it gets.
type heardHub struct {
	sio.HubPort
	ask *msg.Request
}

func (h *heardHub) Port(string) (sio.HubPort, error) { return h, nil }
func (h *heardHub) Close()                           {}
func (h *heardHub) Call(_ string, ask msg.Message) ([]msg.Message, error) {
	h.ask, _ = ask.(*msg.Request)
	return []msg.Message{&msg.Answer{Text: "ok"}}, nil
}

// F11.f: a list of every setting has one line for the levels of the rules that nobody set, and says how to see one. A level that
// somebody set, and a list of the levels alone, stand there whole.
//
// serves: F11.f
func TestAListFoldsTheLevelsNobodySet(t *testing.T) {
	s := func(key, source string) msg.Message {
		return &msg.Settings{Key: key, Value: "error", Source: source, By: "se"}
	}
	levels := []msg.Message{s("rule.chk-001.level", "default"), s("rule.chk-002.level", "default"), s("rule.chk-003.level", "project")}
	all, more := cli.Fold(append([]msg.Message{s("tests.quiet", "default")}, levels...))
	if len(all) != 2 || !strings.Contains(more, "2 levels of rules") || !strings.Contains(more, "cfg get rule.chk-001.level") {
		t.Errorf("%d, %q", len(all), more)
	}
	if got, more := cli.Fold(levels); len(got) != 3 || more != "" {
		t.Errorf("the levels alone: %d, %q", len(got), more)
	}
	if got, more := cli.Fold([]msg.Message{&msg.Answer{Text: "x"}}); len(got) != 1 || more != "" {
		t.Errorf("another answer: %d, %q", len(got), more)
	}
}

// F11: se status says how many rules the person switched off for the chat that asks.
//
// serves: F11
func TestStatusNamesTheRulesThatAreOff(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"C": 0}})
	h.GivenMessages("settings/effective", &msg.Settings{Key: "rule.prc-016.level", Value: "off", Source: "session", By: "person", Session: "s-1"},
		&msg.Settings{Key: "rule.wrk-003.level", Value: "warning", Source: "session", By: "person", Session: "s-1"})
	for chat, want := range map[string]bool{"s-1": true, "s-2": false, "": false} {
		l := cli.Line{Tools: tools(t), Hub: h.Hub(), Caller: func() sio.Caller { return sio.Caller{Chat: chat} }}
		if _, out, _ := run(l, "status"); strings.Contains(out, "(the sentinel has 1 rule off for this chat)") != want {
			t.Errorf("the chat %q: %q", chat, out)
		}
	}
}

// F11: se status counts and lists the findings at the levels of the chat that asks; another chat and the shell have those of the
// project.
//
// serves: F11
func TestStatusCountsAtTheLevelsOfTheChat(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"Q": 0, "N": 0, "S": 0, "I": 0, "W": 2, "E": 0, "C": 0}})
	h.GivenMessages("findings/sentinel", &msg.Finding{ID: "1", Rule: "chk-030", Severity: "warning", Cause: "a", Expectation: "b", Remedy: "c", Link: "d"},
		&msg.Finding{ID: "2", Rule: "chk-031", Severity: "warning", Cause: "a", Expectation: "b", Remedy: "c", Link: "d"})
	h.GivenMessages("settings/effective", &msg.Settings{Key: "rule.chk-030.level", Value: "error", Source: "session", By: "person", Session: "s-1"},
		&msg.Settings{Key: "rule.chk-031.level", Value: "off", Source: "session", By: "person", Session: "s-1"})
	for chat, want := range map[string]string{"s-1": "I 0 W 0 E 1 C 0", "s-2": "I 0 W 2 E 0 C 0", "": "I 0 W 2 E 0 C 0"} {
		l := cli.Line{Tools: tools(t), Hub: h.Hub(), Caller: func() sio.Caller { return sio.Caller{Chat: chat} }}
		if _, out, errs := run(l, "status"); !strings.Contains(out, want) {
			t.Errorf("the chat %q: %q %q; want %s", chat, out, errs, want)
		}
	}
}

// The first se status after a start of the hub: the counts that the checks make are not there yet, so it waits for them and
// shows no ?. Where nobody checks it waits for nothing, and where the checks take too long it says so.
func TestTheFirstStatusWaitsForTheCounts(t *testing.T) {
	counts := func(n any) *msg.State {
		return &msg.State{Kind: "status", Values: map[string]any{"project": "rig", "Q": "?", "N": 1, "S": n, "I": n, "W": n, "E": n, "C": n}}
	}
	for _, c := range []struct {
		name, out, errs string
		first           any
		begun           bool
		why             string
		slow            time.Duration
		asks            int
	}{
		{name: "they come", first: "?", begun: true, asks: 1, out: "rig: Q ? N 1 S 0 I 0 W 0 E 0 C 0\n"},
		{name: "they are there", first: 2, begun: true, out: "rig: Q ? N 1 S 2 I 2 W 2 E 2 C 2\n"},
		{name: "nobody checks", first: "?", asks: 1, out: "rig: Q ? N 1 S ? I ? W ? E ? C ?\n"},
		{name: "the checks cannot look", first: "?", why: "SE cannot check the project (no Git repository); remedy: se check --all", asks: 1,
			out: "rig: Q ? N 1 S ? I ? W ? E ? C ?\n", errs: "se: warning: ? marks what is not known: SE cannot check the project (no Git repository); remedy: se check --all\n"},
		{name: "a hub that hangs", first: "?", slow: 10 * time.Second, asks: 1, out: "rig: Q ? N 1 S ? I ? W ? E ? C ?\n",
			errs: "se: progress: SE has just started and checks the project first\n"},
		{name: "they take too long", first: "?", why: "SE still checks the project; remedy: ask again in a moment", slow: 10 * time.Second, asks: 1, out: "rig: Q ? N 1 S ? I ? W ? E ? C ?\n",
			errs: "se: progress: SE has just started and checks the project first\nse: warning: ? marks what is not known: SE still checks the project; remedy: ask again in a moment\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h, now, asks := hubkit.New(t, "shell"), clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), 0
			h.GivenMessages("work/state", counts(c.first))
			l := cli.Line{Tools: tools(t), Hub: h.Hub(), Clock: now, Begun: func() (bool, string) {
				asks++
				if now.Advance(c.slow); c.begun {
					h.GivenMessages("work/state", counts(0))
				}
				return c.begun, c.why
			}}
			if code, out, errs := run(l, "status"); code != 0 || out != c.out || errs != c.errs || asks != c.asks {
				t.Errorf("%d %q %q after %d asks; want %q %q after %d", code, out, errs, asks, c.out, c.errs, c.asks)
			}
		})
	}
}

// Behind a command can stand a long text, such as a log in a note: it is not looked for as the name of a tool.
func TestTheNameBeforeALongTextIsFound(t *testing.T) {
	words := append([]string{"cfg", "set"}, slices.Repeat([]string{"word"}, 20000)...)
	name := ""
	mb := wild.Takes(func() { name, _ = cli.Line{Tools: tools(t)}.Find(words) })
	if name != "cfg set" || mb > 100 {
		t.Errorf("%q with %d MB; want cfg set with 100 MB at most", name, mb)
	}
}
