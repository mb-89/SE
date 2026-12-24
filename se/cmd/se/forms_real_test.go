package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/sedoc"
	"se/internal/sedoc/templates"
	"se/internal/testkit/real"
	"se/std"
)

// PG2.2 (IF5.b, SE_REAL=1): the built se and its daemon take a form that lies outside the project, and write its answers
// into a new item. A fake has no areas of the disk, so only this sees whether SE may read there.
func TestRealFormIntoAnItem(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built se and its daemon: SE_REAL=1")
	}
	tmp := t.TempDir()
	bin, run, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se := real.Build(t, bin, "se", "se/cmd/se")
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	git := exec.Command("git", "init", "-q", "-b", "main")
	git.Dir = proj
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	requirement, err := (&templates.Service{Std: std.FS}).ItemTemplate("requirement")
	if err != nil {
		t.Fatal(err)
	}
	form := filepath.Join(tmp, "back.html")
	page := fmt.Sprintf("<!doctype html><html><head><meta name=\"se-template\" content=\"%s\"><meta name=\"se-hash\" content=\"%s\"></head><body>"+
		"<script type=\"application/json\" id=\"se-answers\">{\"id\":\"F1\",\"title\":\"The road\",\"kind\":\"guess\",\"status\":\"review\"}</script>"+
		"<script type=\"application/json\" id=\"se-instance\">{}</script></body></html>", requirement.Ref(), sedoc.Hash(map[string]any{}))
	if err := os.WriteFile(form, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	below := filepath.Join(proj, "docs") // a command names its files from the folder where it runs
	if err := os.Mkdir(below, 0o700); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(se, "form", "../../back.html", "--to", `req\f1.md`)
	c.Dir, c.Env = below, append(os.Environ(), hub.DirEnv+"="+run)
	out, err := c.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "Saved 3 answers in docs/req/f1.md. 6 answers need a look:") || !strings.Contains(string(out), "kind: \"guess\" is not allowed here. Allowed: one of functional") {
		t.Errorf("%v: %s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(proj, "docs", "req", "f1.md")); !strings.Contains(string(b), "id: F1") || strings.Contains(string(b), "guess") {
		t.Errorf("the item: %s", b)
	}
}
