package sentinel

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// form is a way to write a command in a shell line; quoted says that it takes a command with double quotes in it.
type form struct {
	name   string
	quoted bool
	line   func(cmd string) string
}

// around gives the line with the command in the place of CMD.
func around(line string) func(string) string {
	return func(cmd string) string { return strings.ReplaceAll(line, "CMD", cmd) }
}

// held gives the line in which a variable holds the word i of the command (the last one for -1).
func held(i int) func(string) string {
	return func(cmd string) string {
		ws := strings.Fields(cmd)
		if i < 0 {
			i = len(ws) - 1
		}
		w := ws[i]
		ws[i] = "$W"
		return "W=" + strconv.Quote(w) + "; " + strings.Join(ws, " ")
	}
}

// forms are the ways of bash to run a command that is not the first word of the line.
func forms() []form {
	return []form{
		{"the command alone", true, around("CMD")},
		{"a for loop", true, around("for b in a c; do CMD; done")},
		{"a while loop", true, around("while true; do CMD; done")},
		{"the condition of a loop", true, around("until CMD; do sleep 1; done")},
		{"an if", true, around("if true; then CMD; fi")},
		{"an else", true, around("if false; then ls; else CMD; fi")},
		{"a condition", true, around("if ! CMD; then ls; fi")},
		{"a case", true, around("case x in x) CMD;; esac")},
		{"a function", true, around("f() { CMD; }; f")},
		{"a function on lines", true, around("function f {\n  CMD\n}\nf")},
		{"a function on one line", true, around("function f { CMD; }; f")},
		{"a function in a loop", true, around("f() { for b in a c; do CMD; done; }; f")},
		{"a subshell", true, around("(cd . && CMD)")},
		{"a group", true, around("{ CMD; }")},
		{"a substitution", true, around("echo $(CMD)")},
		{"the background", true, around("CMD & wait")},
		{"a prefix in a loop", true, around("for b in a c; do timeout 9 CMD; done")},
		{"sh -c", true, around("sh -c 'CMD'")},
		{"bash -lc in a loop", true, around("for b in a c; do bash -lc 'CMD'; done")},
		{"a shell in a shell", false, around(`bash -c "sh -c 'CMD'"`)},
		{"a loop in a shell", true, around("sh -c 'for b in a c; do CMD; done'")},
		{"eval", true, around("eval 'CMD'")},
		{"xargs", true, around("echo a | xargs CMD")},
		{"xargs with options", true, around("ls | xargs -n 1 -I{} CMD")},
		{"xargs sh -c", true, around("ls | xargs -I{} sh -c 'CMD'")},
		{"find -exec", true, around(`find . -name a -exec CMD \;`)},
		{"a variable for the program", false, held(0)},
		{"a variable for the second word", false, held(1)},
		{"a variable for the last word", false, held(-1)},
		{"a variable for the command", false, around("C='CMD'; $C")},
		{"a variable in a shell", false, around("C='CMD'; sh -c \"$C\"")},
		{"a variable of a loop", false, func(cmd string) string {
			p, rest, _ := strings.Cut(cmd, " ")
			return "for p in " + p + "; do $p " + rest + "; done"
		}},
	}
}

