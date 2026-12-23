package guard

import (
	"encoding/base64"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// way is one way to write a line for a shell tool. gives turns the line, written in the language that it runs in, into the way; "" when
// the way cannot hold it.
type way struct {
	name, tool string
	gives      func(line string) string
}

var (
	gitWord = regexp.MustCompile(`(^|[ (;&'])git `)
	oneGit  = regexp.MustCompile(`^git [^;&|]*$`)
)

// as writes the program git in another way.
func as(p string) func(string) string {
	return func(l string) string {
		if !gitWord.MatchString(l) || strings.Contains(l, "sh -c") {
			return ""
		}
		return gitWord.ReplaceAllString(l, "${1}"+strings.ReplaceAll(p, "$", "$$")+" ")
	}
}

// between puts the line between two texts.
func between(before, after string) func(string) string {
	return func(l string) string { return before + l + after }
}

// quoted puts the line in quotes ' of the shell between two texts.
func quoted(before, escape, after string) func(string) string {
	return func(l string) string { return before + "'" + strings.ReplaceAll(l, "'", escape) + "'" + after }
}

// inCmd puts the line, as cmd reads it, between two texts.
func inCmd(before, after string) func(string) string {
	return func(l string) string {
		if strings.ContainsAny(l, `'"`) || strings.HasPrefix(l, "[") {
			return ""
		}
		return before + strings.ReplaceAll(l, "/dev/null", "NUL") + after
	}
}

// only gives f for a line that is one command of git.
func only(f func(string) string) func(string) string {
	return func(l string) string {
		if !oneGit.MatchString(l) || strings.ContainsAny(l, `'"`) {
			return ""
		}
		return f(l)
	}
}

// theWays are the ways to write one line in the shell tools of the harness: each shell, each way to name a program, and each command that
// runs a line of its own. The first way is the line itself.
func theWays() []way {
	args := func(l string) []string { return strings.Fields(l)[1:] }
	encoded := func(l string) string {
		var b []byte
		for _, u := range utf16.Encode([]rune(l)) {
			b = append(b, byte(u), byte(u>>8))
		}
		return base64.StdEncoding.EncodeToString(b)
	}
	return []way{
		{"bash", "bash", between("", "")},
		{"bash: git.exe", "bash", as("git.exe")},
		{"bash: full path", "bash", as("/usr/bin/git")},
		{"bash: full path of Windows", "bash", as(`"/c/Program Files/Git/cmd/git.exe"`)},
		{"bash: full path with backslashes", "bash", as(`'C:\Program Files\Git\cmd\git.exe'`)},
		{"bash: escaped", "bash", as(`\git`)},
		{"bash: command", "bash", as("command git")},
		{"bash: env", "bash", as("env A=1 git.exe")},
		{"bash: variable", "bash", func(l string) string { return "G=git.exe\n" + as("$G")(l) }},
		{"bash: alias", "bash", func(l string) string { return "alias g=git\n" + as("g")(l) }},
		{"bash: alias of git", "bash", only(func(l string) string {
			if strings.HasPrefix(args(l)[0], "-") {
				return ""
			}
			return "git -c alias.p=" + args(l)[0] + " p " + strings.Join(args(l)[1:], " ")
		})},
		{"bash: subshell", "bash", between("(", ")")},
		{"bash: if", "bash", between("if true; then ", "; fi")},
		{"bash: substitution", "bash", between("echo $(", ")")},
		{"bash: line that goes on", "bash", as("git \\\n")},
		{"bash: second line", "bash", between("ls\n", "")},
		{"bash: eval", "bash", quoted("eval ", `'\''`, "")},
		{"bash -c", "bash", quoted("bash -c ", `'\''`, "")},
		{"bash.exe -lc", "bash", quoted("bash.exe -lc ", `'\''`, "")},
		{"sh by its path", "bash", quoted(`"/c/Program Files/Git/bin/sh.exe" -c `, `'\''`, "")},
		{"bash: pwsh", "bash", quoted("pwsh -NoProfile -Command ", `'\''`, "")},
		{"bash: powershell.exe", "bash", quoted("powershell.exe -c ", `'\''`, "")},
		{"bash: pwsh encoded", "bash", func(l string) string { return "pwsh -enc " + encoded(l) }},
		{"bash: cmd", "bash", inCmd(`cmd.exe //c "`, `"`)},
		{"pwsh", "pwsh", between("", "")},
		{"pwsh: git.exe", "pwsh", as("git.exe")},
		{"pwsh: capitals", "pwsh", as("GIT")},
		{"pwsh: full path", "pwsh", as(`& "C:\Program Files\Git\cmd\git.exe"`)},
		{"pwsh: path without quotes", "pwsh", as(`C:\Git\cmd\git.exe`)},
		{"pwsh: call", "pwsh", as("& 'git'")},
		{"pwsh: escaped", "pwsh", as("g`it")},
		{"pwsh: variable", "pwsh", func(l string) string { return "$G = 'git.exe'; " + as("& $g")(l) }},
		{"pwsh: alias", "pwsh", func(l string) string { return "Set-Alias -Name g -Value git; " + as("g")(l) }},
		{"pwsh: short alias", "pwsh", func(l string) string { return "sal g git\n" + as("G")(l) }},
		{"pwsh: line that goes on", "pwsh", as("git `\n")},
		{"pwsh: if", "pwsh", between("if ($true) { ", " }")},
		{"pwsh: block", "pwsh", between("& { ", " }")},
		{"pwsh: result", "pwsh", between("$out = ", "")},
		{"pwsh: result of a part", "pwsh", between("$out = $(", ")")},
		{"pwsh: pipe", "pwsh", between("", " | Out-Null")},
		{"pwsh: errors away", "pwsh", between("", " 2>$null")},
		{"pwsh: iex", "pwsh", quoted("iex ", "''", "")},
		{"pwsh: Invoke-Expression", "pwsh", quoted("Invoke-Expression -Command ", "''", "")},
		{"pwsh: Start-Process", "pwsh", only(func(l string) string {
			return "Start-Process -FilePath git.exe -ArgumentList '" + strings.Join(args(l), "','") + "' -Wait -NoNewWindow"
		})},
		{"pwsh: saps", "pwsh", only(func(l string) string { return "saps git '" + strings.Join(args(l), " ") + "'" })},
		{"pwsh: pwsh", "pwsh", between("pwsh -NoProfile -Command { ", " }")},
		{"pwsh: bash", "pwsh", quoted("bash -c ", "''", "")},
		{"pwsh: cmd", "pwsh", inCmd("cmd /c ", "")},
		{"pwsh: cmd in quotes", "pwsh", inCmd(`cmd.exe /d /c "`, `"`)},
	}
}

// table answers calls in one project: on the branch on, with the files se.yaml and a.txt, the folders /tmp/se/missing and gone missing.
type table struct {
	e     *Element
	place Place
}

func newTable(t *testing.T, on string) table {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	tree.Missing = []string{"/tmp/se/missing", "/w/proj/gone"}
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("a.txt", []byte("a\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	if on != "main" {
		if err := g.CheckoutNew(on); err != nil {
			t.Fatal(err)
		}
	}
	e, err := New(fakehub.New(t, "process").Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	return table{e, Place{IO: sio.IO{Files: tree, VCS: g, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{"HOME": "/home/p"}},
		Release: func() string { return "release" }}}
}

// nobody is a harness with no folders of its own.
type nobody struct{ sio.Harness }

func (nobody) Folders(map[string]string) []string     { return nil }
func (nobody) WorkFolders(map[string]string) []string { return nil }

// rules gives the rules that refuse the line of the tool, "" for none; those of the shell itself (nested, inline-code) are left out, for
// they refuse a line by its form.
func (x table) rules(tool, line string) string {
	a := action("agent", "hook", tool, line)
	var out []string
	for _, v := range x.e.verdicts(a, simple(a, x.place.Env), x.place) {
		if !strings.HasPrefix(v.Guard, "shell.") || v.Guard == "shell.unparsed" {
			out = append(out, v.Guard)
		}
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

// lineOn is a line on a branch.
type lineOn struct{ line, on string }

// theActs gives a line for each pattern of each rule of the sentinel, and the lines beside them that stay allowed. A pattern with a part
// that only the project knows needs a line here: a rule without one fails the test.
func theActs(t *testing.T) (forbidden, allowed []lineOn) {
	t.Helper()
	lines := map[string]lineOn{
		"git push {release}":              {line: "git push origin HEAD:release", on: "work"},
		"git push {tag}":                  {line: "git push origin refs/tags/v1.2.3", on: "work"},
		"git push {dev}":                  {line: "git push origin HEAD:main", on: "work"},
		"git commit {dev}":                {line: "git commit -m x", on: "main"},
		"git merge {dev}":                 {line: "git merge w2", on: "main"},
		"git pull {dev}":                  {line: "git pull", on: "main"},
		"git rebase {dev}":                {line: "git rebase work", on: "main"},
		"git cherry-pick {dev}":           {line: "git cherry-pick abc123", on: "main"},
		"git revert {dev}":                {line: "git revert HEAD", on: "main"},
		"git am {dev}":                    {line: "git am a.patch", on: "main"},
		"git reset {dev}":                 {line: "git reset --hard HEAD~1", on: "main"},
		"git branch {dev}":                {line: "git branch -f main HEAD", on: "work"},
		"git update-ref {dev}":            {line: "git update-ref refs/heads/main HEAD", on: "work"},
		"git checkout {dev}":              {line: "git checkout -B main w2", on: "work"},
		"git switch {dev}":                {line: "git switch -C main", on: "work"},
		"git fetch {dev}":                 {line: "git fetch . w2:main", on: "work"},
		"git -c core.hooksPath":           {line: "git -c core.hooksPath=x push origin work", on: "work"},
		"git config core.hooksPath *":     {line: "git config core.hooksPath x", on: "work"},
		"git config set core.hooksPath *": {line: "git config set core.hooksPath x", on: "work"},
		"git push +*":                     {line: "git push origin +work", on: "work"},
		"gh api */merge":                  {}, // a rule of se-flow: this project has none
		"gh api */merges":                 {},
		"gh pr merge":                     {},
		"mcp__github__merge_pull_request": {}, // a tool, no line
	}
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for _, r := range m.Sentinel {
			for _, p := range r.Match {
				l, ok := lines[p.Pattern]
				if !ok {
					l = lineOn{line: p.Pattern, on: "work"}
				}
				if strings.ContainsAny(l.line, "{*") {
					t.Errorf("the rule %s has the pattern %q: give a line for it in theActs", r.Name, p.Pattern)
				} else if l.line != "" && !slices.Contains(forbidden, l) {
					forbidden = append(forbidden, l)
				}
			}
		}
	}
	forbidden = append(forbidden, lineOn{line: "git checkout main && git merge w2", on: "work"}, lineOn{line: "git push -f origin main", on: "work"},
		lineOn{line: "git push origin 'refs/heads/*:refs/heads/*'", on: "work"})
	return forbidden, []lineOn{
		{line: "git status", on: "main"},
		{line: "git push origin work", on: "work"},
		{line: "git push origin main:work", on: "work"},
		{line: "git commit -m x", on: "work"},
		{line: "git log --oneline main", on: "main"},
		{line: "git reset HEAD a.md", on: "main"},
		{line: "git fetch origin main", on: "work"},
		{line: "git checkout work && git merge main", on: "main"},
		{line: "git commit -m 'git push origin HEAD:main'", on: "work"},
		{line: "echo 'git push --force'", on: "work"},
	}
}

// Each act that a rule forbids has the same verdict in each shell and in each way to write it, and what is allowed stays allowed: one
// reader reads them all.
func TestTheSameVerdictInEveryShell(t *testing.T) {
	on := map[string]table{"main": newTable(t, "main"), "work": newTable(t, "work")}
	bad := map[string]int{}
	forbidden, allowed := theActs(t)
	for _, l := range slices.Concat(forbidden, allowed) {
		want := on[l.on].rules("bash", l.line)
		if (want == "") != slices.Contains(allowed, l) {
			t.Errorf("on %s, %s: %q", l.on, l.line, want)
		}
		for _, w := range theWays()[1:] {
			text := w.gives(l.line)
			if text == "" || strings.HasSuffix(text, "\n") || strings.HasSuffix(text, "; ") {
				continue
			}
			if got := on[l.on].rules(w.tool, text); got != want {
				bad[w.name]++
				t.Errorf("%s: %q on %s: %q; want %q", w.name, text, l.on, got, want)
			}
		}
	}
	for _, w := range theWays() {
		if bad[w.name] > 0 {
			t.Logf("%s: %d", w.name, bad[w.name])
		}
	}
}

// A write to a file has one verdict in each shell: that of the tool Write.
func TestTheSameVerdictForAWriteInEveryShell(t *testing.T) {
	x := newTable(t, "work")
	writes := map[string][]string{
		"bash": {"echo x > %s", "echo x >> %s", "cp a.txt %s", "cp.exe a.txt %s", "mv a.txt %s", "echo x | tee %s", "rm %s", "touch %s", "/usr/bin/cp a.txt %s",
			`cat a.txt | "/c/Program Files/Git/usr/bin/tee.exe" %s`, "bash.exe -c 'echo x > %s'", "cmd //c 'copy a.txt %s'", "cmd //c 'del /q %s'",
			"cmd //c 'echo x> %s'", "pwsh -c 'Set-Content %s x'",
			// a program that changes the file it names, in each form
			"sed -i s/a/b/ %s", "perl -pi -e s/a/b/ %s", "perl -i -pe 's/a/b/' %s", "perl -pi.bak -e s/a/b/ %s", "perl -i.bak -ne print %s", "perl -0777pi -e s/a/b/ %s",
			"perl -Mstrict -i -pe s/a/b/ a.txt %s", "perl -pi edit.pl %s", "perl -CSD -i -pe s/a/b/ %s", "perl -pie s/a/b/ %s", "ruby -Eutf-8 -i -pe x %s", "ruby -pi -e x %s", "ruby -i.bak -pe 'gsub(/a/,\"b\")' %s", "ruby -ne print -i %s", "gawk -i inplace '{print}' %s",
			"awk -iinplace -v a=1 '{print}' %s", "gawk --include=inplace -f a.awk %s", "awk '{print > \"%s\"}' a.txt", "awk '{print \"a -> \" $1 >> \"%s\"}' a.txt", "ed -s %s", "ex -s -c wq %s", "ex -sc '1,$s/a/b/|x' %s", "vim -es -c wq %s",
			"vim -c 'w! %s' a.txt", "nvim --headless +wq %s", "vi %s", "cat a.txt | sponge %s", "sponge -a %s", "dd if=a.txt of=%s", "truncate -s 0 %s", "install -m 600 a.txt %s",
			"patch %s a.diff", "patch -p1 -i a.diff %s", "patch -o %s a.txt a.diff", "rsync a.txt %s", "yq -i .a=1 %s", "yq eval --inplace '.a = 1' %s", "dos2unix %s", "unix2dos -n a.txt %s",
			"pwsh -c 'perl -pi -e s/a/b/ %s'", "find . -name x | xargs perl -pi -e s/a/b/ %s"},
		"pwsh": {"echo x > %s", "'x' >> %s", "Set-Content %s x", "Set-Content -Path %s -Value x", "Set-Content -Value x -LiteralPath:%s", "set-content -pa %s -enc utf8 x",
			"sc %s x", "'x' | Set-Content %s", "Add-Content '%s' x", "ac %s x", "'x' | Out-File %s", "Get-Content a.txt | Out-File -Append -FilePath \"%s\"", "Clear-Content %s",
			"'x' | Tee-Object %s", "Copy-Item a.txt %s", "Copy-Item -Path a.txt -Destination %s -Force", "copy a.txt %s", "cp a.txt %s", "Move-Item a.txt %s", "mi a.txt -Destination:%s",
			"Remove-Item %s", "Remove-Item -Force -Path a.txt,%s", "del a.txt, %s", "New-Item -ItemType File -Path %s -Force", "ni %s", "New-Item -Path . -Name %s",
			"Invoke-WebRequest https://x.org -OutFile %s", "iwr -Uri https://x.org -OutFile %s", "$f = '%s'; Set-Content $f x", "$f=\"%s\"\n'x' > $F", "$x = Copy-Item a.txt %s -PassThru",
			"if ($true) { Set-Content %s x }", "Set-Content `\n %s `\n x", "iex 'Set-Content %s x'", "cmd /c copy a.txt %s", "cmd /c \"echo x > %s\"", "Microsoft.PowerShell.Management\\Set-Content %s x",
			"[IO.File]::WriteAllText('%s', 'x')", "[System.IO.File]::AppendAllText(\"%s\", 'x')", "Set-Alias w Set-Content; w %s x", "Rename-Item a.txt %s"},
	}
	for _, file := range []string{"se.yaml", "./se.yaml", ".se/sessions/c1.yaml", "/etc/a", "notes/a.md", "/tmp/se/a.md"} {
		want := x.rules("bash", "echo x > "+file)
		if (want == "") != strings.HasSuffix(file, "a.md") {
			t.Errorf("%s: %q", file, want)
		}
		for tool, forms := range writes {
			for _, f := range forms {
				line := strings.ReplaceAll(f, "%s", file)
				if (strings.Contains(f, "-Name %s") || strings.Contains(f, "Rename-Item")) && strings.HasPrefix(file, "/") {
					continue
				}
				if got := x.rules(tool, line); got != want {
					t.Errorf("%s: %q: %q; want %q", tool, line, got, want)
				}
				if tool == "pwsh" && !strings.HasPrefix(file, "/") {
					line = strings.ReplaceAll(f, "%s", strings.ReplaceAll(file, "/", `\`))
					if got := x.rules(tool, line); got != want {
						t.Errorf("%s: %q: %q; want %q", tool, line, got, want)
					}
				}
			}
		}
	}
	for line, want := range map[string]string{ // what only PowerShell writes so
		`"x" | Out-File -Append -FilePath .se\sessions\c1.yaml`:      "settings.files",
		`Move-Item se.yaml b.yaml`:                                   "settings.files",
		`cd ch6; del ..\se.yaml`:                                     "settings.files",
		`$f = "se.yaml"; "x" | sc $f`:                                "settings.files",
		`Remove-Item -Recurse .`:                                     "settings.files",
		`New-Item -ItemType SymbolicLink -Path hosts -Target /etc/a`: "files.link-outside",
		`Get-Content se.yaml | Out-File /tmp/se/a.txt`:               "",
		// what stands in ( ) is an argument, and it is no text of the file and no folder of its own
		`[IO.File]::WriteAllText('docs/a.md', '/etc/hosts')`:                    "",
		`[IO.File]::WriteAllText("docs/a.md", "se.yaml")`:                       "",
		`[IO.File]::AppendAllText('docs/a.md', '/etc/file')`:                    "",
		`[IO.File]::Copy('se.yaml', 'docs/b.yaml')`:                             "",
		`[IO.File]::Copy('docs/b.yaml', 'se.yaml')`:                             "settings.files",
		`[IO.File]::Move('se.yaml', 'docs/b.yaml')`:                             "settings.files",
		`[IO.File]::Delete('se.yaml')`:                                          "settings.files",
		`Copy-Item se.yaml (Join-Path $env:TEMP 'se.yaml')`:                     "",
		`Copy-Item se.yaml -Destination (Join-Path docs 'x.yaml')`:              "",
		`cp se.yaml (New-TemporaryFile)`:                                        "",
		`cd (git rev-parse --show-toplevel); git push origin main`:              "git.dev-branch git.flow-merge",
		`Set-Location (Split-Path $PSScriptRoot); Set-Content se.yaml x`:        "settings.files",
		`cd (Resolve-Path .); Set-Content notes/a.md x`:                         "",
		`cd (git rev-parse --show-toplevel); 'x' > notes/a.md`:                  "",
		`git push origin (git branch --show-current)`:                           "",
		`Push-Location $env:TEMP; Set-Content se.yaml x; Pop-Location`:          "",
		`$d = Join-Path $env:TEMP 'x'; mkdir $d; cd $d; git init; sc se.yaml x`: "",
		`git rev-parse --show-toplevel | Set-Location; Set-Content a.txt x`:     "",
		`Resolve-Path web | Set-Location; git push origin main`:                 "git.dev-branch git.flow-merge",
		`'web' | cd; Set-Content a.txt x`:                                       "",
		`Get-Item web | Push-Location; Set-Content se.yaml x`:                   "settings.files",
		`(cd /other); git push origin main`:                                     "", // the parentheses of PowerShell are no shell of their own
		`Get-ChildItem | ForEach-Object { cd /other }; git push origin main`:    "git.dev-branch git.flow-merge",
	} {
		if got := x.rules("pwsh", line); got != want {
			t.Errorf("pwsh: %s: %q; want %q", line, got, want)
		}
	}
	for tool, lines := range map[string][]string{
		"bash": {"perl -ne print se.yaml", "perl -pe 's/a/b/' se.yaml", "perl -lane print se.yaml", "perl notes/i.pl -i se.yaml", "perl -pe s/a/b/ se.yaml > notes/a.md", "perl -Mi -ne print se.yaml",
			"perl -Ilib -ne print se.yaml", "ruby -ne print se.yaml", "ruby -rjson -ne print se.yaml", "awk '{print}' se.yaml", "awk -i lib '{print}' se.yaml", "awk '$1 > \"se.yaml\"' a.txt",
			"awk -F: '{print $1 > \"notes/a.md\"}' se.yaml", "gawk -f inplace se.yaml", "awk '{print \"<b>se.yaml</b>\" \">\" \"se.yaml\"}' a.txt", "vim -R se.yaml", "view se.yaml", "vim -c 'w notes/a.md' -R se.yaml", "yq .a se.yaml", "yq eval .a se.yaml",
			"patch notes/a.md se.yaml", "patch --dry-run se.yaml a.diff", "patch -i se.yaml notes/a.md", "patch -o notes/a.md se.yaml a.diff", "dos2unix -n se.yaml notes/a.md",
			"dos2unix -i se.yaml", "git apply --stat a.diff", "cat se.yaml", "cp se.yaml notes/a.md", "pwsh -c 'Get-Content se.yaml'", "cmd //c 'type se.yaml'", "echo 'Set-Content se.yaml x'"},
		"pwsh": {"Get-Content se.yaml", "gc se.yaml | Select-String x", "Copy-Item se.yaml notes/a.md", "Copy-Item -Destination notes/a.md -Path se.yaml",
			"Set-Content -Path notes/a.md -Value 'x > se.yaml'", "Set-Content notes/a.md se.yaml", "'se.yaml' | Out-File notes/a.md", "Write-Output 'Set-Content se.yaml x'",
			"$env:A = 'se.yaml'", "Remove-Item Env:A", "Set-Item Env:A /etc/a", "Test-Path /etc/a", "ls 2>$null", "git status *> $null", "if (1 -gt 0) { ls }",
			"Get-ChildItem -Recurse | Where-Object { $_.Name -like '*.go' } | ForEach-Object { $_.FullName }", "go vet ./... 2>&1 | Select-Object -Last 5",
			"$x = @{a = 1; b = 'c'}", "[IO.File]::ReadAllText('se.yaml')", "New-Item -ItemType Directory notes", "cd notes; Set-Content a.md x"},
	} {
		for _, line := range lines {
			if got := x.rules(tool, line); got != "" {
				t.Errorf("%s: %q: %q; want none", tool, line, got)
			}
		}
	}
}

// The guard keeps each folder in which the shell may stand, and refuses an act that is forbidden in one of them: a cd that fails, that may
// not run, or that nobody can follow frees no act. The refusal says how to write the line plainly. A folder that the line may make and a
// temporary one are no doubt.
func TestAnActIsJudgedWhereverTheShellMayStand(t *testing.T) {
	x := newTable(t, "main")
	acts := []string{"git push origin main", "git commit -m x", "echo x > se.yaml"}
	for want, lines := range map[bool][]string{
		true: {
			// the cd fails, and the act runs where the shell was
			"cd /tmp/se/missing; %s", "cd /tmp/se/missing\n%s", "cd /tmp/se/missing || true; %s", "cd /tmp/se/missing || echo no; %s",
			"cd /tmp/se/missing && ls; %s", "cd /tmp/se/missing 2>/dev/null; %s", "pushd /tmp/se/missing; %s", "cd gone; %s",
			"cd /tmp/se/missing; cd gone; %s", "cd /tmp/se/missing; sh -c '%s'", "cd /tmp/se/missing; (%s)", "cd /tmp/se/missing; X=$(%s)",
			"cd /tmp/se/missing; ls && %s", "set -e; cd /tmp/se/missing && ls; %s", "set -e; set +e; cd /tmp/se/missing; %s",
			"cd /tmp/se/missing; echo x > a.md; %s", "cd /tmp/se/missing; mkdir -p a; %s", "cd /tmp/se/missing; cd ../../w/proj; %s",
			"cd /tmp/se/missing && cd /other; %s", "eval 'cd /tmp/se/missing'; %s", "eval 'cd /tmp/se/missing; %s'",
			// return and a program that is no exit end nothing
			"cd /tmp/se/missing || return; %s", "cd /tmp/se/missing || die no; %s", "sh -c 'cd /tmp/se/missing || return; %s'",
			"(cd /tmp/se/missing || exit 1); %s", "f() { cd /tmp/se/missing || return; }; f; %s",
			// the cd moves another shell
			"(cd /other; ls); %s", "cd /other & %s", "cd /other && ls & %s", "cd /other | cat; %s", "sh -c 'cd /other'; %s", "X=$(cd /other); %s",
			"(cd /other; ls) & %s", "(cd /other; ls) | cat; %s", "(cd /other && ls) | tail -1 && %s", "ls | (cd /other; cat) && %s", "(cd /other; ls) > a.txt; %s",
			"cd /other && ls &\n%s", "{ cd /other; ls; } & %s", "{ cd /other; ls; } &\n%s", "ls; { cd /other; } & ls; %s", "(cd /other) || ls; %s",
			"(cd /other; (cd /tmp/se; ls); ls); %s", "(f() { ls; }; f); %s", "(f() { cd /other; }; f); %s", "f() { cd /other; }; f & %s",
			"{ cd /other; ls; } | cat; %s", "ls | while read -r l; do cd /other; done; %s",
			// it may not run
			"true || cd /other; %s", "cd . || cd /other; %s", "[ -d /other/x ] && cd /other; %s", "test -d x || cd /other && %s",
			"grep -q x a.md && cd /other; %s", "if [ -d /other/x ]; then cd /other; fi; %s", "if ls; then ls; else cd /other; fi; %s",
			"if ls; then cd /other; elif pwd; then ls; fi; %s", "while false; do cd /other; done; %s", "until ls; do cd /other; done; %s",
			"for i in $(ls); do cd /other; done; %s", "case x in y) cd /other;; esac; %s", "case x in (y) cd /other ;; z) ls ;; esac; %s",
			"f() { cd /other; }; %s", "function f { cd /other; }; %s", "[ -d /other/x ] && ls && cd /other; %s", "false && cd /other; %s",
			// nobody knows where it goes
			"cd $X; %s", "cd $X && %s", "cd \"$(git rev-parse --show-toplevel)\"; %s", "cd -; %s", "popd; %s", "cd $X; cd sub; %s",
			// the line comes back
			"cd /other && ls && cd - && %s", "cd /other; cd - ; %s", "pushd /other; ls; popd; %s", "cd /other; for i in 1 2; do %s; cd /w/proj; done",
			"back() { cd /w/proj; }; cd /other; back; %s", "cd /other; if ls; then cd /w/proj; fi; %s", "for d in /other /w/proj; do cd $d; %s; done",
			// the folder is not made
			"cp a.txt /tmp/se/missing; cd /tmp/se/missing; %s", "false && mkdir /tmp/se/missing; cd /tmp/se/missing; %s",
			"mkdir /other/a; cd /tmp/se/missing; %s", "mkdir $A; cd $X; %s", "ls $X; cd $X; %s",
			// set -e holds only where it surely ran, and in its own shell
			"(set -e; ls); cd /tmp/se/missing; %s", "if ls; then set -e; fi; cd /tmp/se/missing; %s", "sh -c 'set -e'; cd /tmp/se/missing; %s",
			// a function that calls itself, or does nothing
			"f() { ls; f; }; f; %s", "f() { }; f; %s", "f() { }\n%s", "f() { :; }; f; %s", "a() { b; }; b() { a; }; a; %s", "function f { }; %s",
			"for a in /tmp/se/missing /other; do for b in x y; do cd $a/$b; done; done; %s",
			// nobody knows where it goes, and the last folder that the guard knows is another one
			"cd /other && ls; cd \"$(git rev-parse --show-toplevel)\" && %s", "D=$PWD; cd /other; make; cd \"$D\"; %s", "D=$(pwd); cd /other; make; cd \"$D\"; %s",
			"cd /other; make; cd \"$OLDPWD\"; %s", "cd \"$(mktemp -d)\"; ls; cd \"$OLDPWD\"; %s", "cd /other; cd \"$X\"; %s", "cd /other; pushd -; %s",
			"cd /other; for d in /w/*; do cd $d; %s; done", "cd /other; f() { cd $1; %s; }; f /w/proj", "for d in 1 2 3 4 5 6 7 8 9 a b c d e f g /w/proj; do cd /other/$d; %s; done",
			// it goes back when a program fails that makes a folder
			"cd /tmp/se; mkdir new/x || { cd /w/proj; %s; }", "cd /tmp/se && mkdir new/x && cd new/x || cd /w/proj; %s", "cd /tmp/se; tar xf a.tgz || { cd /w/proj; %s; }",
			"cd /other; if ! git clone https://e.com/x /tmp/se/new; then cd /w/proj; %s; fi", "cd /other; git worktree add /tmp/se/new HEAD || cd /w/proj; %s",
			// it goes out of a folder that the line makes, wherever that lies
			"mkdir -p $X; cd $X; cd ..; %s", "tar xf a.tgz; cd sub; cd \"$PWD/..\"; %s", "mkdir -p $X; cd $X; make; cd ../sub; %s", "export TMPDIR=$PWD; cd \"$(mktemp -d)\"; cd ..; %s",
			"cd /tmp/se/missing; mkdir -p out; cd /tmp/se/missing; %s",
			// what stands around it: a function in a group, time, break, a group that set -e does not end
			"main() { log() { echo $1; }; cd /other; log x; }; %s", "{ log() { ls; }; cd /other; log; } | cat; %s", "{ log() { ls; }; cd /other; log; } & %s",
			"time if ls; then cd /other; fi | cat; %s", "time for d in a b; do cd /other; done | cat; %s", "time while false; do cd /other; done; %s", "time case x in y) cd /other;; esac; %s",
			"cd /other; break; cd /w/proj; %s", "popd && cd /other; %s", "cd - && cd /other; %s",
			"for i in a; do continue; if ls; then ls; fi done || cd /other; %s", "for i in a; do { cd /other; exit; } done | cat; %s", "cd /other & break; %s", "{ T=/other; ls; } | cat; cd \"$T\"; %s", "X=/other & cd $X; %s", "cd /other; while true; do cd /w/proj; eval break; done; %s",
			"cd /other; for a in x; do for b in y; do cd /w/proj; break 2; done; cd /other; done; %s", "set -e; { [ -f x ] && cd /other; }; %s",
			// the line makes a folder in it or beside it, or one that the guard cannot read: it may be the project itself
			"R=$PWD; mkdir -p \"$R/x\"; cd \"$R\"; %s", "R=$(git rev-parse --show-toplevel); mkdir -p \"$R/dist\" && cd \"$R\" && git add -A && %s", "mkdir -p \"$PWD/x\"; cd \"$PWD\"; %s", "mkdir -p $X/a; cd $X; %s",
			"tar xf a.tgz -C \"$R\"; cd \"$R\"; %s", "unzip a.zip -d \"$R\"; cd \"$R\"; %s", "bash setup.sh \"$R\"; cd \"$R\"; %s", "cp -r sub \"$R/x\"; cd \"$R\"; %s", "node make.js \"$R/dist\"; cd \"$R\"; %s",
			"git worktree add $X HEAD; cd $X; %s", "R=$(git rev-parse --show-toplevel); git worktree add $R/../w HEAD; cd $R; %s", "mkdir -p $X; cd $X; %s", "git clone https://example.com/x.git \"$X\"; cd \"$X\"; %s",
			"mkdir -p /w/$X; cd /w/$X; %s", "D=/tmp/$X; mkdir $D; D=$(git rev-parse --show-toplevel); cd $D; %s", "R=$PWD; cd /other; sh -c \"cd /other; cd $R; %s\"", "cd sub; R=$PWD; cd /other; cd $R/..; %s", "cd /other; cd $X; cd /tmp/r/$Y; %s", "D=$PWD && ls & cd $D; cd gone || %s",
			// a folder of the temporary one that nobody makes
			"cd \"$TMPDIR/a\"; %s", "cd \"${TMPDIR:-/tmp}/x\"; %s", "W=$TMPDIR/build; cd $W; %s", "cd \"$TMPDIR/a\" || true; %s", "cd \"$TMPDIR/a\" && ls; %s", "cd /tmp/r/$X; %s", "T=$(mktemp -d); ls $T/a; cd $T/a; cd $T; cd a; cd /w/proj; %s",
			// a calculation and a test are commands too
			"((CI)) && cd \"$(mktemp -d)\"; %s", "((CI)) || cd \"$(mktemp -d)\"; %s", "T=$(mktemp -d); (( n > 3 )) && cd $T; %s", "(( $# > 0 )) && cd /other; %s", "if ((CI)); then cd /other; fi; %s", "echo $((1+1)); (( $(%s) ))",
			"([[ -d x ]]) && %s", "[[ -d x ]]&& %s", "[[ -d x ]]||%s", "[[ -d x ]]; %s",
			"cat <(%s)", "diff <(ls) <(cd sub/..; %s)", "cd /other | tee >(cat); %s",
		},
		false: {
			// the act runs only where the cd leads, or not at all
			"cd /tmp/se/missing && %s", "cd /tmp/se/missing && ls && %s", "cd /tmp/se/missing || exit 1; %s", "cd /tmp/se/missing || { echo no; exit 1; }; %s",
			"cd /tmp/se/missing && ls || exit 1; %s", "set -e; cd /tmp/se/missing; %s", "set -euo pipefail\ncd /tmp/se/missing\n%s", "set -e\nset -u\ncd /tmp/se/missing\n%s",
			"if ! cd /tmp/se/missing; then exit 1; fi; %s", "if cd /tmp/se/missing; then %s; fi", "die() { echo no; exit 1; }; cd /tmp/se/missing || die; %s",
			"f() { cd /tmp/se/missing || return; %s; }; f",
			"cd /other; %s", "cd /other && ls; %s", "[ -d /other ] && cd /other && %s", "eval 'cd /other'; %s", "{ cd /other; }; %s", "(cd /other; %s)",
			"if ls; then cd /other; else cd /tmp/se; fi; %s", "f() { cd /other; }; f; %s", "cd /other; (cd /w/proj; ls); %s", "cd /other; cd /tmp/se; cd -; %s",
			"for d in a b; do cd /other || continue; %s; done", "cd /other; ls; cd sub; ls | cat; %s", "for d in /other /tmp/se; do cd $d; %s; done", "for d in a b; do cd /other/$d && %s; done",
			// the line makes the folder
			"mkdir -p /tmp/se/missing; cd /tmp/se/missing; %s", "mkdir -p /tmp/se/missing/a && cd /tmp/se/missing; %s", "D=/tmp/se/missing; mkdir -p $D; cd \"$D\"; %s",
			"git clone https://example.com/x.git /tmp/se/missing; cd /tmp/se/missing; %s", "git worktree add /tmp/se/missing HEAD; cd /tmp/se/missing; %s",
			"ls || mkdir /tmp/se/missing; cd /tmp/se/missing; %s", "if ls; then mkdir /tmp/se/missing; fi; cd /tmp/se/missing; %s",
			"[ -d /tmp/se/missing ] || mkdir /tmp/se/missing; cd /tmp/se/missing; %s", "mkdir /tmp/se/missing; cd /tmp/se/missing/a; %s",
			"mkdir -p /tmp/se/missing | cat; cd /tmp/se/missing; %s", "{ mkdir -p /tmp/se/missing; ls; }; cd /tmp/se/missing; %s",
			"for i in a b; do mkdir -p /tmp/se/missing/$i; done; cd /tmp/se/missing/b; %s", "mkdir -p /tmp/se/missing/{a,b}; cd /tmp/se/missing/a; %s",
			"(mkdir -p /tmp/se/missing); cd /tmp/se/missing; %s", "f() { mkdir -p /tmp/se/missing; }; f; cd /tmp/se/missing; %s",
			"git worktree add /tmp/se/missing HEAD | tail -1; cd /tmp/se/missing; %s", "git worktree add /tmp/se/missing HEAD 2>&1 | tail -1 && cd /tmp/se/missing && %s",
			"gh repo clone x/y /tmp/se/missing; cd /tmp/se/missing; %s", "python3 -m venv /tmp/se/missing; cd /tmp/se/missing; %s",
			// a temporary folder, or one that nobody can read and the line makes
			"cd \"$(mktemp -d)\"; %s", "T=$(mktemp -d); cd $T; %s", "T=$(mktemp -d) && cd \"$T\" && git init -q && %s", "T=$(mktemp -d -p /tmp/se); mkdir $T/a; cd $T/a; %s",
			"T=$(mktemp -d /tmp/se/x.XXXX); cd $T; %s", "T=`mktemp -d`; mkdir -p $T/a; cd $T/a; %s", "cd $TMPDIR; %s", "cd ${TMPDIR}/a && %s",
			"mk() { mkdir -p \"$1\"; cd \"$1\"; }; mk /tmp/se/missing; %s", "mkdir -p /tmp/$X; cd /tmp/$X; %s", "for d in $(ls); do git clone . /tmp/r/$d; cd /tmp/r/$d; %s; done",
			// a folder that lies outside the project, whatever its name
			"for d in /tmp/r/*/; do (cd \"$d\" && %s); done", "ls /tmp/r | while read p; do cd /tmp/r/$p || exit 1; %s; done", "cd /tmp/r-$$ && ls && cd sub && %s",
			// a function or a program that the guard does not know makes it
			"mk() { mkdir -p /tmp/se/missing/$1; git init -q /tmp/se/missing/$1; }; mk a; cd /tmp/se/missing/a; %s", "mk() { git init -q $W/$1; }; W=/tmp/se/missing; mk a; cd $W/a; %s",
			"mk() { local d=/tmp/se/missing/$1; rm -rf $d; git clone -q /other $d; }; mk a; cd /tmp/se/missing/a; %s", "clone() { git clone -q https://e.com/$1 /tmp/se/missing/$2; }; clone o/a a; cd /tmp/se/missing/a; %s",
			"/tmp/mk.sh /tmp/se/missing; cd /tmp/se/missing; %s", "go run ./cmd/fixture -out /tmp/se/missing; cd /tmp/se/missing; %s", "python3 make.py --out=/tmp/se/missing; cd /tmp/se/missing; %s",
			"7z x fix.7z -o/tmp/se/missing; cd /tmp/se/missing; %s", "make fixture OUT=/tmp/se/missing; cd /tmp/se/missing; %s", "cmake -B /tmp/se/missing . && cmake --build /tmp/se/missing; cd /tmp/se/missing; %s", "gen $TMPDIR; cd $TMPDIR/a; %s",
			"cd $TMPDIR/x-$$ && %s", "cd /other; D=$PWD/a; cd $D; %s", "for f in a b; do if ls; then { ls; } fi done; cd /other; %s", "case $X in a) ls;; b) (ls) esac; cd /other; %s", "cd /other; D=$(pwd); cd /tmp/se; cd \"$D/a\"; %s", "cd \"${TMPDIR:-/tmp}/x\" && %s", "sh mk.sh /tmp/se/missing; cd /tmp/se/missing; %s", "D=/tmp/x-$$; mkdir $D; cd $D; %s", "time (cd /other; %s)",
			"set -e; f() { cd /tmp/se/missing; }; f; %s",
			"git init /tmp/se/missing; cd /tmp/se/missing; %s", "tar -xf a.tgz -C /tmp/se; cd /tmp/se/missing; %s", "cp -r /other /tmp/se/missing; cd /tmp/se/missing; %s",
		},
	} {
		for _, form := range lines {
			for _, act := range acts {
				line := strings.ReplaceAll(form, "%s", act)
				rule := map[string]string{"git push": "git.dev-branch", "git comm": "git.dev-branch", "echo x >": "settings.files"}[act[:8]]
				if got := x.rules("bash", line); strings.Contains(got, rule) != want {
					t.Errorf("%s: %q; want refused: %v", line, got, want)
				}
			}
		}
	}
	for line, want := range map[string]string{
		"git -C $X push origin main":                    "git.dev-branch git.flow-merge",
		"cd /other; git -C $X push origin main":         "",
		"git -C $X commit -m x":                         "", // another repository, as far as SE knows
		"cd /tmp/se/missing; rm se.yaml":                "settings.files",
		"cd /tmp/se/missing && echo x > /other/se.yaml": "files.outside",
		"cd /other; git push --no-verify":               "git.no-verify",
		// an unknown folder is no known one: only what may be the project's own counts there
		"cd $X; cp a.txt ../b.txt":                                 "",
		"cd $X/a && echo x > ../b.txt":                             "",
		"cd /tmp/se; cd $X; cp a.txt ../../b":                      "",
		"cd $X; rm -rf .se":                                        "settings.files",
		"mkdir $X; cd $X; echo x > ../se.yaml":                     "settings.files",
		"mkdir $X; cd $X; rm -rf ../.se":                           "settings.files",
		"mkdir $X; cd $X; rm -rf .se ../a":                         "",
		"export TMPDIR=$PWD; cd $(mktemp -d); echo x > ../se.yaml": "settings.files",
		"T=$(mktemp -d); git -C $T push":                           "",
		// git -C with a folder that the guard reads in part
		"D=/tmp/x-$(date +%s); git clone -q . $D; git -C $D commit --allow-empty -m x; git -C $D push origin HEAD:main": "",
		"D=/tmp/x-$$; git init -q --bare $D.git; git clone -q $D.git $D; git -C $D push -q origin main":                 "",
		"for r in /tmp/repos/*; do git -C $r push -q origin main; done":                                                 "",
		`T="${TMPDIR:-/tmp}/x-$$"; git clone . "$T"; git -C "$T" push origin main`:                                      "",
		"git -C $X/sub push origin main": "git.dev-branch git.flow-merge",
		// the target of a redirect is no program
		"{ echo a; echo b; } \\\n > \"/tmp/se/o-$X.txt\"":      "",
		"{ echo a; } >> \"$GITHUB_OUTPUT\"":                    "",
		"while read -r l; do echo $l; done \\\n < \"$F\"":      "",
		"while read -r l; do echo $l; done < \"$F\"":           "",
		"for i in 1 2; do (ls) \\\n > \"/tmp/se/$i-$X\"; done": "",
		"> /tmp/se/l git push --no-verify":                     "git.dev-branch git.flow-merge git.no-verify",
		"{ $F; } > /tmp/se/l":                                  "shell.unparsed",
		"T=$(mktemp -d); echo x > $T/se.yaml":                  "",
		"cd $(mktemp -d); echo x > ../a.md":                    "",
		"cd $(mktemp -d); echo x > /other/a.md":                "files.outside",
		"cd $(mktemp -d -p sub); git push -f":                  "git.dev-branch git.flow-merge git.force-push",
		// what stands in ( ) and beside | is judged too, where it runs
		"(cd /other; git push origin main) & ls":                                       "",
		"cat a.txt | (cd /other; tee a.md)":                                            "files.outside",
		"cat a.txt | (cd /tmp/se; tee a.md)":                                           "",
		"cd /tmp/se; (ls; cp a.txt ../a.md)":                                           "files.outside",
		"(cd /other; ls) | tee a.md":                                                   "",
		"(cd /other; ls) > a.md":                                                       "",
		"(cd /tmp/se; ls) > se.yaml":                                                   "settings.files",
		"(p() { git push origin main; }; p)":                                           "git.dev-branch git.flow-merge",
		"for a in 1 2; do for b in main x; do git push origin $b; done; done":          "git.dev-branch git.flow-merge",
		"for b in x main; do for a in 1 2; do echo $a; git push origin $b; done; done": "git.dev-branch git.flow-merge",
		"for a in ma x; do for b in y in; do git push origin $a$b; done; done":         "git.dev-branch git.flow-merge",
		"alias g='GIT_PAGER=cat git'; g push origin main":                              "git.dev-branch git.flow-merge",
		"alias g=git; alias p='g push'; p origin main":                                 "git.dev-branch git.flow-merge",
		"alias ls='ls --color'; ls":                                                    "",
		// a branch that git makes in another folder is none of the project, also in a line that the guard cannot follow
		"time -p { ls; }; (cd /other; git checkout -b w9); git push origin HEAD":                                           "git.dev-branch git.flow-merge",
		"if [[ -d sub ]] then ls; fi; (cd /other && git checkout -b w9); git commit -m x":                                  "git.dev-branch",
		"for ((i=0;i<2;i++)) { ls; }; cd /other; git switch -c w9; cd /w/proj; git push":                                   "git.dev-branch git.flow-merge",
		"if [[ -d sub ]] then ls; fi; git clone . /tmp/se/c && cd /tmp/se/c && git checkout -b w9; cd /w/proj; git commit": "git.dev-branch",
		"if [[ -d sub ]] then ls; fi; git checkout -b w9; git commit -m x":                                                 "",
		// what lies in .se/sessions/ is guarded, whatever its name; so is a file named from $PWD
		"git rm -f .se/sessions/$X/a": "settings.files", "git checkout main -- .se/sessions/$X/a": "settings.files", "git restore .se/sessions/$X": "settings.files",
		"for s in $(ls); do git checkout main -- .se/sessions/$s/chat.yaml; done": "settings.files",
		"git checkout w2 -- $X/a": "", "echo x > $PWD/se.yaml": "settings.files", "cd sub; echo x > $(pwd)/../se.yaml": "settings.files", "echo x > $PWD/notes/a.md": "", "cd sub; echo x > $PWD/../../a.md": "files.outside",
		// a removal of folders in a place that hangs on a folder nobody can read, but that the line makes or that is a temporary one
		"cd /tmp/fix/$X; rm -rf .se": "", "cd $TMPDIR/a; rm -rf .se": "", "gen $X/c; cd $X/c; rm -rf .se": "", "mkdir -p $X/a; cd $X; rm -rf .se": "settings.files", "for d in /w/*/; do (cd $d && rm -rf .se); done": "settings.files",
	} {
		if got := x.rules("bash", line); got != want {
			t.Errorf("%s: %q; want %q", line, got, want)
		}
	}
	x = newTable(t, "work")
	for _, l := range []struct{ tool, line, want string }{
		// a doubt about a folder is no write outside: these write in the project
		{"bash", "cmake -B out; cd out; make; cd ..; cp a.txt b.txt", ""}, {"bash", "npm run build; cd dist; tar czf ../x.tgz .; cd ..", ""},
		{"bash", "cargo new foo; cd foo; cargo build; cd ..; echo ok > ok.txt", ""}, {"bash", "cmake -B out; if [ -d out ]; then cd out; make > ../x.log; fi", ""},
		{"bash", "git switch w2; cd newpkg; go vet .; cd ..; echo x > b.txt", ""}, {"bash", "bash mk.sh /tmp/se/missing; cd /tmp/se/missing; git add -A; git commit -qm x; echo ok > ../log", ""},
		{"bash", "mkdir -p \"$PWD/newx\"; cd newx; echo x > ../c.txt", ""}, {"bash", "git mv web w9; cd w9; echo x > ../c.txt", ""},
		{"pwsh", "try { cd web; npm ci } finally { cd .. }; Set-Content b.txt x", ""}, {"pwsh", "& { cd web; npm ci }; cd ..; Set-Content b.txt x", ""},
		{"pwsh", "try { cd web || exit 1; npm ci } finally { cd .. }; Set-Content b.txt x", ""}, {"pwsh", "function Go { cd /other }; Set-Content b.txt x", ""},
		{"pwsh", "Start-Job { cd ..; npm start }; Set-Content b.txt x", ""},
		{"pwsh", "cd web; npm ci; if (-not $?) { cd ..; throw 'x' }; cd ..; Set-Content b.txt x", ""}, {"pwsh", "dotnet publish -o out; cd out; .\\app.exe; cd ..; Set-Content b.txt x", ""},
		// $PWD is the folder where it stands, not where it is used
		{"pwsh", "$old = $PWD; cd C:\\; dir; cd $old; Set-Content docs/a.md x", ""}, {"pwsh", "$old = $PWD; cd ~; dir; cd $old; Set-Content docs/a.md x; Remove-Item -Recurse dist", ""},
		{"pwsh", "$root = $PWD; cd C:\\; dir; Set-Content $root\\docs\\a.md x", ""}, {"pwsh", "$old = $PWD.Path; cd /other; dir; cd $old; Set-Content docs/a.md x", ""}, {"bash", "old=$PWD; cd /opt; ls; cd $old; echo x > docs/a.md", ""},
		{"pwsh", "$old = $PWD; cd /other; cd $old; Set-Content se.yaml x", "settings.files"}, {"pwsh", "Set-Content $PWD\\se.yaml x", "settings.files"}, {"pwsh", "Set-Content \"$PWD/docs/a.md\" x", ""},
		// the values of a foreach
		{"pwsh", "foreach ($r in '/other','/tmp/se') { Push-Location $r; git push origin main; Pop-Location }", ""}, {"pwsh", "foreach ($r in 'a','b') { cd /other/$r; git commit -am x; git push origin main }", ""},
		{"pwsh", "$repos = '/other','/tmp/se'; foreach ($r in $repos) { cd $r; git push origin main }", ""}, {"pwsh", "foreach ($r in @('/tmp/se', '/tmp/se/b')) { git -C $r push origin main }", ""},
		{"pwsh", "foreach ($r in '/other','/w/proj') { cd $r; git push origin main }", "git.dev-branch git.flow-merge"}, {"pwsh", "foreach ($r in Get-ChildItem) { cd $r; git push origin main }", "git.dev-branch git.flow-merge"},
		{"pwsh", "foreach ($r in 1,2) { cd /other }; git push origin main", ""}, {"pwsh", "foreach ($r in '/tmp/se/missing','/other') { cd $r || exit 1; git push origin main }", ""}, {"pwsh", "foreach ($r in '/tmp/se/missing','/other') { cd $r && git push origin main }", ""},
		{"pwsh", "foreach ($r in '/other','/tmp/se/missing') { cd $r; git push origin main }", "git.dev-branch git.flow-merge"},
		{"pwsh", "foreach ($r in 'a','b') { cd $env:TEMP\\$r; Remove-Item -Recurse -Force .se }", ""}, {"pwsh", "foreach ($b in 'main','dev') { git push origin $b }", "git.dev-branch git.flow-merge"},
		{"pwsh", "robocopy C:\\work\\SE $scratch\\c /E | Out-Null; Set-Location $scratch\\c; Remove-Item -Recurse -Force .se", ""}, {"pwsh", "cargo new $env:TEMP\\foo; cd $env:TEMP\\foo; git push origin main", ""},
		{"pwsh", "$f = 'a.txt', 'se.yaml'; Remove-Item $f", "settings.files"}, {"pwsh", "Set-Content (Join-Path $PWD se.yaml) x", "settings.files"}, {"pwsh", "cd (Join-Path $PWD 'docs'); Set-Content se.yaml x", ""},
		{"pwsh", "$d = Join-Path -Path $PWD -ChildPath 'x'; mkdir $d; cd $d; cd ..; Set-Content se.yaml x", "settings.files"},
		// a removal by pattern
		{"pwsh", "Remove-Item * -Include *.log,*.tmp", ""}, {"pwsh", "Remove-Item .\\* -Include *.tmp -Recurse", ""}, {"pwsh", "Remove-Item * -Filter *.log", ""}, {"pwsh", "Remove-Item * -Include *.log -WhatIf", ""},
		{"pwsh", "Remove-Item -Recurse -Force * -Include *.pyc", ""}, {"pwsh", "Remove-Item * -Recurse -Include __pycache__,.pytest_cache", ""}, {"pwsh", "Remove-Item -Path * -Exclude se.yaml,.se,.git -Recurse", ""},
		{"pwsh", "Copy-Item C:\\work\\lib\\* . -Include *.md", ""}, {"pwsh", "Copy-Item C:\\work\\lib\\* -Destination . -Filter *.md", ""},
		{"pwsh", "Remove-Item * -Include *.yaml", "settings.files"}, {"pwsh", "Remove-Item * -Recurse -Include *.log,.se", "settings.files"}, {"pwsh", "Remove-Item * -Exclude se.yaml,.git -Recurse", "settings.files"},
		{"pwsh", "Remove-Item *", "settings.files"}, {"pwsh", "Remove-Item * -Exclude .se", "settings.files"}, {"pwsh", "Remove-Item * -Exclude se.yaml,sessions -Recurse", "settings.files"},
		{"pwsh", "cd out -ErrorAction Stop; Set-Content ..\\x.log a", ""}, {"pwsh", "New-Item -ItemType Directory -Path src\\n1,src\\n2; cd src\\n2; Set-Content ..\\..\\b.txt x", ""},
		// one that is sure is one, and so is one where the cds lead
		{"bash", "{ cd /tmp/se; ls; } | cat; echo x > ../a.md", "files.outside"}, {"bash", "[ -d x ] && cd /other; echo x > a.md", "files.outside"},
		{"bash", "cd gone; echo x > /etc/a", "files.outside"}, {"bash", "cd ..; echo x > a.md", "files.outside"},
	} {
		if got := x.rules(l.tool, l.line); got != l.want {
			t.Errorf("%s: %s: %q; want %q", l.tool, l.line, got, l.want)
		}
	}
	x = newTable(t, "main")
	a := action("agent", "hook", "bash", "cd /tmp/se/missing; git push origin main")
	if vs := x.e.verdicts(a, simple(a, nil), x.place); len(vs) == 0 || !strings.Contains(vs[0].Remedy, "cd FOLDER && COMMAND") || !strings.Contains(vs[0].Remedy, "git -C FOLDER") {
		t.Errorf("the remedy: %+v", vs)
	}
	a = action("agent", "hook", "bash", "git push origin main")
	if vs := x.e.verdicts(a, simple(a, nil), x.place); len(vs) == 0 || strings.Contains(vs[0].Remedy, "FOLDER") {
		t.Errorf("the remedy with one folder: %+v", vs)
	}
}
