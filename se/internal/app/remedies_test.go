package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/resolve"
)

// inText is a command of SE as a text names it: se <words> in a shell, /se:<words> in a session.
var inText = regexp.MustCompile(`(^|[^\w./:">-])(se |/se:|/se-)([a-z][a-z0-9-]*)((?: [a-z][a-z0-9-]*)*)`)

// prose gives the words that go on after se or after a command's name and name nothing: "se reads", "se push again".
// The hub is no command for a person; the group tool holds no command today.
func prose() []string {
	return strings.Fields("again and as at belongs binary call can command does for from gave gives goes has hub in inside is it " +
		"lists may merges needs of on once or over prints program proposes reads runs says sent starts takes then to tool " +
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
	if sign == "/se-" {
		return "no typed command starts with /se-"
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
	seen := 0
	check := func(where, text string) {
		if text == "/se-config " { // the start of the old typed command, which the reader of old transcripts looks for
			return
		}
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
