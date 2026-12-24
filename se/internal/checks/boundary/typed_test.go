package boundary

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// typedLine finds where a command begins that a text tells somebody to type, and lineEnd where it ends.
var (
	typedLine = regexp.MustCompile("(?:^|[\\s(`'])(?:git|gh|se|cd|node) (?:[^A-Z]|$)")
	lineEnd   = regexp.MustCompile("[;,:)`\\n]")
	verb      = regexp.MustCompile(`%[-+# 0-9.]*(?:\[\d+\])?[a-z]`)
)

// open says whether a command that is typed goes on at the end of text; before says so of its begin.
func open(text string, before bool) bool {
	text = strings.ReplaceAll(text, "/se:", " se ") // a command of a session
	if at := typedLine.FindAllStringIndex(text, -1); at != nil {
		text, before = text[at[len(at)-1][0]+1:], true
	}
	return before && !lineEnd.MatchString(text)
}

// bare gives each value that n puts into a line to type as it stands: neither a text of the program nor one word of a shell (quote.Word).
func bare(n ast.Node) (out []string) {
	val := func(x ast.Expr) {
		c, ok := x.(*ast.CallExpr)
		if ok && slices.Contains([]string{"quote.Word", "quote.PathWord", "quote.Words", "Word", "cli.Join"}, types.ExprString(c.Fun)) {
			return
		}
		out = append(out, types.ExprString(x))
	}
	text := func(x ast.Expr) (string, bool) {
		l, ok := x.(*ast.BasicLit)
		if !ok || l.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(l.Value)
		return s, err == nil
	}
	switch n := n.(type) {
	case *ast.BinaryExpr:
		var parts []ast.Expr
		var flat func(x ast.Expr)
		flat = func(x ast.Expr) {
			if b, ok := x.(*ast.BinaryExpr); ok && b.Op == token.ADD {
				flat(b.X)
				flat(b.Y)
				return
			}
			parts = append(parts, x)
		}
		flat(n)
		in := false
		for _, x := range parts {
			if s, ok := text(x); ok {
				in = open(s, in)
			} else if in {
				val(x)
			}
		}
	case *ast.CallExpr:
		if f := types.ExprString(n.Fun); f != "fmt.Sprintf" && f != "fmt.Errorf" || len(n.Args) < 2 {
			return nil
		}
		s, ok := text(n.Args[0])
		if !ok {
			return nil
		}
		in, last := false, 0
		for i, at := range verb.FindAllStringIndex(s, -1) {
			if in = open(s[last:at[0]], in); in && i+1 < len(n.Args) && s[at[1]-1] == 's' {
				val(n.Args[i+1])
			}
			last = at[1]
		}
	}
	return out
}

