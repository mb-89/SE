package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/sedoc"
	"se/internal/testkit/real"
	"se/std"
	"se/tests/pages"
)

// formProject builds se, and gives it with a repository of its own and the environment of a person at their computer. Its daemon ends
// with the test.
func formProject(t *testing.T) (se, tmp, proj string, env []string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built se and its daemon: SE_REAL=1")
	}
	tmp = t.TempDir()
	bin, run := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run")
	proj = filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se = real.Build(t, bin, "se", "se/cmd/se")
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
	return se, tmp, proj, append(os.Environ(), hub.DirEnv+"="+run, "CLAUDE_CODE_REMOTE=", "SSH_CONNECTION=")
}

// PG2.2 (IF5.b, SE_REAL=1): the built se and its daemon take a form that lies outside the project, and write its answers
// into a new item. A fake has no areas of the disk, so only this sees whether SE may read there.
func TestRealFormIntoAnItem(t *testing.T) {
	se, tmp, proj, env := formProject(t)
	requirement, err := (&sedoc.Service{Std: std.FS}).ItemTemplate("requirement")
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
	c.Dir, c.Env = below, env
	out, err := c.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "Saved 3 answers in docs/req/f1.md. 6 answers need a look:") || !strings.Contains(string(out), "kind: \"guess\" is not allowed here. Allowed: one of functional") {
		t.Errorf("%v: %s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(proj, "docs", "req", "f1.md")); !strings.Contains(string(b), "id: F1") || strings.Contains(string(b), "guess") {
		t.Errorf("the item: %s", b)
	}
}

// UC21 (SE_REAL=1): the agent asks the built se for the form of a requirement and waits in the background. A person opens the link in
// a browser, changes the title and presses Save. The requirement has the new title, and the wait ends by itself.
//
// serves: IF4.h
func TestRealFormAtTheComputerOfAPerson(t *testing.T) {
	se, tmp, proj, env := formProject(t)
	if err := exec.Command("node", "-e", "require('playwright')").Run(); err != nil {
		t.Skipf("node with Playwright is not there: %v; remedy: %s", err, pages.Install)
	}
	write := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	home := filepath.Join(proj, "docs", "req", "F1.md")
	write(filepath.Join(proj, "se.yaml"), "project:\n  name: proj\n")
	write(home, "---\nid: F1\ntemplate: requirement\ntitle: The old road\nkind: functional\nstatus: review\nstatement: SE shall name the road\nphases: [\"6\"]\nfacets:\n  - verification: {methods: [test], pass: \"Test: it does\"}\nwhy: It is so\ntraces: [UC1]\n---\n")
	run := func(env []string, args ...string) (string, error) {
		c := exec.Command(se, args...)
		c.Dir, c.Env = proj, env
		out, err := c.CombinedOutput()
		return string(out), err
	}
	out, err := run(env, "form", "docs/req/F1.md")
	link := regexp.MustCompile(`http://127\.0\.0\.1:\d+/form/([0-9a-f]+)`).FindStringSubmatch(out)
	name := regexp.MustCompile(`se form wait ([0-9a-f]+);`).FindStringSubmatch(out)
	if err != nil || link == nil || name == nil || strings.Contains(link[1], name[1]) { // each user of the machine sees the name of the wait
		t.Fatalf("%v: %s", err, out)
	}
	type end struct {
		out string
		err error
	}
	waited := make(chan end, 1)
	go func() { out, err := run(env, "form", "wait", name[1]); waited <- end{out, err} }()
	title := `[data-n="title"] textarea`
	job, _ := json.Marshal([]map[string]any{{"url": link[0], "steps": []map[string]string{{"do": "fill", "at": title, "text": "The new road"}, {"do": "click", "at": "#se-act"}, {"do": "says", "text": "complete"}}}})
	write(filepath.Join(tmp, "job.json"), string(job))
	node := exec.Command("node", filepath.FromSlash("../../internal/pages/forms/testdata/drive.cjs"), filepath.Join(tmp, "job.json"))
	saw, err := node.CombinedOutput()
	if err != nil || !strings.Contains(string(saw), "Saved 1 answer in docs/req/F1.md. The form is complete") {
		t.Fatalf("the browser: %v %s", err, saw)
	}
	if b, _ := os.ReadFile(home); !strings.Contains(string(b), "title: The new road") {
		t.Errorf("the requirement: %s", b)
	}
	select {
	case e := <-waited:
		if e.err != nil || !strings.Contains(e.out, "Saved 1 answer in docs/req/F1.md.") {
			t.Errorf("the agent hears: %v %s", e.err, e.out)
		}
	case <-time.After(20 * time.Second):
		t.Error("the person pressed Save, and the agent still waits")
	}
	res, err := http.Get(link[0])
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusGone {
		t.Errorf("a complete form still answers: %s", res.Status)
	}
}

// The daemon of a cloud session makes the form as a file, and says why and what each one does.
//
// serves: IF4.h
func TestRealFormOfACloudSessionIsAFile(t *testing.T) {
	se, _, proj, env := formProject(t)
	c := exec.Command(se, "form", "form-requirement", "--to", "docs/req/F2.md")
	c.Dir, c.Env = proj, append(env, "CLAUDE_CODE_REMOTE=true")
	out, err := c.CombinedOutput()
	file := regexp.MustCompile(`review/\S+\.html`).FindString(string(out))
	if err != nil || !strings.Contains(string(out), "SE runs in a cloud session") || !strings.Contains(string(out), "se form <the file> --to docs/req/F2.md") || strings.Contains(string(out), "http://") {
		t.Fatalf("%v: %s", err, out)
	}
	if b, err := os.ReadFile(filepath.Join(proj, filepath.FromSlash(file))); err != nil || !strings.Contains(string(b), "give the file back") {
		t.Errorf("the file %s: %v", file, err)
	}
}
