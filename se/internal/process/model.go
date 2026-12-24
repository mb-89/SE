// Package process is the process element's module (DEC-U46): it loads SE's process model, written once in CUE.
package process

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"se/internal/errid"
	"se/internal/msg"
	processfiles "se/process"
)

// Pos is the place of a use: its file and line.
type Pos struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// Use is one use of a step, resolved with its parameters (PS1.1 M1).
type Use struct {
	ID          string         `json:"id"`
	Step        string         `json:"step"` // the definition it uses, without "#": "Gate"
	Kind        string         `json:"kind"` // "step" or "gate"
	Name        string         `json:"name"`
	With        map[string]any `json:"with"`
	Tags        []string       `json:"tags"` // sorted
	Owns        []string       `json:"owns"`
	Inputs      []string       `json:"inputs"`
	Repeatable  bool           `json:"repeatable"`
	RenamedFrom []string       `json:"renamed_from"`
	Template    string         `json:"template"`
	Holds       []msg.Hold     `json:"holds,omitempty"`   // what its output must say
	Form        string         `json:"form,omitempty"`    // the form that it makes its file from (TPL1)
	Chapter     int            `json:"chapter,omitempty"` // of its tag chapter-<n>; 0 for none
	DefHash     string         `json:"def_hash"`          // the expanded definition: out of date follows it (F43)
	ResHash     string         `json:"res_hash"`          // the use's concrete values: whether they changed
	Pos         Pos            `json:"pos"`
	Model       *StepModel     `json:"model,omitempty"` // the step model of the board (PS1.3); nil for none
}

// StepModel is the board's step model of a step (PS1.3 C3): each row as its lines.
type StepModel struct {
	Suppliers []string `json:"suppliers"`
	Inputs    []string `json:"inputs"`
	Process   []string `json:"process"`
	Outputs   []string `json:"outputs"`
	Customers []string `json:"customers"`
	Enablers  []string `json:"enablers"`
	Why       []string `json:"why"`
	Skip      []string `json:"skip,omitempty"`
}

