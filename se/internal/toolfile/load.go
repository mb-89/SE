// Package toolfile takes tool files into SE (TF2): a tool file is a whole tool in one HTML file, which a browser opens and
// Node runs. A project names it in se.yaml with its version and its hash; SE reads the manifest that the file holds, runs
// none of its code for that, and offers its commands in the shell, in the session, to the agent and in the help.
//
// The contract of a tool file is that of its builder (mb-89/se-flow, contract/flow.cue): the manifest is the element
// <script type="application/json" id="flow-manifest">, and node <file> serve answers one JSON request on each line.
package toolfile

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/io/programs/quote"
	"se/internal/msg"
	"se/internal/resolve"
)

// projectFile holds the list of the project's components.
const projectFile = "se.yaml"

// loader is the version of the loader contract that this SE reads.
const loader = 1

// Entry is one tool file in se.yaml: an entry of components with a hash.
type Entry struct {
	Name    string `yaml:"-"`
	Source  string `yaml:"source"`
	Version string `yaml:"version"`
	SHA256  string `yaml:"sha256"`
}

// Tool is a tool file that SE took: its entry and the commands of its manifest.
type Tool struct {
	Entry
	Commands []Command
	// Served says that the project starts the same file as a server of the agent: SE then gives the agent no second tool.
	Served bool
	hash   string
}

// Command is a command of a tool's manifest: how it is called, who runs it and what it does.
type Command struct {
	Name  string `json:"name"`
	Usage string `json:"usage"`
	Who   string `json:"who"`
	Says  string `json:"says"`
}

// Refused is a tool file that SE did not take, and why.
type Refused struct {
	Entry
	Why *msg.Refusal
}

// Loaded are the tool files of a project.
type Loaded struct {
	Tools   []Tool
	Refused []Refused
}

// Load reads the tool files of the project f. side says whether a tool of SE's own has a name; nil: none has. A file that
// breaks a rule takes only itself away.
func Load(f sio.Files, side func(name string) bool) Loaded {
	b, _ := f.Read(projectFile) // none: no project, or one that says nothing
	entries, err := Entries(b)
	return take(f, entries, err, side)
}

// take is Load for the entries of se.yaml, or for err, why it does not read.
func take(f sio.Files, entries []Entry, err *msg.Refusal, side func(name string) bool) (out Loaded) {
	if err != nil {
		out.Refused = append(out.Refused, Refused{Entry{Name: "components"}, err})
		return out
	}
	if len(entries) == 0 {
		return out // a project with no tool file reads nothing else
	}
	taken := map[string]string{"se": "SE itself"}
	if reg, err := resolve.Default(); err == nil {
		for _, t := range reg.Tools() {
			if w := strings.Fields(t.Name); w[0] != "tool" {
				taken[w[0]] = "the command se " + t.Name
			}
		}
	}
	served := servers(f)
	for _, e := range entries {
		t, why := load(f, e, taken, side)
		if why != nil {
			out.Refused = append(out.Refused, Refused{e, why})
			continue
		}
		t.Served = slices.Contains(served, path.Clean(e.Source))
		out.Tools = append(out.Tools, *t)
	}
	return out
}

