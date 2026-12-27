package testsel

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/scanner"
	"go/token"
	"io"
	"maps"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The declarations of a Go file, for the question whether a change reaches a test (F29.b): a test is affected when a
// declaration that it uses changed, and not when only a file changed that its package is built from.

// decl is a declaration of a file: a function, a method, a type, a constant or a variable.
type decl struct {
	name  string // F, T.M, or init of a file and _ of a line with the file
	kind  string // func, method, type, const, var or init
	text  string // the hash of its code, with no comment and in the form of gofmt
	node  ast.Node
	like  ast.Node // of a constant with no value: the line whose value it repeats
	binds []string // the patterns of a //go:embed
	table []string // the elements of a generated list, each by its text: nil for any other declaration
}

// code gives the text of the node n in the form of gofmt, without comments.
func code(n any) string {
	var b bytes.Buffer
	_ = printer.Fprint(&b, token.NewFileSet(), n) // a set with no file: the places do not count, so a comment or a line break changes nothing
	return b.String()
}

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return string(h[:12])
}

// directive is a comment that go reads as code, or a line of SE for the tests of the file, such as "// se: suite-only".
var directive = regexp.MustCompile(`^//(go:|export |\s*\+build |\s*se: )`)

// generatedMark is the line of a generated file.
var generatedMark = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

// parsed is a file with its declarations. lines are the directives that hold for the whole file, such as //go:build.
type parsed struct {
	path  string
	file  *ast.File
	decls []decl
	lines string
}

// parseDecls reads the Go file p with the bytes b.
func parseDecls(fset *token.FileSet, p string, b []byte) (parsed, error) {
	f, err := parser.ParseFile(fset, p, b, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return parsed{}, err
	}
	out := parsed{path: p, file: f}
	binds := map[ast.Spec][]string{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, x := range g.Specs {
			doc := x.(*ast.ValueSpec).Doc
			if !g.Lparen.IsValid() {
				doc = g.Doc
			}
			if doc == nil {
				continue
			}
			for _, c := range doc.List {
				if r, ok := strings.CutPrefix(c.Text, "//go:embed "); ok {
					binds[x] = append(binds[x], strings.Fields(strings.ReplaceAll(r, `"`, ""))...)
				}
			}
		}
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if directive.MatchString(c.Text) && !strings.HasPrefix(c.Text, "//go:embed ") {
				out.lines += c.Text + "\n"
			}
		}
	}
	made := generatedMark.Match(b)
	for _, d := range f.Decls { // the C code of cgo stands in the comment of its import
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			for _, i := range g.Specs {
				if i := i.(*ast.ImportSpec); i.Path.Value == `"C"` {
					out.lines += g.Doc.Text() + i.Doc.Text()
				}
			}
		}
	}
	uncomment(f)
	base, from, starts, blanks := path.Base(p), importsOf(f), 0, 0
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			x := decl{name: d.Name.Name, kind: "func", node: d}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				x.name, x.kind = receiver(d.Recv.List[0].Type)+"."+x.name, "method"
			} else if x.name == "init" { // a file can have several
				starts++
				x.name, x.kind = fmt.Sprintf("init %s %d", base, starts), "init"
			}
			t := code(d) + from.of(d)
			if made && d.Body != nil && len(d.Body.List) == 1 {
				if r, ok := d.Body.List[0].(*ast.ReturnStmt); ok && len(r.Results) == 1 {
					x.table = elements(r.Results[0], from.of(d))
				}
			}
			x.text = hashOf(t)
			out.decls = append(out.decls, x)
		case *ast.GenDecl:
			ds := specs(d, base, binds, made, from)
			for i, x := range ds {
				if x.name == "_" { // var _ I = T{}: the compiler looks at it, and a call in it runs at the start
					ds[i].name = "_ " + base + " " + x.text // it is no user's
					if x.kind == "init" {
						blanks++
						ds[i].name = fmt.Sprintf("_ %s %d", base, blanks)
					}
				}
			}
			out.decls = append(out.decls, ds...)
		}
	}
	return out, nil
}

// imported gives by the name of a package in a file its import path. An import with no name of its own stands under each name
// that its path can mean: the last part, also with no version (m/x/v2, yaml.v3) or prefix (go-x).
type imported map[string]string

