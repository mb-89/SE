package resolve_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"se/internal/testkit/hubkit"
	"slices"
	"sort"
	"strings"
	"testing"

	"se/internal/resolve"
)

// The tests of MF1.2: each command and parameter of the stories is in one manifest. The stories are read as
// the generator of the cases reads them (se/tests/cases/casegen): the "## Usage" section of each stories/story-*.md that is not backlogged, and in it
// the fenced blocks. A `shell` block line `se ...` and a `session` block line `/se:...` are commands of SE.

const storiesDir = "../../../stories/"

// storyLine is one line of a usage block that calls SE.
type storyLine struct {
	story, place string // place: shell or session
	words        []string
}

func (l storyLine) String() string {
	return l.story + ": " + l.place + ": " + strings.Join(l.words, " ")
}

var fence = regexp.MustCompile("(?s)```(\\w*)\n(.*?)```")

// removed names the story commands that SE does not offer; the stories are not this package's to change. Remove an
// entry once the story follows (UN1 Open), or once the command works.
var removed = map[string]string{"se tool undo": "DEC-U83",
	"se benchmark": "cli.Gone says what to do in its place", "/se:benchmark": "cli.Gone says what to do in its place"}

// isRemoved says whether the line calls a removed command.
func isRemoved(line string) bool {
	for cmd := range removed {
		if line == cmd || strings.HasPrefix(line, cmd+" ") {
			return true
		}
	}
	return false
}

// storyLines gives the lines of the stories that call se, and the lines that call se/RUNME.
func storyLines(t *testing.T) (se, runme []storyLine) {
	t.Helper()
	files, err := filepath.Glob(storiesDir + "story-*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no stories in %s: %v", storiesDir, err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		story := strings.TrimSuffix(filepath.Base(f), ".md")
		if strings.HasPrefix(text, "---") {
			if parts := strings.SplitN(text, "\n---", 2); regexp.MustCompile(`(?m)^backlogged:`).MatchString(parts[0]) {
				continue
			}
		}
		_, usage, ok := strings.Cut(text, "\n## Usage")
		if !ok {
			continue
		}
		usage, _, _ = strings.Cut(usage, "\n## ")
		for _, m := range fence.FindAllStringSubmatch(usage, -1) {
			for _, line := range strings.Split(m[2], "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				words := split(line)
				if isRemoved(strings.Join(words, " ")) {
					continue
				}
				switch {
				case m[1] == "shell" && len(words) > 0 && words[0] == "se/RUNME":
					runme = append(runme, storyLine{story, "shell", words[1:]})
				case m[1] == "shell" && len(words) > 0 && words[0] == "se":
					se = append(se, storyLine{story, "shell", words[1:]})
				case m[1] == "session" && strings.HasPrefix(line, "/se:"):
					se = append(se, storyLine{story, "session", split(strings.TrimPrefix(line, "/se:"))})
				}
			}
		}
	}
	if len(se) == 0 {
		t.Fatal("the stories have no line that calls se")
	}
	return se, runme
}

// split splits a command line into words; double quotes hold a word with spaces.
func split(line string) []string {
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

// declared maps each command name to the manifests that declare it, with the command.
type declared map[string][]struct {
	element string
	cmd     resolve.Command
}

func builtinManifests(t *testing.T) ([]*resolve.Manifest, declared) {
	t.Helper()
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatalf("the built-in manifests do not load: %v", err)
	}
	d := declared{}
	for _, m := range ms {
		for _, c := range m.Commands {
			d[c.Name] = append(d[c.Name], struct {
				element string
				cmd     resolve.Command
			}{m.Element, c})
		}
	}
	return ms, d
}

// command finds the longest declared command that starts the words, and gives the rest of the words.
func (d declared) command(words []string) (string, []string) {
	for n := len(words); n > 0; n-- {
		name := strings.Join(words[:n], " ")
		if _, ok := d[name]; ok {
			return name, words[n:]
		}
	}
	return "", words
}

// S1: every se command of the stories is declared once, in the place the story uses, with each flag as an input.
// serves: IF4.b, Q20
func TestStoryCommandsAreInOneManifest(t *testing.T) {
	lines, runme := storyLines(t)
	_, d := builtinManifests(t)
	for _, l := range lines {
		if slices.Equal(l.words, []string{"-h"}) {
			continue // the command line's own help: it lists the commands (contracts.cue: registry/manifests)
		}
		name, rest := d.command(l.words)
		if name == "" {
			t.Errorf("%s: no manifest declares this command", l)
			continue
		}
		if n := len(d[name]); n != 1 {
			t.Errorf("%s: %d manifests declare %q, want 1", l, n, name)
			continue
		}
		c := d[name][0].cmd
		if _, ok := c.Places[l.place]; !ok {
			t.Errorf("%s: the command %q (%s) declares no place %s", l, name, d[name][0].element, l.place)
		}
		for _, w := range rest {
			flag, ok := strings.CutPrefix(w, "--")
			if !ok {
				continue
			}
			// A flag is an input, or a value of an input with values (RG1.2 L4: --project sets scope).
			if !slices.ContainsFunc(c.Inputs, func(in resolve.Input) bool {
				return in.Name == flag && !in.Positional || slices.Contains(in.Values, flag)
			}) {
				t.Errorf("%s: the command %q has no flag --%s", l, name, flag)
			}
		}
	}
	// se/RUNME runs before the se binary exists; its commands are not in a manifest (MF1.2 D7). Only setup is known.
	for _, l := range runme {
		if len(l.words) == 0 || l.words[0] != "setup" {
			t.Errorf("%s: se/RUNME has no command %q; only setup is known outside the manifests", l, strings.Join(l.words, " "))
		}
	}
}

