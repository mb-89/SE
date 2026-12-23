package stories

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"se/tests/pages"
)

// Story 16, the last row: an SE project names the flow tool in its se.yaml, as a person writes it there, and the commands of
// the tool are the agent's and the person's. GitHub is the stand-in.
func TestStory16UseAToolInSE(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("the flow tool needs node")
	}
	m, dir := project(t)
	b, err := os.ReadFile("../../../.flow/flow.html")
	if err := errors.Join(err, os.MkdirAll(filepath.Join(dir, ".flow"), 0o755), os.WriteFile(filepath.Join(dir, ".flow", "flow.html"), b, 0o644)); err != nil {
		t.Fatal(err)
	}
	version := regexp.MustCompile(`id="flow-manifest">\s*\{[^{]*?"version": ?"([^"]+)"`).FindSubmatch(b)
	if version == nil {
		t.Fatal("the flow tool names no version in its manifest")
	}
	list, err := os.OpenFile(filepath.Join(dir, "se.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(list, "components:\n  flow:\n    source: .flow/flow.html\n    version: %s\n    sha256: %x\n", version[1], sha256.Sum256(b))
	if err := errors.Join(err, list.Close()); err != nil {
		t.Fatal(err)
	}
	m.github(t, node, dir)
	if out, code := m.Run(t, dir, "", "git", "remote", "set-url", "origin", "https://github.com/mb-89/rig.git"); code != 0 {
		t.Fatalf("git remote: %d\n%s", code, out)
	}
	m.stopHub() // the next one has the stand-in for GitHub in its environment, and gives it to the tool that it starts
	walkOf(t, m, dir, "story-16-in-an-se-project", "story-16-use-a-tool-with-or-without-se")
}

// browser gives the machine page.js, which opens the page of the flow tool in the Chromium of this computer.
func (m *Machine) browser(t *testing.T) {
	t.Helper()
	at, err := filepath.Abs("testdata/flow/page.js")
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("node", "-e", "require('playwright')").Run(); err != nil {
		if os.Getenv("SE_REAL") != "1" {
			t.Skip("the page of the flow tool needs " + pages.Install)
		}
		t.Fatalf("node with Playwright is not there (%v); remedy: %s", err, pages.Install)
	}
	m.Env = append(m.Env, "PAGE_JS="+at)
	if os.Getenv("PLAYWRIGHT_BROWSERS_PATH") == "" { // Playwright looks for its browsers below the home, and that of the machine is empty
		if cache, err := os.UserCacheDir(); err == nil {
			m.Env = append(m.Env, "PLAYWRIGHT_BROWSERS_PATH="+filepath.Join(cache, "ms-playwright"))
		}
	}
}
