package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/items/filter"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/tally"
)

// Line is the command line generated from the registry (RG1.2). Each tool that declares the place shell is the
// command `se <name>`, with -h. A command sends its request on the hub as the instance shell and prints the answer.
// The command line runs the tools without a request itself: status and the side tools (contracts.cue
// not_commands).
type Line struct {
	// Tools is the registry the commands come from.
	Tools *resolve.Registry
	// Caller gives who runs the command (C39): an agent's shell names its chat. nil: a person with no chat.
	Caller func() sio.Caller
	// Here gives the requests that this process answers itself, by name.
	Here map[string]Here
	// Own gives the commands that read their words themselves and answer in this process, by name (words in module.yaml).
	Own map[string]Own
	// Used hears the name of each command that another part answers, for the op log; Here and Own log their own. nil: nobody.
	Used func(name string)
	// Hub is the machine's hub. nil: this run has none.
	Hub sio.Hub
	// Clock times the progress reports of a hub call (RG1.5), and the age of Q in se status. nil: neither.
	Clock resolve.Timer
	// Stdin is the command's standard input; nil: none (RG1.6).
	Stdin io.Reader
	// Terminal says whether stdin is a person's terminal (sio.Programs.Terminal). nil: none is.
	Terminal func(io.Reader) bool
	// ReadFile reads the file of a word @<path> (RG1.7). nil: no file can be read.
	ReadFile func(path string) ([]byte, error)
	// Path gives the file of an input that names one (Input.Path). nil: as the word says.
	Path func(path string) string
	// Theirs says whether the call stands in a repository of somebody else (state.Theirs). nil: it does not.
	Theirs func() bool
	// Begun waits until the checks have looked at the project once since the hub started, and says whether they have; else why
	// is what to tell. It says false at once, with nothing to tell, where nobody checks. nil: nobody waits.
	Begun func() (begun bool, why string)
	// Side runs a side tool (TL1.1): the command tool <name> [words] runs the tool name with the words after it and
	// gives its exit code. An error that is sio.ErrNotImplemented is "not built yet". nil: this run has no launcher.
	Side func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)
}

// Here answers a request in the process of the caller: an act that needs the caller's folder, its chat or its terminal.
// The hub's answerers are shared by every session of the workspace, so they have none of the three. t.In is nil when no
// person is at a terminal, so an agent or a pipe never gives a person's yes.
type Here func(args map[string]any, t Term) Answer

// Own answers a command with its words as they are: no input is read, nothing is corrected.
type Own func(words []string, t Term) Answer

// instance is the shell's instance in the wiring.
const instance = ModuleName

// findingsName is the findings family the status reads: every writer present (CK3.4).
const findingsName = "findings/*"

// HelpWord says whether the word asks for help: a flag of the line itself, not of a manifest.
func HelpWord(w string) bool { return w == "-h" || w == "--help" }

