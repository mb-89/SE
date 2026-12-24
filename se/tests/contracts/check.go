package contracts

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/msg"
)

// The checks of the contracts that CUE and the resolver do not make (MSG2). CUE holds each example to its contract, and
// the resolver each port to its name (Load refuses both). Here: the stories against the names, the inputs of an example
// against the ports of its instance, and the acts that only a person may do.

// KnownPath is the list of the errors that stood in the contracts before the check read their source, one in a line. It
// only gets shorter: the command write takes out what is gone, and a new error is refused.
const KnownPath = "se/tests/contracts/known.txt"

// Known gives the errors of the list; a line that starts with # is a comment.
func Known(list []byte) (out []string) {
	for l := range strings.Lines(strings.ReplaceAll(string(list), "\r\n", "\n")) {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// ofTool says that the page of a line, such as "flow: open the file", is that of a tool of its own: its acts reach no name of SE.
func ofTool(at string) bool { return strings.HasPrefix(at, "flow: ") }

// Fault is what a check finds. A warning is told and stops nothing.
type Fault struct {
	Text    string
	Warning bool
}

// acts are the reserved acts of F64.a with their requests. The verdict on a gate is the bless of its issue (PS5.2).
func acts() [][2]string {
	return [][2]string{{"project setting", "cfg/set"}, {"guard override", "cfg/set"}, {"bless", "work/bless"},
		{"plan bless", "plan/bless"}}
}

// line is a line of a story: From with an order.
type line = From

// told is what the stories say of the names.
type told struct {
	needs    map[string]map[line]bool // name -> the lines that need an example or an error case
	mentions map[string]map[line]bool // name -> the bare commands in the prose, with no arguments
	stories  map[string]bool          // the names that a story reaches
	faults   []Fault
}

// commandIn is a command of SE in a text: se cfg get, /se:status, se -h.
var (
	commandIn = regexp.MustCompile(`(?:se\s+|/se:)(-h|[a-z][a-z-]*)(?:\s+([a-z][a-z-]*))?`)
	fences    = regexp.MustCompile("(?s)```(?:shell|session|cloud)\n(.*?)```")
	pages     = regexp.MustCompile("(?s)```page\n(.*?)```")
	quoted    = regexp.MustCompile("`([^`\n]*)`")
	word      = regexp.MustCompile(`[\w/.-]$`)
)

// commandsIn gives the one or two words of each command in the text.
func commandsIn(text string) (out [][2]string) {
	for at := 0; at < len(text); {
		m := commandIn.FindStringSubmatchIndex(text[at:])
		if m == nil {
			return out
		}
		if text[at+m[0]] == 's' && word.MatchString(text[:at+m[0]]) { // the end of another word: "use the"
			at += m[0] + 1
			continue
		}
		c := [2]string{text[at+m[2] : at+m[3]]}
		if m[4] >= 0 {
			c[1] = text[at+m[4] : at+m[5]]
		}
		out = append(out, c)
		at += m[1]
	}
	return out
}

// listen reads the commands and the page actions of the stories.
func listen(s Source) told {
	t := told{needs: map[string]map[line]bool{}, mentions: map[string]map[line]bool{}, stories: map[string]bool{}}
	commands, actions := map[string]string{}, map[string]string{}
	for _, kind := range []string{msg.KindValue, msg.KindRequest} { // where a value and a request list one action, the request has it
		for _, n := range s.names() {
			c := s.Contracts[n]
			if c.Kind != kind {
				continue
			}
			for _, x := range c.Commands {
				commands[x] = n
			}
			for _, a := range c.Actions {
				actions[a] = n
			}
		}
	}
	note := func(to map[string]map[line]bool, n string, l line) {
		if to[n] == nil {
			to[n] = map[line]bool{}
		}
		to[n][l], t.stories[n] = true, true
	}
	comment := func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "#") }
	for _, id := range slices.Sorted(maps.Keys(s.Stories)) {
		text := s.Stories[id]
		type said struct {
			text  string
			prose bool
		}
		var lines []said
		for _, m := range fences.FindAllStringSubmatch(text, -1) {
			for _, l := range strings.Split(strings.TrimSuffix(m[1], "\n"), "\n") {
				if !comment(l) {
					lines = append(lines, said{l, false})
				}
			}
		}
		for _, m := range quoted.FindAllStringSubmatchIndex(text, -1) {
			if !strings.HasSuffix(text[:m[0]], "no ") { // "There is no `se log`" names a command that does not exist
				lines = append(lines, said{text[m[2]:m[3]], true})
			}
		}
		for _, l := range lines {
			for _, c := range commandsIn(l.text) {
				name := c[0]
				if two := c[0] + " " + c[1]; commands[two] != "" {
					name = two
				}
				sub := func(k string) bool { return strings.HasPrefix(k, name+" ") }
				switch n := commands[name]; {
				case n != "":
					bare := regexp.MustCompile(`^(?:se\s+|/se:)` + regexp.QuoteMeta(name) + `(?:\s+<[^>]*>)?$`)
					if at := strings.TrimSpace(l.text); l.prose && bare.MatchString(at) {
						note(t.mentions, n, line{id, at})
					} else {
						note(t.needs, n, line{id, at})
					}
				case s.NotCommands[name] != "":
				case slices.ContainsFunc(slices.Collect(maps.Keys(commands)), sub): // the bare name of a command with subcommands
				default:
					t.faults = append(t.faults, Fault{Text: fmt.Sprintf("%s.md: the command %q reaches no name", id, name)})
				}
			}
		}
		for _, m := range pages.FindAllStringSubmatch(text, -1) {
			for _, l := range strings.Split(m[1], "\n") {
				at := strings.TrimSpace(l)
				if at == "" || comment(l) || ofTool(at) {
					continue
				}
				_, action, ok := strings.Cut(l, ": ")
				if !ok {
					action = l
				}
				best := ""
				for _, a := range slices.Sorted(maps.Keys(actions)) {
					if strings.Contains(action, a) && len(a) > len(best) {
						best = a
					}
				}
				if best == "" {
					t.faults = append(t.faults, Fault{Text: fmt.Sprintf("%s.md: the page action %q reaches no name", id, at)})
					continue
				}
				note(t.needs, actions[best], line{id, at})
			}
		}
	}
	for _, c := range slices.Sorted(maps.Keys(commands)) {
		if !t.stories[commands[c]] {
			t.faults = append(t.faults, Fault{fmt.Sprintf("the command %q (%s) is in no story", c, commands[c]), true})
		}
	}
	return t
}

