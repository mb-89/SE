// Command cueprobe is the SP2 spike probe. It is thrown away after the spike; the note keeps what it showed.
// Run: go run . (from this folder). Each section prints what it found.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/encoding/jsonschema"
	"cuelang.org/go/encoding/openapi"
	"cuelang.org/go/encoding/yaml"
	sjs "github.com/santhosh-tekuri/jsonschema/v6"
)

func main() {
	ctx := cuecontext.New()
	t0 := time.Now()
	model := loadDir(ctx, "model")
	fmt.Printf("== load model/ (cue/load): %v\n", time.Since(t0))

	params(ctx, model)
	derived(ctx, model)
	itemChecks(ctx, model)
	schemas(ctx, model)
	speed()
	contracts()
	quack5()
}

func loadDir(ctx *cue.Context, dir string) cue.Value {
	insts := load.Instances([]string{"./" + dir}, nil)
	v := ctx.BuildInstance(insts[0])
	must(v.Err())
	return v
}

func must(err error) {
	if err != nil {
		fmt.Println("FATAL:", errors.Details(err, nil))
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// F43, DEC-6b, DEC-6e: steps with parameters, a use that sets an undeclared parameter, a change that reaches each use.

func params(ctx *cue.Context, model cue.Value) {
	fmt.Println("\n== F43 parameters per use")
	must(model.LookupPath(cue.ParsePath("uses")).Validate(cue.Concrete(true)))
	uses := model.LookupPath(cue.ParsePath("uses"))
	it, _ := uses.Fields()
	for it.Next() {
		u := it.Value()
		var r struct {
			With map[string]any  `json:"with"`
			Tags map[string]bool `json:"tags"`
			Owns []string        `json:"owns"`
		}
		must(u.Decode(&r))
		fmt.Printf("use %-12s with=%v tags=%v owns=%v hash=%s\n", it.Selector(), r.With, keys(r.Tags), r.Owns, hashOf(u))
	}

	// A use that sets an undeclared parameter. The use is a separate file, as a project would write it.
	bad := ctx.CompileString(`uses: "ch7/gate": #Gate & {with: {chapter: "ch7", reviewer: 2}}`,
		cue.Scope(model), cue.Filename("project/ch7/uses.cue"))
	err := model.Unify(bad).Validate(cue.Concrete(true))
	fmt.Println("undeclared parameter:")
	for _, e := range errors.Errors(err) {
		f, a := e.Msg()
		fmt.Printf("  path=%v pos=%v inputs=%v msg=%q\n", e.Path(), e.Position(), e.InputPositions(), fmt.Sprintf(f, a...))
	}
	// A wrong type on a declared parameter.
	bad2 := ctx.CompileString(`uses: "ch7/gate": #Gate & {with: {chapter: "ch7", reviewers: 0}}`,
		cue.Scope(model), cue.Filename("project/ch7/uses.cue"))
	err = model.Unify(bad2).Validate(cue.Concrete(true))
	fmt.Println("out-of-range parameter:")
	for _, e := range errors.Errors(err) {
		f, a := e.Msg()
		fmt.Printf("  path=%v pos=%v msg=%q\n", e.Path(), e.Position(), fmt.Sprintf(f, a...))
	}

	// A change to the step: the gate's reviewer default goes from 1 to 2. Which uses change their hash?
	src, _ := os.ReadFile("model/steps.cue")
	for _, ch := range [][2]string{
		{"reviewers: int & >=1 | *1", "reviewers: int & >=1 | *2"},
		{"tags: {gate: true, review: true}", "tags: {gate: true, review: true, signoff: true}"},
	} {
		changed := strings.Replace(string(src), ch[0], ch[1], 1)
		tsrc, _ := os.ReadFile("model/templates.cue")
		m2 := ctx.CompileString(string(tsrc) + "\n" + strings.Replace(changed, "package model", "", 1))
		must(m2.Err())
		fmt.Printf("after a change to #Gate %q -> %q (resolved-use hash, definition hash):\n", ch[0], ch[1])
		for _, u := range []string{"ch5/kickoff", "ch5/gate", "ch6/kickoff", "ch6/gate"} {
			p := cue.MakePath(cue.Str("uses"), cue.Str(u))
			a, b := hashOf(model.LookupPath(p)), hashOf(m2.LookupPath(p))
			fmt.Printf("  %-12s %s -> %s out_of_date=%v\n", u, a, b, a != b)
		}
		for _, d := range []string{"#Gate", "#DesignReview", "#Kickoff"} {
			a, b := defHash(model, d), defHash(m2, d)
			fmt.Printf("  def %-14s %s -> %s changed=%v\n", d, a, b, a != b)
		}
	}
}

// hashOf hashes the concrete JSON of a resolved use: the pinned resolution of DEC-6b.
func hashOf(v cue.Value) string {
	b, err := v.MarshalJSON()
	must(err)
	s := sha256.Sum256(b)
	return fmt.Sprintf("%x", s[:4])
}

// defHash hashes the formatted syntax of a definition with its references expanded: a template version (F44.b).
func defHash(v cue.Value, def string) string {
	d := v.LookupPath(cue.ParsePath(def))
	b, err := format.Node(d.Syntax(cue.Final(), cue.Definitions(true), cue.Hidden(true), cue.Optional(true), cue.Docs(false)))
	must(err)
	s := sha256.Sum256(b)
	return fmt.Sprintf("%x", s[:4])
}

func keys[V any](m map[string]V) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

// ---------------------------------------------------------------------------------------------------------------
// F44.a: derived templates, narrowing and widening.

func derived(ctx *cue.Context, model cue.Value) {
	fmt.Println("\n== F44.a derived templates")
	req := model.LookupPath(cue.ParsePath("#Requirement"))
	it, _ := req.Fields(cue.Optional(true))
	for it.Next() {
		fmt.Printf("  #Requirement.%s: %v\n", it.Selector(), it.Value())
	}
	for _, c := range []struct{ name, src string }{
		{"narrow status", `#X: #Item & {status: "draft" | "done"}`},
		{"widen status", `#X: #Item & {status: "archived"}`},
		{"replace type of title", `#X: #Item & {title: int}`},
		{"add field with &", `#X: #Item & {due: string}`},
		{"add field by embedding", `#X: {#Item, due: string}`},
		{"widen by embedding", `#X: {#Item, status: "archived"}`},
		{"replace via base without the field", `#Base: {id: string, ...}` + "\n" + `#X: #Base & {status: "archived"}`},
	} {
		v := ctx.CompileString(c.src, cue.Scope(model))
		x := v.LookupPath(cue.ParsePath("#X"))
		err := x.Validate()
		fmt.Printf("  %-36s err=%v\n", c.name, oneLine(err))
	}
}

func oneLine(err error) string {
	if err == nil {
		return "none"
	}
	return strings.ReplaceAll(errors.Details(err, nil), "\n", " | ")
}

// ---------------------------------------------------------------------------------------------------------------
// F44.d, Q5: check an item's YAML front matter against its template; map each error to a finding without
// reading the English message.

type finding struct {
	File, Path, Kind, Expectation, Remedy string
	Line                                  int
}

func itemChecks(ctx *cue.Context, model cue.Value) {
	fmt.Println("\n== F44.d item checks")
	files, _ := filepath.Glob("items/*.md")
	for _, f := range files {
		src, _ := os.ReadFile(f)
		tmpl := templateFor(model, filepath.Base(f))
		for _, mode := range []string{"validate", "walk"} {
			var fs []finding
			if mode == "walk" {
				fs = checkItemWalk(ctx, tmpl, f, src)
			} else {
				fs = checkItem(ctx, tmpl, f, src)
			}
			fmt.Printf("%s (%s): %d findings\n", f, mode, len(fs))
			for _, x := range fs {
				fmt.Printf("  %s:%d %s [%s] expected %s. %s\n", x.File, x.Line, x.Path, x.Kind, x.Expectation, x.Remedy)
			}
		}
	}
}

func templateFor(model cue.Value, name string) cue.Value {
	switch name[0] {
	case 'F':
		return model.LookupPath(cue.ParsePath("#Requirement"))
	case 'S':
		return model.LookupPath(cue.ParsePath("#StepItem"))
	}
	return model.LookupPath(cue.ParsePath("#Item"))
}

// frontMatter returns the YAML between the first two "---" lines and the line number of its first line.
func frontMatter(src []byte) ([]byte, int) {
	lines := bytes.SplitAfter(src, []byte("\n"))
	if len(lines) == 0 || strings.TrimSpace(string(lines[0])) != "---" {
		return nil, 0
	}
	var out []byte
	for _, l := range lines[1:] {
		if strings.TrimSpace(string(l)) == "---" {
			return out, 2
		}
		out = append(out, l...)
	}
	return nil, 0
}

func checkItem(ctx *cue.Context, tmpl cue.Value, file string, src []byte) []finding {
	fm, first := frontMatter(src)
	expr, err := yaml.Extract(file, fm)
	if err != nil {
		return []finding{{File: file, Kind: "yaml", Remedy: err.Error()}}
	}
	data := ctx.BuildFile(expr)
	v := tmpl.Unify(data)
	err = v.Validate(cue.Concrete(true), cue.All())
	var out []finding
	seen := map[string]bool{}
	for _, e := range errors.Errors(err) {
		p := e.Path()[len(tmpl.Path().Selectors()):] // the error path starts at the package root
		key := strings.Join(p, ".")
		if seen[key] {
			continue
		}
		seen[key] = true
		cp := cue.MakePath(selectors(p)...)
		inData := data.LookupPath(cp).Exists()
		inTmpl := tmpl.LookupPath(cp).Exists()
		x := finding{File: file, Path: key}
		if inData {
			// Position from the data value: yaml.Extract keeps the line of each field.
			x.Line = data.LookupPath(cp).Pos().Line() + first - 1
		} else {
			x.Line = first - 1 // the opening "---"
		}
		switch {
		case inData && !inTmpl:
			x.Kind = "unknown field"
			x.Expectation = "one of " + strings.Join(fieldNames(tmpl.LookupPath(cue.MakePath(selectors(p[:len(p)-1])...))), ", ")
			x.Remedy = "Remove the field" + nearest(p[len(p)-1], tmpl.LookupPath(cue.MakePath(selectors(p[:len(p)-1])...)))
		case !inData && inTmpl:
			x.Kind = "missing field"
			x.Expectation = fmt.Sprint(tmpl.LookupPath(cp))
			x.Remedy = "Add the field " + p[len(p)-1] + "."
		default:
			x.Kind = "wrong value"
			x.Expectation = fmt.Sprint(tmpl.LookupPath(cp))
			x.Remedy = "Change the value to match."
		}
		out = append(out, x)
	}
	return out
}

func selectors(p []string) []cue.Selector {
	var s []cue.Selector
	for _, x := range p {
		var n int
		if _, err := fmt.Sscan(x, &n); err == nil {
			s = append(s, cue.Index(n))
		} else {
			s = append(s, cue.Str(x))
		}
	}
	return s
}

func fieldNames(v cue.Value) []string {
	var n []string
	it, _ := v.Fields(cue.Optional(true))
	for it.Next() {
		n = append(n, strings.TrimRight(it.Selector().String(), "?!"))
	}
	return n
}

func nearest(name string, v cue.Value) string {
	best, bd := "", 3
	for _, f := range fieldNames(v) {
		if d := lev(name, f); d < bd {
			best, bd = f, d
		}
	}
	if best == "" {
		return "."
	}
	return ", or rename it to " + best + "."
}

func lev(a, b string) int {
	d := make([]int, len(b)+1)
	for j := range d {
		d[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := d[0]
		d[0] = i
		for j := 1; j <= len(b); j++ {
			t := d[j]
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			d[j] = min(d[j]+1, d[j-1]+1, prev+c)
			prev = t
		}
	}
	return d[len(b)]
}

// ---------------------------------------------------------------------------------------------------------------
// JSON Schema export for MCP tool inputs and forms.

func schemas(ctx *cue.Context, model cue.Value) {
	fmt.Println("\n== JSON Schema export")
	for _, mode := range []string{"generate", "flatten", "own"} {
		fmt.Println("-- mode:", mode)
		for _, name := range []string{"#Item", "#Requirement", "#StepItem"} {
			v := model.LookupPath(cue.ParsePath(name))
			t0 := time.Now()
			var m map[string]any
			bare := false
			if mode == "own" {
				m = ownSchema(v)
				m["$schema"] = "https://json-schema.org/draft/2020-12/schema"
			} else {
				src := v
				if mode == "flatten" {
					src = flat(ctx, v)
				}
				expr, err := jsonschema.Generate(src, &jsonschema.GenerateConfig{})
				must(err)
				b, err := ctx.BuildExpr(expr).MarshalJSON()
				must(err)
				must(json.Unmarshal(b, &m))
				bare = strings.Contains(string(b), "description")
				addDocs(m, v)
			}
			dt := time.Since(t0)
			out, _ := json.MarshalIndent(m, "", "  ")
			fn := "out/" + mode + "/" + strings.TrimPrefix(name, "#") + ".schema.json"
			os.MkdirAll("out/"+mode, 0o755)
			os.WriteFile(fn, out, 0o644)
			fmt.Printf("%s: %d bytes, %v, descriptions from Generate=%v, after addDocs=%v\n", name, len(out), dt, bare, strings.Count(string(out), "description"))

			// A standard validator (santhosh-tekuri/jsonschema v6, draft 2020-12) must accept the schema.
			c := sjs.NewCompiler()
			var doc any
			must(json.Unmarshal(out, &doc))
			must(c.AddResource(fn, doc))
			sch, err := c.Compile(fn)
			if err != nil {
				fmt.Println("  validator refuses schema:", err)
				continue
			}
			for _, f := range []string{"items/F43.md", "items/F44-bad.md", "items/S1-bad.md"} {
				if templateFor(model, filepath.Base(f)).Path().String() != v.Path().String() {
					continue
				}
				src, _ := os.ReadFile(f)
				fm, _ := frontMatter(src)
				var inst any
				ye, _ := yaml.Extract(f, fm)
				jb, _ := ctx.BuildFile(ye).MarshalJSON()
				json.Unmarshal(jb, &inst)
				err := sch.Validate(inst)
				n := 0
				if ve, ok := err.(*sjs.ValidationError); ok {
					n = countLeaves(ve)
					fmt.Printf("  %s: validator errors=%d\n%s\n", f, n, indent(ve.Error()))
				} else {
					fmt.Printf("  %s: validator ok=%v\n", f, err == nil)
				}
			}
		}
	}
	// OpenAPI keeps the doc comments as description by itself.
	v := model.LookupPath(cue.ParsePath("#Requirement"))
	_ = v
	f, err := openapi.Generate(model, &openapi.Config{ExpandReferences: true})
	if err != nil {
		fmt.Println("openapi:", oneLine(err))
		return
	}
	b, _ := format.Node(f)
	fmt.Printf("openapi: %d bytes, descriptions=%d\n", len(b), strings.Count(string(b), "description"))
}

func countLeaves(e *sjs.ValidationError) int {
	if len(e.Causes) == 0 {
		return 1
	}
	n := 0
	for _, c := range e.Causes {
		n += countLeaves(c)
	}
	return n
}

func indent(s string) string { return "    " + strings.ReplaceAll(s, "\n", "\n    ") }

// addDocs copies each field's doc comment into the schema as description. Generate drops them in v0.15.4.
func addDocs(m map[string]any, v cue.Value) {
	if d := docOf(v); d != "" {
		m["description"] = d
	}
	props, _ := m["properties"].(map[string]any)
	it, _ := v.Fields(cue.Optional(true))
	for it.Next() {
		name := strings.TrimRight(it.Selector().String(), "?!")
		p, ok := props[name].(map[string]any)
		if !ok {
			continue
		}
		if d := docOf(it.Value()); d != "" {
			p["description"] = d
		}
		if it.Value().IncompleteKind() == cue.StructKind {
			addDocs(p, it.Value())
		}
	}
}

func docOf(v cue.Value) string {
	var s []string
	for _, d := range v.Doc() {
		s = append(s, strings.TrimSpace(d.Text()))
	}
	return strings.Join(s, " ")
}

// flat evaluates a template and compiles the result again as one closed definition with no embedding.
func flat(ctx *cue.Context, v cue.Value) cue.Value {
	b, err := format.Node(v.Syntax(cue.Final(), cue.Optional(true), cue.Definitions(true), cue.Docs(true)))
	must(err)
	f := ctx.CompileString("#X: " + string(b)).LookupPath(cue.ParsePath("#X"))
	must(f.Err())
	return f
}

// checkItemWalk checks field by field, so one conflict does not hide the other errors. CUE still decides each
// value; SE only walks the fields.
func checkItemWalk(ctx *cue.Context, tmpl cue.Value, file string, src []byte) []finding {
	fm, first := frontMatter(src)
	expr, err := yaml.Extract(file, fm)
	if err != nil {
		return []finding{{File: file, Kind: "yaml", Remedy: err.Error()}}
	}
	data := ctx.BuildFile(expr)
	if data.Kind() != cue.StructKind { // an empty front matter is an empty item
		data = ctx.CompileString("{}")
	}
	var out []finding
	walk(tmpl, data, nil, file, first, &out)
	return out
}

func walk(tmpl, data cue.Value, path []string, file string, first int, out *[]finding) {
	at := func(p []string) string { return strings.Join(p, ".") }
	it, _ := data.Fields()
	for it.Next() {
		sel, dv := it.Selector(), it.Value()
		p := append(append([]string{}, path...), sel.String())
		line := dv.Pos().Line() + first - 1
		if !tmpl.Allows(sel) {
			*out = append(*out, finding{file, at(p), "unknown field", "one of " + strings.Join(fieldNames(tmpl), ", "),
				"Remove the field" + nearest(sel.String(), tmpl), line})
			continue
		}
		tv := tmpl.LookupPath(cue.MakePath(sel))
		if !tv.Exists() { // an optional field needs the optional selector
			tv = tmpl.LookupPath(cue.MakePath(sel.Optional()))
		}
		if !tv.Exists() { // allowed by a pattern
			tv = tmpl.LookupPath(cue.MakePath(cue.AnyString))
		}
		if tv.IncompleteKind() == cue.StructKind && dv.Kind() == cue.StructKind {
			walk(tv, dv, p, file, first, out)
			continue
		}
		if err := tv.Unify(dv).Validate(cue.Concrete(true)); err != nil {
			*out = append(*out, finding{file, at(p), "wrong value", fmt.Sprint(tv), "Change the value to match.", line})
		}
	}
	ti, _ := tmpl.Fields(cue.Optional(true))
	for ti.Next() {
		if ti.IsOptional() || data.LookupPath(cue.MakePath(ti.Selector())).Exists() {
			continue
		}
		if d, ok := ti.Value().Default(); ok && d.IsConcrete() && ti.FieldType()&cue.RequiredConstraint == 0 {
			continue
		}
		required := ti.FieldType()&cue.RequiredConstraint != 0 // a field marked with ! must be written in the item
		if !required && ti.Value().IsConcrete() && ti.Value().Kind() != cue.StructKind && ti.Value().Kind() != cue.ListKind {
			continue // a fixed value needs no entry
		}
		p := append(append([]string{}, path...), strings.TrimRight(ti.Selector().String(), "?!"))
		*out = append(*out, finding{file, at(p), "missing field", fmt.Sprint(ti.Value()), "Add the field " + p[len(p)-1] + ".", first - 1})
	}
}

// ownSchema writes JSON Schema from the evaluated template: a small walker over the subset templates use.
func ownSchema(v cue.Value) map[string]any {
	m := map[string]any{}
	if d := docOf(v); d != "" {
		m["description"] = d
	}
	if d, ok := v.Default(); ok && d.IsConcrete() {
		var x any
		d.Decode(&x)
		m["default"] = x
	}
	switch k := v.IncompleteKind(); {
	case k == cue.StructKind:
		m["type"] = "object"
		props, req := map[string]any{}, []string{}
		it, _ := v.Fields(cue.Optional(true))
		for it.Next() {
			name := strings.TrimRight(it.Selector().String(), "?!")
			props[name] = ownSchema(it.Value())
			_, hasDef := it.Value().Default()
			if !it.IsOptional() && !hasDef {
				req = append(req, name)
			}
		}
		m["properties"] = props
		if len(req) > 0 {
			m["required"] = req
		}
		if !v.Allows(cue.Str("__no_such_field__")) {
			m["additionalProperties"] = false
		}
	case k == cue.ListKind:
		m["type"] = "array"
		m["items"] = ownSchema(v.LookupPath(cue.MakePath(cue.AnyIndex)))
		if v.Unify(v.Context().CompileString("[]")).Err() != nil {
			m["minItems"] = 1
		}
	default:
		if enum := enumOf(v); enum != nil {
			m["enum"] = enum
			break
		}
		switch k {
		case cue.StringKind:
			m["type"] = "string"
		case cue.IntKind:
			m["type"] = "integer"
		case cue.NumberKind, cue.FloatKind:
			m["type"] = "number"
		case cue.BoolKind:
			m["type"] = "boolean"
		}
		var patterns []string
		constraints(v, m, &patterns)
		if len(patterns) == 1 {
			m["pattern"] = patterns[0]
		} else if len(patterns) > 1 {
			var all []any
			for _, p := range patterns {
				all = append(all, map[string]any{"pattern": p})
			}
			m["allOf"] = all
		}
	}
	return m
}

func enumOf(v cue.Value) []any {
	op, args := v.Expr()
	if op != cue.OrOp {
		if v.IsConcrete() && v.IncompleteKind()&(cue.StringKind|cue.IntKind|cue.BoolKind) != 0 {
			var x any
			v.Decode(&x)
			return []any{x}
		}
		return nil
	}
	var out []any
	for _, a := range args {
		if !a.IsConcrete() {
			return nil
		}
		var x any
		a.Decode(&x)
		out = append(out, x)
	}
	return out
}

func constraints(v cue.Value, m map[string]any, patterns *[]string) {
	op, args := v.Expr()
	switch op {
	case cue.AndOp:
		for _, a := range args {
			constraints(a, m, patterns)
		}
	case cue.RegexMatchOp:
		s, _ := args[0].String()
		*patterns = append(*patterns, s)
	case cue.NotEqualOp:
		if s, err := args[0].String(); err == nil && s == "" {
			m["minLength"] = 1
		}
	case cue.GreaterThanEqualOp:
		n, _ := args[0].Int64()
		m["minimum"] = n
	case cue.GreaterThanOp:
		n, _ := args[0].Int64()
		m["exclusiveMinimum"] = n
	case cue.LessThanEqualOp:
		n, _ := args[0].Int64()
		m["maximum"] = n
	}
}
