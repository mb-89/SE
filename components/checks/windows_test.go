package checks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"kern/v4/git"
	"se/components/template"
	"se/components/wrapup"
)

// The fixtures spell what the check finds with placeholders, so this file does not break its own
// rules: @BS@ is a backslash, @CR@ the two characters of a carriage return's escape and [SL] a
// slash.
var spelled = strings.NewReplacer("@BS@", `\`, "@CR@", `\`+"r", "[SL]", "/")

func fixtureText(lines ...string) string { return spelled.Replace(strings.Join(lines, "\n") + "\n") }

// lineRules are a file's findings as `<line> <rule>`.
func lineRules(found []Parity) []string {
	var got []string
	for _, p := range found {
		got = append(got, fmt.Sprintf("%d %s", p.Line, p.Rule))
	}
	return got
}

func want(t *testing.T, what string, got, wanted []string) {
	t.Helper()
	if !reflect.DeepEqual(nonNil(got), nonNil(wanted)) {
		t.Errorf("%s:\n got  %q\n want %q", what, got, wanted)
	}
}

func TestLineEndingsWantsLFForAllAndCRLFForCmdAndBat(t *testing.T) {
	want(t, "missing", lineRules(ParityTree(nil, "", false)), []string{"1 line-endings"})
	want(t, "without the rule", lineRules(ParityFindings(Attributes, "*.sh text eol=lf\n")),
		[]string{"1 line-endings", "1 line-endings", "1 line-endings"})
	want(t, "cmd and bat before the rule", lineRules(ParityFindings(Attributes,
		"*.cmd text eol=crlf\n*.bat text eol=crlf\n* text=auto eol=lf\n")), []string{"1 line-endings", "1 line-endings"})
	want(t, "the rule", lineRules(ParityFindings(Attributes,
		"# LF everywhere\n* text=auto eol=lf\n*.cmd text eol=crlf\n*.bat text eol=crlf\n*.png binary\n")), nil)
}

func TestPowerShellFindsEachEscapeAndStrayDollarOncePerLine(t *testing.T) {
	text := fixtureText(
		`Write-Host "one@BS@ntwo"`,                      // 1: \n
		`Write-Host "one@BS@ttwo"`,                      // 2: \t
		`git commit -m "say @BS@"hi@BS@""`,              // 3: \"
		`$price = "costs $5"`,                           // 4: $ before a digit
		`$sum = "100 $ in all"`,                         // 5: $ before nothing
		"Write-Host \"one`ntwo `$5 $env:HOME ${name}\"", // the backtick's escapes and variables
		`Write-Host "$($item.Name) $_ $? $$ $^"`,
		`Write-Host 'one@BS@ntwo $5'`,
		`$lines = $text -split "@CR@?@BS@n"`,
		`if ($text -match "^@BS@d+$") { }`,
		`# Write-Host "one@BS@ntwo"`,
		`Write-Host "one@BS@ntwo" # windows-parity: the backslash is the text's own`,
		`$body = @"`,
		`a here-string@BS@n`, // 14: \n in a here-string
		`"@`,
		`<# "one@BS@ntwo" #>`,
		`Write-Host "said ""yes"""`,
	)
	want(t, "ps1", lineRules(ParityFindings("scripts/x.ps1", text)), []string{
		"1 powershell-escape", "2 powershell-escape", "3 powershell-escape", "4 powershell-dollar",
		"5 powershell-dollar", "14 powershell-escape"})
}

func TestPowerShellInAWorkflowIsTheStepsPowerShellRuns(t *testing.T) {
	text := fixtureText(
		"name: ci",
		"on: push",
		"jobs:",
		"  windows:",
		"    runs-on: windows-2025",
		"    steps:",
		"      - uses: actions/checkout@v7",
		"      - name: default shell, PowerShell on Windows",
		"        run: |",
		`          Write-Host "${{ matrix.os }} $env:RUNNER_OS"`,
		`          Write-Host "one@BS@ntwo"`, // 11
		"      - name: bash",
		"        shell: bash",
		`        run: echo "one@BS@ntwo"`,
		"  linux:",
		"    runs-on: ubuntu-26.04",
		"    steps:",
		"      - shell: pwsh",
		`        run: Write-Host "costs $5"`, // 19
		"      - run: echo \"$5\"",
	)
	want(t, "workflow", lineRules(ParityFindings(".github/workflows/ci.yml", text)),
		[]string{"11 powershell-escape", "19 powershell-dollar"})
	defaults := fixtureText(
		"defaults:",
		"  run:",
		"    shell: powershell",
		"jobs:",
		"  one:",
		"    runs-on: ubuntu-26.04",
		"    steps:",
		`      - run: Write-Host "one@BS@ttwo"`, // 8
	)
	want(t, "workflow defaults", lineRules(ParityFindings(".github/workflows/d.yml", defaults)),
		[]string{"8 powershell-escape"})
	action := fixtureText("runs:", "  using: composite", "  steps:", "    - shell: pwsh", `      run: Write-Host "a $ b"`)
	want(t, "composite action", lineRules(ParityFindings(".github/actions/x/action.yml", action)),
		[]string{"5 powershell-dollar"})
}