// Run runs one command line: the words after se. It gives the exit code, and false when the first word names no
// shell command and no group of them, so that the caller may try another table. -h or --help alone gives the list.
func (l Line) Run(args []string, stdout, stderr io.Writer) (int, bool) {
	if len(args) == 0 || (len(args) == 1 && HelpWord(args[0])) {
		fmt.Fprint(stdout, l.Usage())
		return 0, true
	}
	name, ok := l.Find(args)
	if !ok {
		if no, was := goneRefusal(args); was {
			return refuse(stderr, no), true
		}
		group := l.group(args)
		if len(group) == 0 {
			return 0, false
		}
		prefix := strings.Join(args[:l.groupDepth(args)], " ")
		if slices.ContainsFunc(args, HelpWord) {
			fmt.Fprint(stdout, table("usage: se "+prefix+" <command>; se "+prefix+" <command> -h gives its usage", group))
			return 0, true
		}
		var names []string
		for _, t := range group {
			names = append(names, "se "+t.Name)
		}
		return refuse(stderr, msg.Refuse(errid.CliUsage, "se "+prefix+" needs a command",
			"one of "+strings.Join(names, ", "), "se "+prefix+" -h lists them")), true
	}
	t, _ := l.Tools.Get(name)
	if n := len(strings.Fields(name)); n > 1 && len(args) > n && len(t.Inputs) == 0 && !strings.HasPrefix(args[n], "-") {
		// a command that takes no words got some: they are the text of the shorter command, as in se note list the pumps
		if short, ok := l.Find(args[:n-1]); ok {
			if s, _ := l.Tools.Get(short); s.In(resolve.PlaceShell) && slices.ContainsFunc(s.Inputs, func(i resolve.Input) bool { return i.Positional }) {
				name, t = short, s
			}
		}
	}
	rest := args[len(strings.Fields(name)):]
	if !t.In(resolve.PlaceShell) {
		return refuse(stderr, elsewhere(t)), true
	}
	if slices.ContainsFunc(rest, HelpWord) {
		fmt.Fprint(stdout, Help(t))
		return 0, true
	}
	if strings.HasPrefix(t.Name, "tool ") { // a side tool takes its words as they are: no request, no hub (TL1.1 L2)
		l.used(t.Name)
		return l.side(t, rest, stdout, stderr), true
	}
	if own := l.Own[t.Name]; own != nil {
		return own(rest, Term{In: l.Stdin, Out: stdout, Err: stderr}).Write(strings.Join(args, " "), stdout, stderr), true
	}
	in, fixes, err := Input{Stdin: l.Stdin, ReadFile: l.ReadFile, Path: l.Path}.Parse(t, rest)
	if err != nil {
		return refuse(stderr, err), true
	}
	for _, f := range fixes { // the correction is reported, and the command goes on (C43 use 9, F33)
		fmt.Fprintln(stderr, f.Line())
	}
	if l.Here[t.Request] == nil {
		l.used(t.Name)
	}
	switch {
	case t.Name == "status":
		f, _ := in["filter"].(string)
		return l.status(f, stdout, stderr), true
	case l.Here[t.Request] != nil:
		term := Term{Out: stdout, Err: stderr}
		if l.Terminal != nil && l.Stdin != nil && l.Terminal(l.Stdin) {
			term.In = l.Stdin
		}
		return l.Here[t.Request](in, term).Write("se "+strings.Join(args, " "), stdout, stderr), true
	case t.Request == "":
		fmt.Fprint(stdout, Help(t))
		return notBuilt(stderr, t), true
	}
	if l.Hub == nil {
		return refuse(stderr, noHub(t.Name)), true
	}
	p, err := l.Hub.Port(instance)
	if err != nil {
		return refuse(stderr, err), true
	}
	proof, err := l.proof(t, in, stderr)
	if err != nil {
		return refuse(stderr, err), true
	}
	caller := l.caller()
	dropped := caller.Within && proof == ProofTyped
	if dropped { // a session started this shell: that a command was typed there is no proof of a person
		proof = ""
	}
	var ms []msg.Message
	err = resolve.Progress(l.Clock, func(d time.Duration) { // Q15: an operation over a second reports (RG1.5)
		fmt.Fprintf(stderr, "se: progress: %s, %d s\n", t.Name, int(d.Seconds()))
	}, func() (err error) {
		ms, err = p.Call(t.Request, &msg.Request{Kind: t.Request, Args: in, Actor: cmp.Or(caller.By, "person"),
			Proof: proof, Session: caller.Chat})
		return err
	})
	if err != nil {
		var r *msg.Refusal
		if dropped && errors.As(err, &r) {
			told := *r
			told.Remedy += caller.Below()
			err = &told
		}
		return refuse(stderr, err), true
	}
	if len(ms) == 0 { // a list with nothing in it
		fmt.Fprintln(stdout, "none")
	}
	for _, l := range Lines(ms) {
		switch {
		case l.Warning: // a warning is no result: standard error, exit unchanged (PS3.6 V3)
			fmt.Fprintln(stderr, "se: "+l.Text)
		case l.Refused:
			fmt.Fprintln(stderr, l.Text)
			return Refusal.exit(), true
		default:
			fmt.Fprintln(stdout, l.Text)
		}
	}
	return 0, true
}

// Said is one text of an answer: a result, the warning of a verdict that lets the act through, or a refusal.
type Said struct {
	Text             string
	Warning, Refused bool
}

// Lines gives the texts of the answer ms. The shell, the MCP tools and a typed command all show these.
func Lines(ms []msg.Message) (out []Said) {
	ms, more := Fold(ms)
	for _, m := range ms {
		if v, ok := m.(*msg.Verdict); ok && Warning(v) != "" { // the act went through: the text says why to take care (PS3.6 V2)
			out = append(out, Said{Text: Warning(v), Warning: true})
		} else if ok && !v.Allow {
			out = append(out, Said{Text: VerdictLine(v), Refused: true})
		} else if s := Show(m); s != "" {
			out = append(out, Said{Text: s})
		}
	}
	if more != "" {
		out = append(out, Said{Text: more})
	}
	return out
}

// Fold takes the levels of the rules that nobody set out of a list of settings that has other ones too: there is one for each rule, and
// they hide the rest. more says how many there are and how to see one; "" where nothing was taken out.
func Fold(ms []msg.Message) (left []msg.Message, more string) {
	first, n, others := "", 0, false
	for _, m := range ms {
		s, ok := m.(*msg.Settings)
		level := ok && strings.HasPrefix(s.Key, "rule.") && strings.HasSuffix(s.Key, ".level")
		others = others || !level
		if level && s.Source == api.FromDefault {
			first = cmp.Or(first, s.Key)
			n++
			continue
		}
		left = append(left, m)
	}
	if n < 2 || !others {
		return ms, ""
	}
	return left, fmt.Sprintf("and %d levels of rules that nobody set: cfg get %s shows one, cfg get 'rule.*' all, and se help <ID> says what a rule is about", n, first)
}

// caller gives who made the call; nobody where the line has no harness.
func (l Line) caller() (c sio.Caller) {
	if l.Caller != nil {
		c = l.Caller()
	}
	return c
}

func (l Line) used(name string) {
	if l.Used != nil {
		l.Used(name)
	}
}