// boundTo gives the names that the ports of the instance of the direction dir are bound to, a family with its members.
func boundTo(s Source, inst string, dir msg.Dir) map[string]bool {
	out := map[string]bool{}
	for _, p := range s.Wiring.Ports() {
		if x, _ := s.Wiring.Port(p); p.Instance != inst || x.Dir != dir {
			continue
		}
		for _, n := range s.Wiring.NamesOf(p) {
			out[n] = true
			if msg.IsFamily(n) {
				for _, m := range s.Wiring.Members(n) {
					out[m] = true
				}
			}
		}
	}
	return out
}

// thing gives the outside thing of an entry of io, and whether the module only reads it.
func thing(entry string) (string, bool) {
	t, how, _ := strings.Cut(entry, " ")
	return t, how == "read-only"
}

// Check gives the faults of the contracts, in one order.
func Check(s Source) []Fault {
	t := listen(s)
	out := t.faults
	add := func(format string, a ...any) { out = append(out, Fault{Text: fmt.Sprintf(format, a...)}) }

	used := map[string]bool{}
	for _, n := range s.names() {
		c := s.Contracts[n]
		if c.Kind == msg.KindValue {
			used[c.Type] = true
			if len(c.Default) == 0 || string(c.Default) == "null" {
				add("the value %s has no built-in value (default)", n)
			}
		} else {
			used[c.Asks], used[c.Answers] = true, true
		}
		if len(s.Wiring.Readers(n)) == 0 {
			out = append(out, Fault{n + ": no reader or caller", true})
		}
	}
	for _, x := range slices.Sorted(maps.Keys(used)) {
		if !slices.Contains(s.Types, x) {
			add("the type %s is not defined", x)
		}
	}
	for _, x := range s.Types {
		if !used[x] {
			add("the type %s is defined, and no name carries it", x)
		}
	}

	owners := map[string][]string{}
	for _, i := range slices.Sorted(maps.Keys(s.Instances)) {
		for _, e := range s.Instances[i].IO {
			x, reads := thing(e)
			readers, ok := s.Outside[x]
			switch {
			case !ok:
				add("%s: unknown outside thing %q", i, x)
			case reads && !slices.Contains(readers, i):
				add("%s reads %s, which does not name it as a reader", i, x)
			case !reads:
				owners[x] = append(owners[x], i)
			}
		}
	}
	for _, x := range slices.Sorted(maps.Keys(s.Outside)) {
		if len(owners[x]) != 1 {
			add("the outside thing %q has %d owning modules: %s", x, len(owners[x]), strings.Join(owners[x], ", "))
		}
	}

	for _, a := range acts() {
		if !s.Contracts[a[1]].Reserved {
			add("reserved act %s: %s is not marked reserved", a[0], a[1])
		}
	}
	for _, n := range s.names() {
		out = append(out, examples(s, n, t)...)
	}
	for _, c := range Relies(s) {
		add("%s", c.Unmet)
	}
	var once []Fault // a story can use a command that reaches no name several times
	for _, f := range out {
		if !slices.Contains(once, f) {
			once = append(once, f)
		}
	}
	return once
}

