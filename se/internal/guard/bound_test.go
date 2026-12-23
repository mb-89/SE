package guard

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
)

// heavy gives lines that have much to read for their length: each ends with a push that is forbidden.
func heavy() map[string]string {
	many := func(n int, form string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.ReplaceAll(form, "#", fmt.Sprint(i)))
		}
		return b.String()
	}
	twice := "f0() { cd sub; }\n"
	for i := 1; i < 40; i++ {
		twice += fmt.Sprintf("f%d() { f%d; f%d; }\n", i, i-1, i-1)
	}
	loops := ""
	for i := range 8 {
		loops += fmt.Sprintf("for v%d in 1 2 3 4 5 6 7 8 9; do cd s$v%d; ", i, i)
	}
	return map[string]string{
		"folders that are missing":         many(60, "cd gone#; make\n"),
		"folders, and back":                many(60, "cd gone#; make; cd ..\n"),
		"folders behind tests":             many(60, "if [ -d p# ]; then cd p#; fi\n"),
		"folders behind other tests":       many(60, "[ -d p# ] && cd p#\n"),
		"folders of pushd":                 many(300, "pushd p#\n"),
		"functions that call each other":   "a() { b; b; cd x; }; b() { a; a; cd ..; }; a; b",
		"a function that walks":            `w() { for f in *; do if [ -d "$f" ]; then cd "$f"; w; cd ..; fi; done; }; w`,
		"functions that call one twice":    twice + "f39",
		"loops in loops":                   loops + "ls; " + many(8, "done; "),
		"the variables of loops":           many(12, "for v# in 1 2 3 4 5 6 7 8; do :; done; ") + "echo " + many(12, "$v#"),
		"commands":                         many(5000, "ls #\n"),
		"variables":                        many(5000, "A#=x; ls $A#\n"),
		"substitutions":                    "echo " + many(4000, "$(ls #) "),
		"substitutions in substitutions":   "echo " + many(50000, "$(") + "ls" + many(50000, ")"),
		"parentheses":                      many(50000, "("),
		"parentheses of a calculation":     many(20000, "(( "),
		"groups":                           many(3000, "{ ") + "ls; " + many(3000, "}; "),
		"conditions":                       many(3000, "if ls; then ") + "ls; " + many(3000, "fi; "),
		"a variable that grows":            "A=xxxxxxxxxx\n" + many(12, "A=$A$A$A$A$A$A$A$A$A$A\n") + "echo $A",
		"variables that hold variables":    "a='" + many(1000, "$b ") + "'; b='" + many(1000, "$c ") + "'; c='" + many(1000, "$a ") + "'; $a",
		"words":                            "echo " + many(50000, "x "),
		"a test":                           "[[ " + many(20000, "a | "),
		"commands of find":                 "find . " + many(3000, `-exec ls {} \; `),
		"folders that the line makes":      many(300, "mkdir a#; cd a#; "),
		"shells in shells":                 strings.Repeat("eval ", 40) + "ls",
		"a here-document with many a $( )": "cat > a.txt <<'E'\n" + many(20000, "text $(x) `y`\n") + "E",
	}
}

// Any line has an answer in a bounded work: the test counts what the guard asks of the disk, and a line without a bound would never end it.
// A line over the bound is judged more strictly, never less: the push in it stays refused.
func TestEachLineHasAnAnswerInBoundedWork(t *testing.T) {
	x := newTable(t, "main")
	for _, tool := range []string{"bash", "pwsh"} {
		for _, name := range slices.Sorted(maps.Keys(heavy())) {
			text := heavy()[name] + "\ngit push origin main"
			looks := map[string]int{}
			Where(action("agent", "hook", tool, text), x.place.Env, func(p string) bool { looks[p]++; return strings.Contains(p, "/p") })
			if len(looks) > 1500 {
				t.Errorf("%s: %s: %d folders looked at; want fewer than the work of a line", tool, name, len(looks))
			}
			for p, n := range looks {
				if n > 1 {
					t.Errorf("%s: %s: %d looks at %s; want one", tool, name, n, p)
				}
			}
			if tool == "bash" && x.rules(tool, text) == "" {
				t.Errorf("%s: %s: no rule refuses the push in the line", tool, name)
			}
		}
	}
}