// Warning gives the line of a verdict that allows with a cause, a sentinel rule at warn (PS3.1 R10):
// warning: <rule>: <reason>, without the rule where it has none. It gives "" for any other verdict. Every door
// that shows a warning uses it (PS3.6 V1).
func Warning(v *msg.Verdict) string {
	if v == nil || !v.Allow || v.Cause == "" {
		return ""
	}
	if v.Rule == "" {
		return "warning: " + v.Cause
	}
	return "warning: " + v.Rule + ": " + v.Cause
}

// Find gives the registered tool that the words start with: the longest run of words that names one, in any place.
func (l Line) Find(words []string) (string, bool) {
	for n := len(words); n > 0; n-- {
		name := strings.Join(words[:n], " ")
		if _, ok := l.Tools.Get(name); ok {
			return name, true
		}
	}
	return "", false
}

// Names gives the first words of the shell commands, sorted: the words the line takes.
func (l Line) Names() []string {
	var out []string
	for _, t := range l.Tools.In(resolve.PlaceShell) {
		if w := strings.Fields(t.Name)[0]; !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	return out
}

// groupDepth gives how many of the first words start the names of shell commands.
func (l Line) groupDepth(words []string) int {
	n := 0
	for n < len(words) && len(l.under(words[:n+1])) > 0 {
		n++
	}
	return n
}

// group gives the shell commands whose names start with the leading words of words, as many as match.
func (l Line) group(words []string) []resolve.Tool {
	n := l.groupDepth(words)
	if n == 0 {
		return nil
	}
	return l.under(words[:n])
}

func (l Line) under(prefix []string) []resolve.Tool {
	p := strings.Join(prefix, " ") + " "
	return slices.DeleteFunc(l.Tools.In(resolve.PlaceShell), func(t resolve.Tool) bool { return !strings.HasPrefix(t.Name+" ", p) || t.Name == strings.TrimSpace(p) })
}

// Usage is se -h: how to call se, and each shell command with its purpose.
func (l Line) Usage() string {
	return table("usage: se <command> [inputs]; se <command> -h gives its usage\ncommands:", l.Tools.In(resolve.PlaceShell))
}

// table gives a head line and one row per tool, its name and its purpose, in two columns.
func table(head string, ts []resolve.Tool) string {
	width := 0
	for _, t := range ts {
		width = max(width, len(t.Name))
	}
	var b strings.Builder
	b.WriteString(head + "\n")
	for _, t := range ts {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, t.Name, t.Purpose)
	}
	return b.String()
}

// Help is se <name> -h: the usage line, the purpose, the help, what the command does in the shell, the
// steps by hand that it replaces, and its inputs.
func Help(t resolve.Tool) string {
	var b strings.Builder
	b.WriteString("usage: se " + t.Name)
	for _, in := range t.Inputs {
		b.WriteString(" " + usageOf(in))
	}
	if t.Words != "" {
		b.WriteString(" " + t.Words)
	}
	b.WriteString("\n" + t.Purpose + "\n")
	if t.Help != "" {
		b.WriteString(t.Help + "\n")
	}
	if s := t.Places[resolve.PlaceShell]; s != "" {
		b.WriteString("in the shell: " + s + "\n")
	}
	if len(t.Replaces) > 0 {
		b.WriteString("so nobody has to: " + strings.Join(t.Replaces, "; ") + "\n")
	}
	width := 0
	for _, in := range t.Inputs {
		width = max(width, len(label(in)))
	}
	if len(t.Inputs) > 0 {
		b.WriteString("inputs:\n")
	}
	for _, in := range t.Inputs {
		text := in.Help
		if len(in.Values) > 0 {
			text += " (" + strings.Join(in.Values, ", ")
			if in.Default != nil {
				text += fmt.Sprintf("; default %v", in.Default)
			}
			text += ")"
		}
		fmt.Fprintf(&b, "  %-*s  %s\n", width, label(in), text)
	}
	b.WriteString("  " + fmt.Sprintf("%-*s", width, "-h, --help") + "  this help\n")
	if slices.ContainsFunc(t.Inputs, takesText) { // DEC-U28: long text never needs shell quotes (RG1.7)
		b.WriteString("a text input takes @<file> for a file's text, or - (stdin); @@ starts a text with @\n")
	}
	return b.String()
}

// label gives an input as its help lists it.
func label(in resolve.Input) string {
	if in.Positional {
		return "<" + in.Name + ">"
	}
	if in.Type == "bool" {
		return "--" + in.Name
	}
	return "--" + in.Name + " <" + in.Type + ">"
}

// usageOf gives an input as the usage line shows it: optional ones in brackets; an input with values as its
// choices.
func usageOf(in resolve.Input) string {
	s := label(in)
	if len(in.Values) > 0 && !in.Positional {
		var flags []string
		for _, v := range in.Values {
			flags = append(flags, "--"+v)
		}
		s = strings.Join(flags, " | ")
	}
	if in.Required {
		return s
	}
	return "[" + s + "]"
}