func TestATestPathIsJoinedByTheLanguagesJoin(t *testing.T) {
	python := fixtureText(
		`target = str(tmp_path) + "/se.toml"`, // 1
		`target = f"{tmp_path}/se.toml"`,      // 2
		`target = home + "@BS@@BS@x"`,         // 3
		`target = tmp_path / "se.toml"`,
		`url = f"repos/{repo}/issues"`,
		`hook = "bash ${CLAUDE_PLUGIN_ROOT}/x.sh"`,
		`ref = name + "/" + branch`,
		`page = f"https://{root}/x"`,
		`posix = f"{tmp_path.as_posix()}/x"`,
		`said = f"{root}/x"  # windows-parity: the text names the path as a person reads it`,
	)
	want(t, "python", lineRules(ParityFindings("tests/test_x.py", python)),
		[]string{"1 test-path-join", "2 test-path-join", "3 test-path-join"})
	golang := fixtureText(
		`	path := dir + "[SL]se.toml"`,                // 1
		`	path := t.TempDir() + "[SL]se.toml"`,        // 2
		`	path := fmt.Sprintf("%s[SL]se.toml", root)`, // 3
		`	path := filepath.Join(dir, "se.toml")`,
		`	ref := "refs/remotes/" + remote + "/" + branch`,
	)
	want(t, "go", lineRules(ParityFindings("x/y_test.go", golang)),
		[]string{"1 test-path-join", "2 test-path-join", "3 test-path-join"})
	want(t, "not a test", lineRules(ParityFindings("x/y.go", golang)), nil)
	want(t, "a helper in a test folder", lineRules(ParityFindings("test/helpers.py", python)),
		[]string{"1 test-path-join", "2 test-path-join", "3 test-path-join"})
	want(t, "not a test either", lineRules(ParityFindings("scripts/helpers.py", python)), nil)
}

func TestATestStripsNoCarriageReturn(t *testing.T) {
	python := fixtureText(
		`text = text.replace("@CR@@BS@n", "@BS@n")`, // 1
		`lines = text.split("@CR@@BS@n")`,           // 2
		`line = line.rstrip("@CR@")`,                // 3
		`crlf = text.replace("@BS@n", "@CR@@BS@n")`,
		`data = data.replace(b"@CR@@BS@n", b"@BS@n")  # windows-parity: a process's output on Windows`,
	)
	want(t, "python", lineRules(ParityFindings("tests/test_x.py", python)),
		[]string{"1 test-cr-strip", "2 test-cr-strip", "3 test-cr-strip"})
	golang := fixtureText(
		`	got = strings.ReplaceAll(string(want), "@CR@@BS@n", "@BS@n")`, // 1
		`	line = strings.TrimSuffix(line, "@CR@")`,                      // 2
		`	crlf := strings.ReplaceAll(text, "@BS@n", "@CR@@BS@n")`,
	)
	want(t, "go", lineRules(ParityFindings("x/y_test.go", golang)), []string{"1 test-cr-strip", "2 test-cr-strip"})
}

// index is a git door backend over one repository's index and HEAD, as the commit hook reads them.
type index struct {
	staged map[string]string
	head   map[string]string
}

func (b *index) Run(_ context.Context, c git.Command) (string, error) {
	args := strings.Join(c.Args, " ")
	names := func(files map[string]string) string {
		var all []string
		for name := range files {
			all = append(all, name)
		}
		sort.Strings(all)
		return strings.Join(all, "\x00") + "\x00"
	}
	switch {
	case args == "ls-files -z":
		return names(b.staged), nil
	case args == "rev-parse --verify -q HEAD":
		if b.head == nil {
			return "", &git.Error{Command: c, Code: 1}
		}
		return "0123456789abcdef\n", nil
	case strings.HasPrefix(args, "diff --cached --name-only -z"):
		changed := map[string]string{}
		for name, text := range b.staged {
			if b.head[name] != text {
				changed[name] = text
			}
		}
		return names(changed), nil
	case strings.HasPrefix(args, "show :"):
		return b.staged[strings.TrimPrefix(args, "show :")], nil
	}
	return "", fmt.Errorf("the index answers no %s", c)
}

