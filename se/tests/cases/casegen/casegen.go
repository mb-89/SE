// Package casegen makes runner cases (AT1.1) from the story usage blocks and the integration tests (AT1.2). Each
// "# expect:" line of a usage block gives one case, a story row with a prose usage gives one, and each integration
// test of ch6/i2/integration.yaml gives one. A new case is pending: its run is the call "pending", which no element
// registers, so the runner sees it red for the right reason ("not implemented") until the package that turns it
// green writes its setup, run and want. A written case is kept while its text stays the same; a changed line puts
// it back to pending, and a line that is gone removes it. A line that Go tests hold already names them in "proof", in
// place of setup, run and want: the runner does not get it, so no test runs twice. A proof must be a test that can fail.
// The tables on disk hold the written cases only: the pending ones are made from their lines at each run (Tables), so
// no copy of them is kept.
//
//	go run ./tests/cases/casegen/write          writes the tables in se/tests/cases/i2 (run it in se/)
//	go run ./tests/cases/casegen/write IT1      prints the pending case IT1, to write it into its table
package casegen

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io/port"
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
	Idle   bool     // SE does nothing here: the line has a case only when somebody wrote one
}

var (
	reBacklog = regexp.MustCompile(`(?m)^backlogged:`)
	reID      = regexp.MustCompile(`(?m)^id:\s*Story\s+([0-9][0-9.]*)\s*$`)
	reExpect  = regexp.MustCompile(`^#\s*expect:\s*(.*)$`)
	reFence   = regexp.MustCompile("(?ms)^```(\\S*)\n(.*?)^```")
)

// Story reads the lines of one story file. name is the file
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
				Text: "you: " + you + " | SE: " + se, Serves: []string{row}, Idle: strings.HasPrefix(se, "Nothing;")})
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

// pending is the form of a pending case, its fields in the order of a written one.
type pending struct {
	ID     string         `yaml:"id"`
	Source string         `yaml:"source"`
	Text   string         `yaml:"text"`
	Serves []string       `yaml:"serves,flow"`
	Level  string         `yaml:"level"`
	Kind   string         `yaml:"kind"`
	Setup  []any          `yaml:"setup"`
	Run    map[string]any `yaml:"run"`
	Want   map[string]any `yaml:"want"`
	Status string         `yaml:"status"`
	Note   string         `yaml:"note"`
}

const pendingNote = "pending (AT1.2): the package that turns this line green writes setup, kind, run and want, " +
	"and keeps id, source, text and serves"

// node gives the YAML of a value that is made of texts, lists and maps.
func node(v any) *yaml.Node {
	var n yaml.Node
	_ = n.Encode(v) // such a value always has a YAML
	return &n
}

// Pending gives the pending case of a line.
func Pending(l Line) *yaml.Node {
	return node(pending{ID: l.ID, Source: l.Source, Text: l.Text, Serves: l.Serves, Level: "system", Kind: "api",
		Setup: []any{}, Run: map[string]any{"call": PendingCall, "args": map[string]string{"case": l.ID}},
		Want: map[string]any{"result": map[string]bool{"written": true}}, Status: "ready", Note: pendingNote})
}

// IsPending says whether a case is still pending: its run is the pending call.
func IsPending(c *yaml.Node) bool {
	var x struct{ Run struct{ Call string } }
	return c.Decode(&x) == nil && x.Run.Call == PendingCall
}

