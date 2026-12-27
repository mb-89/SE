package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/testkit/real"
)

// agentStarts are the files of tests and test kits that name the program of the real agent where a program is found or
// started, each with the reason why no run of it is paid by surprise.
func agentStarts() map[string]string {
	return map[string]string{
		"internal/testkit/real/agent.go":        "the one door: SE_PAID=1, or no way to a model",
		"tests/judged_test.go":                  "the release tier, SE_SUITE=1: judged tests and agent runs",
		"tests/stories/machine_test.go":         "says whether an agent is there; it is the real one with SE_PAID=1 only",
		"tests/stories/realagent_test.go":       "the agent of a walk, which machine_test.go gives",
		"tests/stories/replay_test.go":          "SE_REPLAY=1 with SE_PAID=1, and a ceiling of dollars",
		"tests/memory_test.go":                  "the fake of the programs door",
		"internal/io/programs/on_test.go":       "a script that the test writes",
		"internal/io/programs/contract_test.go": "the fake of the programs door",
	}
}

// startsAgent gives the places in f where the program of the agent is the first text of a call that finds or starts a
// program.
func startsAgent(fset *token.FileSet, f *ast.File) (lines []int) {
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := ""
		switch x := c.Fun.(type) {
		case *ast.SelectorExpr:
			name = x.Sel.Name
		case *ast.Ident:
			name = x.Name
		}
		if !slices.Contains([]string{"LookPath", "Command", "CommandContext", "StartProcess", "Exec", "ForkExec", "Run", "Tool", "Interactive", "Sealed", "Detached", "OnPath", "find"}, name) {
			return true
		}
		for _, a := range c.Args {
			l, ok := a.(*ast.BasicLit)
			if !ok || l.Kind != token.STRING {
				continue
			}
			s, _ := strconv.Unquote(l.Value)
			if base := strings.TrimSuffix(filepath.Base(filepath.ToSlash(strings.Fields(s + " .")[0])), ".exe"); base == "claude" {
				lines = append(lines, fset.Position(l.Pos()).Line)
			}
			break // the first text names the program
		}
		return true
	})
	return lines
}

// A start of the real agent with a prompt is paid. So no test and no test kit finds that program by itself: it asks
// real.PaidAgent, which wants SE_PAID=1, or real.FreeAgent, which leaves no way to a model.
func TestNoTestStartsThePaidAgentByItself(t *testing.T) {
	allowed, met := agentStarts(), map[string]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("..", p)
		rel = filepath.ToSlash(rel)
		kit := strings.HasPrefix(rel, "internal/testkit/") || strings.HasPrefix(rel, "tests/") || strings.HasPrefix(rel, "tools/")
		if d.IsDir() || !strings.HasSuffix(p, ".go") || !kit && !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if ls := startsAgent(fset, f); len(ls) > 0 {
			if met[rel] = true; allowed[rel] == "" {
				t.Errorf("%s:%v finds or starts the real agent by itself; take real.PaidAgent, or real.FreeAgent where no model is asked", rel, ls)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for p := range allowed {
		if !met[p] {
			t.Errorf("%s starts no agent any more: take it off the list", p)
		}
	}
}

// The job "real" of battery.yml sets SE_REAL=1 and no SE_PAID, and fails on a skipped test that asks for SE_REAL=1. So the
// reason of a paid test does not.
func TestPaidSkipPassesTheRealJob(t *testing.T) {
	if strings.Contains(real.PaidSkip, "SE_REAL=1") || !strings.Contains(real.PaidSkip, real.PaidEnv+"=1") {
		t.Errorf("the reason %q: name %s=1, and not SE_REAL=1", real.PaidSkip, real.PaidEnv)
	}
}

// SE_REAL=1 alone starts no paid session.
func TestRealAloneIsNotPaid(t *testing.T) {
	for _, c := range []struct {
		real, paid string
		want       bool
	}{{"1", "", false}, {"1", "0", false}, {"", "1", false}, {"1", "1", true}} {
		t.Setenv("SE_REAL", c.real)
		t.Setenv(real.PaidEnv, c.paid)
		if got := real.Paid(); got != c.want {
			t.Errorf("SE_REAL=%q SE_PAID=%q: paid %v; want %v", c.real, c.paid, got, c.want)
		}
	}
}
