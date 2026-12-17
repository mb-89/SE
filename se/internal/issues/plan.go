package issues

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
	"se/internal/msg"
)

// Limit is the largest body in characters (DEC-U43). Half of it gives a note (finding F4).
const Limit = 65536

// Plan is the cut as IS1.1 reads it.
type Plan struct {
	// Iter is the iteration of the cut's folder ch6/i<n>/, or "".
	Iter     string
	Packages []Package
}

// Package is one package of the cut, with its text: the package file, else a body made from its card.
type Package struct {
	ID, Title string
	In        []string
	Text      string
}

// card is one package of the cut as packages.yaml writes it.
type card struct {
	Title   string   `yaml:"title"`
	Kind    string   `yaml:"kind"`
	Serves  []string `yaml:"serves"`
	In      []string `yaml:"in"`
	Do      string   `yaml:"do"`
	Out     string   `yaml:"out"`
	Where   []string `yaml:"where"`
	Test    string   `yaml:"test"`
	Names   []string `yaml:"names"`
	Refs    []string `yaml:"refs"`
	Open    []string `yaml:"open"`
	Trivial bool     `yaml:"trivial"`
}

var iterFolder = regexp.MustCompile(`(?:^|/)ch6/i([0-9A-Za-z-]+)/[^/]+$`)

// refuse gives the refusal of a run.
func refuse(cause, expectation, remedy string) error {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy}
}

// Load reads the cut at cut and the package files of its iteration, in plan order. It refuses a cut with a
// package twice or an `in` that names no package of the cut (D15).
func Load(r Reader, cut string) (Plan, error) {
	b, err := r.Read(cut)
	if err != nil {
		return Plan{}, refuse("the cut "+cut+" cannot be read ("+err.Error()+")", "a cut in ch6/i<n>/packages.yaml",
			"give the path of the cut in cut")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil || len(doc.Content) == 0 {
		return Plan{}, refuse(fmt.Sprintf("the cut %s is no YAML (%v)", cut, err), "a cut in ch6/i<n>/packages.yaml",
			"fix the cut")
	}
	p := Plan{}
	if m := iterFolder.FindStringSubmatch(cut); m != nil {
		p.Iter = m[1]
	}
	files := path.Join(path.Dir(path.Dir(path.Dir(cut))), "ch7", "i"+p.Iter, "packages")
	groups := value(doc.Content[0], "groups")
	if groups == nil || groups.Kind != yaml.MappingNode {
		return Plan{}, refuse("the cut "+cut+" has no groups", "a cut with groups and their packages", "fix the cut")
	}
	seen := map[string]bool{}
	cards := map[string]card{}
	for k := 0; k+1 < len(groups.Content); k += 2 {
		group := groups.Content[k].Value
		pkgs := value(groups.Content[k+1], "packages")
		if pkgs == nil {
			continue
		}
		for j := 0; j+1 < len(pkgs.Content); j += 2 {
			id := pkgs.Content[j].Value
			var c card
			if err := pkgs.Content[j+1].Decode(&c); err != nil {
				return Plan{}, refuse(fmt.Sprintf("the card %s cannot be read (%v)", id, err), "cards as packages.yaml describes them", "fix the card "+id)
			}
			if seen[id] {
				return Plan{}, refuse("the cut names "+id+" twice", "each package once", "give one of them a new ID")
			}
			seen[id] = true
			cards[id] = c
			text, err := r.Read(path.Join(files, id+".md"))
			switch {
			case errors.Is(err, sio.ErrNotFound):
				text = []byte(cardText(id, group, cut, c))
			case err != nil:
				return Plan{}, refuse("the package file of "+id+" cannot be read ("+err.Error()+")", "a readable package file", "fix the file")
			}
			p.Packages = append(p.Packages, Package{ID: id, Title: c.Title, In: c.In, Text: string(text)})
		}
	}
	for _, pk := range p.Packages {
		for _, in := range pk.In {
			if !seen[in] {
				return Plan{}, refuse(pk.ID+" names "+in+" in `in`, which is no package of the cut",
					"each `in` names a package of the cut", "fix the card "+pk.ID)
			}
		}
	}
	return p, nil
}

// value gives the value of key in a mapping node, or nil.
func value(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for k := 0; k+1 < len(n.Content); k += 2 {
		if n.Content[k].Value == key {
			return n.Content[k+1]
		}
	}
	return nil
}

// cardText is the text of a package with no package file: its card, in the format of the one-off script that it
// replaces (DEC-U52).
func cardText(id, group, cut string, c card) string {
	list := func(xs []string) string {
		q := make([]string, len(xs))
		for k, x := range xs {
			q[k] = strconv.Quote(x)
		}
		return "[" + strings.Join(q, ", ") + "]"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: %s\ntitle: %s\ngroup: %s\nkind: %s\nserves: %s\nin: %s\nwhere: %s\n",
		id, c.Title, group, c.Kind, list(c.Serves), list(c.In), list(c.Where))
	if c.Trivial {
		b.WriteString("trivial: true\n")
	}
	fmt.Fprintf(&b, "---\n# %s %s\n\n## For the person\n\n", id, c.Title)
	b.WriteString("- Not designed yet. This is the plan card; a worker writes the design input when the package is ready to design.\n")
	if c.Do != "" {
		fmt.Fprintf(&b, "- Does: %s\n", c.Do)
	}
	if c.Out != "" {
		fmt.Fprintf(&b, "- Delivers: %s\n", c.Out)
	}
	var rows []string
	if c.Test != "" {
		rows = append(rows, "- **test:** "+c.Test)
	}
	for _, x := range []struct {
		name string
		vs   []string
	}{{"names", c.Names}, {"refs", c.Refs}, {"open", c.Open}} {
		for _, v := range x.vs {
			rows = append(rows, "- **"+x.name+":** "+v)
		}
	}
	if len(rows) > 0 {
		b.WriteString("\n## Plan card\n\n" + strings.Join(rows, "\n") + "\n")
	}
	b.WriteString("\nSource: `" + cut + "`.\n")
	return b.String()
}

// Marker is the hidden first line of a body (D5): its package, its iteration and the hash of the package text as
// IS1.1 wrote it.
type Marker struct {
	V    int    `json:"v"`
	ID   string `json:"id"`
	Iter string `json:"iter"`
	Cut  string `json:"cut"`
}

const (
	markerStart = "<!-- se:package "
	markerEnd   = " -->"
	versions    = "## Versions\n\n| Version | Date | Event | What changed |\n|---|---|---|---|\n"
)

// Hash gives the SHA-256 of a package text in hex.
func Hash(text string) string {
	s := sha256.Sum256([]byte(text))
	return hex.EncodeToString(s[:])
}

// markerLine gives the marker of the package text.
func markerLine(id, iter, text string) string {
	b, _ := json.Marshal(Marker{V: 1, ID: id, Iter: iter, Cut: Hash(text)}) // a struct of strings always marshals
	return markerStart + string(b) + markerEnd
}

// BodyOf gives the body of a new issue: the marker, the versions list with its first row (DEC-U51), and the text.
func BodyOf(p Package, iter string, date time.Time) string {
	return markerLine(p.ID, iter, p.Text) + "\n" + versions +
		"| v1 | " + date.UTC().Format("2006-01-02") + " | Initial version | Made from the plan. |\n\n" + p.Text
}

// MarkerOf gives the marker of a body: its first line.
func MarkerOf(body string) (Marker, bool) {
	line, _, _ := strings.Cut(body, "\n")
	line = strings.TrimRight(line, "\r")
	if !strings.HasPrefix(line, markerStart) || !strings.HasSuffix(line, markerEnd) {
		return Marker{}, false
	}
	var m Marker
	if json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(line, markerStart), markerEnd)), &m) != nil || m.ID == "" {
		return Marker{}, false
	}
	return m, true
}