// Rows gives the step model by row name, the rows with no lines left out; nil for no step model.
func (m *StepModel) Rows() map[string][]string {
	if m == nil {
		return nil
	}
	out := map[string][]string{}
	for k, v := range map[string][]string{"suppliers": m.Suppliers, "inputs": m.Inputs, "process": m.Process,
		"outputs": m.Outputs, "customers": m.Customers, "enablers": m.Enablers, "why": m.Why, "skip": m.Skip} {
		if len(v) > 0 {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Model is a loaded process model. It does not change after Load, so a Cache shares it.
type Model struct{ uses []Use }

// Uses gives the uses in the order of the files (by path) and of each file.
func (m *Model) Uses() []Use {
	out := make([]Use, len(m.uses))
	for i, u := range m.uses {
		u.With = maps.Clone(u.With)
		u.Tags, u.Owns, u.Inputs = slices.Clone(u.Tags), slices.Clone(u.Owns), slices.Clone(u.Inputs)
		u.RenamedFrom = slices.Clone(u.RenamedFrom)
		if u.Model != nil {
			m := *u.Model
			u.Model = &m
		}
		out[i] = u
	}
	return out
}

// Rules of the findings of a load (Q5).
const (
	ruleParam = string(errid.ProcessParam) // a use sets a parameter its step does not declare
	ruleModel = string(errid.ProcessModel) // any other fault of the process files
)

// schemaFile is the embedded file with #StepDef; every load includes it.
const schemaFile = "model/step.cue"

// Load loads the process model from the .cue files of fsys, with the embedded schema (#StepDef). It gives every
// use that resolves, and one finding per fault. It keeps no state (DEC-U46); a Cache keeps loads for a caller. The full process
// built into SE never changes, so a program loads it once: every caller gets the same model, which nobody changes.
func Load(fsys fs.FS) (*Model, []msg.Finding) {
	if fsys == processfiles.Full {
		m, fs := builtin().full()
		return m, slices.Clone(fs)
	}
	return loadAll(fsys)
}

// builtIn is what is worked out from the processes built into SE, each part once, when somebody asks for it.
type builtIn struct {
	full, installed, small func() (*Model, []msg.Finding) // the full process as it is written, and each size as it is installed
	steps                  func() []string                // the ids of the full process
}

var builtin = sync.OnceValue(func() *builtIn {
	b := &builtIn{steps: sync.OnceValue(func() []string { return ids(processfiles.Full) })}
	b.full = sync.OnceValues(func() (*Model, []msg.Finding) { return loadAll(processfiles.Full) })
	knows := func(load func() (*Model, []msg.Finding), others func() []string) func() (*Model, []msg.Finding) {
		return sync.OnceValues(func() (*Model, []msg.Finding) {
			m, found := load()
			if !hasError(found) {
				m = knowsSteps(m, others())
			}
			return m, found
		})
	}
	b.installed = knows(b.full, func() []string { return ids(processfiles.Small) })
	b.small = knows(func() (*Model, []msg.Finding) { return loadAll(processfiles.Small) }, b.steps)
	return b
})

func loadAll(fsys fs.FS) (*Model, []msg.Finding) {
	files, fs := read(fsys)
	if fs != nil {
		return &Model{}, fs
	}
	return load(files)
}

// read gives the process files, or the finding why they cannot be read.
func read(fsys fs.FS) ([]file, []msg.Finding) {
	files, err := cueFiles(fsys)
	if err != nil {
		return nil, []msg.Finding{finding(ruleModel, ".", 0, "the process files cannot be read: "+err.Error(),
			"the process files are readable", "check the process folder")}
	}
	return files, nil
}

// file is one process file.
type file struct {
	name string
	src  []byte
}

// cueFiles gives the schema and the .cue files of fsys, sorted by path.
func cueFiles(fsys fs.FS) ([]file, error) {
	schema, err := fs.ReadFile(processfiles.Schema, schemaFile)
	if err != nil {
		return nil, err
	}
	var out []file
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".cue" {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		out = append(out, file{p, b})
		return err
	})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return append([]file{{"se/process/" + schemaFile, schema}}, out...), err
}

// useSite is a use as written: the step it names and its place.
type useSite struct {
	id, step string
	pos      Pos
}

// load parses the files into one, builds it and resolves each use.
func load(files []file) (*Model, []msg.Finding) {
	merged := &ast.File{}
	var sites []useSite
	var out []msg.Finding
	for _, f := range files {
		af, err := parser.ParseFile(f.name, f.src)
		if err != nil {
			out = append(out, cueFindings(cueerrors.Errors(err))...)
			continue
		}
		for _, d := range af.Decls {
			switch d.(type) {
			case *ast.Package, *ast.ImportDecl:
				continue // one package; the process files import nothing
			}
			merged.Decls = append(merged.Decls, d)
		}
		sites = append(sites, usesOf(af)...)
	}
	if len(out) > 0 {
		return &Model{}, out
	}
	resolveAgain(merged)
	root := cuecontext.New().BuildFile(merged)
	if err := root.Err(); err != nil {
		// A fault in a use shows at the root too; the uses below report it at their own place.
		var outside []cueerrors.Error
		for _, e := range cueerrors.Errors(err) {
			if p := e.Path(); len(p) == 0 || p[0] != "uses" {
				outside = append(outside, e)
			}
		}
		if len(outside) > 0 || !root.Exists() {
			return &Model{}, cueFindings(outside)
		}
	}
	m := &Model{}
	defHash := map[string]string{}
	seen := map[string]bool{}
	for _, s := range sites {
		if seen[s.id] {
			continue // a use written in parts: its first place stands for it
		}
		seen[s.id] = true
		v := root.LookupPath(cue.MakePath(cue.Str("uses"), cue.Str(s.id)))
		if err := v.Validate(cue.Concrete(true), cue.All()); err != nil {
			out = append(out, useFindings(root, s, err)...)
			continue
		}
		u, err := resolve(v, s)
		if err != nil {
			out = append(out, finding(ruleModel, s.pos.File, s.pos.Line, s.id+" does not resolve: "+err.Error(),
				"each use resolves to a step", "check "+s.id))
			continue
		}
		if s.step != "" {
			if _, ok := defHash[s.step]; !ok {
				defHash[s.step] = hashDef(root.LookupPath(cue.MakePath(cue.Def(s.step))))
			}
			u.DefHash = defHash[s.step]
		} else {
			u.DefHash = u.ResHash // a use of no definition: its own values are its definition
		}
		u.Form, _ = root.LookupPath(cue.MakePath(cue.Str("forms"), cue.Str(s.id))).String() // none for most steps
		m.uses = append(m.uses, u)
	}
	inChapters(m.uses)
	return m, append(out, gateFindings(m.uses)...)
}

// resolveAgain binds the names of the merged file anew: the parser bound each name in its own file, so a reference
// from one file to a field of another (the schema's check of `uses`, PS1.3) would point to a node the merged file
// does not hold.
func resolveAgain(f *ast.File) {
	ast.Walk(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			id.Node, id.Scope = nil, nil
		}
		return true
	}, nil)
	astutil.Resolve(f, func(token.Pos, string, ...any) {})
}

