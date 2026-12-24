package sentinel_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/sentinel"
)

// The project of a call follows from the folders its commands work in and the files it writes, never from what it reads.
func TestWhereACallWorks(t *testing.T) {
	for line, want := range map[string][]string{
		"git status":                                 {"/w"},
		"cd proj && go test ./...":                   {"/w/proj"},
		"git -C proj push":                           {"/w/proj"},
		"cd proj; ls; cd ../flow; ls":                {"/w/proj", "/w/flow"},
		"(cd proj && ls); echo x > a.md":             {"/w/proj", "/w", "/w/a.md"},
		"cp a.md /w/proj/a.md":                       {"/w", "/w/proj/a.md"},
		"cat proj/a.md":                              {"/w"},
		"cd - && rm -rf a":                           nil,
		"pushd proj && git push; popd; ls":           {"/w/proj", "/w"},
		"pushd proj; pushd ../flow; pushd; git push": {"/w/proj"},
		"command cd proj && git push":                {"/w/proj"},
		"builtin cd proj && git push":                {"/w/proj"},
		"sh -c 'cd proj && git commit'":              {"/w", "/w/proj"},
	} {
		got := sentinel.Where(&msg.Action{Tool: "bash", Args: []string{line}, Cwd: "/w"}, nil)
		for _, p := range want {
			if !slices.Contains(got, p) {
				t.Errorf("%s: %q; want %q in it", line, got, p)
			}
		}
		if want == nil && len(got) > 0 {
			t.Errorf("%s: %q; want none", line, got)
		}
	}
	if got := sentinel.Where(&msg.Action{Tool: "Edit", Paths: []string{"/w/proj/a.md"}, Cwd: "/w"}, nil); !slices.Equal(got, []string{"/w/proj/a.md"}) {
		t.Errorf("an edit: %q", got)
	}
	if got := sentinel.Where(&msg.Action{Tool: "Read", Paths: []string{"/w/proj/a.md"}, Cwd: "/w"}, nil); len(got) != 0 {
		t.Errorf("a read: %q; want none", got)
	}
}

// A folder has many spellings on Windows: with either slash, in quotes, as Git Bash names a drive, from the home folder.
// Each place of a command that names a folder reads them all, so no push there is missed.
func TestWhereACallWorksOnWindows(t *testing.T) {
	env := map[string]string{"USERPROFILE": `C:\w`}
	for _, dir := range []string{`"C:\w\rig"`, `'C:\w\rig'`, `C:\\w\\rig`, "C:/w/rig", `"C:/w/rig"`, `"C:\w/rig\\"`, "/c/w/rig", `"/c/w/rig/"`, "/C/w/rig", "rig",
		`".\rig"`, "./rig", `"..\w\rig"`, `"C:\w\x\..\rig"`, "~/rig", `"$USERPROFILE/rig"`, `"$USERPROFILE\rig"`, "/c/w/r?g/../rig"} {
		for _, form := range []string{"cd %s && git push", "cd %s; git push", "cd -- %s && git push", "pushd %s && git push", "git -C %s push", "env -C %s git push",
			"(cd %s && git push)", "bash -c 'x' ; cd %s && git push", "D=%s; cd \"$D\" && git push", "cd / && cd %s && git push", "pushd / ; popd ; cd %s ; git push"} {
			relative := strings.HasPrefix(strings.Trim(dir, `"`), ".") || dir == "rig"
			if strings.HasPrefix(form, "cd / ") && relative {
				continue
			}
			line := strings.ReplaceAll(form, "%s", dir)
			got := sentinel.Where(&msg.Action{Tool: "bash", Args: []string{line}, Cwd: "C:/w"}, env)
			if !slices.Contains(got, "C:/w/rig") {
				t.Errorf("bash: %s: %q; want C:/w/rig", line, got)
			}
		}
	}
	for _, line := range []string{`cd C:\w\rig; git push`, `Set-Location -Path "C:\w\rig" && git push`, `sl .\rig; git push`, `Push-Location -LiteralPath 'C:\w\rig'; git push`,
		`pushd C:/w/rig; git push`, `git -C C:\w\rig push`, `cd $env:USERPROFILE\rig; git push`, "CD rig\ngit push", `if ($true) { cd C:\w\rig; git push }`} {
		if got := sentinel.Where(&msg.Action{Tool: "pwsh", Args: []string{line}, Cwd: "C:/w"}, env); !slices.Contains(got, "C:/w/rig") {
			t.Errorf("PowerShell: %s: %q; want C:/w/rig", line, got)
		}
	}
	for _, git := range []string{"git.exe", "GIT.EXE", `"C:/Program Files/Git/cmd/git.exe"`} {
		if got := sentinel.Where(&msg.Action{Tool: "bash", Args: []string{git + " -C rig push --force"}, Cwd: "C:/w"}, env); !slices.Contains(got, "C:/w/rig") {
			t.Errorf("%s: %q; want C:/w/rig", git, got)
		}
	}
	// bash takes the backslashes of a path with no quotes: that cd fails, and the push runs where the shell was.
	if got := sentinel.Where(&msg.Action{Tool: "bash", Args: []string{`cd C:\w\rig; git push`}, Cwd: "C:/w/proj"}, env); !slices.Equal(got, []string{"C:/w/proj"}) {
		t.Errorf("a cd that fails: %q; want the folder before", got)
	}
	// a write there is found too, and on Linux /c is a folder like any other
	if got := sentinel.Where(&msg.Action{Tool: "bash", Args: []string{`echo x > "C:\w\rig\a.md"; cp b "/c/w/rig/b.md"`}, Cwd: "C:/w"}, env); !slices.Contains(got, "C:/w/rig/a.md") || !slices.Contains(got, "C:/w/rig/b.md") {
		t.Errorf("the writes: %q", got)
	}
	if got := sentinel.Where(&msg.Action{Tool: "bash", Args: []string{"cd /c/w && git push"}, Cwd: "/w"}, nil); !slices.Equal(got, []string{"/c/w"}) {
		t.Errorf("on Linux: %q", got)
	}
}

// The cost before a call has a bound: a line that works in very many places is refused, and no place is looked at. A place counts
// once, and those below the folder of the call do not count.
func TestALineWithTooManyPlacesIsRefused(t *testing.T) {
	many := func(n int, one string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.ReplaceAll(one, "#", strconv.Itoa(i)))
		}
		return b.String()
	}
	for line, want := range map[string]bool{many(900, "git -C /x# status;"): true, many(300, "git -C /x status;"): false, "rm" + many(300, " a#"): false, "rm" + many(60, " /tmp/a#"): false} {
		a := &msg.Action{Tool: "bash", Args: []string{line}, Cwd: "/w"}
		if got := sentinel.Crowded(a, sentinel.Where(a, nil)); got != want {
			t.Errorf("%.40s: too many places %v; want %v", line, got, want)
		}
	}
}