// ParseCorrected reads the words after a command's name into the args of its request (RG1 D2), by the tool's inputs: a flag
// --<input> takes the next word, a bool flag none; --<value> sets the input that has the value among its values;
// the positional inputs take the words in order, and the last text positional takes the rest, joined by spaces. A
// - of an input's name is _ in the args; a declared default fills an input not given. Bad input is a refusal.
//
// It also gives the corrections it made (RG1.4, F33): a flag name or a value of an input with values that has one
// certain reading (resolve.Readings) is read as it; two readings are refused, naming both.
func ParseCorrected(t resolve.Tool, words []string) (map[string]any, []resolve.Correction, error) {
	return parse(t, words, nil)
}

// parse is the generated parser. src reads the words @<path> and - of a text input (RG1.7); nil reads none.
func parse(t resolve.Tool, words []string, src *Input) (map[string]any, []resolve.Correction, error) {
	args := map[string]any{}
	var fixes []resolve.Correction
	var pos []resolve.Input
	for _, in := range t.Inputs {
		if in.Positional {
			pos = append(pos, in)
		}
	}
	usage := "the inputs of se " + t.Name + ": " + strings.TrimPrefix(strings.SplitN(Help(t), "\n", 2)[0], "usage: ")
	bad := func(cause string) error {
		return msg.Refuse(errid.CliUsage, cause, usage, "se "+t.Name+" -h gives the inputs")
	}
	var loose []string
	last := "" // the flag after which each positional input has its word already: more words were meant for the flag
	for i := 0; i < len(words); i++ {
		w := words[i]
		if !strings.HasPrefix(w, "--") || len(w) == 2 {
			if last != "" {
				return nil, nil, bad(last + ` takes one word, and "` + w + `" comes after it; put a text of several words in quotes`)
			}
			loose = append(loose, w)
			continue
		}
		switch found := resolve.Readings(w, flags(t)); {
		case len(found) > 1:
			return nil, nil, bad(w + " " + resolve.Ambiguous(found) + "; write it in full")
		case len(found) == 1 && found[0] != w:
			fixes = append(fixes, resolve.Correction{From: w, To: found[0]})
			w = found[0]
		}
		flag := strings.TrimPrefix(w, "--")
		at := slices.IndexFunc(t.Inputs, func(in resolve.Input) bool { return in.Name == flag && !in.Positional })
		if at < 0 {
			at = slices.IndexFunc(t.Inputs, func(in resolve.Input) bool { return slices.Contains(in.Values, flag) })
			if at < 0 {
				return nil, nil, bad("se " + t.Name + " has no input " + w)
			}
			args[Key(t.Inputs[at])] = flag
			continue
		}
		in := t.Inputs[at]
		if in.Type == "bool" {
			args[Key(in)] = true
			continue
		}
		if i+1 >= len(words) {
			return nil, nil, bad(w + " needs a value")
		}
		i++
		word := words[i]
		if takesText(in) {
			txt, err := src.text(w, word)
			if err != nil {
				return nil, nil, err
			}
			word = txt
			if len(loose) >= len(pos) {
				last = w
			}
		}
		v, fix, err := Corrected(in, w, word)
		if err != nil {
			return nil, nil, bad(w + " " + err.Error())
		}
		fixes = append(fixes, fix...)
		args[Key(in)] = v
	}
	for i, in := range pos {
		if len(loose) == 0 {
			break
		}
		word := loose[0]
		loose = loose[1:]
		if takesText(in) && (len(loose) == 0 || i < len(pos)-1) { // the whole value: one word (F1)
			txt, err := src.text("<"+in.Name+">", word)
			if err != nil {
				return nil, nil, err
			}
			word = txt
		} else if i == len(pos)-1 && in.Type == "text" {
			word = strings.Join(append([]string{word}, loose...), " ")
			loose = nil
		}
		v, fix, err := Corrected(in, "<"+in.Name+">", word)
		if err != nil {
			return nil, nil, bad("<" + in.Name + "> " + err.Error())
		}
		fixes = append(fixes, fix...)
		args[Key(in)] = v
	}
	if len(loose) > 0 {
		return nil, nil, bad("se " + t.Name + " does not take " + strings.Join(loose, " "))
	}
	for _, in := range t.Inputs {
		_, given := args[Key(in)]
		switch {
		case !given && in.Default != nil:
			args[Key(in)] = in.Default
		case !given && in.Required:
			return nil, nil, bad("se " + t.Name + " needs <" + in.Name + ">")
		case given && in.Path && src != nil && src.Path != nil:
			args[Key(in)] = src.Path(args[Key(in)].(string))
		}
	}
	return args, fixes, nil
}

// flags gives the flags a command takes: --<input> of each flag input, and --<value> of each value of an input
// with values (RG1.2 L4).
func flags(t resolve.Tool) []string {
	var out []string
	for _, in := range t.Inputs {
		if !in.Positional {
			out = append(out, "--"+in.Name)
		}
		for _, v := range in.Values {
			out = append(out, "--"+v)
		}
	}
	return out
}

