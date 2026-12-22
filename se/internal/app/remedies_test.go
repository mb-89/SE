package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"iter"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/help"
	"se/internal/io/localdoor"
	"se/internal/msg"
	"se/internal/resolve"
)

// source is the product's Go code (se/internal and se/cmd, no test).
type source struct {
	files  map[string][]*ast.File // a folder -> its files
	params map[string]int         // a function's name -> the place of its parameter remedy
}

func product(t *testing.T) source {
	t.Helper()
	s := source{files: map[string][]*ast.File{}, params: map[string]int{}}
	set := token.NewFileSet()
	for _, root := range []string{"..", "../../cmd"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") ||
				strings.Contains(filepath.ToSlash(p), "/testkit/") {
				return err
			}
			f, err := parser.ParseFile(set, p, nil, parser.SkipObjectResolution)
			if err == nil {
				s.files[filepath.Dir(p)] = append(s.files[filepath.Dir(p)], f)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for f := range s.each() {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			at := 0
			for _, field := range fn.Type.Params.List {
				for _, n := range field.Names {
					if n.Name == "remedy" {
						s.params[fn.Name.Name] = at
					}
					at++
				}
			}
		}
	}
	return s
}

// each gives every file of the source.
func (s source) each() iter.Seq[*ast.File] {
	return func(yield func(*ast.File) bool) {
		for _, fs := range s.files {
			for _, f := range fs {
				if !yield(f) {
					return
				}
			}
		}
	}
}

// text gives the text of an expression: its string literals, with <value> for each part the program fills in.
func text(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.BasicLit:
		s, _ := strconv.Unquote(x.Value)
		return s
	case *ast.BinaryExpr:
		return text(x.X) + text(x.Y)
	case *ast.ParenExpr:
		return text(x.X)
	case *ast.CallExpr:
		if len(x.Args) > 0 {
			if l, ok := x.Args[0].(*ast.BasicLit); ok && l.Kind == token.STRING { // Sprintf
				return regexp.MustCompile(`%[a-z]`).ReplaceAllString(text(l), "<value>")
			}
		}
	}
	return "<value>"
}

// remedies gives the text of each remedy in the code: a field Remedy, and an argument for a parameter remedy.
func (s source) remedies() []string {
	var out []string
	for f := range s.each() {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.KeyValueExpr:
				if k, ok := x.Key.(*ast.Ident); ok && k.Name == "Remedy" {
					out = append(out, text(x.Value))
				}
			case *ast.CallExpr:
				name := ""
				switch fn := x.Fun.(type) {
				case *ast.Ident:
					name = fn.Name
				case *ast.SelectorExpr:
					name = fn.Sel.Name
				}
				if i, ok := s.params[name]; ok && i < len(x.Args) {
					out = append(out, text(x.Args[i]))
				}
			}
			return true
		})
	}
	return out
}

