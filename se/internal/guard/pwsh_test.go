package guard

import (
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"

	sio "se/internal/io"
)

// F51.a: a rule reads the same command in each shell, and the program git.exe as git. A line that only reads passes.
func TestEachShellHasTheSameRules(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	h := hubkit.New(t, "process")
	e, err := New(h.Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	e.In(func(a *msg.Action) (Place, func()) {
		return Place{IO: sio.IO{Files: tree, VCS: g, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{"HOME": "/home/p"}},
			Release: func() string { return "release" }}, func() {}
	})
	refuses := func(tool, line string) string {
		t.Helper()
		a := action("agent", "hook", tool, line)
		for _, v := range e.verdicts(a, simple(a, nil), Place{IO: sio.IO{Files: tree, VCS: g, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{"HOME": "/home/p"}},
			Release: func() string { return "release" }}) {
			if !strings.HasPrefix(v.Guard, "shell.") && v.Guard != "git.flow-merge" { // that one is off here: no flow
				return v.Guard
			}
		}
		return ""
	}
	for line, want := range map[string]string{
		"git push origin HEAD:main":     "git.push-dev",
		"git push origin HEAD:release":  "git.push-release",
		"git.exe push origin HEAD:main": "git.push-dev",
		"git push --force origin work":  "git.force-push",
		"echo x > se.yaml":              "settings.files",
		"echo x > /etc/a":               "files.outside",
		"git push origin work":          "",
		"cat se.yaml":                   "",
	} {
		for _, tool := range []string{"bash", "pwsh"} {
			if got := refuses(tool, line); got != want {
				t.Errorf("%s: %s: %q; want %q", tool, line, got, want)
			}
		}
	}
	for line, want := range map[string]string{
		`"x" | Set-Content se.yaml`:                                  "settings.files",
		`Set-Content -Path se.yaml -Value x`:                         "settings.files",
		`Set-Content -Value x -Encoding utf8 .\se.yaml`:              "settings.files",
		`"x" | Out-File -Append -FilePath .se\sessions\c1.yaml`:      "settings.files",
		`Copy-Item a.yaml se.yaml`:                                   "settings.files",
		`cp -Destination se.yaml -Path a.yaml`:                       "settings.files",
		`copy a.yaml -Dest:se.yaml -Force`:                           "settings.files",
		`Rename-Item a.yaml se.yaml`:                                 "settings.files",
		`Move-Item se.yaml b.yaml`:                                   "settings.files",
		`Remove-Item a.txt, se.yaml`:                                 "settings.files",
		`cd ch6; del ..\se.yaml`:                                     "settings.files",
		`New-Item -Path . -Name se.yaml`:                             "settings.files",
		`$f = "se.yaml"; "x" | sc $f`:                                "settings.files",
		`Invoke-WebRequest https://example.org/a -OutFile se.yaml`:   "settings.files",
		`Set-Content /etc/a x`:                                       "files.outside",
		`New-Item -ItemType SymbolicLink -Path hosts -Target /etc/a`: "files.link-outside",
		`Set-Content notes/a.md x`:                                   "",
		`Get-Content se.yaml`:                                        "",
		`Copy-Item se.yaml notes/a.yaml`:                             "",
		`Get-Content se.yaml | Out-File /tmp/se/a.txt`:               "",
	} {
		if got := refuses("pwsh", line); got != want {
			t.Errorf("pwsh: %s: %q; want %q", line, got, want)
		}
	}
}

// nobody is a harness with no folders of its own.
type nobody struct{ sio.Harness }

func (nobody) Folders(map[string]string) []string     { return nil }
func (nobody) WorkFolders(map[string]string) []string { return nil }
