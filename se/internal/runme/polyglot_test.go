package runme

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/io/programs"
)

// IN1.1 (C14): RUNME is one polyglot file that cmd, PowerShell and sh all run. cmd reads its batch part; sh skips
// the batch part as a here-document and runs its sh part. PowerShell runs a .cmd file through cmd.

// scriptName is the name of the one RUNME file at the root of SE. The rename is this one line (IN1.1, the name
// question).
const scriptName = "RUNME.cmd"

// Lines that join the two parts. In sh, head opens a here-document that ends at tail; in cmd, head is a label and
// tail a comment.
const (
	head = `:<<"::SH"`
	tail = "::SH"
)

// root is the root of this copy of SE, seen from this package.
var root = filepath.Join("..", "..", "..")

// polyglot reads the RUNME file and answers its batch part and its sh part.
func polyglot(t *testing.T) (file []byte, batch, sh string) {
	t.Helper()
	file, err := os.ReadFile(filepath.Join(root, scriptName))
	if err != nil {
		t.Fatalf("no RUNME file: %v", err)
	}
	s := string(file)
	if !strings.HasPrefix(s, head+"\n") {
		t.Fatalf("the first line is not %q: %q", head, strings.SplitN(s, "\n", 2)[0])
	}
	batch, sh, ok := strings.Cut(strings.TrimPrefix(s, head+"\n"), "\n"+tail+"\n")
	if !ok {
		t.Fatalf("no line %q ends the batch part", tail)
	}
	return file, batch, sh
}

// R-1: the structure of the polyglot. Each fault here breaks one shell, and only a run on that shell shows it.
func TestRunmeIsOnePolyglot(t *testing.T) {
	file, batch, sh := polyglot(t)
	if bytes.ContainsRune(file, '\r') {
		t.Error("the file has a CR: the sh part breaks (R5)")
	}
	for i, b := range file {
		if b > 0x7e || (b < 0x20 && b != '\n') {
			t.Errorf("byte %d is %#x: the file is plain ASCII (R5)", i, b)
			break
		}
	}
	if strings.HasPrefix(string(file), "#!") {
		t.Error("a #! line: cmd runs it as a command")
	}
	if !strings.HasPrefix(batch, "@echo off\n") {
		t.Errorf("the batch part does not start with @echo off: %q", strings.SplitN(batch, "\n", 2)[0])
	}
	last := func(part string) string {
		lines := strings.Split(strings.TrimRight(part, "\n"), "\n")
		return lines[len(lines)-1]
	}
	if got := last(batch); got != "exit /b %errorlevel%" {
		t.Errorf("the batch part ends with %q, want the exit code of runme", got)
	}
	if !strings.Contains(batch, `"%bin%\runme.exe" %*`) {
		t.Error("the batch part does not hand every word to runme.exe")
	}
	if got := last(sh); got != `exec "$bin/runme" "$@"` {
		t.Errorf("the sh part ends with %q, want exec of runme", got)
	}
	if strings.Contains(sh, "\n"+tail+"\n") || strings.Contains(batch, "\n"+tail) {
		t.Errorf("the line %q is in the file twice", tail)
	}
	// cmd finds a label in a file with LF line ends only when no label crosses a 512-byte block (R5). Every label
	// that goto or call names is in the first 512 bytes; a label line is ":name", a comment is "::".
	label := regexp.MustCompile(`(?mi)^\s*:([a-z_][a-z0-9_]*)\s*$`)
	for _, m := range label.FindAllStringSubmatchIndex(string(file), -1) {
		if name := string(file[m[2]:m[3]]); m[1] > 512 {
			t.Errorf("the label %q ends at byte %d, after the first 512 bytes", name, m[1])
		}
	}
	jump := regexp.MustCompile(`(?i)\b(?:goto\s+:?|call\s+:)([a-z_][a-z0-9_]*)`)
	for _, m := range jump.FindAllStringSubmatch(batch, -1) {
		if !regexp.MustCompile(`(?mi)^\s*:` + m[1] + `\s*$`).MatchString(string(file[:min(512, len(file))])) {
			t.Errorf("%q names a label that is not in the first 512 bytes", m[0])
		}
	}
	// The batch part says what the sh part says (RUNME.ps1 did too): the same progress, refusal and failure lines.
	for _, want := range []string{"RUNME: installing %s (winget)", "RUNME: refused: %s is missing and there is no winget to install it; remedy: install %s, then run RUNME again",
		"RUNME: could not install %s with winget; remedy: install %s, then run RUNME again"} {
		for _, what := range []string{"Git", "Go"} {
			line := strings.ReplaceAll(strings.ReplaceAll(want, "%s", what), "(winget)", "^(winget^)")
			if !strings.Contains(batch, line) {
				t.Errorf("the batch part has no line %q", line)
			}
		}
	}
	for _, want := range []string{"Git.Git", "GoLang.Go", "GOTOOLCHAIN=auto", "-buildvcs=false", "reg query"} {
		if !strings.Contains(batch, want) {
			t.Errorf("the batch part has no %q", want)
		}
	}
	if regexp.MustCompile(`(?mi)^\s*[^r\s].*powershell`).MatchString(batch) { // a rem line may name it
		t.Error("the batch part calls PowerShell: one shell per run (R3)")
	}
	if files.ModesHold {
		if info, err := os.Stat(filepath.Join(root, scriptName)); err != nil || info.Mode()&0o111 == 0 {
			t.Errorf("the file is not executable: sh runs it as %s only then", scriptName)
		}
	} else if out, err := exec.Command("git", "-C", root, "ls-files", "-s", scriptName).Output(); err != nil || !strings.HasPrefix(string(out), "100755 ") {
		t.Errorf("the file is not executable: sh runs it as %s only then", scriptName)
	}
	attrs, err := os.ReadFile(filepath.Join(root, ".gitattributes"))
	if err != nil || !regexp.MustCompile(`(?m)^/?`+regexp.QuoteMeta(scriptName)+`\s.*\beol=lf\b`).Match(attrs) {
		t.Errorf(".gitattributes does not keep %s at LF (R5)", scriptName)
	}
}