// Work of an agent that goes through some folders is read exactly: the bound is far from it.
func TestALineWithSomeFoldersIsReadExactly(t *testing.T) {
	x := newTable(t, "main")
	for _, line := range []string{
		"for d in api web cli; do (cd $d && make && make test); done; echo x > a.md",
		"for d in api web cli docs a b c d e f; do cd /other/$d || exit 1; make; git status | head -3; cd - ; done; cd /other && git push origin main",
		"cd /other\n" + strings.Repeat("if ls; then make; else make clean; fi\nfor a in 1 2 3; do ls $a; done\n", 20) + "git push origin main",
		strings.Repeat("cd /other && make && cd /tmp/se && ls; ", 20) + "cd /tmp/se && git commit -m x",
	} {
		if got := x.rules("bash", line); got != "" {
			t.Errorf("%s: %q; want none", line, got)
		}
	}
}

// A line at which the guard breaks does not pass: the reader of the folders reads it once more in the simplest way, and any other break
// refuses the call.
func TestALineAtWhichTheGuardBreaksDoesNotPass(t *testing.T) {
	x := newTable(t, "main")
	check := func(text string) *msg.Verdict {
		out, err := x.e.In(func(*msg.Action) (Place, func()) { return x.place, func() {} }).Check(action("agent", "hook", "bash", text))
		if err != nil || len(out) != 1 {
			t.Fatalf("%s: %v, %v", text, out, err)
		}
		return out[0].(*msg.Verdict)
	}
	if v := check("ls"); !v.Allow {
		t.Errorf("ls: %+v", v)
	}
	x.e.Unless(func(string, string) string { panic("planted") })
	if v := check("git push --no-verify"); v.Allow || v.Guard != unparsed || !strings.Contains(v.Cause, "planted") || v.Remedy != plainer {
		t.Errorf("a break: %+v", v)
	}
	if got := Where(action("agent", "hook", "bash", "cd sub; ls"), x.place.Env, func(string) bool { panic("planted") }); !slices.Contains(got, ".") {
		t.Errorf("the places of a line at which the disk breaks: %v; want the project among them", got)
	}
}

// The hint of a refusal can be followed: the line that it asks for passes, all of it.
func TestTheHintOfARefusalHolds(t *testing.T) {
	x := newTable(t, "main")
	for _, c := range []struct{ line, rule, hint, followed string }{
		{"cd /tmp/se/missing; git add -A; git commit -m x; git push origin main", "git.dev-branch", "cd FOLDER || exit 1",
			"cd /tmp/se/missing || exit 1; git add -A; git commit -m x; git push origin main"},
		{"cd /tmp/se/missing; git commit -m x", "git.dev-branch", "cd FOLDER && COMMAND", "cd /tmp/se/missing && git commit -m x"},
		{"cd /tmp/se/missing; git commit -m x", "git.dev-branch", "git -C FOLDER", "git -C /tmp/se/missing commit -m x"},
		{"cd /tmp/se/missing; echo x > se.yaml", "settings.files", "cd FOLDER || exit 1", "cd /tmp/se/missing || exit 1; echo x > se.yaml"},
		{"cd /tmp/se/missing; cp a.txt ../a.md", "files.outside", "cd FOLDER || exit 1", "cd /tmp/se/missing || exit 1; cp a.txt ../a.md"},
		{"cd $X; git commit -m x; echo x > se.yaml", "git.dev-branch", "cd /tmp/NAME || exit 1", "cd /tmp/se || exit 1; git commit -m x; echo x > se.yaml"},
		{"cd $X; rm -rf .se", "settings.files", "cd /tmp/NAME && COMMAND", "cd /tmp/se && rm -rf .se"},
	} {
		a := action("agent", "hook", "bash", c.line)
		var hint string
		for _, v := range x.e.verdicts(a, simple(a, x.place.Env), x.place) {
			if v.Guard == c.rule {
				hint = v.Remedy
			}
		}
		if !strings.Contains(hint, c.hint) {
			t.Errorf("%s: the remedy of %s is %q; want %q in it", c.line, c.rule, hint, c.hint)
		}
		if got := x.rules("bash", c.followed); got != "" {
			t.Errorf("%s: %q; want none, for the hint asks for it", c.followed, got)
		}
	}
	for _, line := range []string{"git push origin main", "echo x > se.yaml", "cd sub && cd .. && echo x > /etc/a", "cd /tmp/se/missing; echo x > /etc/a"} {
		a := action("agent", "hook", "bash", line)
		for _, v := range x.e.verdicts(a, simple(a, x.place.Env), x.place) {
			if strings.Contains(v.Remedy, "FOLDER") || strings.Contains(v.Remedy, "/tmp/NAME") {
				t.Errorf("%s: the remedy speaks of a folder that changes nothing: %q", line, v.Remedy)
			}
		}
	}
}