// Entries gives the entries of tool files in the components of the se.yaml b, by name.
func Entries(b []byte) ([]Entry, *msg.Refusal) {
	if !bytes.Contains(b, []byte("sha256")) {
		return nil, nil
	}
	var doc struct {
		Components map[string]yaml.Node `yaml:"components"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, msg.Refuse(errid.ToolfileEntry, projectFile+" does not read: "+phrase.YAMLCause(err), wantEntry, "correct the line of "+projectFile)
	}
	var out []Entry
	for _, name := range slices.Sorted(maps.Keys(doc.Components)) {
		n := doc.Components[name]
		if !IsEntry(&n) {
			continue
		}
		e := Entry{}
		_ = n.Decode(&e) // a field of another type stays empty, which load refuses
		e.Name = name
		out = append(out, e)
	}
	return out, nil
}

// IsEntry says whether the entry n of components is a tool file: it has a hash. The other readers of components leave such
// an entry out.
func IsEntry(n *yaml.Node) bool {
	for i := 0; n.Kind == yaml.MappingNode && i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "sha256" {
			return true
		}
	}
	return false
}

const wantEntry = "components: {<name>: {source: <path in the project>, version: <version>, sha256: <64 characters>}}"

// word is the form of the name of a tool and of its commands: they become words of a command line, names of the agent's
// tools and a folder.
var word = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func load(f sio.Files, e Entry, taken map[string]string, side func(string) bool) (*Tool, *msg.Refusal) {
	switch {
	case !word.MatchString(e.Name):
		return nil, msg.Refuse(errid.ToolfileEntry, "the name "+e.Name+" of a tool file is no command word", "small letters, digits and -, a letter first",
			"give the entry in "+projectFile+" another name")
	case e.Source == "" || e.Version == "" || len(e.SHA256) != 2*sha256.Size:
		return nil, msg.Refuse(errid.ToolfileEntry, "the entry components."+e.Name+" lacks its source, its version or a whole hash", wantEntry,
			"write all three in "+projectFile)
	case !filepath.IsLocal(filepath.FromSlash(e.Source)) || strings.Contains(e.Source, `\`):
		return nil, msg.Refuse(errid.ToolfileEntry, "the source "+e.Source+" of "+e.Name+" is no path inside the project", wantEntry,
			"save the file in the project, and write its path with /")
	case taken[e.Name] != "":
		return nil, msg.Refuse(errid.ToolfileName, "the tool file "+e.Source+" is called "+e.Name+", as "+taken[e.Name]+" is",
			"a name that no command of SE has", "give the entry in "+projectFile+" another name")
	case side != nil && side(e.Name):
		return nil, msg.Refuse(errid.ToolfileName, "the tool file "+e.Source+" is called "+e.Name+", as a tool of SE's own is", "a name that no tool of SE has",
			"give the entry in "+projectFile+" another name")
	}
	b, err := f.Read(e.Source)
	if err != nil {
		return nil, msg.Refuse(errid.ToolfileMissing, "the tool file "+e.Source+" of "+e.Name+" cannot be read: "+err.Error(), "the file that "+projectFile+" names",
			"put the file there, or remove the entry components."+e.Name)
	}
	if got := hashOf(b); !strings.EqualFold(got, e.SHA256) {
		return nil, otherHash(e, b, got)
	}
	m, broken := manifestOf(b)
	if broken != "" {
		return nil, msg.Refuse(errid.ToolfileRule, e.Source+" of "+e.Name+" is no tool file: "+broken, "a tool file keeps each rule of se help tool file",
			"take the file of a release of the tool, or tell its author")
	}
	if m.Version != e.Version {
		return nil, msg.Refuse(errid.ToolfileVersion, projectFile+" says version "+e.Version+" of "+e.Name+", and the file is version "+m.Version,
			"the version of the file", "write version: "+m.Version+" in components."+e.Name)
	}
	return &Tool{Entry: e, Commands: m.Commands, hash: strings.ToLower(e.SHA256)}, nil
}

func hashOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// otherHash is the refusal of a file that is not the pinned one. Git on Windows can change only the ends of its lines.
func otherHash(e Entry, b []byte, got string) *msg.Refusal {
	cause := fmt.Sprintf("the tool file %s of %s has the hash %s, and %s names %s", e.Source, e.Name, got, projectFile, e.SHA256)
	lf := bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	for _, same := range [][]byte{lf, bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n"))} {
		if strings.EqualFold(hashOf(same), e.SHA256) {
			return msg.Refuse(errid.ToolfileHash, cause+"; only the ends of its lines differ, as Git changes them on Windows", "the file as its author made it",
				"write the line "+e.Source+" -text in .gitattributes, then check the file out again")
		}
	}
	return msg.Refuse(errid.ToolfileHash, cause, "the file that the project pinned",
		"get the pinned file back; or, when you want the new one, write its hash and its version in components."+e.Name)
}

// The parts of a tool file. Its first lines are a page and a script at once; the page ends where the script begins.
const (
	manifestTag = `<script type="application/json" id="flow-manifest">`
	toScript    = "<!--*/"
	lastLine    = "//-->"
)

var opening = regexp.MustCompile(`(?i)^<!--\s*/\*-->\s*<!doctype html>`)

// manifest is what SE reads of the manifest in a tool file.
type manifest struct {
	Version  string    `json:"version"`
	Loader   int       `json:"loader"`
	Commands []Command `json:"commands"`
}

// manifestOf checks the rules of a tool file and gives its manifest, or names the first rule that is broken.
func manifestOf(b []byte) (m manifest, broken string) {
	text := strings.TrimPrefix(string(b), "\ufeff")
	head := opening.FindString(text)
	if head == "" {
		return m, "it does not start as a page and a script at once (<!--, /*-->, <!doctype html>)"
	}
	rest := text[len(head):]
	end := strings.Index(rest, "*/")
	switch {
	case end < 0:
		return m, "it holds no script after its page"
	case end+2 < len(toScript) || rest[end+2-len(toScript):end+2] != toScript:
		return m, "its page holds */, which ends the page for Node"
	}
	page, script := rest[:end], strings.TrimRight(rest[end+2:], " \t\r\n")
	if at := strings.Index(script, "-->"); at < 0 || !strings.HasSuffix(script, "\n"+lastLine) || at != len(script)-len("-->") {
		return m, "its script holds -->, which ends the script for a browser, in another place than its last line " + lastLine
	}
	if strings.Contains(script, "--!>") {
		return m, "its script holds --!>, which ends the script for a browser as --> does"
	}
	if n := strings.Count(page, manifestTag); n != 1 {
		return m, fmt.Sprintf("its page holds %d manifests (%s), and not one", n, manifestTag)
	}
	_, body, _ := strings.Cut(page, manifestTag)
	body, _, _ = strings.Cut(body, "</script>")
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		return m, "its manifest is no JSON: " + err.Error()
	}
	if m.Loader != loader {
		return m, fmt.Sprintf("its manifest has loader %d, and this SE reads loader %d", m.Loader, loader)
	}
	seen := map[string]bool{}
	for _, c := range m.Commands {
		switch {
		case !word.MatchString(c.Name):
			return m, fmt.Sprintf("its command %q is no command word (small letters, digits and -)", c.Name)
		case seen[c.Name]:
			return m, "it has the command " + c.Name + " twice"
		case strings.TrimSpace(c.Says) == "":
			return m, "its command " + c.Name + ` does not say what it does: "says" is missing in the manifest`
		}
		seen[c.Name] = true
	}
	if len(m.Commands) == 0 {
		return m, "its manifest names no command"
	}
	return m, ""
}

// servers gives the project files that .mcp.json starts as servers of the agent.
func servers(f sio.Files) []string {
	b, err := f.Read(".mcp.json")
	if err != nil {
		return nil
	}
	var doc struct {
		Servers map[string]struct {
			Args []string `json:"args"`
		} `json:"mcpServers"`
	}
	_ = json.Unmarshal(b, &doc)
	var out []string
	for _, s := range doc.Servers {
		for _, a := range s.Args {
			a = strings.ReplaceAll(a, `\`, "/")
			if strings.HasPrefix(a, "${CLAUDE_PROJECT_DIR") {
				_, a, _ = strings.Cut(a, "}/")
			}
			out = append(out, path.Clean(a))
		}
	}
	return out
}

// who says who may run a command, by what its manifest says: a list of words. Only the person: person. A program, and
// nobody in a session: runner and tool. Each other word is an agent.
func who(w string) (person, agent bool) {
	for _, x := range strings.Split(w, ",") {
		switch strings.TrimSpace(x) {
		case "person":
			person = true
		case "runner", "tool", "":
		default:
			agent = true
		}
	}
	return person, agent
}

// ForAgent says whether an agent may run the command.
func (c Command) ForAgent() bool { _, agent := who(c.Who); return agent }

// forNobody says that only a program runs the command.
func (c Command) forNobody() bool { person, agent := who(c.Who); return !person && !agent }

// places gives where the command stands.
func (t Tool) places(c Command) map[string]string {
	if c.forNobody() {
		return nil
	}
	out := map[string]string{resolve.PlaceShell: "runs the tool in your folder, as node " + quote.PathWord(t.Source) + " " + c.Name + " does"}
	if !c.ForAgent() {
		return out
	}
	out[resolve.PlaceSession] = "/se:" + t.Name + " " + c.Name + ": the agent runs it and shows the answer"
	if !t.Served {
		out[resolve.PlaceTool] = "runs it as this session and gives the answer"
	}
	return out
}

// command gives the command c as SE's registry has it.
func (t Tool) command(c Command) (resolve.Command, bool) {
	places := t.places(c)
	says := strings.TrimSuffix(strings.TrimSpace(c.Says), ".")
	out := resolve.Command{Name: "tool " + t.Name + " " + c.Name, Purpose: says, Help: says + ". Usage: " + c.Usage + ". " + t.Name + " is a tool of this project, " + t.Source + ".",
		Places:   places,
		Replaces: []string{"write node " + quote.PathWord(t.Source) + " " + c.Name + " by hand"}}
	if _, agent := places[resolve.PlaceTool]; agent {
		out.Request = RunName
		out.Fixed = map[string]any{"tool": t.Name, "command": c.Name}
		out.Inputs = []resolve.Input{
			{Name: "args", Type: "list", Help: "the words after the command, as in the usage: " + c.Usage, Positional: true},
			{Name: "stdin", Type: "text", Help: "the text that the command reads for the word -"},
		}
	}
	return out, places != nil
}

// Manifests gives the tools as SE's registry and its help take them. A refused file has one command, which says why.
func (l Loaded) Manifests() []*resolve.Manifest {
	var out []*resolve.Manifest
	for _, t := range l.Tools {
		m := resolve.Manifest{Element: t.Name}
		for _, c := range t.Commands {
			if x, ok := t.command(c); ok {
				m.Commands = append(m.Commands, x)
			}
		}
		out = append(out, m.At(t.Source, t.hash[:12]))
	}
	for _, r := range l.Refused {
		if !word.MatchString(r.Name) || r.Why.ID == errid.ToolfileName {
			continue
		}
		m := resolve.Manifest{Element: r.Name, Commands: []resolve.Command{{Name: "tool " + r.Name, Purpose: "refused: " + r.Why.Cause,
			Places: map[string]string{resolve.PlaceShell: "says why SE does not take the tool"}}}}
		out = append(out, m.At(projectFile, hashOf([]byte(r.Why.Cause))[:12]))
	}
	return out
}

// Get gives the tool with the name, or why SE does not take it; nil and nil when the project has no such tool.
func (l Loaded) Get(name string) (*Tool, *msg.Refusal) {
	for i := range l.Tools {
		if l.Tools[i].Name == name {
			return &l.Tools[i], nil
		}
	}
	for _, r := range l.Refused {
		if r.Name == name || r.Name == "components" {
			return nil, r.Why
		}
	}
	return nil, nil
}

// Command gives the command with the name.
func (t Tool) Command(name string) (Command, bool) {
	i := slices.IndexFunc(t.Commands, func(c Command) bool { return c.Name == name })
	if i < 0 {
		return Command{}, false
	}
	return t.Commands[i], true
}

// NotForAgents is the refusal of a command that the person or a program runs, asked by an agent.
func (t Tool) NotForAgents(c Command) *msg.Refusal {
	if c.forNobody() {
		return msg.Refuse(errid.ToolfileWho, "se tool "+t.Name+" "+c.Name+" is for programs, not for a session", "a command that se tool "+t.Name+" -h lists",
			"use another command of "+t.Name)
	}
	return msg.Refuse(errid.ToolfileWho, "only the person runs se tool "+t.Name+" "+c.Name, "a command that its tool file lets an agent run",
		"ask the person to run se tool "+t.Name+" "+c.Name+" in their own shell")
}
