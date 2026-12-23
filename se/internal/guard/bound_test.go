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
	files := func(n int, name string) string { return many(n, " "+name+"-#") }
	in := func(turns int, body string) string { // three loops, one in the other
		values := strings.TrimSpace(many(turns, "# "))
		return "for a in " + values + "; do for b in " + values + "; do for c in " + values + "; do " + body + "; done; done; done"
	}
	return map[string]string{
		"settings files in loops":          in(12, "rm -f"+files(10, ".se/sessions/$a-$b-$c")),
		"files in loops":                   in(12, "touch"+files(20, "o/$a-$b-$c")),
		"a push in loops":                  in(16, "git push origin r$a-$b-$c"),
		"a program in loops":               in(16, "node run.js --a $a --b $b --c $c > out/$a-$b-$c.txt"),
		"folders in loops":                 in(12, "mkdir -p $a/$b/$c; cd $a/$b/$c; ls; cd -"),
		"a long path":                      "cd " + many(30000, "a/") + "\n" + many(900, "touch #; "),
		"a long temporary path":            "cd /tmp/" + many(1000, "b#/") + "\n" + many(400, "rm x1 x2 x3; "),
		"settings files":                   many(200, "rm"+files(60, ".se/sessions/a")+"\n"),
		"branches":                         many(900, "git push origin"+files(20, "b")+"\n"),
		"folders of a program":             many(100, "gen"+files(200, "d")+"\n") + many(300, "cd e#; ls\n"),
		"calls of a function":              "f() { ls $1; }; " + many(900, "f a#; "),
		"calculations and tests":           many(400, "((#)) && [[ -d x ]]&& ls; "),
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
		"words":                            "echo " + many(50000, "x "),
		"a test":                           "[[ " + many(20000, "a | "),
		"process substitutions":            many(2000, "cat <(") + "ls" + many(2000, ")"),
		"redirects":                        "ls " + many(20000, "<<<<") + " a",
		"commands of find":                 "find . " + many(3000, `-exec ls {} \; `),
		"folders that the line makes":      many(300, "mkdir a#; cd a#; "),
		"shells in shells":                 strings.Repeat("eval ", 40) + "ls",
		"a here-document with many a $( )": "cat > a.txt <<'E'\n" + many(20000, "text $(x) `y`\n") + "E",
	}
}

// mostMade bounds the allocations of the reading of a line, a measure of its work that no other program changes: about a tenth of a second.
const mostMade = 350_000

// Any line has an answer in a bounded work: the test counts what the guard asks of the disk and what it allocates.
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
			made := testing.AllocsPerRun(1, func() { Where(action("agent", "hook", tool, text), x.place.Env, nil) })
			if made > mostMade {
				t.Errorf("%s: %s: %.0f allocations; want fewer than the work of a line", tool, name, made)
			}
			if tool == "bash" && x.rules(tool, text) == "" {
				t.Errorf("%s: %s: no rule refuses the push in the line", tool, name)
			}
		}
	}
}

// A list, a loop and a pattern of PowerShell are bounded as those of bash are, and the act behind them stays refused.
func TestEachListOfPowerShellIsReadInBoundedWork(t *testing.T) {
	x := newTable(t, "main")
	var b strings.Builder
	for i := range 3000 {
		fmt.Fprintf(&b, "'d%d',", i)
	}
	list := b.String() + "'z'"
	for _, line := range []string{
		"$r = " + list + "; " + strings.Repeat("Remove-Item $r; ", 300), "foreach ($a in " + list + ") { cd $a; ls }; ", strings.Repeat("@(", 20000) + "; ",
		"foreach ($a in " + list + ") { foreach ($b in " + list + ") { foreach ($c in " + list + ") { cd $a/$b/$c; ls } } }; ",
		strings.Repeat("Remove-Item * -Include *.a,*.b,*.c,*.d,*.e,*.f,*.g,*.h -Exclude x,y,z\n", 300),
	} {
		line += "git push origin main"
		if made := testing.AllocsPerRun(1, func() { Where(action("agent", "hook", "pwsh", line), x.place.Env, nil) }); made > mostMade {
			t.Errorf("%.60s: %.0f allocations; want fewer than the work of a line", line, made)
		}
		if x.rules("pwsh", line) == "" {
			t.Errorf("%.60s: no rule refuses the push in the line", line)
		}
	}
}

// What the split of a line reads again and again is bounded too, and the refusal says so.
func TestADeepLineIsRefused(t *testing.T) {
	x := newTable(t, "work")
	for name, line := range map[string]string{
		"process substitutions": strings.Repeat("cat <(", 2500) + "ls" + strings.Repeat(")", 2500),
		"a text of megabytes":   "echo " + strings.Repeat("x", 5<<20),
		"a long variable":       "A=" + strings.Repeat("x", 250000) + "; " + strings.Repeat("ls $A; ", 400),
	} {
		if got := x.rules("bash", line); got != "shell.unparsed" {
			t.Errorf("%s: %q; want shell.unparsed", name, got)
		}
	}
	if got := x.rules("bash", strings.Repeat("cat <(", 5)+"git push origin main"+strings.Repeat(")", 5)); got != "git.dev-branch git.flow-merge" {
		t.Errorf("a push in some process substitutions: %q", got)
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
		"for a in 1 2 3 4 5 6 7 8 9 10 11 12; do for b in 1 2 3 4 5 6 7 8 9 10 11 12; do for c in 1 2 3 4 5; do node run.js --a $a --b $b --c $c > out/$a-$b-$c.txt; done; done; done",
		"for a in 1 2 3 4 5 6 7 8 9 10 11 12; do for b in 1 2 3 4 5 6 7 8 9 10 11 12; do git push origin work/$a-$b; rm -f o/$a-$b.log; done; done; cd /other && git push origin main",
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
		{"cd $X; git commit -m x; echo x > se.yaml", "git.dev-branch", "full path as FOLDER write cd FOLDER || exit 1", "cd /tmp/se || exit 1; git commit -m x; echo x > se.yaml"},
		{"cd $X; rm -rf .se", "settings.files", "cd FOLDER && COMMAND", "cd /tmp/se && rm -rf .se"},
		{"cd /tmp/se; cd \"$X\"; git push origin main", "git.dev-branch", "cd FOLDER && COMMAND", "cd /tmp/se; cd /tmp/se/missing && git push origin main"},
		{"git -C $X push origin main", "git.dev-branch", "git -C: write its full path", "git -C /tmp/se push origin main"},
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
	for _, line := range []string{"git push origin main", "echo x > se.yaml", "cd sub && cd .. && echo x > /etc/a", "cd /tmp/se/missing; echo x > /etc/a", "cd /other; cp a b"} {
		a := action("agent", "hook", "bash", line)
		for _, v := range x.e.verdicts(a, simple(a, x.place.Env), x.place) {
			if strings.Contains(v.Remedy, "FOLDER") {
				t.Errorf("%s: the remedy speaks of a folder that changes nothing: %q", line, v.Remedy)
			}
		}
	}
}