// Sort says which errors of a check are new: the known ones stood there before this check read the source (KnownPath).
// gone are the known ones that are not there any more: they leave the list, which only gets shorter.
func Sort(faults []Fault, known []string) (fresh, gone []string) {
	var texts []string
	for _, f := range faults {
		if f.Warning {
			continue
		}
		texts = append(texts, f.Text)
		if !slices.Contains(known, f.Text) {
			fresh = append(fresh, f.Text)
		}
	}
	for _, k := range known {
		if !slices.Contains(texts, k) {
			gone = append(gone, k)
		}
	}
	return fresh, gone
}

// examples checks the examples and the error cases of the name n.
func examples(s Source, n string, t told) (out []Fault) {
	add := func(format string, a ...any) { out = append(out, Fault{Text: fmt.Sprintf(format, a...)}) }
	c := s.Contracts[n]
	if len(c.Examples.Keys) == 0 {
		add("%s: no example", n)
		return out
	}
	lead, ok := s.Wiring.Lead(n)
	if !ok {
		return out // the resolver refuses a needed name with no lead
	}
	inst := lead.Instance
	in, call, answer, writes := boundTo(s, inst, msg.DirIn), boundTo(s, inst, msg.DirCall), boundTo(s, inst, msg.DirAnswer), boundTo(s, inst, msg.DirOut)
	touches := map[string]bool{}
	for _, e := range s.Instances[inst].IO {
		x, _ := thing(e)
		touches[x] = true
	}
	cited, seen := map[line]bool{}, map[string]bool{}
	one := func(what, k string, e Example) {
		at := fmt.Sprintf("%s %s %q", n, what, k)
		for _, g := range e.Given.Keys {
			if !in[g] {
				add("%s: given %s, but %s has no in port for it", at, g, inst)
			}
		}
		for _, x := range e.Calls {
			if !call[x.Name] {
				add("%s: calls %s, but %s has no call port for it", at, x.Name, inst)
			}
		}
		for _, x := range slices.Concat(e.Before, e.When) {
			if !answer[x.Name] {
				add("%s: the step %s is not answered by %s", at, x.Name, inst)
			}
		}
		for _, w := range e.Writes {
			if !writes[w] {
				add("%s: writes %s, but %s has no out port for it", at, w, inst)
			}
		}
		for _, o := range e.Outside.Keys {
			if !touches[o] {
				add("%s: the outside thing %s is not in the io of %s", at, o, inst)
			}
		}
		if e.From != nil {
			cited[*e.From] = true
			if !t.needs[n][*e.From] && !t.mentions[n][*e.From] {
				add("%s: from %q (%s) is no story line that reaches %s", at, e.From.Line, e.From.Story, n)
			}
		}
	}
	for _, k := range c.Examples.Keys {
		one("example", k, c.Examples.Vals[k])
		seen[inputs(c.Examples.Vals[k])] = true
	}
	for _, k := range c.Errors.Keys {
		e := c.Errors.Vals[k]
		one("error case", k, e)
		if !e.OutsideAssume && seen[inputs(e)] {
			add("%s error case %q: its ask meets assume, and its inputs equal an example", n, k)
		}
	}
	for _, l := range slices.SortedFunc(maps.Keys(t.needs[n]), func(a, b line) int { return strings.Compare(a.Story+a.Line, b.Story+b.Line) }) {
		if !cited[l] {
			add("%s: the story line %q (%s) has no example or error case", n, l.Line, l.Story)
		}
	}
	if !c.Reserved {
		return out
	}
	var sends []string // the proofs of the callers but the agent: a person gives them
	for _, p := range s.Wiring.Followers(n) {
		if p.Instance != "agent" {
			sends = append(sends, s.Instances[p.Instance].Proof...)
		}
	}
	if len(sends) == 0 {
		add("%s: a reserved act, but no caller other than the agent sends proof", n)
	}
	acting := 0
	for _, k := range c.Examples.Keys {
		e := c.Examples.Vals[k]
		if !e.Acts {
			continue
		}
		acting++
		var ask struct{ Proof string }
		_ = json.Unmarshal(e.Ask, &ask)
		if !slices.Contains(sends, ask.Proof) {
			add("%s example %q: no caller other than the agent sends the proof %q", n, k, ask.Proof)
		}
	}
	if acting == 0 {
		add("%s: a reserved act, but no example meets act", n)
	}
	return out
}

// inputs gives what goes into an example, in one form: two cases with the same inputs test the same.
func inputs(e Example) string {
	norm := func(raw json.RawMessage) any {
		var v any
		_ = json.Unmarshal(raw, &v)
		return v
	}
	calls := func(cs []Call) (out []any) {
		for _, c := range cs {
			out = append(out, norm(c.raw))
		}
		return out
	}
	given, outside := map[string]any{}, map[string]any{}
	for k, v := range e.Given.Vals {
		given[k] = norm(v)
	}
	for k, v := range e.Outside.Vals {
		outside[k] = norm(v)
	}
	b, _ := json.Marshal([]any{given, outside, calls(e.Before), calls(e.Calls), norm(e.Ask)})
	return string(b)
}
