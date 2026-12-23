package guard_test

import (
	"slices"
	"strings"
	"testing"

	"se/internal/guard"
	"se/internal/msg"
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
		"cd - && rm -rf a":                           {"/w"}, // nobody knows where: the project of the session judges it
		"pushd proj && git push; popd; ls":           {"/w/proj", "/w"},
		"pushd proj; pushd ../flow; pushd; git push": {"/w/proj"},
		"command cd proj && git push":                {"/w/proj"},
		"builtin cd proj && git push":                {"/w/proj"},
		"sh -c 'cd proj && git commit'":              {"/w", "/w/proj"},
	} {
		got := guard.Where(&msg.Action{Tool: "bash", Args: []string{line}, Cwd: "/w"}, nil, nil)
		for _, p := range want {
			if !slices.Contains(got, p) {
				t.Errorf("%s: %q; want %q in it", line, got, p)
			}
		}
	}
	if got := guard.Where(&msg.Action{Tool: "Edit", Paths: []string{"/w/proj/a.md"}, Cwd: "/w"}, nil, nil); !slices.Equal(got, []string{"/w/proj/a.md"}) {
		t.Errorf("an edit: %q", got)
	}
	if got := guard.Where(&msg.Action{Tool: "Read", Paths: []string{"/w/proj/a.md"}, Cwd: "/w"}, nil, nil); len(got) != 0 {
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
			got := guard.Where(&msg.Action{Tool: "bash", Args: []string{line}, Cwd: "C:/w"}, env, nil)
			if !slices.Contains(got, "C:/w/rig") {
				t.Errorf("bash: %s: %q; want C:/w/rig", line, got)
			}
		}
	}
	for _, line := range []string{`cd C:\w\rig; git push`, `Set-Location -Path "C:\w\rig" && git push`, `sl .\rig; git push`, `Push-Location -LiteralPath 'C:\w\rig'; git push`,
		`pushd C:/w/rig; git push`, `git -C C:\w\rig push`, `cd $env:USERPROFILE\rig; git push`, "CD rig\ngit push", `if ($true) { cd C:\w\rig; git push }`} {
		if got := guard.Where(&msg.Action{Tool: "pwsh", Args: []string{line}, Cwd: "C:/w"}, env, nil); !slices.Contains(got, "C:/w/rig") {
			t.Errorf("PowerShell: %s: %q; want C:/w/rig", line, got)
		}
	}
	// bash takes the backslashes of a path with no quotes: that cd fails, and the push runs where the shell was.
	if got := guard.Where(&msg.Action{Tool: "bash", Args: []string{`cd C:\w\rig; git push`}, Cwd: "C:/w/proj"}, env, nil); !slices.Equal(got, []string{"C:/w/proj"}) {
		t.Errorf("a cd that fails: %q; want the folder before", got)
	}
	// a write there is found too, and on Linux /c is a folder like any other
	if got := guard.Where(&msg.Action{Tool: "bash", Args: []string{`echo x > "C:\w\rig\a.md"; cp b "/c/w/rig/b.md"`}, Cwd: "C:/w"}, env, nil); !slices.Contains(got, "C:/w/rig/a.md") || !slices.Contains(got, "C:/w/rig/b.md") {
		t.Errorf("the writes: %q", got)
	}
	if got := guard.Where(&msg.Action{Tool: "bash", Args: []string{"cd /c/w && git push"}, Cwd: "/w"}, nil, nil); !slices.Equal(got, []string{"/c/w"}) {
		t.Errorf("on Linux: %q", got)
	}
}

// A call above projects goes also to the project that the shell was in, when a cd after it may fail or leads nobody knows where.
func TestWhereACallWorksAfterACdThatFails(t *testing.T) {
	there := func(abs string) bool { return !strings.HasPrefix(abs, "/missing") }
	for line, also := range map[string]bool{
		"cd proj; cd /missing; git push":                  true,
		"cd proj; cd /missing && git push":                false,
		"cd proj && cd /missing; git push":                true,
		"cd proj; cd $X; git push":                        true,
		"cd proj; cd $X && git push":                      true,
		"cd proj; cd -; git push":                         false, // back
		"cd proj; git -C $X push":                         true,
		"cd /a/b; cd /missing; cd ../../w/proj; git push": true,
		"cd proj; cd /flow | cat; git push":               true,
		"cd proj; cd /flow & git push":                    true, // the whole list is in the background: the shell stays
		"cd proj; cd /flow; git push":                     false,
	} {
		got := guard.Where(&msg.Action{Tool: "bash", Args: []string{line}, Cwd: "/w"}, nil, there)
		if slices.Contains(got, "/w/proj") != also {
			t.Errorf("%s: %q; want /w/proj: %v", line, got, also)
		}
	}
}

// cmd takes a cd with no blank before its path, and PowerShell has the two commands cd.. and cd\: the folder after it is the
// one that the next command works in.
func TestWhereACdHasNoBlank(t *testing.T) {
	for _, c := range []struct{ tool, line, want string }{
		{"pwsh", `cd..; git push`, "C:/w"},
		{"pwsh", `CD..; git push`, "C:/w"},
		{"pwsh", `cd\; git push`, "/"},
		{"cmd", `cd.. && git push`, "C:/w"},
		{"cmd", `cd..\rig && git push`, "C:/w/rig"},
		{"cmd", `chdir.\sub & git push`, "C:/w/proj/sub"},
		{"cmd", `cd/d C:\w\rig && git push`, "C:/w/rig"},
		{"bash", `cmd //c "cd.. && git push"`, "C:/w"},
	} {
		if got := guard.Where(&msg.Action{Tool: c.tool, Args: []string{c.line}, Cwd: "C:/w/proj"}, nil, nil); !slices.Contains(got, c.want) {
			t.Errorf("%s: %s: %q; want %s", c.tool, c.line, got, c.want)
		}
	}
}

// Git Bash has the folder for temporary files of the person as /tmp. PowerShell has no such name: there it is C:/tmp.
func TestWhereTmpOfGitBash(t *testing.T) {
	env := map[string]string{"TMP": `C:\Users\p\AppData\Local\Temp`}
	const temp = "C:/Users/p/AppData/Local/Temp"
	for _, c := range []struct{ tool, line, want string }{
		{"bash", "echo x > /tmp/a.txt", temp + "/a.txt"},
		{"bash", "cp a.txt /tmp", temp},
		{"bash", "cd /tmp && touch b", temp + "/b"},
		{"bash", "cd /tmp/x && git push", temp + "/x"},
		{"bash", "echo x > /tmpfile", "/tmpfile"},
		{"pwsh", "'x' > /tmp/a.txt", "/tmp/a.txt"},
	} {
		if got := guard.Where(&msg.Action{Tool: c.tool, Args: []string{c.line}, Cwd: "C:/w"}, env, nil); !slices.Contains(got, c.want) {
			t.Errorf("%s: %s: %q; want %s", c.tool, c.line, got, c.want)
		}
	}
	if got := guard.Where(&msg.Action{Tool: "bash", Args: []string{"echo x > /tmp/a.txt"}, Cwd: "/w"}, map[string]string{"TMP": "/var/t"}, nil); !slices.Contains(got, "/tmp/a.txt") {
		t.Errorf("on another system /tmp is /tmp: %q", got)
	}
}