// split gives the head of a body (the marker and the versions list, with the blank line after it) and its package
// text.
func split(body string) (head, text string) {
	_, rest, ok := strings.Cut(body, "\n")
	if !ok {
		return body, ""
	}
	n := len(body) - len(rest)
	if !strings.HasPrefix(rest, "## Versions\n") {
		return body[:n], rest
	}
	lines := strings.SplitAfter(rest, "\n")
	k := 1
	for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
		k++
	}
	for k < len(lines) && strings.HasPrefix(lines[k], "|") {
		k++
	}
	if k < len(lines) && strings.TrimSpace(lines[k]) == "" {
		k++
	}
	for _, l := range lines[:k] {
		n += len(l)
	}
	return body[:n], body[n:]
}

// TextOf gives the package text of a body: what follows the marker and the versions list.
func TextOf(body string) string {
	_, text := split(body)
	return text
}

// withText gives body with the package text and the marker replaced, its versions list kept.
func withText(body, id, iter, text string) string {
	head, _ := split(body)
	_, after, _ := strings.Cut(head, "\n")
	return markerLine(id, iter, text) + "\n" + after + text
}

// chars counts the characters of a body, as GitHub's limit does (SP4: characters, not bytes).
func chars(s string) int { return len([]rune(s)) }

// ids gives the IDs of the packages.
func (p Plan) ids() []string {
	var out []string
	for _, pk := range p.Packages {
		out = append(out, pk.ID)
	}
	return out
}

// has says whether the cut holds the package.
func (p Plan) has(id string) bool { return slices.Contains(p.ids(), id) }