func TestTheCommitHookRefusesAFindingItChangesUntilItIsResolvedAndKeepsItsNote(t *testing.T) {
	root := t.TempDir()
	attributes := "* text=auto eol=lf\n*.cmd text eol=crlf\n*.bat text eol=crlf\n"
	b := &index{staged: map[string]string{Attributes: attributes, "tests/test_old.py": fixtureText(`x.rstrip("@CR@")`)},
		head: map[string]string{Attributes: attributes}}
	b.head["tests/test_old.py"] = b.staged["tests/test_old.py"]
	t.Cleanup(git.Use(b))
	env := wrapup.Env{Root: root, Session: "s1"}.Defaults()
	run := ParityRun{Root: root, Staged: true, Note: NoteOnce(env)}
	check := func() (int, string) {
		var out strings.Builder
		return run.Check(context.Background(), &out), out.String()
	}
	// A finding in a file the commit leaves alone is not this commit's.
	if code, out := check(); code != 0 || !strings.Contains(out, "passed (0 file(s))") {
		t.Fatal(code, out)
	}
	b.staged["tests/test_new.py"] = fixtureText(`target = str(tmp_path) + "/se.toml"`)
	code, out := check()
	if code != 1 || !strings.Contains(out, "tests/test_new.py:1: test-path-join:") || !strings.Contains(out, "refused (1 finding(s))") {
		t.Fatal(code, out)
	}
	notes, err := env.Notes()
	if err != nil || len(notes) != 1 || !strings.HasPrefix(notes[0], "windows-parity: tests/test_new.py:1: test-path-join:") {
		t.Fatal(notes, err)
	}
	// Resolved by its reason beside it.
	b.staged["tests/test_new.py"] = fixtureText(`target = str(tmp_path) + "/se.toml"  # windows-parity: the text a person reads`)
	if code, out := check(); code != 0 {
		t.Fatal(code, out)
	}
	// Resolved by the fix; a .gitattributes the commit leaves alone without the rule only warns.
	b.staged["tests/test_new.py"] = fixtureText(`target = tmp_path / "se.toml"`)
	b.staged[Attributes], b.head[Attributes] = "*.sh text eol=lf\n", "*.sh text eol=lf\n"
	if code, out := check(); code != 0 || strings.Count(out, "warning: .gitattributes:1: line-endings:") != 3 ||
		!strings.Contains(out, "3 warning(s)") {
		t.Fatal(code, out)
	}
	// The commit that touches it without the rule is refused.
	b.staged[Attributes] = "*.sh text eol=lf\n*.md text\n"
	if code, out := check(); code != 1 || !strings.Contains(out, "refused (3 finding(s))") {
		t.Fatal(code, out)
	}
	// Each finding is noted once, however often a commit is tried.
	check()
	notes, _ = env.Notes()
	if len(notes) != 1+3 {
		t.Fatal(notes)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(wrapup.Folder), "s1", "notes.md")); err != nil {
		t.Fatal(err)
	}
}

func TestThePushHookChecksWhatThePushedCommitsChange(t *testing.T) {
	root := t.TempDir()
	tree := map[string]string{Attributes: "* text=auto eol=lf\n*.cmd text eol=crlf\n*.bat text eol=crlf\n",
		"tests/test_a.py": fixtureText(`x.rstrip("@CR@")`), "tests/test_b.py": fixtureText(`y.rstrip("@CR@")`)}
	var asked []string
	t.Cleanup(git.Use(backend(func(c git.Command) (string, error) {
		args := strings.Join(c.Args, " ")
		asked = append(asked, args)
		switch {
		case args == "ls-tree -r --name-only -z abc":
			return ".gitattributes\x00tests/test_a.py\x00tests/test_b.py\x00", nil
		case strings.HasPrefix(args, "log --format= --name-only -z --no-renames --diff-filter=d old..abc --not --remotes=origin"):
			return "tests/test_b.py\x00\x00gone.py\x00", nil
		case strings.HasPrefix(args, "show abc:"):
			return tree[strings.TrimPrefix(args, "show abc:")], nil
		}
		return "", fmt.Errorf("no %s", args)
	})))
	var out strings.Builder
	run := ParityRun{Root: root, Rev: "abc", Range: "old..abc --not --remotes=origin"}
	if code := run.Check(context.Background(), &out); code != 1 || strings.Contains(out.String(), "test_a.py") ||
		!strings.Contains(out.String(), "tests/test_b.py:1: test-cr-strip:") {
		t.Fatal(code, out.String(), asked)
	}
}

type backend func(git.Command) (string, error)

func (b backend) Run(_ context.Context, c git.Command) (string, error) { return b(c) }

// A repository `se new repo` starts holds the line-endings rule from its first commit: SE's
// template software, which every kind of software adds to, scaffolds a `.gitattributes` that
// passes it.
func TestTheSoftwareTemplateScaffoldsTheLineEndingsRule(t *testing.T) {
	catalog, err := template.LoadFolder(filepath.Join("..", "..", "templates"), template.SERepository)
	if err != nil {
		t.Fatal(err)
	}
	software, ok := catalog["software"]
	if !ok {
		t.Fatal("no template software")
	}
	files, err := template.Scaffold(software, "app", "An app.", "", "app")
	if err != nil {
		t.Fatal(err)
	}
	attributes, ok := files[filepath.Join("app", Attributes)] // Scaffold names its files natively
	if !ok {
		var names []string
		for name := range files {
			names = append(names, name)
		}
		t.Fatalf("software scaffolds no %s: %q", Attributes, names)
	}
	want(t, "the scaffolded attributes", lineRules(ParityFindings(Attributes, attributes)), nil)
}
