// Package casegen makes runner cases (AT1.1) from the story usage blocks and the integration tests (AT1.2). Each
// "# expect:" line of a usage block gives one case, a story row with a prose usage gives one, and each integration
// test of ch6/i2/integration.yaml gives one. A new case is pending: its run is the call "pending", which no element
// registers, so the runner sees it red for the right reason ("not implemented") until the package that turns it
// green writes its setup, run and want. A written case is kept while its text stays the same; a changed line puts
// it back to pending, and a line that is gone removes it.
//
//	go run ./tests/cases/casegen/write    writes the tables in se/tests/cases/i2 (run it in se/)
package casegen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
)

// The places of the sources and of the tables, from the root of the repository.
const (
	StoriesDir  = "stories"
	Integration = "ch6/i2/integration.yaml"
	TablesDir   = "se/tests/cases/i2"
	// PendingCall is the call of a pending case. No element registers it: the api registry answers
	// "pending: not implemented".
	PendingCall = "pending"
)

// Line is one source line: a story's expect line or prose usage, or an integration test.
type Line struct {
	ID     string   // S2.u1.e2, S2.u3, IT1
	Table  string   // the table it goes to: the story's file name, or "integration"
	Source string   // the source file
	Text   string   // what the case checks; a change of it puts a written case back to pending
	Serves []string // the story row (S2.r1), or the integration test and its sentence (IT1, C1.a)
}

var (
	reBacklog = regexp.MustCompile(`(?m)^backlogged:`)
	reID      = regexp.MustCompile(`(?m)^id:\s*Story\s+([0-9][0-9.]*)\s*$`)
	reExpect  = regexp.MustCompile(`^#\s*expect:\s*(.*)$`)
	reFence   = regexp.MustCompile("(?ms)^```(\\S*)\n(.*?)^```")
)

// Story reads the lines of one story file, with the rules of ch6/i2/usage61.py, which it replaces. name is the file
// name without ".md". Each row of the story's table has one usage under "## Usage", with the row's "You do" text as
// its heading; a row where SE does nothing needs none. A usage with a fenced block gives one line per "# expect:"
// line, a usage with no block (prose) one line. A story with "backlogged:" in its front matter gives none.
func Story(name, text string) ([]Line, error) {
	fm := ""
	if strings.HasPrefix(text, "---") {
		fm, _, _ = strings.Cut(text[3:], "\n---") // the front matter, between the two marks
	}
	if reBacklog.MatchString(fm) {
		return nil, nil
	}
	m := reID.FindStringSubmatch(fm)
	if m == nil {
		return nil, fmt.Errorf("%s: no \"id: Story <n>\" in the front matter", name)
	}
	sid, src := "S"+m[1], StoriesDir+"/"+name+".md"
	var rows [][2]string
	for _, l := range strings.Split(strings.SplitN(text, "\n## ", 2)[0], "\n") {
		c := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|")
		if strings.HasPrefix(l, "| ") && len(c) == 2 {
			you, se := strings.TrimSpace(c[0]), strings.TrimSpace(c[1])
			if you != "You do" && !strings.HasPrefix(you, "---") {
				rows = append(rows, [2]string{you, se})
			}
		}
	}
	_, usage, ok := strings.Cut(text, "\n## Usage")
	if !ok {
		return nil, fmt.Errorf("%s: no \"## Usage\" section", name)
	}
	usage = strings.SplitN(usage, "\n## ", 2)[0]
	blocks, order := map[string]string{}, []string{}
	for _, part := range strings.Split("\n"+usage, "\n### ")[1:] {
		h, b, _ := strings.Cut(part, "\n")
		h = strings.TrimSpace(h)
		blocks[h] = b
		order = append(order, h)
	}
	var out []Line
	var errs []error
	known := map[string]bool{}
	for i, r := range rows {
		you, se := r[0], r[1]
		known[you] = true
		row := fmt.Sprintf("%s.r%d", sid, i+1)
		b, ok := blocks[you]
		switch {
		case !ok && se != "":
			errs = append(errs, fmt.Errorf("%s: row %q has no usage", name, you))
		case !ok:
		case !strings.Contains(b, "```"):
			out = append(out, Line{ID: fmt.Sprintf("%s.u%d", sid, i+1), Table: name, Source: src,
				Text: "you: " + you + " | SE: " + se, Serves: []string{row}})
		default:
			k := 0
			for _, f := range reFence.FindAllStringSubmatch(b, -1) {
				place, cmds, after := f[1], []string(nil), false
				for _, l := range strings.Split(f[2], "\n") {
					l = strings.TrimSpace(l)
					e := reExpect.FindStringSubmatch(l)
					switch {
					case l == "":
					case e != nil:
						k++
						out = append(out, Line{ID: fmt.Sprintf("%s.u%d.e%d", sid, i+1, k), Table: name, Source: src,
							Text: place + ": " + strings.Join(cmds, " / ") + " # expect: " + strings.TrimSpace(e[1]), Serves: []string{row}})
						after = true
					default:
						if after {
							cmds, after = nil, false
						}
						cmds = append(cmds, l)
					}
				}
			}
			if k == 0 {
				errs = append(errs, fmt.Errorf("%s: usage %q has a block but no \"# expect:\" line", name, you))
			}
		}
	}
	for _, h := range order {
		if !known[h] {
			errs = append(errs, fmt.Errorf("%s: usage %q matches no row", name, h))
		}
	}
	return out, errors.Join(errs...)
}

