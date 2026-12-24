package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// PS2.3 (F44.b, SE_REAL=1): the template version that a document started with reaches the other computers, also where
// the project keeps .se/ or each JSON file out of Git. Here a second clone opens and changes the document after its
// template changed.
func TestRealFrozenTemplateReachesAClone(t *testing.T) {
	d := startWorld(t)
	tmp := filepath.Dir(d.proj)
	company := filepath.Join(tmp, "acme")
	if err := os.CopyFS(company, os.DirFS("../../internal/sedoc/testdata/company")); err != nil {
		t.Fatal(err)
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(d.home, ".gitconfig"), "[user]\n\tname = t\n\temail = t@example.com\n")
	run := func(dir, name string, args ...string) string {
		t.Helper()
		c := exec.Command(name, args...)
		c.Dir, c.Env = dir, d.env
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v: %s", name, args, err, out)
		}
		return string(out)
	}
	module := func(dir, version string) {
		write(filepath.Join(dir, "se.yaml"), "project:\n  name: p\ncomponents:\n  acme: {dev: true, path: "+real.JSON(company)+", version: "+version+"}\n")
	}
	content := filepath.Join(company, "risk", "content.cue")
	first, err := os.ReadFile(content)
	if err != nil {
		t.Fatal(err)
	}
	for name, ignore := range map[string]string{"whole folder": ".se/\n", "a pattern": "*.json\n/.se/results/\n"} {
		write(content, string(first))
		one, two := filepath.Join(tmp, name, "one"), filepath.Join(tmp, name, "two")
		if err := os.MkdirAll(one, 0o700); err != nil {
			t.Fatal(err)
		}
		run(one, "git", "init", "-q", "-b", "main")
		module(one, "v1.0.0")
		write(filepath.Join(one, ".gitignore"), ignore)
		said := run(one, d.se, "doc", "create", "acme/risk", "docs/risk.md", "--state", "complete", "--instance", `{"title":"Supplier fails","level":"high"}`)
		if strings.Contains(said, "Git ignores") {
			t.Errorf("%s: %s", name, said)
		}
		run(one, "git", "add", "-A")
		run(one, "git", "commit", "-qm", "one")
		if held := run(one, "git", "ls-files"); name == "whole folder" && strings.Contains(held, ".se/status.json") || !strings.Contains(held, "tokens.json") {
			t.Errorf("%s: Git holds\n%s", name, held)
		}
		run(tmp, "git", "clone", "-q", one, two)
		write(content, strings.Replace(string(first), ` | "high"`, "", 1))
		module(two, "v2.0.0")
		// SE tells of the older version by itself: in a project that the daemon opens now, and in one that it follows.
		module(one, "v2.0.0")
		for _, dir := range []string{one, two} {
			told := ""
			for end := time.Now().Add(20 * time.Second); !strings.Contains(told, "docs/risk.md is on acme/risk@1.0.0; the template is now acme/risk@2.0.0") && time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
				told = run(dir, d.se, "status", "W")
			}
			if !strings.Contains(told, "docs/risk.md is on acme/risk@1.0.0; the template is now acme/risk@2.0.0") {
				t.Errorf("%s, %s: the warnings are\n%s", name, filepath.Base(dir), told)
			}
		}
		run(two, d.se, "doc", "get", "docs/risk.md")
		run(two, d.se, "doc", "patch", "docs/risk.md", "--patch", `[{"op":"replace","path":"/title","value":"Two"}]`)
		if b, _ := os.ReadFile(filepath.Join(two, "docs", "risk.md")); !strings.Contains(string(b), "acme/risk@1.0.0") || !strings.Contains(string(b), "Two") {
			t.Errorf("%s: the document of the clone is\n%s", name, b)
		}
	}
}
