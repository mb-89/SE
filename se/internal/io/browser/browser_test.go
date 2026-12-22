package browser

import (
	"path/filepath"
	"testing"
)

// The addresses escape the token, so a token with a reserved character still opens its page.
func TestLinksEscapeTheToken(t *testing.T) {
	if got, want := LiveLink(9000, "status", "a b"), "http://127.0.0.1:9000/status.html?obs-live=a+b&obs-answers=a+b"; got != want {
		t.Errorf("LiveLink: %q; want %q", got, want)
	}
}

// PG2.3: the program that opens a page on each system, and none in a cloud session or without a screen.
func TestCommandOpensAPage(t *testing.T) {
	there := func(p string) bool { return filepath.ToSlash(p) == "/b/xdg-open" }
	for _, c := range []struct {
		goos string
		env  map[string]string
		want string
	}{
		{"windows", map[string]string{"SystemRoot": `C:\Windows`}, `C:\Windows\System32\rundll32.exe`},
		{"darwin", nil, "/usr/bin/open"},
		{"linux", map[string]string{"DISPLAY": ":0", "PATH": "/a:/b"}, "/b/xdg-open"},
		{"linux", map[string]string{"PATH": "/a:/b"}, ""},
		{"linux", map[string]string{"DISPLAY": ":0", "PATH": "/a"}, ""},
		{"windows", map[string]string{"SystemRoot": `C:\Windows`, "CLAUDE_CODE_REMOTE": "true"}, ""},
	} {
		exe, args := Command(c.goos, c.env, "http://127.0.0.1:1/x", there)
		if filepath.ToSlash(exe) != filepath.ToSlash(c.want) || exe != "" && args[len(args)-1] != "http://127.0.0.1:1/x" {
			t.Errorf("%s %v: %s %v; want %s", c.goos, c.env, exe, args, c.want)
		}
	}
}