// Corrected reads a word as the input's value, and first corrects it to one of the input's values (RG1.4): one
// certain reading is taken, two or more are refused, none leaves the word to value.
func Corrected(in resolve.Input, label, word string) (any, []resolve.Correction, error) {
	var fixes []resolve.Correction
	if len(in.Values) > 0 {
		switch found := resolve.Readings(word, in.Values); {
		case len(found) > 1:
			return nil, nil, fmt.Errorf("%q %s; write it in full", word, resolve.Ambiguous(found))
		case len(found) == 1 && found[0] != word:
			fixes = append(fixes, resolve.Correction{Input: label, From: word, To: found[0]})
			word = found[0]
		}
	}
	v, err := value(in, word)
	return v, fixes, err
}

// Key gives the args key of an input: its name with _ for -.
func Key(in resolve.Input) string { return strings.ReplaceAll(in.Name, "-", "_") }

// value reads a word as the input's type and checks it against the input's values.
func value(in resolve.Input, word string) (any, error) {
	if len(in.Values) > 0 && !slices.Contains(in.Values, word) {
		return nil, fmt.Errorf("takes one of %s, not %q", strings.Join(in.Values, ", "), word)
	}
	switch in.Type {
	case "int":
		n, err := strconv.Atoi(word)
		if err != nil {
			return nil, fmt.Errorf("takes a whole number, not %q", word)
		}
		return n, nil
	case "number":
		n, err := strconv.ParseFloat(word, 64)
		if err != nil {
			return nil, fmt.Errorf("takes a number, not %q", word)
		}
		return n, nil
	case "bool":
		b, err := strconv.ParseBool(word)
		if err != nil {
			return nil, fmt.Errorf("takes true or false, not %q", word)
		}
		return b, nil
	}
	return word, nil
}

// elsewhere is the refusal of a tool that does not declare the shell: it names the places it declares.
func elsewhere(t resolve.Tool) *msg.Refusal {
	var where []string
	if t.In(resolve.PlaceSession) {
		where = append(where, "type /se:"+t.Name+" in a session")
	}
	if t.In(resolve.PlaceTool) {
		where = append(where, "the agent calls it as the tool "+t.AgentName())
	}
	return msg.Refuse(errid.CliPlace, t.Name+" is not a shell command",
		"a command runs only in the places its manifest declares",
		strings.Join(where, "; or "))
}

// notBuilt writes the refusal of a command whose element is not built yet, and gives exit 3 (C43 use 6).
func notBuilt(stderr io.Writer, t resolve.Tool) int {
	fmt.Fprintln(stderr, NotBuiltLine(t))
	return NotBuilt.exit()
}

// side runs the side tool of the command t with the words after the command, and gives its exit code. A tool with
// no source, and a run with no launcher, print the help, then "not built yet", exit 3 (L7 of RG1.2, TL1.1 L8).
func (l Line) side(t resolve.Tool, rest []string, stdout, stderr io.Writer) int {
	words := strings.Fields(t.Name)[1:]
	code, err := 0, error(msg.Refuse(errid.ToolsNotBuilt, "not built yet: this run of se has no launcher of side tools",
		"the command line builds and runs the side tool from tools/"+words[0]+"/ of SE's copy (TL1.1)",
		"run the command from the se program"))
	if l.Side != nil {
		code, err = l.Side(words[0], append(slices.Clone(words[1:]), rest...), l.Stdin, stdout, stderr)
	}
	if err != nil && (l.Side == nil || errors.Is(err, sio.ErrNotImplemented)) {
		var r *msg.Refusal
		if !errors.As(err, &r) {
			r = msg.Refuse(errid.ToolsNotBuilt, "not built yet: "+err.Error(), "the command line runs the side tool",
				"se -h lists the commands")
		}
		fmt.Fprint(stdout, Help(t))
		fmt.Fprintln(stderr, "se: not implemented: "+t.Name+": "+msg.Line(errid.Text(r.ID), r.Cause, r.Expectation, r.Remedy))
		return NotBuilt.exit()
	}
	if err != nil {
		return refuse(stderr, err)
	}
	return code
}

// NotBuiltLine is the line of a tool whose element is not built yet: se: not implemented: <name>: <cause>;
// expected: ...; remedy: .... The command line and the MCP tools (RG1.3) give it alike.
func NotBuiltLine(t resolve.Tool) string {
	r := msg.Refuse(errid.CliNotBuilt, "not built yet: no element of this build answers "+t.Request,
		"the element "+t.Element+" answers "+t.Request,
		"use the old way until the package that builds the element "+t.Element+" is in")
	return "se: not implemented: " + t.Name + ": " + msg.Line(errid.Text(r.ID), r.Cause, r.Expectation, r.Remedy)
}

func noHub(name string) *msg.Refusal {
	return msg.Refuse(errid.HubNone, "no hub in this run", "se "+name+" reads the hub of the machine",
		"run se "+name+" from the se binary, which starts the hub")
}

// VerdictLine gives a verdict that refuses as the refusal line. Its ID is that of its rule, which se help explains.
func VerdictLine(v *msg.Verdict) string {
	id := errid.ProcessRefused.String()
	if v.Rule != "" {
		id = register.RuleID(v.Rule)
	}
	return "se: refused: " + msg.Line(id, v.Cause, v.Expectation, v.Remedy)
}