// guarded are the rules that read a command line, each with a command that it judges, or more.
func guarded() map[string][]string {
	return map[string][]string{
		"git.force-push":        {"git push --force"},
		"git.no-verify":         {"git push --no-verify"},
		"git.hooks-path":        {"git config core.hooksPath x"},
		"git.push-release":      {"git push origin HEAD:release"},
		"git.push-dev":          {"git push origin HEAD:main"},
		"docs.by-hand":          {"cp a.txt doc.md"},
		"ids.ledger":            {"cp a.txt .se/ids.local"},
		"release.record":        {"cp a.txt .se/releases/0.1.0.yaml"},
		"retro.report":          {"cp a.txt .se/retros/retro-1/retro.yaml"},
		"git.flow-merge":        {"gh pr merge 12 --squash"},
		"git.flow-new":          {"gh issue create --title a", "gh pr create --fill"},
		"acts.flow":             {"node .flow/flow.html bless", "npx se-flow send-back 12"},
		"tests.direct":          {"go test ./..."},
		"settings.files":        {"cp a.txt se.yaml"},
		"settings.agent-change": {"se cfg set rule.x off"},
		"files.outside":         {"cp a.txt /etc/hosts"},
		"files.link-outside":    {"ln -s /etc/hosts hosts"},
		"card.direct-write":     {"gh issue edit 7 --body-file card.md"},
		"acts.reserved":         {"gh issue close 7", "gh api graphql -F query=@close.graphql"},
		"private.send":          {"gh issue comment 7 -b AKIAQZ7M2XW9KD4RTB6P"},
		"shell.nested":          {"bash -c ls"},
		"shell.inline-code":     {`python3 -c "print(1)"`},
		"shell.long-text":       {"git commit -m \"a\nb\""},
		"shell.wrong-shell":     {"Get-ChildItem -Recurse"},
		"shell.old-shell":       {"powershell -File x.ps1"},
	}
}

// Each rule finds its command in each form of the line, in a project that se-flow manages: each rule but one (git.push-dev) holds there. The log
// tells it: another rule may refuse the line first.
func TestEachRuleReadsEachForm(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}, Repo: "/w/proj", Temp: "/tmp/se"})
	for p, text := range map[string]string{"se.yaml": "{}\n", "close.graphql": "mutation { closeIssue(input: {issueId: 7}) { issue { id } } }", "card.md": "---\ntemplate: work-item\n---\n"} {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	h := hubkit.New(t, ModuleName)
	h.Given(SettingsName, "settings/all-defaults-from-manifests.yaml")
	e, err := New(h.Port(), session)
	if err != nil {
		t.Fatal(err)
	}
	e.In(func(*msg.Action) (Place, func()) {
		return Place{IO: doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Dir: "/w/proj", Env: map[string]string{"HOME": "/home/p"}},
			Release: func() string { return "release" }, Flow: func() bool { return true }, Document: func(_, p string) bool { return p == "doc.md" },
			Private: func() (*private.List, error) { return private.Public(), nil }}, func() {}
	})
	read := 0
	for name, cmds := range guarded() {
		kind := "finding"
		if f := registered(t, name).Flow; f != nil && f.Level == resolve.LevelOff { // another rule decides there
			kind = "override"
		}
		for i := range len(cmds) * len(forms()) {
			cmd, f := cmds[i/len(forms())], forms()[i%len(forms())]
			if strings.Contains(cmd, `"`) && !f.quoted {
				continue
			}
			line := f.line(cmd)
			if _, err := e.Check(action("agent", "hook", "bash", line)); err != nil {
				t.Fatal(err)
			}
			log := logs(t, h)
			if !slices.ContainsFunc(log[read:], func(l *msg.Log) bool { return l.Kind == kind && strings.HasPrefix(l.Text, name+" ") }) {
				t.Errorf("%s in %s: %q", name, f.name, line)
			}
			read = len(log)
		}
	}
}

// Each rule is a sentinel rule, so the person has one setting for it (sentinel.<name>); and each rule of the manifests is in
// the table above, but for those that judge no command of bash.
func TestEachRuleHasASettingAndACase(t *testing.T) {
	rules, _, _ := Join(manifests(t))
	other := []string{"requirement.no-example", "git.big-files", "git.dev-branch", "git.handover", "git.many-binaries", "git.record", "git.retro", "templates.home", "tools.replaced", "shell.ps-expanding", "shell.here-string", "shell.unparsed"}
	for name := range guarded() {
		if _, ok := rules[name]; !ok {
			t.Errorf("%s has no setting: no manifest brings the sentinel rule", name)
		}
	}
	for name, r := range rules {
		if !slices.Contains(r.Doors, "command") { // it reads a text, and has its cases in the checks
			continue
		}
		if _, ok := guarded()[name]; ok == slices.Contains(other, name) {
			t.Errorf("the rule %s: in the table %v; want it there, or in the list of the others", name, ok)
		}
	}
}