var version = regexp.MustCompile(`^v\d+$`)

func importsOf(f *ast.File) imported {
	out := imported{}
	for _, i := range f.Imports {
		p, _ := strconv.Unquote(i.Path.Value)
		if i.Name != nil {
			out[i.Name.Name] = p
			continue
		}
		last := path.Base(p)
		if version.MatchString(last) {
			last = path.Base(path.Dir(p))
		}
		name, _, _ := strings.Cut(last, ".")
		out[last], out[name], out[strings.TrimPrefix(name, "go-")] = p, p, p
	}
	return out
}

// of gives the import paths that the declaration n uses: the same text with another import is other code.
func (m imported) of(n ast.Node) string {
	var out []string
	ast.Inspect(n, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := s.X.(*ast.Ident); ok && m[x.Name] != "" {
				out = append(out, m[x.Name])
			}
		}
		return true
	})
	if m["."] != "" {
		out = append(out, m["."])
	}
	return strings.Join(slices.Compact(slices.Sorted(slices.Values(out))), " ")
}

// specs gives the declarations of a const, var, type or import. A constant with no value repeats the one before it, and
// iota gives the line its place: both stand in the text of the constant.
func specs(d *ast.GenDecl, base string, binds map[ast.Spec][]string, made bool, from imported) []decl {
	var out []decl
	var like *ast.ValueSpec
	for n, s := range d.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			out = append(out, decl{name: s.Name.Name, kind: "type", text: hashOf(code(s) + from.of(s)), node: s})
		case *ast.ImportSpec:
			if s.Name != nil && s.Name.Name == "_" { // it runs the init of the package
				out = append(out, decl{name: "_ " + base + " " + s.Path.Value, kind: "init", text: s.Path.Value, node: s})
			}
		case *ast.ValueSpec:
			t := code(s) + from.of(s)
			if d.Tok == token.CONST {
				if s.Type != nil || len(s.Values) > 0 {
					like = s
				} else if like != nil {
					t += "\n" + code(like) + from.of(like)
				}
				if strings.Contains(t, "iota") {
					t += fmt.Sprint("\n", n)
				}
			}
			for i, n := range s.Names {
				x := decl{name: n.Name, kind: d.Tok.String(), text: hashOf(t), node: s, binds: binds[s]}
				switch {
				case d.Tok == token.CONST:
					if like != nil && like != s {
						x.like = like
					}
				case n.Name == "_" && calls(s):
					x.kind = "init"
				case made && i < len(s.Values):
					x.table = elements(s.Values[i], from.of(s))
				}
				out = append(out, x)
			}
		}
	}
	return out
}

// calls says whether a value of the variables runs code: a call, but not the conversion (*T)(nil).
func calls(s *ast.ValueSpec) bool {
	found := false
	for _, v := range s.Values {
		ast.Inspect(v, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if _, conv := c.Fun.(*ast.ParenExpr); !conv {
					found = true
				}
			}
			return !found
		})
	}
	return found
}

// elements gives the elements of a list, a map or a struct that is written out, each by its text, after its type and the
// imports that it uses; nil for any other value.
func elements(e ast.Expr, from string) []string {
	l, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	out := []string{code(l.Type) + " " + from}
	for _, x := range l.Elts {
		out = append(out, code(x))
	}
	return out
}

// receiver gives the name of the type of a method.
func receiver(e ast.Expr) string {
	for {
		switch t := e.(type) {
		case *ast.StarExpr:
			e = t.X
		case *ast.ParenExpr:
			e = t.X
		case *ast.IndexExpr:
			e = t.X
		case *ast.IndexListExpr:
			e = t.X
		case *ast.Ident:
			return t.Name
		default:
			return "?"
		}
	}
}

// uncomment takes the comments out of the file f.
func uncomment(f *ast.File) {
	f.Comments, f.Doc = nil, nil
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			n.Doc = nil
		case *ast.GenDecl:
			n.Doc = nil
		case *ast.TypeSpec:
			n.Doc, n.Comment = nil, nil
		case *ast.ValueSpec:
			n.Doc, n.Comment = nil, nil
		case *ast.ImportSpec:
			n.Doc, n.Comment = nil, nil
		case *ast.Field:
			n.Doc, n.Comment = nil, nil
		}
		return true
	})
}

