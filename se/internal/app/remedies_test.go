package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"iter"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/help"
	"se/internal/msg"
	"se/internal/process"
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
	out := []string{errid.HubPortNone.String(), errid.HubPortTaken.String(), errid.HubPortConfig.String()}
	for k := range checks.Settings() {
		if id, ok := strings.CutPrefix(k, "rule."); ok && strings.HasSuffix(id, ".on") && id != "all.on" {
			out = append(out, strings.TrimSuffix(id, ".on"))
		}
	}
	for _, fs := range s.files {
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
		if links {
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
	daemon(t, x)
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

// A remedy that cannot be followed is an error. Each command that a remedy of the code or of a manifest names runs:
// se knows it, an element answers it, and it takes the flags that the remedy gives.
func TestEachCommandOfARemedyRuns(t *testing.T) {
	x, _ := world(t, true)
	daemon(t, x)
	defer answering(t, x)()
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
		for _, e := range m.Errors {
			remedies = append(remedies, e.Remedy)
		}
	}
	command := regexp.MustCompile(`(?:^|[^-\w/.~])se ([a-z][^;,()]*)`)
	flag := regexp.MustCompile(`--[a-z][a-z-]*`)
	ran := map[string]bool{}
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
			code, _, errs := run(x, "", strings.Fields(name)...)
			dead := code == 3 || strings.Contains(errs, "unknown command") || strings.Contains(errs, "is not a shell command")
			if dead {
				t.Errorf("the remedy %q cannot be followed: se %s: %d %s", r, name, code, errs)
			}
		}
	}
	if len(ran) < 15 {
		t.Errorf("only %d commands ran: %v", len(ran), ran)
	}
}

// Q17.a: a remedy that needs an install names the setup command. The parts of SE get one version only by an install, so
// each remedy of a manifest that asks for one version names RUNME setup, with a command that it has.
func TestARemedyThatNeedsAnInstallNamesTheSetupCommand(t *testing.T) {
	reg, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	setup, met := regexp.MustCompile(`\bRUNME setup (install|upgrade|repair)\b`), 0
	for _, m := range reg {
		for _, e := range m.Errors {
			if !strings.Contains(e.Remedy, "one version") {
				continue
			}
			met++
			if !setup.MatchString(e.Remedy) {
				t.Errorf("%s: the remedy %q names no setup command", e.ID, e.Remedy)
			}
		}
	}
	if met == 0 {
		t.Error("no remedy asks for one version: the test looks at nothing")
	}
}

// inText is a command of SE as a text names it: se <words> in a shell, /se:<words> in a session.
var inText = regexp.MustCompile(`(^|[^\w./:">-])(se |/se:|/se-)([a-z][a-z0-9-]*)((?: [a-z][a-z0-9-]*)*)`)

// prose gives the words that go on after se or after a command's name and name nothing: "se reads", "se push again".
// The hub is no command for a person; the group tool holds no command today.
func prose() []string {
	return strings.Fields("again and as at belongs binary call can command does for from gave gives goes has hub in inside is it " +
		"lists may merges needs of on once or over prints program proposes reads runs says sent starts takes then there to tool " +
		"true until when where which with works writes")
}

// deadCommand gives why the command that a text names does not run, "" when it does. A command of the manifests must
// declare the place; a word after one that takes no words must be prose.
func deadCommand(line cli.Line, old []string, sign, first, rest string) string {
	words := append([]string{first}, strings.Fields(rest)...)
	place := resolve.PlaceShell
	if sign != "se " {
		place = resolve.PlaceSession
	}
	if sign == "/se-" { // the one that Prompt answers
		if first == "config" {
			return ""
		}
		return "no typed command has the name"
	}
	name, ok := line.Find(words)
	if !ok && slices.Contains(prose(), first) {
		return ""
	}
	switch {
	case !ok && place == resolve.PlaceShell && slices.Contains(old, first):
		return ""
	case !ok && slices.ContainsFunc(line.Tools.In(place), func(t resolve.Tool) bool { return strings.HasPrefix(t.Name, first+" ") }):
		return "" // the group: se cfg
	case !ok:
		return "no command has the name"
	}
	t, _ := line.Tools.Get(name)
	after := words[len(strings.Fields(name)):]
	switch {
	case !t.In(place):
		return "the command is not offered there"
	case len(after) > 0 && !slices.Contains(prose(), after[0]) &&
		!slices.ContainsFunc(t.Inputs, func(in resolve.Input) bool { return in.Positional }):
		return "the command takes no word " + after[0]
	}
	return ""
}

// Each command that a text of SE names is one that runs: a remedy that sends a person or an agent to a command
// that does not exist is a dead end. The texts are the string literals of the program, the manifests and the agent
// files.
func TestTheCommandsOfTheTextsExist(t *testing.T) {
	x, _ := world(t, true)
	line, err := commandLine(x)
	if err != nil {
		t.Fatal(err)
	}
	var old []string
	for _, c := range oldTools() {
		old = append(old, strings.Fields(c.Name)[0])
	}
	small, probs := process.Installed(process.Small)
	if len(probs) > 0 {
		t.Fatal(probs)
	}
	for _, u := range small.Uses() { // the agent file names the steps of a new project
		old = append(old, u.ID)
	}
	seen := 0
	check := func(where, text string) {
		for _, m := range inText.FindAllStringSubmatch(text, -1) {
			seen++
			if why := deadCommand(line, old, m[2], m[3], m[4]); why != "" {
				t.Errorf("%s names %q: %s", where, strings.TrimSpace(m[2]+m[3]+m[4]), why)
			}
		}
	}
	const root = "../.."
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if d.Name() == "testdata" || d.Name() == "testkit" || d.Name() == "fixtures" || rel == "tests" || strings.HasPrefix(d.Name(), ".") && rel != "." {
				return filepath.SkipDir
			}
			return nil
		case strings.HasSuffix(p, "_test.go"):
			return nil
		case strings.HasSuffix(p, ".go"):
			set := token.NewFileSet()
			f, err := parser.ParseFile(set, p, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
					s, _ := strconv.Unquote(l.Value)
					check(rel+":"+strconv.Itoa(set.Position(l.Pos()).Line), s)
				}
				return true
			})
		case d.Name() == "module.yaml" || strings.HasPrefix(rel, "internal/agent/") && strings.HasSuffix(p, ".md"):
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for i, l := range strings.Split(string(b), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(l), "#") {
					check(rel+":"+strconv.Itoa(i+1), l)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 100 {
		t.Errorf("the scan met %d commands: it does not read the texts", seen)
	}
}

// ER1.3, new 6.5 sentence: an error about a setting starts with its ID, which se help explains.
func TestSettingsRefusalShowsItsID(t *testing.T) {
	x, _ := world(t, true)
	daemon(t, x)
	defer answering(t, x)()
	code, _, errs := run(x, "", "cfg", "get", "no.such.key")
	if want := "se: refused: cfg-008: no setting has the key no.such.key"; code != 2 || !strings.HasPrefix(errs, want) {
		t.Errorf("%d %q; want 2 and %q", code, errs, want)
	}
}