// refuse writes a refusal in the answer form (C43, Q5) and gives exit 2.
func refuse(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, RefusedLine(err))
	return Refusal.exit()
}

// RefusedLine gives an error as the refusal line (resolve.RefusedLine).
func RefusedLine(err error) string { return resolve.RefusedLine(err) }

// status is se status: the value work/state as one line (DEC-U17). A default that no writer provides shows ? and
// says so. With a filter (DEC-U5), it lists the counts the filter selects instead (AB5.2).
func (l Line) status(f string, stdout, stderr io.Writer) int {
	if l.Hub == nil {
		return refuse(stderr, noHub("status"))
	}
	var sel *filter.Node
	if strings.TrimSpace(f) != "" {
		var err error
		if sel, err = filter.BoxWith(f, shortKind); err == nil {
			err = filter.Check(sel)
		}
		if err != nil {
			return refuse(stderr, badFilter(f, err))
		}
	}
	p, err := l.Hub.Port(instance)
	if err != nil {
		return refuse(stderr, err)
	}
	v, s, err := l.workState(p, stderr)
	if err != nil {
		return refuse(stderr, err)
	}
	if err := tally.Critical(p, s); err != nil {
		return refuse(stderr, err)
	}
	if err := l.inChat(p, s); err != nil {
		return refuse(stderr, err)
	}
	age := ""
	if l.Clock != nil {
		age, _ = tally.QueueAge(s, l.Clock.Now())
	}
	if n, err := l.guardsOff(p); err != nil {
		return refuse(stderr, err)
	} else if n > 0 {
		what := map[bool]string{true: " rule", false: " rules"}[n == 1] + " off for this chat"
		age = strings.TrimPrefix(age+"; the sentinel has "+strconv.Itoa(n)+what, "; ")
	}
	if sel == nil {
		fmt.Fprintln(stdout, summary(s, age, l.Theirs != nil && l.Theirs()))
	} else {
		fs, err := l.readFindings(p)
		if err != nil {
			return refuse(stderr, err)
		}
		fmt.Fprint(stdout, counts(s, fs, sel, f, age))
	}
	if !v.Provided {
		fmt.Fprintln(stderr, "se: warning: "+v.Need("").Error()+", so ? marks what is unknown; remedy: se next writes it")
	}
	return 0
}

// The time that se status gives the counts of the checks to come into work/state, and the pause between two looks.
const (
	countsMost  = time.Second
	countsPause = 20 * time.Millisecond
)

// workState reads work/state. After a start of the hub the checks look at the project first, so the counts that come from
// them are not known for a moment: it waits for them, and shows ? only for what nobody can say.
func (l Line) workState(p sio.HubPort, stderr io.Writer) (sio.Value, *msg.State, error) {
	read := func() (sio.Value, *msg.State, error) {
		s := &msg.State{Values: map[string]any{}}
		v, err := p.Read(tally.Name)
		for _, m := range v.Messages {
			if st, ok := m.(*msg.State); ok {
				s = st
			}
		}
		return v, s, err
	}
	v, s, err := read()
	// With no value the part that writes it does not run, and the hub has waited for it: the checks would not answer either.
	if err != nil || !v.Provided || l.Clock == nil || l.Begun == nil || s.Values["foreign"] != nil || !toCome(s) || l.Theirs != nil && l.Theirs() {
		return v, s, err
	}
	begun, why := false, ""
	_ = resolve.Progress(l.Clock, func(time.Duration) {
		fmt.Fprintln(stderr, "se: progress: SE has just started and checks the project first")
	}, func() error { begun, why = l.Begun(); return nil })
	if !begun {
		if why != "" {
			fmt.Fprintln(stderr, "se: warning: ? marks what is not known: "+why)
		}
		return v, s, err
	}
	for until := l.Clock.Now().Add(countsMost); err == nil && toCome(s) && l.Clock.Now().Before(until); {
		if v, s, err = read(); err == nil && toCome(s) {
			<-l.Clock.After(countsPause)
		}
	}
	return v, s, err
}

// toCome says whether a count of s that comes from the checks is not known.
func toCome(s *msg.State) bool {
	return slices.ContainsFunc([]string{"S", "I", "W", "E", "C"}, func(k string) bool { return at(s, k) == "?" })
}

