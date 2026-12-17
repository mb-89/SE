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
		{"& git push `-f; git log", true, [][]string{{"git", "push", "-f"}, {"git", "log"}}},
	} {
		got, err := Commands(c.line, c.pwsh)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("Commands(%q): %q %v; want %q", c.line, got, err, c.want)
		}
	}
	if _, err := Commands("echo 'open", false); err == nil {
		t.Errorf("Commands of an open quote: no error")
	}
}