// rules gives the rules that a finding or a refusal links to with se help <rule>: the constants named after a rule in
// each package that writes such a link, the rules of the check levels and the refusals of the local door.
func (s source) rules() []string {
	named := regexp.MustCompile(`^[rR]ule[A-Z]|[a-z]Rule$`)
	out := []string{localdoor.IDNone, localdoor.IDTaken, localdoor.IDConfig}
	for k := range checks.Settings() {
		if id, ok := strings.CutPrefix(k, "rule."); ok && strings.HasSuffix(id, ".on") && id != "all.on" {
			out = append(out, strings.TrimSuffix(id, ".on"))
		}
	}
	for dir, fs := range s.files {
		links := false
		var found []string
		for _, f := range fs {
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.BasicLit:
					links = links || x.Value == `"se help "`
				case *ast.SelectorExpr: // checks.New writes the link
					on, ok := x.X.(*ast.Ident)
					links = links || ok && on.Name == "checks" && x.Sel.Name == "New"
				case *ast.ValueSpec:
					for i, e := range x.Values {
						if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING && named.MatchString(x.Names[i].Name) {
							found = append(found, text(l))
						}
					}
				}
				return true
			})
		}
		if links && filepath.Base(dir) != "designinput" { // the check on SE's own design inputs: only its tests run it
			out = append(out, found...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// A finding and a refusal link to se help <rule>. Each such rule, and each entry that an entry points to, has its own
// entry: a person who follows the link reads why the rule exists and what corrects it.
func TestEachHelpLinkLeadsToItsEntry(t *testing.T) {
	x, _ := world(t, true)
	_, stop, err := serveHelp(x)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	shell, err := x.Hub.Port(cli.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	topics := product(t).rules()
	if len(topics) < 50 {
		t.Fatalf("only %d rules found: %q", len(topics), topics)
	}
	reg, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range reg {
		for _, e := range m.Help {
			topics = append(topics, e.See...)
		}
	}
	slices.Sort(topics)
	for _, topic := range slices.Compact(topics) {
		ms, err := shell.Call(help.Name, &msg.Request{Kind: help.Name, Args: map[string]any{"question": topic},
			Actor: "person", Proof: "typed command"})
		if err != nil || len(ms) != 1 {
			t.Fatalf("se help %s: %v %v", topic, ms, err)
		}
		if a := ms[0].(*msg.Answer); a.Link != "se help "+topic {
			t.Errorf("se help %s has no entry of its own: %q; add one to the help: of the element's module.yaml", topic, a.Text)
		}
	}
}

// unanswered are the commands that a remedy names and that no element answers in this build. The list only shrinks.
func unanswered() map[string]string {
	return map[string]string{
		"new":     "no element answers project/new",
		"note":    "no element answers notes/add",
		"push":    "se push dev and se push release: the manifest took the name for the agent's tool se_push",
		"release": "no element answers release/start",
		"retro":   "the shell has no se retro: the manifest gives it to the session only",
	}
}

// prose are the words after se that start no command: the sentence speaks of the program.
func prose() []string {
	return []string{"and", "belongs", "binary", "for", "in", "may", "of", "on", "once", "program", "sent", "starts"}
}

// A remedy that cannot be followed is an error. Each command that a remedy of the code or of a manifest names runs:
// se knows it, an element answers it, and it takes the flags that the remedy gives.
func TestEachCommandOfARemedyRuns(t *testing.T) {
	x, _ := world(t, true)
	daemon(t, x)
	line, err := commandLine(x)
	if err != nil {
		t.Fatal(err)
	}
	remedies := product(t).remedies()
	reg, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range reg {
		for _, g := range m.Sentinel {
			remedies = append(remedies, g.Remedy)
		}
	}
	command := regexp.MustCompile(`(?:^|[^-\w/.~])se ([a-z][^;,()]*)`)
	flag := regexp.MustCompile(`--[a-z][a-z-]*`)
	open, ran := unanswered(), map[string]bool{}
	for _, r := range remedies {
		for _, c := range command.FindAllStringSubmatch(r, -1) {
			words := strings.Fields(c[1])
			if slices.Contains(prose(), words[0]) {
				continue
			}
			name, usage := words[0], ""
			if n, ok := line.Find(words); ok {
				tool, _ := line.Tools.Get(n)
				name, usage = n, cli.Help(tool)
				for _, in := range tool.Inputs {
					usage += " --" + in.Name + " --" + strings.Join(in.Values, " --")
				}
				for _, in := range tool.Inputs { // the least that the command takes
					if in.Required && !ran[name] {
						name += map[string]string{"int": " 1"}[in.Type]
						if in.Type != "int" {
							name += " x"
						}
					}
				}
			} else if i := slices.IndexFunc(oldTools(), func(o oldTool) bool { return o.Name == name }); i >= 0 {
				usage = oldTools()[i].Help
			}
			for _, f := range flag.FindAllString(c[1], -1) {
				if !strings.Contains(usage, f) {
					t.Errorf("the remedy %q: se %s has no %s", r, name, f)
				}
			}
			if ran[name] {
				continue
			}
			ran[name] = true
			first := strings.Fields(name)[0]
			code, _, errs := run(x, "", strings.Fields(name)...)
			dead := code == 3 || strings.Contains(errs, "unknown command") || strings.Contains(errs, "is not a shell command")
			if why, listed := open[first]; dead && !listed {
				t.Errorf("the remedy %q cannot be followed: se %s: %d %s", r, name, code, errs)
			} else if !dead && listed {
				t.Errorf("se %s answers now: take it off the list (%s)", first, why)
			}
		}
	}
	if len(ran) < 15 {
		t.Errorf("only %d commands ran: %v", len(ran), ran)
	}
}
