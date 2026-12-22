package shell

import (
	"reflect"
	"testing"
)

// TestCommands: the exported entry for the block list of PS3.1 gives the words of each simple command, the
// prefixes stripped.
func TestCommands(t *testing.T) {
	for _, c := range []struct {
		line string
		pwsh bool
		want [][]string
	}{
		{"cd x && git push -f origin main", false, [][]string{{"cd", "x"}, {"git", "push", "-f", "origin", "main"}}},
		{"env FOO=1 timeout 5 git push --no-verify", false, [][]string{{"git", "push", "--no-verify"}}},
		{"A=1 sudo git 'push' \"--force\"", false, [][]string{{"git", "push", "--force"}}},
		{"git status; ls | head -5", false, [][]string{{"git", "status"}, {"ls"}, {"head", "-5"}}},
		{"$x = & git push & git log &", true, [][]string{{"$x", "="}, {"git", "push"}, {"git", "log"}}},
		{"& git push `-f; git log", true, [][]string{{"git", "push", "-f"}, {"git", "log"}}},
		// the words are what the shell passes on: a part that expands stays as it is written
		{"echo a$(ls 'b)' \"c)\" (d))e \"x$(ls \"y z\")\" `ls f`g", false, [][]string{{"echo", "a$(ls 'b)' \"c)\" (d))e", "x$(ls \"y z\")", "`ls f`g"}}},
		{`git log 2>&1 --all v2>x "a\"b" 'c'd`, false, [][]string{{"git", "log", "--all", "v2", "x", `a"b`, "cd"}}},
		{"echo $(cat <<-'E' # it's )\n\tit's \"a ) b\n\tE\n) \"$(echo \"`echo \")\"`\\\" )\")\"; ls", false, [][]string{
			{"echo", "$(cat <<-'E' # it's )\n\tit's \"a ) b\n\tE\n)", "$(echo \"`echo \")\"`\\\" )\")"}, {"ls"}}},
		{"echo $(cat <<<\")\"; echo $((1<<2))\n) a", false, [][]string{{"echo", "$(cat <<<\")\"; echo $((1<<2))\n)", "a"}}},
		{"echo $(ls C:\\) \"$(ls 'C:\\' `))\" b", true, [][]string{{"echo", "$(ls C:\\)", "$(ls 'C:\\' `))", "b"}}},
		{"diff a<(git push -f; ls) b", false, [][]string{{"git", "push", "-f"}, {"ls"}, {"diff", "a", "<(git push -f; ls)", "b"}}},
		{"cat<<X -n; ls\nbody\n\tX\nX\ngit push", false, [][]string{{"cat", "-n"}, {"ls"}, {"git", "push"}}},
		{"git tag 'it''s' \"a \"\"b`$c\"", true, [][]string{{"git", "tag", "it's", `a "b$c`}}},
	} {
		got, err := Commands(c.line, c.pwsh)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("Commands(%q): %q %v; want %q", c.line, got, err, c.want)
		}
	}
	for _, open := range []string{"echo 'open", "echo $(ls", "echo $(ls 'a)", "echo $(ls \"a)", "echo $(ls `a)", "echo $(ls \"$(a\")", "echo `ls"} {
		if got, err := Commands(open, false); err == nil {
			t.Errorf("Commands(%q), which stays open: %q", open, got)
		}
	}
}

// Runs gives each command with the variables of the line: a word that is only one of them is its value.
func TestRunsReadsTheVariables(t *testing.T) {
	for line, want := range map[string][]Run{
		"G=git; $G push":           {{Words: []string{"git", "push"}, Vars: map[string]string{"G": "git"}}},
		"export G=git; ${G} push":  {{Words: []string{"export", "G=git"}, Vars: map[string]string{}}, {Words: []string{"git", "push"}, Vars: map[string]string{"G": "git"}}},
		"A=1 env B=2 git push; ls": {{Words: []string{"git", "push"}, Vars: map[string]string{"A": "1", "B": "2"}}, {Words: []string{"ls"}, Vars: map[string]string{}}},
		"G=git; echo G $G/x '$H'":  {{Words: []string{"echo", "G", "$G/x", "$H"}, Vars: map[string]string{"G": "git"}}},
	} {
		if got, err := Runs(line, false); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Runs(%q): %+v %v; want %+v", line, got, err, want)
		}
	}
}