// rename gives a written case the id, source and serves of its line; every other field stays as it is, with its
// comments.
func rename(c *yaml.Node, l Line) {
	set := map[string]*yaml.Node{"id": node(l.ID), "source": node(l.Source), "serves": node(l.Serves)}
	set["serves"].Style = yaml.FlowStyle
	for i := 0; i+1 < len(c.Content); i += 2 {
		if v, ok := set[c.Content[i].Value]; ok {
			v.HeadComment, v.LineComment, v.FootComment = c.Content[i+1].HeadComment, c.Content[i+1].LineComment, c.Content[i+1].FootComment
			c.Content[i+1] = v
		}
	}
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
	var olds []yaml.Node
	if err := yaml.Unmarshal(old, &olds); err != nil {
		return nil, Report{}, fmt.Errorf("the table does not read: %w", err)
	}
	type head struct{ ID, Text string }
	pool := map[string][]int{} // text -> the written cases with it, in table order
	heads := make([]head, len(olds))
	for i := range olds {
		if err := olds[i].Decode(&heads[i]); err != nil {
			return nil, Report{}, err
		}
		if !IsPending(&olds[i]) {
			pool[heads[i].Text] = append(pool[heads[i].Text], i)
		}
	}
	var rep Report
	used, ids := map[int]bool{}, map[string]bool{}
	out := make([]*yaml.Node, 0, len(lines))
	for _, l := range lines {
		ids[l.ID] = true
		if p := pool[l.Text]; len(p) > 0 {
			pool[l.Text], used[p[0]] = p[1:], true
			rename(&olds[p[0]], l)
			out = append(out, &olds[p[0]])
			rep.Kept = append(rep.Kept, l.ID)
			continue
		}
		if !l.Idle {
			out = append(out, Pending(l))
		}
	}
	reset := map[string]bool{}
	for i := range olds {
		switch {
		case used[i]:
		case ids[heads[i].ID] && !IsPending(&olds[i]):
			reset[heads[i].ID] = true
			rep.Reset = append(rep.Reset, heads[i].ID)
		case !ids[heads[i].ID]:
			rep.Removed = append(rep.Removed, heads[i].ID)
		}
	}
	for _, l := range lines {
		if !l.Idle && !reset[l.ID] && !slices.Contains(rep.Kept, l.ID) {
			rep.Pending = append(rep.Pending, l.ID)
		}
	}
	b, err := encode(out)
	return b, rep, err
}

// Written gives a table without its pending cases, as it stands on disk; nil when it has no written case.
func Written(table []byte) ([]byte, error) {
	var all []yaml.Node
	if err := yaml.Unmarshal(table, &all); err != nil {
		return nil, err
	}
	var cs []*yaml.Node
	for i := range all {
		if !IsPending(&all[i]) {
			cs = append(cs, &all[i])
		}
	}
	if len(cs) == 0 {
		return nil, nil
	}
	return encode(cs)
}

// encode gives the text of a table.
func encode(cs []*yaml.Node) ([]byte, error) {
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	err := errors.Join(e.Encode(cs), e.Close())
	return b.Bytes(), err
}

// OnDisk gives the tables as they stand on disk, from Tables' answer: without the pending cases. A table with no
// written case is gone.
func OnDisk(tables map[string][]byte, gone []string) (map[string][]byte, []string, error) {
	out := map[string][]byte{}
	for p, b := range tables {
		w, err := Written(b)
		switch {
		case err != nil:
			return nil, nil, fmt.Errorf("%s: %w", p, err)
		case w == nil:
			gone = append(gone, p)
		default:
			out[p] = w
		}
	}
	return out, gone, nil
}

// All reads the tables with every case that runs, the pending ones too: a Reader of the folder TablesDir for the runner.
type All map[string][]byte

// Proven gives what holds the line of a case in place of a run: Go tests, as "internal/work::TestX" from se/ and
// "../tools/call-listener::TestX" for a side tool, or a case of another table that runs, as "tests/cases/RF.yaml::F22.vd". None for a
// case that runs.
func Proven(c *yaml.Node) []string {
	var x struct{ Proof []string }
	_ = c.Decode(&x) // a case that does not read is the runner's to name
	return x.Proof
}

// proofs gives an error for each proof in the table p that proves nothing, and for a case that has a proof and a run.
func proofs(r Reader, p string, table []byte) error {
	var cs []yaml.Node
	if err := yaml.Unmarshal(table, &cs); err != nil {
		return err
	}
	var errs []error
	for i := range cs {
		proven := Proven(&cs[i])
		if len(proven) > 0 && runs(&cs[i]) {
			errs = append(errs, fmt.Errorf("%s:%d: the case has a proof and a run, and the run would be left out: keep one", p, cs[i].Line))
		}
		for _, proof := range proven {
			if err := proves(r, proof); err != nil {
				errs = append(errs, fmt.Errorf("%s:%d: %s %w", p, cs[i].Line, proof, err))
			}
		}
	}
	return errors.Join(errs...)
}