// fileDiff gives what changed between two versions of a Go file: the names of the declarations that changed or are
// gone, and those that are new. grown are the generated tables that only gained elements. A changed directive of the file
// changes each declaration in it.
type fileDiff struct {
	changed, gone, fresh, grown []decl
}

func diffDecls(old, now parsed) fileDiff {
	var out fileDiff
	was := map[string]decl{}
	for _, d := range old.decls {
		was[d.name] = d
	}
	here := map[string]bool{}
	for _, d := range now.decls {
		here[d.name] = true
		o, ok := was[d.name]
		switch {
		case !ok:
			out.fresh = append(out.fresh, d)
		case old.lines != now.lines:
			out.changed = append(out.changed, d)
		case o.text == d.text && slices.Equal(o.binds, d.binds):
		case d.table != nil && o.table != nil && onlyMore(o.table, d.table):
			out.grown = append(out.grown, d)
		default:
			out.changed = append(out.changed, d)
		}
	}
	for _, d := range old.decls {
		if !here[d.name] {
			out.gone = append(out.gone, d)
		}
	}
	return out
}

// onlyMore says whether now has each element of old in its order, and more.
func onlyMore(old, now []string) bool {
	i := 0
	for _, e := range now {
		if i < len(old) && old[i] == e {
			i++
		}
	}
	return i == len(old)
}

// dataFile says whether the file p holds entries, so that a new one changes no old one.
func dataFile(p string) bool {
	return slices.Contains([]string{".yaml", ".yml", ".json", ".cue"}, path.Ext(p))
}

// entriesOnly says whether the data now of the file p has all of old, and new entries beside it: elements of a list, or
// keys with a list or a map of their own beside others such. What is added inside an entry that was there changes it.
func entriesOnly(p string, old, now []byte) bool {
	if len(old) == 0 {
		return true
	}
	if path.Ext(p) == ".cue" {
		return newBlocks(string(old), string(now))
	}
	a, no := documents(old)
	b, bad := documents(now)
	return no == nil && bad == nil && slices.EqualFunc(a, b, func(o, n any) bool { return grew(o, n, true) })
}

