package guard_test

import (
	"encoding/json"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
)

// What a line of bash hides from a quick reader: each of these runs a command that a rule refuses, and so did the guard before
// this one, but for the lines marked "both".
func TestALineHidesNoCommand(t *testing.T) {
	x := door(t, nil)
	for _, line := range []string{
		"[[ -f a ]]&& echo x > se.yaml", // the ]] ends the test with no space after it
		"[[ -f a ]]||git push --no-verify",
		"[[ -f a ]]&&echo x > /etc/a",
		"[[ -f a ]]&se config set tests.quiet 1",
		"[[ -f a ]]>se.yaml",
		"(cd /tmp/se; [[ -f a ]]); echo x > se.yaml",
		"((echo x > se.yaml); (ls))", // two subshells, and no calculation
		"((git push --no-verify) || (ls))",
		"((ls); (echo x > /etc/a))",
		"echo $((echo x > se.yaml); (ls))",
		"for F in a b; do echo $F; done; F=se.yaml; rm $F", // the variable has another value than those of the loop
		"for F in a b; do echo $F; done; F=/etc/a; touch $F",
		"for F in a b; do export F=se.yaml; rm $F; done",
		"for F in se; do F=$F.yaml; rm $F; done",
		"FOO=se.yaml; for F in a; do F=$FOO; rm $F; done",
		"for F in a se.yaml; do test -n \"$F\" || F=b; rm $F; done",
		"git push \\\n--no-verify", // both: the shell takes a backslash and its line break away
		"git push --no-\\\nverify",
		"rm \\\nse.yaml",
		"rm se.\\\nyaml",
		"rm \"se.\\\nyaml\"",
		"diff <(ls) <(rm se.yaml)", // both: a process substitution runs its line
		"ls > >(tee se.yaml)",
		"echo $(( $(git push --no-verify; echo 1) ))", // both: and so does a substitution in a calculation
		"(( $(rm se.yaml) + 1 ))",
		"if (( $(ls | wc -l) > 5 )); then rm se.yaml; fi",
		"for ((i=0;i<3;i++)) do rm se.yaml; done", // no sign stands between the calculation and the body
		"for ((i=0;i<3;i++)) { git push --no-verify; }",
		"for a in 1; do :; done; for b in 2; do :; done; a=se.yaml; b=x; echo $a; touch $a $b",
	} {
		if a := call(t, x, line); a.Kind != cli.Refusal {
			t.Errorf("%q: %+v; want a refusal", line, a)
		}
	}
	for _, line := range []string{
		"[[ a < b && (c > d || e) ]]&& ls",
		"[[ -f a || -f b ]] && ls",
		"((i = 1 << 2))",
		"for ((i = 0; i < 3; i++)); do ls; done",
		"(( (1 + 2) * (3 + 4) ))",
		"echo $(( (1 + 2) * (3 + 4) ))",
		"if (( $(git rev-list --count HEAD) > 5 )); then echo many; fi",
		"while (( i < $(wc -l < f) )); do ((i++)); done",
		"(( n = $(wc -l < f) + 1 )); echo $n",
		"((n += $((a*b)) ))",
		"for ((i=0;i<3;i++)) do echo $i; done",
		"for F in a b; do cat $F; done; F=c; rm $F",
		"ls \\\n  -l",
		"diff <(ls) <(ls -a)",
	} {
		if a := call(t, x, line); a.Kind == cli.Refusal {
			t.Errorf("%q: %+v; want it to pass", line, a)
		}
	}
}

// Each se of a line gets the chat ID, also beside a variable that gives more than one word, and in a subshell after a test.
func TestTheChatIDStandsBesideAVariable(t *testing.T) {
	x := door(t, nil)
	for line, want := range map[string]string{
		"X='a b'; se note $X":             "X='a b'; se --chat c1 note $X",
		"P='-n 5'; nice $P se note x":     "P='-n 5'; nice $P se --chat c1 note x",
		"X='a b'; se note $X; se note $X": "X='a b'; se --chat c1 note $X; se --chat c1 note $X",
		"[[ -f a ]]&& se state":           "[[ -f a ]]&& se --chat c1 state",
		"((se state); (ls))":              "((se --chat c1 state); (ls))",
		"for ((;;)) do se note a; done":   "for ((;;)) do se --chat c1 note a; done",
		"X='a b'; echo $X se state":       "",
	} {
		var in struct{ Command string }
		a := call(t, x, line)
		_ = json.Unmarshal([]byte(a.Input), &in)
		if in.Command != want {
			t.Errorf("%q: %q, want %q: %+v", line, in.Command, want, a)
		}
	}
}

// A write tool names its file in one field. A call with a second one is judged by both: only the harness knows which it takes.
func TestAWriteIsJudgedByEachFileItNames(t *testing.T) {
	x := door(t, nil)
	for args, refused := range map[string]bool{
		`{"notebook_path": "a.ipynb"}`:                         false,
		`{"notebook_path": "/etc/a.ipynb"}`:                    true,
		`{"notebook_path": "/etc/a.ipynb", "path": "a.ipynb"}`: true,
		`{"notebook_path": "se.yaml", "file_path": "a.ipynb"}`: true,
	} {
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "NotebookEdit", Cwd: "/w/proj", Chat: "c1", Args: args})
		if (a.Kind == cli.Refusal) != refused {
			t.Errorf("%s: %+v; want refused %v", args, a, refused)
		}
	}
}
