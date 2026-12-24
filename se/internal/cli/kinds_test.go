package cli_test

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// The tests of this file say word for word what a command line gives back for each form of what a person or an agent types.

// brew gives a command line with commands made for the test: brew has one input of each form, and the others one place each.
func brew(t *testing.T, h sio.Hub) cli.Line {
	t.Helper()
	shell := map[string]string{resolve.PlaceShell: "brews"}
	in := []resolve.Input{
		{Name: "count", Type: "int", Help: "how many", Required: true, Positional: true},
		{Name: "word", Type: "text", Help: "what to say", Positional: true},
		{Name: "size", Type: "text", Help: "how big", Values: []string{"small", "smart", "large"}, Default: "small"},
		{Name: "to-go", Type: "bool", Help: "in a paper cup"},
		{Name: "price", Type: "number", Help: "in euro"},
		{Name: "from", Type: "text", Help: "a file", Path: true},
	}
	r, err := resolve.New([]*resolve.Manifest{{Element: "test", Commands: []resolve.Command{
		{Name: "brew", Purpose: "make coffee", Help: "It is hot.", Request: "brew/run", Places: shell, Inputs: in, Replaces: []string{"boil water", "grind"}},
		{Name: "bare", Purpose: "do it", Request: "bare/run", Places: shell},
		{Name: "tool kettle fill", Purpose: "fill it", Places: shell},
		{Name: "both", Purpose: "p", Places: map[string]string{resolve.PlaceSession: "a", resolve.PlaceTool: "b"}},
		{Name: "typed", Purpose: "p", Places: map[string]string{resolve.PlaceSession: "a"}},
		{Name: "called", Purpose: "p", Places: map[string]string{resolve.PlaceTool: "b"}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return cli.Line{Tools: r, Hub: h}
}

// The page of a command is what an agent learns it from: each input stands there with its form, its values and its default, and what a
// command does not have leaves no line.
//
// serves: C5
func TestThePageOfACommand(t *testing.T) {
	for words, want := range map[string]string{
		"brew -h": `usage: se brew <count> [<word>] [--small | --smart | --large] [--to-go] [--price <number>] [--from <text>]
make coffee
It is hot.
in the shell: brews
so nobody has to: boil water; grind
inputs:
  <count>           how many
  <word>            what to say
  --size <text>     how big (small, smart, large; default small)
  --to-go           in a paper cup
  --price <number>  in euro
  --from <text>     a file
  -h, --help        this help
a text input takes @<file> for a file's text, or - (stdin); @@ starts a text with @
`,
		"bare --help": "usage: se bare\ndo it\nin the shell: brews\n  -h, --help  this help\n",
		"tool -h":     "usage: se tool <command>; se tool <command> -h gives its usage\n  tool kettle fill  fill it\n",
		"": "usage: se <command> [inputs]; se <command> -h gives its usage\ncommands:\n" +
			"  bare              do it\n  brew              make coffee\n  tool kettle fill  fill it\n",
	} {
		if code, out, errs := run(brew(t, nil), strings.Fields(words)...); code != 0 || out != want || errs != "" {
			t.Errorf("se %s: %d %q\n%s\nwant\n%s", words, code, errs, out, want)
		}
	}
	if got := brew(t, nil).Names(); !slices.Equal(got, []string{"bare", "brew", "tool"}) {
		t.Errorf("the first words: %q", got)
	}
}

// Each form of an input reaches the part that answers as its type says, and each word that is none is refused with what the input takes.
//
// serves: C5
func TestTheWordsOfACommand(t *testing.T) {
	for _, c := range []struct{ words, sent, refused string }{
		{"3", "count:3 size:small", ""},
		{"3 good morning you", "count:3 size:small word:good morning you", ""},
		{"3 --large --to-go --price 2.5", "count:3 price:2.5 size:large to_go:true", ""},
		{"3 --size large --from a.md", "count:3 from:/top/a.md size:large", ""},
		{"", "", "se brew needs <count>"},
		{"three", "", `<count> takes a whole number, not "three"`},
		{"3 --price much", "", `--price takes a number, not "much"`},
		{"3 --size huge", "", `--size takes one of small, smart, large, not "huge"`},
		{"3 --smal", "count:3 size:small", ""},
		{"3 --price", "", "--price needs a value"},
		{"3 --cold", "", "se brew has no input --cold"},
		{"3 hi --from a b", "", `--from takes one word, and "b" comes after it; put a text of several words in quotes`},
		{"3 -", "", "<word> - reads standard input (stdin), and this command has none"},
		{"3 - --from -", "", "reads standard input (stdin), which another input of this command read already"},
		{"3 @gone", "", "<word> @gone: cannot read the file gone: it is gone"},
	} {
		h := &heardHub{}
		l := brew(t, h)
		l.Path = func(p string) string { return "/top/" + p }
		l.ReadFile = func(string) ([]byte, error) { return nil, errors.New("it is gone") }
		if strings.Count(c.words, " -") > 1 {
			l.Stdin = strings.NewReader("in")
		}
		code, _, errs := run(l, append([]string{"brew"}, strings.Fields(c.words)...)...)
		sent := ""
		if h.ask != nil {
			sent = strings.TrimSuffix(strings.TrimPrefix(fmt.Sprint(h.ask.Args), "map["), "]")
		}
		if sent != c.sent || (code == 2) != (c.refused != "") || !strings.Contains(errs, c.refused) {
			t.Errorf("se brew %s: %d, sent %q, %q; want %q or %q", c.words, code, sent, errs, c.sent, c.refused)
		}
	}
	if code, _, errs := run(brew(t, &heardHub{}), "bare", "words"); code != 2 || !strings.Contains(errs, "se bare does not take words") {
		t.Errorf("%d %q", code, errs)
	}
	for word, want := range map[string]string{"both": "type /se:both in a session; or the agent calls it as the tool se_both\n", "typed": "remedy: type /se:typed in a session\n",
		"called": "remedy: the agent calls it as the tool se_called\n"} {
		if code, _, errs := run(brew(t, nil), word); code != 2 || !strings.HasSuffix(errs, want) {
			t.Errorf("se %s in the shell: %d %q", word, code, errs)
		}
	}
}

// saysHub answers each call with its messages.
type saysHub struct {
	sio.HubPort
	says []msg.Message
	no   error
}

func (h saysHub) Port(string) (sio.HubPort, error)                { return h, h.no }
func (saysHub) Close()                                            {}
func (h saysHub) Call(string, msg.Message) ([]msg.Message, error) { return h.says, nil }

// Whatever answers a command, a person reads all of it and nothing else, and the op log hears its name once: of a part of the hub, of this
// process, and of a side tool.
//
// serves: C5
func TestWhatACommandPrints(t *testing.T) {
	level := func(n int) msg.Message {
		return &msg.Settings{Key: fmt.Sprintf("rule.r%d.level", n), Value: "error", Source: "default"}
	}
	hub := func(ms ...msg.Message) func(l *cli.Line) { return func(l *cli.Line) { l.Hub = saysHub{says: ms} } }
	side := func(code int, err error) func(l *cli.Line) {
		return func(l *cli.Line) {
			l.Side = func(name string, args []string, in io.Reader, out, errs io.Writer) (int, error) {
				fmt.Fprint(out, name, args)
				return code, err
			}
		}
	}
	here := func(l *cli.Line) {
		l.Here = map[string]cli.Here{"bare/run": func(_ map[string]any, at cli.Term) cli.Answer { return cli.Result(fmt.Sprint(at.In != nil)) }}
	}
	for _, c := range []struct {
		words     string
		with      func(l *cli.Line)
		code      int
		out, errs string // how each ends
		used      string
	}{
		{"bare", hub(), 0, "none\n", "", "bare"},
		{"bare", hub(&msg.Answer{Text: "a", Lines: []string{"b"}, Link: "c", Choices: []string{"d", "e"}}), 0, "a\nb\nc\nchoices: d, e\n", "", "bare"},
		{"bare", hub(&msg.Answer{Lines: []string{"b"}}, &msg.Answer{}), 0, "b\n", "", "bare"},
		{"bare", hub(&msg.Verdict{Allow: true}, &msg.Verdict{Allow: true, Reason: "kept"}), 0, "done\nkept\n", "", "bare"},
		{"bare", hub(&msg.Settings{Key: "k", Value: 1, Source: "default"}, level(1), level(2)), 0,
			"k = 1 (default)\nand 2 levels of rules that nobody set: cfg get rule.r1.level shows one, cfg get 'rule.*' all, and se help <ID> says what a rule is about\n", "", "bare"},
		{"bare", func(l *cli.Line) { l.Hub = nil }, 2, "", "run se bare from the se binary, which starts the hub\n", "bare"},
		{"bare", func(l *cli.Line) { l.Hub = saysHub{no: errors.New("the hub is gone")} }, 2, "", "the hub is gone", "bare"},
		{"bare", here, 0, "true\n", "", ""},
		{"bare", func(l *cli.Line) { here(l); l.Terminal = piped }, 0, "false\n", "", ""},
		{"bare", func(l *cli.Line) { here(l); l.Stdin = nil }, 0, "false\n", "", ""},
		{"tool kettle fill -x --level 2", side(7, nil), 7, "kettle[fill -x --level 2]", "", "tool kettle fill"},
		{"tool kettle fill", side(0, msg.Refuse(errid.ToolsNoGo, "no Go", "Go", "get it")), 2, "kettle[fill]", "no Go; expected: Go; remedy: get it\n", "tool kettle fill"},
		{"tool kettle fill", side(0, fmt.Errorf("no source: %w", sio.ErrNotImplemented)), 3, "  -h, --help  this help\n", "remedy: se -h lists the commands\n", "tool kettle fill"},
		{"tool kettle fill", func(*cli.Line) {}, 3, "  -h, --help  this help\n", "remedy: run the command from the se program\n", "tool kettle fill"},
	} {
		l, used := brew(t, nil), []string{}
		l.Stdin, l.Terminal, l.Used = strings.NewReader(""), terminal, func(name string) { used = append(used, name) }
		c.with(&l)
		code, out, errs := run(l, strings.Fields(c.words)...)
		if code != c.code || !strings.HasSuffix(out, c.out) || c.out == "" && out != "" || c.code == 0 && out != c.out ||
			!strings.Contains(errs, c.errs) || c.errs == "" && errs != "" || strings.Join(used, ",") != c.used {
			t.Errorf("se %s: %d %q %q, heard %q; want %+v", c.words, code, out, errs, used, c)
		}
	}
}

// C39, C43: what a hook answers reaches the harness: a result and its warnings, the input to run in place of the call, a refusal with its
// remedy; and SE's own failure stops nobody's work with an answer that is none.
//
// serves: F33
func TestAHookAnswersTheHarness(t *testing.T) {
	warned := cli.Result("found").Warn("odd", "look")
	warned.Input = `{"a":1}`
	for _, c := range []struct {
		a          cli.Answer
		told       string // Context, Input, Notice, Reason and Remedy
		code       int
		says, errs string
	}{
		{cli.Result(""), "||||", 0, "", ""},
		{warned, "found\nse: warning: odd; remedy: look|{\"a\":1}|||", 0, "found", "se: warning: odd; remedy: look\n"},
		{cli.Refuse(errid.CliUsage, "no", "try"), "|||se: refused: cli-005: no|try", 2, "", "no"},
		{cli.Fail(errid.AppHook, "broke", "again"), "", 1, "", "broke; remedy: again\n"},
		{cli.Stub().Warn("odd", "look"), "", 3, "", "se: warning: odd; remedy: look\nse: not implemented: hook x\n"},
	} {
		h := harness.NewFake(nil)
		var out, errs strings.Builder
		code := c.a.Hook(h, "post-tool", "hook x", &out, &errs)
		told := ""
		if len(h.Answers) > 0 {
			a := h.Answers[0]
			told = strings.Join([]string{a.Context, a.Input, a.Notice, a.Reason, a.Remedy}, "|")
		}
		if told != c.told || code != c.code || !strings.Contains(out.String(), c.says) || !strings.HasSuffix(errs.String(), c.errs) && !strings.Contains(errs.String(), c.errs) {
			t.Errorf("%+v: told %q, exit %d, %q %q", c.a, told, code, out.String(), errs.String())
		}
	}
	if e := cli.Fail(errid.AppHook, "broke", "again").Event("post-tool"); e.Context != "" || !strings.HasPrefix(e.Notice, "se: critical: ") || !strings.HasSuffix(e.Notice, "broke; remedy: again") {
		t.Errorf("SE's own failure goes to the person: %+v", e)
	}
	var out, errs strings.Builder
	exit := cli.Result("")
	exit.Exit = 4
	if code := exit.Write("x", &out, &errs); code != 4 || out.Len()+errs.Len() > 0 {
		t.Errorf("a program with no word: %d %q %q", code, out.String(), errs.String())
	}
}

// A line that a person types in the chat has the words that they mean, and a line that SE writes for them reads back as the same words.
//
// serves: F33
func TestALineAndItsWords(t *testing.T) {
	for line, want := range map[string][]string{
		"": nil, "  a  b ": {"a", "b"}, `a "b c" 'd "e'`: {"a", "b c", `d "e`}, `a ""`: {"a", ""}, `no"te"s x`: {"notes", "x"}, `a "b c`: {"a", "b c"},
	} {
		if got := cli.Fields(line); !slices.Equal(got, want) {
			t.Errorf("%q: %q; want %q", line, got, want)
		}
	}
	words := []string{"a", "", "b c", "don't", "x"}
	if line := cli.Join(words); line != `a "" "b c" "don't" x` || !slices.Equal(cli.Fields(line), words) {
		t.Errorf("%q", line)
	}
}

// deafPort fails at the read of one value.
type deafPort struct {
	sio.HubPort
	to string
}

func (h deafPort) Port(string) (sio.HubPort, error) { return h, nil }
func (h deafPort) Close()                           {}
func (h deafPort) Read(name string, groups ...string) (sio.Value, error) {
	if name == h.to {
		return sio.Value{}, errors.New("no word of " + name)
	}
	return h.HubPort.Read(name, groups...)
}

// se status gives no count that it could not read: it is refused with the cause. A finding says where it is as far as SE knows.
//
// serves: F11
func TestStatusOfWhatItCannotRead(t *testing.T) {
	h := hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"C": 0, "S": "?", "E": 4}})
	h.GivenMessages("settings/effective", &msg.Settings{Key: "rule.b.level", Value: "error", Source: "session", By: "person", Session: "s-1"})
	h.GivenMessages("findings/checks", &msg.Finding{ID: "2", Rule: "b", Severity: "warning", Cause: "x", Expectation: "e", Remedy: "r", Link: "l", Path: "a.md"},
		&msg.Finding{ID: "1", Rule: "a", Severity: "error", Cause: "x", Expectation: "e", Remedy: "r", Link: "l", Path: "a.md", Line: 3})
	p, err := h.Hub().Port("shell")
	if err != nil {
		t.Fatal(err)
	}
	chat := func(to string) cli.Line {
		return cli.Line{Tools: tools(t), Hub: deafPort{p, to}, Caller: func() sio.Caller { return sio.Caller{Chat: "s-1"} }}
	}
	for _, to := range []string{"work/state", "settings/effective", "findings/*"} {
		if code, out, errs := run(chat(to), "status"); code != 2 || out != "" || !strings.Contains(errs, "no word of "+to) {
			t.Errorf("%s: %d %q %q", to, code, out, errs)
		}
	}
	_, out, _ := run(chat(""), "status", "E or S")
	if want := "S??  specification issues: trace errors, suspects, unneeded items; more: /se:cockpit (the trace)\n     not known: no part of SE gave this count\n" +
		"E02  open findings: errors; more: the findings below\n     a  a.md:3: x; remedy: r\n     b  a.md: x; remedy: r\n"; out != want {
		t.Errorf("%s\nwant\n%s", out, want)
	}
	l := chat("")
	l.Theirs = func() bool { return true }
	if _, out, _ := run(l, "status"); !strings.HasSuffix(out, "; se check --all gives advice: Q ? N ? S ? I ? W ? E ? C ?\n") {
		t.Errorf("a repository of somebody else: %q", out)
	}
	h = hubkit.New(t, "shell")
	h.GivenMessages("work/state", &msg.State{Kind: "status", Values: map[string]any{"foreign": "other", "N": 1}})
	if _, out, _ := run(cli.Line{Tools: tools(t), Hub: h.Hub()}, "status"); out != "no project here yet: tell the agent what you want to build, or se new <name>: Q ? N 1 S ? I ? W ? E ? C ?\n" {
		t.Errorf("no project: %q", out)
	}
}