// summary is the line of se status: where the work is, the seven counts, and what they lack: the age of Q ("": not
// known), and why the findings are not whole.
func summary(s *msg.State, age string, theirs bool) string {
	if theirs { // SE counts nothing there, also while the state is still that of the SE project it was
		s, age = &msg.State{Values: map[string]any{}}, ""
	}
	var cs []string
	for _, k := range kinds() {
		cs = append(cs, k.letter+" "+at(s, k.letter))
	}
	out := strings.Join(cs, " ")
	var where []string
	for _, k := range []string{"project", "step"} { // no iteration: SE names versions (WQ1.8)
		if x, ok := s.Values[k]; ok {
			where = append(where, strings.TrimSpace(map[string]string{"project": "", "step": "step "}[k]+fmt.Sprint(x)))
		}
	}
	if theirs { // also while the state is still that of the SE project it was
		return msg.NoMarker + "; se check --all gives advice: " + out
	}
	if _, ok := s.Values["foreign"]; ok {
		return "no project here yet: tell the agent what you want to build, or se new <name>: " + out
	}
	if len(where) > 0 {
		out = strings.Join(where, ", ") + ": " + out
	}
	var lacks []string
	if age != "" {
		lacks = append(lacks, age)
	}
	if x, ok := s.Values["part"]; ok {
		lacks = append(lacks, fmt.Sprint(x))
	}
	if len(lacks) > 0 {
		out += " (" + strings.Join(lacks, "; ") + ")"
	}
	return out
}

// at gives a value of work/state as text; a value no writer gave is ?.
func at(s *msg.State, k string) string {
	if x, ok := s.Values[k]; ok {
		return fmt.Sprint(x)
	}
	return "?"
}

// kind is one count of the status summary: its letter, what it counts, and where the person looks for more. The
// words are the band's words (DEC-U61); every place is a slash command.
type kind struct{ letter, what, more string }

func kinds() []kind {
	return []kind{
		{"Q", "items wait for you", "/se:cockpit (the queue)"},
		{"N", "open notes", "se retro (the next retro reads them)"},
		{"S", "specification issues: trace errors, suspects, unneeded items", "/se:cockpit (the trace)"},
		{"I", "open findings: info", ""},
		{"W", "open findings: warnings", ""},
		{"E", "open findings: errors", ""},
		{"C", "open findings: critical", ""},
	}
}

// countRow is one count as a record of the filter: kind: <letter>, count: <n> (a number, or null when not
// known), and its letter and words as se.text.
type countRow struct {
	k kind
	n string
}

func (r countRow) Property(name string) (any, bool) {
	switch name {
	case "kind":
		return r.k.letter, true
	case "count":
		if x, err := strconv.Atoi(r.n); err == nil {
			return x, true
		}
		return nil, true
	}
	return nil, false
}
func (r countRow) File(string) (any, bool) { return nil, false }
func (r countRow) Resolve(string) string   { return "" }
func (r countRow) LinksOf(string) []string { return nil }
func (r countRow) SE(name string) (any, bool) {
	if name == "text" {
		return strings.ToLower(r.k.letter + " " + r.k.what), true
	}
	return nil, false
}

// shortKind reads one letter of the seven, in either case, as kind: <letter> (AB5.2).
func shortKind(w string) (string, string, bool) {
	u := strings.ToUpper(w)
	if len(u) == 1 && strings.Contains("QNSIWEC", u) {
		return "kind", u, true
	}
	return "", "", false
}

// counts lists the counts the filter selects, one line each: the band's cell (letter and two digits, ?? not known),
// what it counts, and where to look. Under I, W, E and C come their findings, one line each: the rule, the place, the
// cause and the remedy (CK3.4). The items of Q, N and S are at the place that the line names.
func counts(s *msg.State, fs map[string][]msg.Finding, sel *filter.Node, f, age string) string {
	var b strings.Builder
	run := filter.NewRunner(sel)
	for _, k := range kinds() {
		n := at(s, k.letter)
		if ok, _ := run.Match(countRow{k, n}); !ok {
			continue
		}
		cell := "??"
		if x, err := strconv.Atoi(n); err == nil {
			cell = fmt.Sprintf("%02d", x)
		}
		more := k.more
		if more == "" {
			more = "the findings below"
		}
		fmt.Fprintf(&b, "%s%s  %s; more: %s\n", k.letter, cell, k.what, more)
		if k.more == "" { // a finding count: its items are in the findings family
			list := fs[k.letter]
			switch {
			case len(list) == 0 && cell == "??":
				b.WriteString("     not known: no check of the whole tree ran; se check --all runs it\n")
			case len(list) == 0:
				b.WriteString("     no findings\n")
			}
			for _, x := range list {
				fmt.Fprintf(&b, "     %s  %s: %s; remedy: %s\n", x.Rule, place(x), msg.First(x.Cause), msg.First(x.Remedy))
			}
			continue
		}
		switch {
		case k.letter == "Q" && cell == "??":
			b.WriteString("     not known: " + noQueue(s) + "\n")
		case k.letter == "Q" && age != "":
			b.WriteString("     " + age + ": se-flow read the cards then\n")
		case cell == "??":
			b.WriteString("     not known: no part of SE gave this count\n")
		}
	}
	if b.Len() == 0 {
		return "no count matches the filter " + f + "\n"
	}
	return b.String()
}

// noQueue says why Q is not known, and what helps.
func noQueue(s *msg.State) string {
	if _, ok := s.Values["foreign"]; ok {
		return "this is a foreign project: SE counts no queue there"
	}
	return "SE found no saved queue of se-flow for the GitHub origin of this project; run se-flow's command waiting; if that does not help, update se-flow and SE"
}

