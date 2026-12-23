package guard_test

import (
	"slices"
	"testing"

	"se/internal/guard"
	"se/internal/msg"
)

// The project of a call follows from the folders its commands work in and the files it writes, never from what it reads.
func TestWhereACallWorks(t *testing.T) {
	for line, want := range map[string][]string{
		"git status":                     {"/w"},
		"cd proj && go test ./...":       {"/w/proj"},
		"git -C proj push":               {"/w/proj"},
		"cd proj; ls; cd ../flow; ls":    {"/w/proj", "/w/flow"},
		"(cd proj && ls); echo x > a.md": {"/w/proj", "/w", "/w/a.md"},
		"cp a.md /w/proj/a.md":           {"/w", "/w/proj/a.md"},
		"cat proj/a.md":                  {"/w"},
		"cd - && rm -rf a":               nil,
		"sh -c 'cd proj && git commit'":  {"/w", "/w/proj"},
	} {
		got := guard.Where(&msg.Action{Tool: "bash", Args: []string{line}, Cwd: "/w"}, nil)
		for _, p := range want {
			if !slices.Contains(got, p) {
				t.Errorf("%s: %q; want %q in it", line, got, p)
			}
		}
		if want == nil && len(got) > 0 {
			t.Errorf("%s: %q; want none", line, got)
		}
	}
	if got := guard.Where(&msg.Action{Tool: "Edit", Paths: []string{"/w/proj/a.md"}, Cwd: "/w"}, nil); !slices.Equal(got, []string{"/w/proj/a.md"}) {
		t.Errorf("an edit: %q", got)
	}
	if got := guard.Where(&msg.Action{Tool: "Read", Paths: []string{"/w/proj/a.md"}, Cwd: "/w"}, nil); len(got) != 0 {
		t.Errorf("a read: %q; want none", got)
	}
}