// runs says whether the case has a run, or a part of one.
func runs(c *yaml.Node) bool {
	var x struct{ Setup, Kind, Run, Want yaml.Node }
	_ = c.Decode(&x)
	return !x.Setup.IsZero() || !x.Kind.IsZero() || !x.Run.IsZero() || !x.Want.IsZero()
}

// proves says why the proof holds no line; nil when it does.
func proves(r Reader, proof string) error {
	place, name, _ := strings.Cut(proof, "::")
	if strings.HasSuffix(place, ".yaml") {
		return caseProves(r, "se/"+place, name)
	}
	place = path.Join("se", place)
	files, err := r.List(place)
	if err != nil {
		return fmt.Errorf("is no Go test: %w", err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := r.Read(place + "/" + f)
		if err != nil {
			return err
		}
		if !bytes.Contains(b, []byte("func "+name+"(")) {
			continue // most files: not worth a parse
		}
		tree, err := parser.ParseFile(token.NewFileSet(), f, b, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, d := range tree.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
				return testProves(fn, f, b)
			}
		}
	}
	return errors.New("is no Go test")
}

// caseProves says why the case of the table p holds no line.
func caseProves(r Reader, p, id string) error {
	b, err := r.Read(p)
	if err != nil {
		return fmt.Errorf("is no case: %w", err)
	}
	var cs []yaml.Node
	if err := yaml.Unmarshal(b, &cs); err != nil {
		return err
	}
	for i := range cs {
		var h struct{ ID, Status string }
		if _ = cs[i].Decode(&h); h.ID == id && h.Status == "ready" && runs(&cs[i]) {
			return nil
		}
	}
	return errors.New("is no case that runs")
}

// testProves says why the function of the file f holds no line: it is no test, no system of SE builds it, it checks nothing, or it always
// skips.
func testProves(fn *ast.FuncDecl, f string, src []byte) error {
	if !strings.HasPrefix(fn.Name.Name, "Test") || len(fn.Type.Params.List) != 1 || types.ExprString(fn.Type.Params.List[0].Type) != "*testing.T" ||
		len(fn.Type.Params.List[0].Names) != 1 {
		return errors.New("is no Go test")
	}
	if !slices.ContainsFunc([]string{"linux", "windows"}, func(system string) bool {
		c := build.Default
		c.GOOS, c.OpenFile = system, func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(src)), nil }
		ok, err := c.MatchFile("", f)
		return ok && err == nil
	}) {
		return errors.New("stands in a file that neither Linux nor Windows builds")
	}
	t, used := fn.Type.Params.List[0].Names[0].Name, false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		used = used || ok && id.Name == t
		return !used
	})
	if !used {
		return errors.New("checks nothing")
	}
	for _, s := range fn.Body.List { // a skip behind a condition stands deeper
		if x, ok := s.(*ast.ExprStmt); ok {
			if call, ok := x.X.(*ast.CallExpr); ok && strings.HasPrefix(types.ExprString(call.Fun), t+".Skip") {
				return errors.New("always skips")
			}
		}
	}
	return nil
}

// List gives the names of the tables.
func (a All) List(string) ([]string, error) {
	var ns []string
	for p := range a {
		ns = append(ns, path.Base(p))
	}
	sort.Strings(ns)
	return ns, nil
}

// Read gives the table of the name.
func (a All) Read(p string) ([]byte, error) {
	b, ok := a[TablesDir+"/"+path.Base(p)]
	if !ok {
		return nil, fmt.Errorf("%s: %w", p, sio.ErrNotFound)
	}
	var cs []yaml.Node
	if err := yaml.Unmarshal(b, &cs); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	left := []*yaml.Node{}
	for i := range cs {
		if len(Proven(&cs[i])) == 0 {
			left = append(left, &cs[i])
		}
	}
	return encode(left)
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
		p := TablesDir + "/" + t + ".yaml"
		old, err := r.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, nil, rep, err
		}
		b, one, err := Merge(by[t], old)
		if err == nil {
			err = proofs(r, p, b)
		}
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
		if p := TablesDir + "/" + n; strings.HasSuffix(n, ".yaml") && tables[p] == nil {
			gone = append(gone, p)
		}
	}
	return tables, gone, rep, nil
}
