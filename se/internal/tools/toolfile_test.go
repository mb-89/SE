package tools

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The flow tool in .flow/flow.html is the tool file that SE uses: one HTML file that a browser and Node both run.

const toolFile = "../../../.flow/flow.html"

// The two marks of the file: what stands between them is the page, and a comment for Node; the rest is a script, and a
// comment for the browser.
const pageFrom, pageTo = "/*-->", "<!--*/"

// The file loads nothing beside it, starts as a page in standards mode, and neither part ends the comment around the other.
// serves: F65.a, F65.b, F65.e
func TestTheToolFileIsOneFile(t *testing.T) {
	b, err := os.ReadFile(toolFile)
	if err != nil {
		t.Fatal(err)
	}
	head, rest, ok := strings.Cut(string(b), pageFrom)
	page, script, ok2 := strings.Cut(rest, pageTo)
	if !ok || !ok2 || strings.TrimSpace(head) != "<!--" {
		t.Fatalf("the file has no page between %s and %s", pageFrom, pageTo)
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(page)), "<!doctype html>") {
		t.Error("the page starts with no doctype: a browser shows it in quirks mode")
	}
	if strings.Contains(page, "*/") {
		t.Error("the page holds */, which ends the comment that Node reads it as")
	}
	if script = strings.TrimSpace(script); strings.Count(script, "-->") != 1 || !strings.HasSuffix(script, "//-->") {
		t.Error("the script holds -->, which ends the comment that a browser reads it as")
	}
	if l := regexp.MustCompile(`(?i)<script[^>]*\ssrc\s*=[^>]*>|<link[^>]*\shref\s*=\s*["']?[^"'>d#][^>]*>`).FindString(page); l != "" {
		t.Errorf("the page loads a second file: %s", l)
	}
}

// Node runs the same file with nothing to install: each command of the manifest is in the help, each setting has its value
// and its source, and the file gives the steps of a role.
// serves: F65.c, F65.d, F67.a, F67.b, F67.c
func TestRealTheToolFileRunsInNode(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real Node: set SE_REAL=1")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node on this machine")
	}
	file, err := filepath.Abs(toolFile)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir() // a project with the tool, a file of settings for it, and nothing else
	if err := os.WriteFile(filepath.Join(dir, "flow.yaml"), []byte("max_workers: 7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	run := func(args ...string) (string, error) {
		c := exec.Command("node", append([]string{file}, args...)...)
		c.Dir = dir
		c.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "USERPROFILE=" + dir, "SYSTEMROOT=" + os.Getenv("SYSTEMROOT")}
		out, err := c.CombinedOutput()
		return string(out), err
	}
	text, err := run("manifest")
	var m struct{ Commands []struct{ Name string } }
	if err != nil || json.Unmarshal([]byte(text), &m) != nil || len(m.Commands) == 0 {
		t.Fatalf("the manifest: %v %.300s", err, text)
	}
	help, err := run("help")
	if err != nil {
		t.Fatalf("the help: %v %s", err, help)
	}
	lines := strings.Split(help, "\n")
	for _, c := range m.Commands {
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l+" ", "  "+c.Name+" ") }) {
			t.Errorf("the help does not name the command %s of the manifest", c.Name)
		}
	}
	settings, err := run("settings")
	for _, want := range []string{`max_workers\s+7\s+\[flow\.yaml\]`, `depth\s+\d+\s+\[default\]`} {
		if err != nil || !regexp.MustCompile(want).MatchString(settings) {
			t.Errorf("the settings: %v, no %s in %.900s", err, want, settings)
		}
	}
	if out, err := run("how", "agent"); err != nil || len(out) < 200 {
		t.Errorf("the steps of a role: %v %.300s", err, out)
	}
	if out, err := run("how", "nobody"); err == nil || !strings.Contains(out, "expected one of") {
		t.Errorf("a role that the file does not have: %v %.300s", err, out)
	}
}