// R-3: the polyglot is the only RUNME file, and the README names no other.
func TestOneRunmeFile(t *testing.T) {
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "RUNME") && e.Name() != scriptName {
			t.Errorf("a second RUNME file: %s", e.Name())
		}
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`RUNME(\.\w+)?`).FindAllString(string(readme), -1) {
		if m != "RUNME" && m != scriptName {
			t.Errorf("the README names %s", m)
		}
	}
}

// R-4 (door, SE_REAL=1, Linux): a copy of SE without a build builds SE with the real Go, then hands the words to
// runme. The copy holds only the RUNME file and se/.
func TestRunmeBuildsAndHandsOver(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real build: set SE_REAL=1")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on this machine")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go on this machine")
	}
	d := filepath.Join(t.TempDir(), "se")
	if err := os.CopyFS(filepath.Join(d, "se"), os.DirFS(filepath.Join(root, "se"))); err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join(root, scriptName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, scriptName), script, 0o755); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(sh, filepath.Join(d, scriptName), "--help")
	c.Dir = t.TempDir()
	var o, e strings.Builder
	c.Stdout, c.Stderr = &o, &e
	if err := c.Run(); err != nil {
		t.Fatalf("%v; stdout %q, stderr %q", err, o.String(), e.String())
	}
	if !strings.HasPrefix(o.String(), "usage: se ") {
		t.Errorf("runme did not answer: stdout %q, stderr %q", o.String(), e.String())
	}
	for _, p := range []string{"runme", "se"} {
		if _, err := os.Stat(filepath.Join(d, ".build", programs.Real{}.File(p))); err != nil {
			t.Errorf("no build of %s: %v", p, err)
		}
	}
}