// ids gives the ids of the uses that the .cue files of fsys write, in their order. It resolves none of them, which is most
// of the work of a Load.
func ids(fsys fs.FS) (out []string) {
	files, _ := read(fsys)
	for _, f := range files {
		af, err := parser.ParseFile(f.name, f.src)
		if err != nil {
			continue
		}
		for _, s := range usesOf(af) {
			if !slices.Contains(out, s.id) {
				out = append(out, s.id)
			}
		}
	}
	return out
}

// usesOf gives the uses a file writes under `uses:`, in the file's order.
func usesOf(f *ast.File) []useSite {
	var out []useSite
	for _, d := range f.Decls {
		fd, ok := d.(*ast.Field)
		if !ok || label(fd.Label) != "uses" {
			continue
		}
		st, ok := fd.Value.(*ast.StructLit)
		if !ok {
			continue
		}
		for _, e := range st.Elts {
			uf, ok := e.(*ast.Field)
			if !ok {
				continue
			}
			id := label(uf.Label)
			if id == "" {
				continue // a pattern such as [string]: #StepDef
			}
			p := uf.Pos().Position()
			out = append(out, useSite{id, stepOf(uf.Value), Pos{p.Filename, p.Line}})
		}
	}
	return out
}

// label gives the name of a field label, or "" for a pattern.
func label(l ast.Label) string {
	switch l := l.(type) {
	case *ast.Ident:
		return l.Name
	case *ast.BasicLit:
		s, err := strconv.Unquote(l.Value)
		if err != nil {
			return ""
		}
		return s
	}
	return ""
}

// stepOf gives the definition a use's value names first, without "#": `#Gate & {...}` gives "Gate".
func stepOf(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		if strings.HasPrefix(e.Name, "#") {
			return e.Name[1:]
		}
	case *ast.BinaryExpr:
		if s := stepOf(e.X); s != "" {
			return s
		}
		return stepOf(e.Y)
	case *ast.ParenExpr:
		return stepOf(e.X)
	}
	return ""
}

// resolve decodes a concrete use.
func resolve(v cue.Value, s useSite) (Use, error) {
	var r struct {
		Kind        string          `json:"kind"`
		Name        string          `json:"name"`
		With        map[string]any  `json:"with"`
		Tags        map[string]bool `json:"tags"`
		Owns        []string        `json:"owns"`
		Inputs      []string        `json:"inputs"`
		Repeatable  bool            `json:"repeatable"`
		RenamedFrom []string        `json:"renamed_from"`
		Template    string          `json:"template"`
		Holds       []msg.Hold      `json:"holds"`
		Model       *StepModel      `json:"model"`
	}
	if err := v.Decode(&r); err != nil {
		return Use{}, err
	}
	b, err := v.MarshalJSON()
	if err != nil {
		return Use{}, err
	}
	tags := slices.Sorted(maps.Keys(r.Tags))
	if len(r.Holds) == 0 {
		r.Holds = nil
	}
	if r.With == nil {
		r.With = map[string]any{}
	}
	return Use{ID: s.id, Step: s.step, Kind: r.Kind, Name: r.Name, With: r.With, Tags: nonNil(tags),
		Owns: nonNil(r.Owns), Inputs: nonNil(r.Inputs), Repeatable: r.Repeatable, RenamedFrom: nonNil(r.RenamedFrom),
		Template: r.Template, Holds: r.Holds, Chapter: chapterOf(tags), Model: r.Model, ResHash: hash(b), Pos: s.pos}, nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// hashDef hashes a definition with its references expanded, so a change in a parent reaches a derived step (SP2).
func hashDef(d cue.Value) string {
	b, err := format.Node(d.Syntax(cue.Final(), cue.Definitions(true), cue.Hidden(true), cue.Optional(true),
		cue.Docs(false)))
	if err != nil {
		return ""
	}
	return hash(b)
}

// hash gives the first 12 hex digits of the SHA-256 of b.
func hash(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])[:12]
}