// Each line that SE tells somebody to type holds a name from outside as one word of a shell: a branch, a remote, a file, a test, an ID that a
// person wrote. This looks at the source, in a text that is put together in one place. It does not see a line that one function begins and
// another ends, a value that got its name before (fix := "git push " and later fix + x), or a list that strings.Join puts into its variable first.
func TestALineToTypeHasEachNameAsOneWord(t *testing.T) {
	for text, want := range map[string]string{`"git push "+remote`: "remote", `"git push " + quote.Word(r) + " " + b`: "b", `"cannot read "+b`: "", `"run se "+x+"; "+y`: "x",
		`fmt.Sprintf("%s: git checkout %s, or %s", a, b, c)`: "b", `"the push of git is "+x`: "x", `"type /se:cfg set "+k+" "+cli.Join(v)`: "k"} {
		if got := strings.Join(bare(expr(t, text)), " "); got != want {
			t.Errorf("%s: %q; want %q", text, got, want)
		}
	}
	made := ours()
	used := map[string]bool{}
	err := walkGo(os.DirFS(module(t)), "the lines to type", func(fset *token.FileSet, p string, f *ast.File) {
		for _, d := range []string{"internal/testkit/", "tests/", "cmd/", "internal/io/vcs/fake"} {
			if strings.HasPrefix(p, d) {
				return
			}
		}
		inside := map[ast.Node]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			if b, ok := n.(*ast.BinaryExpr); ok && b.Op == token.ADD && !inside[n] {
				for x := ast.Expr(b); ; { // the parts of the same text are looked at once
					c, ok := x.(*ast.BinaryExpr)
					if !ok {
						break
					}
					inside[c], x = true, c.X
				}
			} else if inside[n] {
				return true
			}
			for _, x := range bare(n) {
				key := strings.TrimPrefix(p, "internal/") + " " + x
				if _, ok := made[x]; ok {
					used[x] = true
				} else if _, ok := made[key]; ok {
					used[key] = true
				} else {
					t.Errorf("%s: %s stands bare in a line to type; put it into quote.Word, or quote.PathWord for a file, or into the list ours with who makes it", fset.Position(n.Pos()), x)
				}
			}
			return true
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for k := range made {
		if !used[k] {
			t.Errorf("the list ours has %q, which no line has any more", k)
		}
	}
}

func expr(t *testing.T, s string) ast.Expr {
	t.Helper()
	x, err := parser.ParseExpr(s)
	if err != nil {
		t.Fatal(fmt.Errorf("%s: %w", s, err))
	}
	return x
}

// ours are the values that stand bare, by the reason. A key with a file, from internal/, holds there alone.
func ours() map[string]string {
	out := map[string]string{}
	for reason, keys := range map[string]string{
		"the ID of a step, which the model of the process takes only as letters, digits and the signs . _ - /": `l.Step.ID | state/change/change.go enters | s.ID | step.ID | g.ID | st.Next.ID | model[0].ID | st.Model[0].ID | state/session/status.go e.Step | testsel/elements/elements.go step |
			state/session/checkpoint.go id | state/session/verdict.go id`,
		"a command, a module, a template or a setting: its manifest or its tool file is refused with any other form than a-z, 0-9 and -": `t.Name | c.Name | g.Name | u.Name |
			app/app.go name | app/app.go cmd | app/app.go args[0] | cli/line.go name | cli/line.go prefix | cli/line.go in.Name | toolfile/run.go a.Tool | toolfile/run.go what |
			toolfile/run.go tool | toolfile/run.go command | help/resolve.go s.Key | settings/resolve.go now | settings/cfg.go key | sentinel/verdict.go api.LevelKey(e.rules[name].ID) | agent/typed/typed.go words[0] | help/resolve.go name | help/resolve.go strings.ToLower(src) | help/documents.go name |
			help/help.go e.Topic | help/help.go es[0].Topic | help/help.go strings.Join(e.See, ", se help ") | state/session/checkpoint.go st.Next.Form | state/session/form.go s.Form`,
		"the ID of a rule or of an error, or a prefix of IDs that SE knows": `rule | agent/part/door.go id | agent/part/door.go r.ID.String() | checks/report.go id |
			checks/check.go strings.Join(unread, " ") | checks/ids.go pre | items/check.go r`,
		"a text of the program, or a word that it compared with one": `checks/takes/big.go LargeKey | land/version.go VersionKey | state/session/status.go process.SizeKey |
			state/session/status.go process.Full | testsel/testsel.go NotRunRule | settings/resolve.go level | state/change/change.go args[0] | state/change/change.go word | yesOption | FlowTool | state/githook/githook.go olderDir | land/prepush.go OnKey | editable/editable.go sio.LocalFile | state/session/form.go sedoc.Module |
			learn/retro/findings.go flag | app/target.go done | app/target.go holdText(s) | app/target.go reviewer | app/target.go session.WithYou(s) |
			state/session/checkpoint.go WithYou(*st.Next) | state.Caller(x).Below() | checks/looks/fits.go by.Below()`,
		"the ID of a commit or of a request for a change, a version, a hash, or a number that was read as one": `checks/takes/handover.go from[:min(12, len(from))] | land/confirm.go c | land/dev.go to.from | land/tree.go c.ID[:7] |
			land/tree.go id[:7] | work/recover.go c.ID | work/recover.go log[i].ID | land/publish.go o.release.Version | checks/looks/fits.go p.issue |
			state/change/change.go c.ID | work/next.go rs[0].ID | pages/forms/live.go waitName(a.Text, 0) | pages/forms/live.go waitName(key, len(l.saves))`,
		"names that went through quote.Word one by one, a few lines above": `sentinel/gone.go quoted(all) | checks/check.go strings.Join(near, " or se check ") | checks/itemlist/traces.go strings.Join(words, " or se trace ") |
			checks/takes/handover.go strings.Join(paths, " ") | settings/cfg.go typedAs | checks/joinloss/lost.go remoteWord(remote) | checks/joinloss/lost.go remoteWord(s.Remote) | state/change/change.go ideaWord(args[0]) |
			state/change/change.go ideaWord(idea) | state/change/change.go strings.Join(words, ",") | checks/report.go next | derived/derived.go strings.Join(found, " ") | learn/retro.go of |
			work/recover.go strings.Join(words, " ") | work/state/flow.go tool`,
		"Git quoted it itself, in the line that it proposes": `vc/serve.go dir`,
		"no line to type: a report, a cause or the name of a call in the log": `install/install.go s.l.SE | install/install.go offered[len(offered) - 1] | install/install.go target |
			install/install.go lockName | install/install.go sum(b)[:4] | io/files/real.go l | io/vcs/real.go args[0] | io/vcs/shared.go strings.Join(append([]string{…}, r.Env...), "\x00") |
			cli/input.go path | cli/line.go w | cli/line.go strings.Join(args, " ") | cli/line.go strings.Join(loose, " ") | app/below.go args[0] | install/skills.go skill | sentinel/part/byhand.go remote | learn/raid/cmd.go args[0] |
			land/tree.go why.Error() | state/underway.go u.Branch | testsel/byhand/byhand.go lang | testsel/byhand/byhand.go why | sentinel/acts.go a.Args[2] | sentinel/verdict.go what |
			sedoc/part/service.go strings.ReplaceAll(r.Kind, "/", " ") | settings/component/components.go name`,
	} {
		for k := range strings.SplitSeq(keys, " |") {
			out[strings.TrimSpace(k)] = reason
		}
	}
	return out
}