// documents gives the documents of a yaml or json file.
func documents(b []byte) (out []any, err error) {
	d := yaml.NewDecoder(bytes.NewReader(b))
	for {
		var v any
		if err := d.Decode(&v); err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
}

// grew says whether now is old with new entries. top says that old is a document.
func grew(old, now any, top bool) bool {
	switch o := old.(type) {
	case []any:
		n, ok := now.([]any)
		i := 0
		for _, e := range n {
			if i < len(o) && reflect.DeepEqual(o[i], e) {
				i++
			}
		}
		return ok && i == len(o)
	case map[string]any:
		n, ok := now.(map[string]any)
		if !ok || len(n) < len(o) {
			return false
		}
		holds := func(v any) bool { // it can hold entries
			switch v.(type) {
			case []any, map[string]any:
				return true
			}
			return false
		}
		if !top && slices.ContainsFunc(slices.Collect(maps.Values(o)), func(v any) bool { return !holds(v) }) {
			return reflect.DeepEqual(old, now) // an entry with its fields
		}
		for k, v := range o {
			if w, there := n[k]; !there || !grew(v, w, false) {
				return false
			}
		}
		for k, v := range n {
			if _, there := o[k]; !there && !holds(v) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(old, now)
}

// cueName gives the names before the block that a line of a cue file opens: #values: "a": {.
func cueName(l string) []string {
	head, _, _ := strings.Cut(l, "{")
	var out []string
	for _, n := range strings.Split(head, ": ") {
		if n = strings.Trim(n, ": \t\"?!"); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// joined says whether cue joins the blocks of the names a and b: one is the start of the other.
func joined(a, b []string) bool {
	n := min(len(a), len(b))
	return n > 0 && slices.Equal(a[:n], b[:n])
}

// cueBlock is a block of a cue file: where it stands, and whether each line of its own opens one.
type cueBlock struct {
	up     *cueBlock
	blocks bool
}

// newBlocks says whether now is old with whole blocks added, each at the top or in a block that holds only blocks. Blank
// lines and comments count for nothing.
func newBlocks(old, now string) bool {
	lines := func(s string) (out []string) {
		for _, l := range strings.Split(s, "\n") {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "//") {
				out = append(out, l)
			}
		}
		return out
	}
	was := lines(old)
	at := make([]*cueBlock, len(was)+1) // the block that each line of old stands in
	names := map[*cueBlock][][]string{}
	in := &cueBlock{blocks: true}
	for i, l := range was {
		opens, ends := strings.Count(l, "{"), strings.Count(l, "}")
		if strings.HasPrefix(l, "}") && ends > opens && in.up != nil {
			in = in.up
			at[i] = in
			continue
		}
		at[i] = in
		names[in] = append(names[in], cueName(l))
		if opens <= ends {
			in.blocks = in.blocks && in.up == nil
		} else {
			in = &cueBlock{up: in, blocks: true}
		}
	}
	at[len(was)] = in
	i, depth := 0, 0
	for _, l := range lines(now) {
		if depth == 0 && i < len(was) && was[i] == l {
			i++
			continue
		}
		place := at[i]
		if i < len(was) && strings.HasPrefix(was[i], "}") { // before the end of a block is in the block
			place = at[max(i-1, 0)]
			if i > 0 && strings.Count(was[i-1], "{") > strings.Count(was[i-1], "}") {
				return false // a block that was empty
			}
		}
		if depth == 0 && !place.blocks || depth == 0 && !strings.Contains(l, "{") {
			return false
		}
		if depth == 0 && slices.ContainsFunc(names[place], func(n []string) bool { return joined(n, cueName(l)) }) {
			return false // cue joins two blocks of one name
		}
		if depth += strings.Count(l, "{") - strings.Count(l, "}"); depth < 0 {
			return false
		}
	}
	return i == len(was) && depth == 0
}

// readsMark is the line of a test file with the files that its tests read as a whole: "// se: reads <pattern>...". A
// pattern is a path from the folder of the file; * stands for one folder or a part of a name.
var readsMark = regexp.MustCompile(`(?m)^\s*// se: reads (.+)$`)

// readsOf gives the patterns of the test file p with the bytes b, as paths of the repository.
func readsOf(p string, b []byte) []string {
	var out []string
	for _, m := range readsMark.FindAllSubmatch(b, -1) {
		for _, w := range strings.Fields(string(m[1])) {
			out = append(out, path.Join(path.Dir(p), w))
		}
	}
	return out
}

// codeComment is a comment that is more than one: go, a tool or SE reads it, or go test compares it (the output of an example).
var codeComment = regexp.MustCompile(`(?i)^//[a-z0-9]+:[a-z0-9]|^//(?:line|export|extern) |^//\s*(?:\+build|se:)|^/\*line |^// Code generated `)

// exampleOutput starts the output of an example: go test compares each line of it.
var exampleOutput = regexp.MustCompile(`(?i)^/[/*]\s*(?:unordered\s+)?output:`)

// sameCode says whether two texts of a Go file differ at most in comments, spaces and line ends. In doubt they do not: so in
// a file with cgo, whose C code stands in a comment.
func sameCode(old, now []byte) bool {
	a, ok := codeTokens(old)
	b, too := codeTokens(now)
	return ok && too && slices.Equal(a, b)
}

// codeTokens gives the tokens of a Go file, with the comments that are code; false when it does not read, or has cgo.
func codeTokens(text []byte) (out []string, ok bool) {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile("", fset.Base(), len(text)), text, func(token.Position, string) {}, scanner.ScanComments)
	output := false // in the comment of an example, each line after "Output:" counts
	for {
		_, t, lit := s.Scan()
		switch {
		case t == token.EOF:
			return out, s.ErrorCount == 0
		case t == token.COMMENT:
			output = output || exampleOutput.MatchString(lit)
			if output || codeComment.MatchString(lit) {
				out = append(out, lit)
			}
			continue
		case t == token.SEMICOLON:
			lit = "" // one that stands there, or the end of a line
		case t == token.STRING && lit == `"C"`:
			return nil, false
		case (t == token.RPAREN || t == token.RBRACE) && len(out) > 0 && out[len(out)-1] == ";":
			out = out[:len(out)-1] // a line end before it
		}
		output = output && t == token.SEMICOLON
		out = append(out, t.String()+lit)
	}
}