// useFindings gives the findings of a use that does not resolve: one per CUE path, and one for an undeclared
// parameter however many errors CUE adds after it.
func useFindings(root cue.Value, s useSite, err error) []msg.Finding {
	var params []string
	if s.step != "" {
		params = declared(root.LookupPath(cue.MakePath(cue.Def(s.step), cue.Def("params"))))
	}
	var out []msg.Finding
	seen := map[string]bool{}
	var order []string
	paths := map[string][]string{}
	texts := map[string][]string{}
	for _, e := range cueerrors.Errors(err) {
		p := e.Path()
		if len(p) == 4 && p[2] == "with" && params != nil && !slices.Contains(params, p[3]) {
			if !seen["with:"+p[3]] {
				seen["with:"+p[3]] = true
				out = append(out, finding(ruleParam, s.pos.File, s.pos.Line,
					fmt.Sprintf("%s sets %s, which %s does not declare", s.id, p[3], s.step),
					"a use sets only the parameters its step declares",
					fmt.Sprintf("remove %s, or set one of the parameters %s declares: %s", p[3], s.step,
						strings.Join(params, ", "))))
			}
			continue
		}
		if len(p) == 3 && p[2] == "_id" {
			if !seen["id"] {
				seen["id"] = true
				out = append(out, finding(ruleModel, s.pos.File, s.pos.Line, fmt.Sprintf("the step %q has no ID that people can type", s.id),
					"the ID of a step is one word of the shell", "give the step an ID of letters, digits, '.', '_', '-' and '/'"))
			}
			continue
		}
		if len(p) == 4 && p[2] == "_inputs" { // the schema's input check (PS1.3 C9)
			if in := strings.Trim(p[3], `"`); !seen["in:"+in] {
				seen["in:"+in] = true
				out = append(out, finding(ruleModel, s.pos.File, s.pos.Line,
					fmt.Sprintf("%s takes %s, which is no step of the process", s.id, in),
					"each input names a step of the process, or is a path with a /",
					fmt.Sprintf("name a step in the inputs of %s, or add the step %s", s.id, in)))
			}
			continue
		}
		key := strings.Join(p, ".")
		if _, ok := paths[key]; !ok {
			order = append(order, key)
			paths[key] = p
		}
		if m := message(e); m != "" && !slices.Contains(texts[key], m) {
			texts[key] = append(texts[key], m)
		}
	}
	for _, key := range order {
		p := paths[key]
		field := strings.Join(p[min(2, len(p)):], ".")
		expect := "each use resolves to concrete values its step allows"
		if len(p) == 4 && p[2] == "with" && s.step != "" {
			c := root.LookupPath(cue.MakePath(cue.Def(s.step), cue.Def("params"), cue.Str(p[3])))
			if b, err := format.Node(c.Syntax(cue.Raw())); err == nil {
				expect = fmt.Sprintf("%s of %s is %s", p[3], s.step, b)
			}
		}
		out = append(out, finding(ruleModel, s.pos.File, s.pos.Line,
			fmt.Sprintf("%s: %s: %s", s.id, field, strings.Join(texts[key], "; ")), expect,
			"fix the value of "+field+" in "+s.id))
	}
	return out
}

// message gives the text of one CUE error. A failed disjunction's own line ("2 errors in empty disjunction") is
// left out: its reasons follow as errors at the same path. So is "invalid interpolation": it follows the fault.
func message(e cueerrors.Error) string {
	f, a := e.Msg()
	if strings.HasSuffix(f, "errors in empty disjunction:") || strings.HasPrefix(f, "invalid interpolation") {
		return ""
	}
	return fmt.Sprintf(f, a...)
}

// declared gives the names of the parameters of a step, in their order.
func declared(params cue.Value) []string {
	out := []string{}
	it, err := params.Fields(cue.Optional(true))
	if err != nil {
		return nil
	}
	for it.Next() {
		out = append(out, it.Selector().Unquoted())
	}
	return out
}

// cueFindings gives a finding per CUE error at its own place, for a fault outside a use.
func cueFindings(errs []cueerrors.Error) []msg.Finding {
	var out []msg.Finding
	seen := map[string]bool{}
	for _, e := range errs {
		key := strings.Join(e.Path(), ".")
		pos := e.Position().Position()
		if seen[key+pos.Filename] {
			continue
		}
		seen[key+pos.Filename] = true
		f, a := e.Msg()
		out = append(out, finding(ruleModel, pos.Filename, pos.Line, fmt.Sprintf(f, a...),
			"the process files are valid CUE", "fix "+pos.Filename))
	}
	return out
}

// finding gives a finding in the Q5 shape.
func finding(rule, p string, line int, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{Type: "finding", V: msg.Version("finding"),
		ID: fmt.Sprintf("%s@%s#%d", rule, p, line), Rule: rule, Severity: "error", Path: p, Line: line,
		Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}