// letter gives the count letter of a finding severity (DEC-U17).
func letter(severity string) string {
	return map[string]string{"info": "I", "warning": "W", "error": "E", "critical": "C"}[severity]
}

// readFindings reads the findings family (findings/*, every writer) and sorts the findings by letter, then by ID.
func (l Line) readFindings(p sio.HubPort) (map[string][]msg.Finding, error) {
	v, err := p.Read(findingsName)
	if err != nil {
		return nil, err
	}
	own, err := l.chatLevels(p)
	if err != nil {
		return nil, err
	}
	out := map[string][]msg.Finding{}
	for _, m := range v.Messages {
		if x, ok := m.(*msg.Finding); ok {
			f := *x
			if f.Severity = cmp.Or(own[api.LevelKey(f.Rule)], f.Severity); f.Severity != "off" {
				out[letter(f.Severity)] = append(out[letter(f.Severity)], f)
			}
		}
	}
	for _, l := range out {
		slices.SortFunc(l, func(a, b msg.Finding) int { return strings.Compare(a.ID, b.ID) })
	}
	return out, nil
}

// chatLevels gives the levels that the chat which asks has of its own (F11).
func (l Line) chatLevels(p sio.HubPort) (map[string]string, error) {
	if l.Caller == nil || l.Caller().Chat == "" {
		return nil, nil
	}
	v, err := p.Read("settings/effective")
	return api.ChatLevels(v, l.Caller().Chat), err
}

// guardsOff counts the rules that the person switched off for the chat which asks.
func (l Line) guardsOff(p sio.HubPort) (n int, err error) {
	if l.Caller == nil || l.Caller().Chat == "" {
		return 0, nil
	}
	blocks := map[string]bool{} // the rules that refuse by their default
	for _, e := range register.Rules() {
		blocks[api.LevelKey(e.ID.String())] = e.Level == "block"
	}
	v, err := p.Read("settings/effective")
	for _, m := range v.Messages {
		if s, ok := m.(*msg.Settings); ok && s.Session == l.Caller().Chat && blocks[s.Key] && s.Value == "off" {
			n++
		}
	}
	return n, err
}

// inChat puts the counts of the findings into s at the levels of the chat that asks: work/state has those of the project, for each
// chat reads it. It reads the findings only for a chat with levels of its own.
func (l Line) inChat(p sio.HubPort, s *msg.State) error {
	own, err := l.chatLevels(p)
	if err != nil || len(own) == 0 {
		return err
	}
	fs, err := l.readFindings(p)
	if err != nil {
		return err
	}
	s.Values = maps.Clone(s.Values)
	for _, k := range []string{"I", "W", "E", "C"} {
		if n := len(fs[k]); s.Values[k] != "?" || n > 0 {
			s.Values[k] = n
		}
	}
	return nil
}

// place gives where a finding is: its file and line, else the writer it came from, else "this machine".
func place(x msg.Finding) string {
	switch {
	case x.Path != "" && x.Line > 0:
		return fmt.Sprintf("%s:%d", x.Path, x.Line)
	case x.Path != "":
		return x.Path
	case x.Source != "":
		return x.Source
	}
	return "this machine"
}

// badFilter is the refusal of a filter that cannot be read.
func badFilter(f string, err error) *msg.Refusal {
	r := msg.Refuse(errid.ItemsFilter, "the filter "+f+" cannot be read: "+err.Error(),
		"a filter in SE's filter language (DEC-U5, IF4.e): the short form (words, name: value, and, or, "+
			"not, brackets, * and /patterns/) or a Bases statement",
		"close every quote, bracket and /pattern/; for one count, give its letter, for example se status S")
	var fe *filter.Error
	if errors.As(err, &fe) {
		r.Cause = "the filter " + f + " cannot be read: " + strings.SplitN(fe.Error(), ";", 2)[0]
		r.Remedy = fe.Remedy + "; for one count, give its letter, for example se status S"
	}
	return r
}

// Show gives one message of an answer as the shell prints it.
func Show(m msg.Message) string {
	switch a := m.(type) {
	case *msg.Answer:
		lines := []string{}
		if a.Text != "" {
			lines = append(lines, a.Text)
		}
		lines = append(lines, a.Lines...)
		if a.Link != "" {
			lines = append(lines, a.Link)
		}
		if len(a.Choices) > 0 {
			lines = append(lines, "choices: "+strings.Join(a.Choices, ", "))
		}
		return strings.Join(lines, "\n")
	case *msg.Settings:
		s := fmt.Sprintf("%s = %v (%s", a.Key, a.Value, a.Source)
		if a.By != "" && a.By != a.Source { // a source as the setter: SE does not know who wrote the file
			s += ", " + a.By
		}
		if a.Why != "" {
			s += ": " + a.Why
		}
		return s + ")"
	case *msg.Note:
		return a.ID + ": " + cmp.Or(strings.Join(strings.Fields(a.Text), " "), "its text is not on this machine")
	case *msg.Verdict: // a refusal and a warning have lines of their own; an allowed act says what it did
		if a.Allow {
			return cmp.Or(a.Reason, "done")
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
}