// Tests reads the lines of integration.yaml, in the order of the test numbers.
func Tests(data []byte) ([]Line, error) {
	var y struct {
		Tests map[string]struct{ Serves, Given, When, Then string }
	}
	if err := yaml.Unmarshal(data, &y); err != nil {
		return nil, fmt.Errorf("%s: %w", Integration, err)
	}
	num := func(id string) int { n, _ := strconv.Atoi(strings.TrimPrefix(id, "IT")); return n }
	var out []Line
	var errs []error
	for id, t := range y.Tests {
		if t.Serves == "" || t.Given == "" || t.When == "" || t.Then == "" {
			errs = append(errs, fmt.Errorf("%s: %s needs serves, given, when and then", Integration, id))
			continue
		}
		out = append(out, Line{ID: id, Table: "integration", Source: Integration, Serves: []string{id, t.Serves},
			Text: fmt.Sprintf("%s (%s): given %s; when %s; then %s", id, t.Serves, t.Given, t.When, t.Then)})
	}
	sort.Slice(out, func(i, j int) bool { return num(out[i].ID) < num(out[j].ID) })
	return out, errors.Join(errs...)
}

// pending is the form of a pending case, its fields in the order of the iteration 1 tables.
type pending struct {
	ID     string         `json:"id"`
	Source string         `json:"source"`
	Text   string         `json:"text"`
	Serves []string       `json:"serves"`
	Level  string         `json:"level"`
	Kind   string         `json:"kind"`
	Setup  []any          `json:"setup"`
	Run    map[string]any `json:"run"`
	Want   map[string]any `json:"want"`
	Status string         `json:"status"`
	Note   string         `json:"note"`
}

const pendingNote = "pending (AT1.2): the package that turns this line green writes setup, kind, run and want, " +
	"and keeps id, source, text and serves"

func marshal(v any) json.RawMessage {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(v) // the values are strings, lists and maps of them
	return bytes.TrimSpace(b.Bytes())
}

// Pending gives the pending case of a line.
func Pending(l Line) json.RawMessage {
	return marshal(pending{ID: l.ID, Source: l.Source, Text: l.Text, Serves: l.Serves, Level: "system", Kind: "api",
		Setup: []any{}, Run: map[string]any{"call": PendingCall, "args": map[string]string{"case": l.ID}},
		Want: map[string]any{"result": map[string]bool{"written": true}}, Status: "ready", Note: pendingNote})
}

// IsPending says whether a case is still pending: its run is the pending call.
func IsPending(c json.RawMessage) bool {
	var x struct{ Run struct{ Call string } }
	return json.Unmarshal(c, &x) == nil && x.Run.Call == PendingCall
}

// field is one field of a case, in the order of the table.
type field struct {
	key string
	val json.RawMessage
}

// fields reads a case's fields in their order.
func fields(c json.RawMessage) ([]field, error) {
	d := json.NewDecoder(bytes.NewReader(c))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("a case is not an object: %.60s", c)
	}
	var out []field
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		if err := d.Decode(&v); err != nil {
			return nil, err
		}
		out = append(out, field{t.(string), v})
	}
	return out, nil
}