// S2: the key of every cfg line of the stories is a parameter or a rule of one manifest; a pattern matches one.
func TestStoryParametersAreInOneManifest(t *testing.T) {
	lines, _ := storyLines(t)
	ms, d := builtinManifests(t)
	owners := map[string][]string{} // key -> elements
	for _, m := range ms {
		for _, p := range m.Parameters {
			owners[p.Key] = append(owners[p.Key], m.Element)
		}
		for _, e := range m.Rules {
			if len(e.Doors) > 0 { // a person can name it by its name too (settings.Match)
				owners["sentinel."+e.Name[strings.Index(e.Name, ".")+1:]] = []string{m.Element}
			}
			if e.Fixed == "" {
				owners["rule."+e.ID+".level"] = append(owners["rule."+e.ID+".level"], m.Element)
			}
		}
	}
	n := 0
	for _, l := range lines {
		name, rest := d.command(l.words)
		if name != "cfg get" && name != "cfg set" || len(rest) == 0 {
			continue
		}
		n++
		key := rest[0]
		if strings.Contains(key, "*") {
			if key == "*" {
				continue
			}
			re := regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(key), `\*`, ".*") + "$")
			if !slices.ContainsFunc(keys(owners), re.MatchString) {
				t.Errorf("%s: the pattern %q matches no parameter or rule of a manifest", l, key)
			}
			continue
		}
		if strings.HasPrefix(key, "component.") {
			continue // the installation gives the key of each installed component (settings.Params)
		}
		if got := owners[key]; len(got) != 1 {
			t.Errorf("%s: the key %q is declared by %v, want one manifest", l, key, got)
		}
	}
	if n == 0 {
		t.Fatal("the stories have no cfg line")
	}
}

func keys(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type contractRequests map[string]struct{ Commands []string }

func readContracts(t *testing.T) (contractRequests, map[string]any) {
	t.Helper()
	cb, err := hubkit.ContractsJSON(t), error(nil)
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Requests contractRequests `json:"requests"`
	}
	if err := json.Unmarshal(cb, &c); err != nil {
		t.Fatal(err)
	}
	// the wires: each port of the plan with its one name (MOD1.2: the modules' ports, not wiring.yaml)
	wires := map[string]any{}
	w := hubkit.Contracts(t).Wiring
	for _, p := range w.Ports() {
		if ns := w.NamesOf(p); len(ns) == 1 {
			wires[p.String()] = ns[0]
		}
	}
	return c.Requests, wires
}

// S3: each command that contracts.cue lists for a request is declared, with that request.
func TestContractCommandsAreDeclared(t *testing.T) {
	reqs, _ := readContracts(t)
	_, d := builtinManifests(t)
	for r, v := range reqs {
		for _, name := range v.Commands {
			got := d[name]
			if len(got) != 1 {
				t.Errorf("request %s: command %q is declared %d times, want 1", r, name, len(got))
				continue
			}
			if got[0].cmd.Request != r {
				t.Errorf("request %s: command %q (%s) names request %q", r, name, got[0].element, got[0].cmd.Request)
			}
		}
	}
}

// S4: the places of a command with a request match the 6.3 ports: shell needs a port of the instance shell that
// calls the request, session and tool need one of the instance agent; and each such port has a command there.
func TestPlacesMatchThePorts(t *testing.T) {
	reqs, wires := readContracts(t)
	_, d := builtinManifests(t)
	calls := map[string]map[string]bool{"shell": {}, "agent": {}} // instance -> requests it is wired to
	for port, name := range wires {
		inst, _, _ := strings.Cut(port, ".")
		if s, ok := name.(string); ok && calls[inst] != nil {
			calls[inst][s] = true
		}
	}
	callerOf := map[string]string{"shell": "shell", "session": "agent", "tool": "agent"}
	has := map[string]map[string]bool{"shell": {}, "agent": {}} // instance -> requests with a command in its place
	for name, ds := range d {
		for _, x := range ds {
			if x.cmd.Request == "" {
				continue
			}
			for place := range x.cmd.Places {
				inst := callerOf[place]
				has[inst][x.cmd.Request] = true
				if !calls[inst][x.cmd.Request] {
					t.Errorf("command %q (%s): place %s, but no port of %s is wired to %s", name, x.element, place, inst, x.cmd.Request)
				}
			}
		}
	}
	for inst, rs := range calls {
		for r := range rs {
			if v, ok := reqs[r]; ok && len(v.Commands) > 0 && !has[inst][r] {
				t.Errorf("%s calls %s, and no command of it declares a place there", inst, r)
			}
		}
	}
}