// renamed gives a written case with the id, source and serves of its line; every other field stays as it is.
func renamed(c json.RawMessage, l Line) (json.RawMessage, error) {
	fs, err := fields(c)
	if err != nil {
		return nil, err
	}
	set := map[string]json.RawMessage{"id": marshal(l.ID), "source": marshal(l.Source), "serves": marshal(l.Serves)}
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range fs {
		if v, ok := set[f.key]; ok {
			f.val = v
		}
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(marshal(f.key))
		b.WriteByte(':')
		b.Write(f.val)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Report is what a merge did.
type Report struct {
	Kept, Pending, Reset, Removed []string // the ids: written and kept, new or still pending, back to pending, gone
}

func (r *Report) add(o Report) {
	r.Kept, r.Pending = append(r.Kept, o.Kept...), append(r.Pending, o.Pending...)
	r.Reset, r.Removed = append(r.Reset, o.Reset...), append(r.Removed, o.Removed...)
}

// Merge gives the table of the lines, from the table as it is (nil: none). A written case whose text is a line's
// text is kept under the line's id, source and serves; every other line gets its pending case. A written case
// whose text no line has any more is reset when its id is still a line's, else removed.
func Merge(lines []Line, old []byte) ([]byte, Report, error) {
	var olds []json.RawMessage
	if len(bytes.TrimSpace(old)) > 0 {
		if err := json.Unmarshal(old, &olds); err != nil {
			return nil, Report{}, fmt.Errorf("the table does not read: %w", err)
		}
	}
	type head struct{ ID, Text string }
	pool := map[string][]int{} // text -> the written cases with it, in table order
	heads := make([]head, len(olds))
	for i, c := range olds {
		if err := json.Unmarshal(c, &heads[i]); err != nil {
			return nil, Report{}, err
		}
		if !IsPending(c) {
			pool[heads[i].Text] = append(pool[heads[i].Text], i)
		}
	}
	var rep Report
	used, ids := map[int]bool{}, map[string]bool{}
	out := make([][]byte, 0, len(lines))
	for _, l := range lines {
		ids[l.ID] = true
		if p := pool[l.Text]; len(p) > 0 {
			pool[l.Text], used[p[0]] = p[1:], true
			c, err := renamed(olds[p[0]], l)
			if err != nil {
				return nil, Report{}, fmt.Errorf("%s: %w", heads[p[0]].ID, err)
			}
			out = append(out, c)
			rep.Kept = append(rep.Kept, l.ID)
			continue
		}
		out = append(out, Pending(l))
	}
	reset := map[string]bool{}
	for i, c := range olds {
		switch {
		case used[i]:
		case ids[heads[i].ID] && !IsPending(c):
			reset[heads[i].ID] = true
			rep.Reset = append(rep.Reset, heads[i].ID)
		case !ids[heads[i].ID]:
			rep.Removed = append(rep.Removed, heads[i].ID)
		}
	}
	for _, l := range lines {
		if !reset[l.ID] && !slices.Contains(rep.Kept, l.ID) {
			rep.Pending = append(rep.Pending, l.ID)
		}
	}
	var b bytes.Buffer
	if err := json.Indent(&b, append(append([]byte("["), bytes.Join(out, []byte(","))...), ']'), "", " "); err != nil {
		return nil, Report{}, err
	}
	b.WriteByte('\n')
	return b.Bytes(), rep, nil
}

// Reader reads the sources and the tables; files.Real fits it.
type Reader interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// Tables gives every table (its path from the root of the repository -> its content) from the sources as they are
// now and the tables as they are, and the paths of the tables that are no more.
func Tables(r Reader) (tables map[string][]byte, gone []string, rep Report, err error) {
	names, err := r.List(StoriesDir)
	if err != nil {
		return nil, nil, rep, fmt.Errorf("%s: %w", StoriesDir, err)
	}
	sort.Strings(names)
	var lines []Line
	var errs []error
	for _, n := range names {
		if !strings.HasPrefix(n, "story-") || !strings.HasSuffix(n, ".md") {
			continue
		}
		b, err := r.Read(StoriesDir + "/" + n)
		if err != nil {
			return nil, nil, rep, err
		}
		ls, err := Story(strings.TrimSuffix(n, ".md"), string(b))
		errs = append(errs, err)
		lines = append(lines, ls...)
	}
	y, err := r.Read(Integration)
	if err != nil {
		return nil, nil, rep, fmt.Errorf("%s: %w", Integration, err)
	}
	ls, err := Tests(y)
	errs = append(errs, err)
	if err := errors.Join(errs...); err != nil {
		return nil, nil, rep, err
	}
	lines = append(lines, ls...)
	by, order := map[string][]Line{}, []string{}
	for _, l := range lines {
		if by[l.Table] == nil {
			order = append(order, l.Table)
		}
		by[l.Table] = append(by[l.Table], l)
	}
	tables = map[string][]byte{}
	for _, t := range order {
		p := TablesDir + "/" + t + ".json"
		old, err := r.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, nil, rep, err
		}
		b, one, err := Merge(by[t], old)
		if err != nil {
			return nil, nil, rep, fmt.Errorf("%s: %w", p, err)
		}
		tables[p] = b
		rep.add(one)
	}
	have, err := r.List(TablesDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, nil, rep, err
	}
	for _, n := range have {
		if p := TablesDir + "/" + n; strings.HasSuffix(n, ".json") && tables[p] == nil {
			gone = append(gone, p)
		}
	}
	return tables, gone, rep, nil
}
