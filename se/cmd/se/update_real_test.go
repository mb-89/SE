package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/releases"
	"se/internal/testkit/real"
)

// SE_REAL=1, IT6 and Q6 of IN1.6: a project of an older SE, with a document of an older template and a setting at its old place.
// se new in a session lists what changes and writes nothing; with the yes of the person the part of the daemon that owns the
// documents moves them. The settings wait for the line that the person types, and then the project names the SE that is here.
func TestRealAProjectComesAlongWithSE(t *testing.T) {
	d := startWorld(t)
	free, port := listen(t)
	_ = free.Close()
	d.door(t, port) // the hook of the line that the person types
	company := filepath.Join(filepath.Dir(d.proj), "acme")
	if err := os.CopyFS(company, os.DirFS("../../internal/sedoc/testdata/company")); err != nil {
		t.Fatal(err)
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(p string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(d.proj, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	run := func(name string, args ...string) string {
		t.Helper()
		c := exec.Command(name, args...)
		c.Dir, c.Env = d.proj, d.env
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v: %s", name, args, err, out)
		}
		return string(out)
	}
	module := func(version string) {
		write(filepath.Join(d.proj, "se.yaml"), "project:\n  name: p\n  se: 0.4.0\ntests.quiet: 9 # ours\ncomponents:\n  acme: {dev: true, path: "+real.JSON(company)+", version: "+version+"}\n")
	}
	write(filepath.Join(d.home, ".gitconfig"), "[user]\n\tname = t\n\temail = t@example.com\n")
	module("v1.0.0")
	run(d.se, "doc", "create", "acme/risk", "docs/risk.md", "--state", "complete", "--instance", `{"title":"Supplier fails","level":"low"}`)
	run("git", "add", "-A")
	run("git", "commit", "-qm", "with SE 0.4.0")
	content := filepath.Join(company, "risk", "content.cue")
	first, err := os.ReadFile(content)
	if err != nil {
		t.Fatal(err)
	}
	write(content, strings.Replace(string(first), ` | "high"`, "", 1))
	module("v2.0.0")

	yaml, doc := read("se.yaml"), read("docs/risk.md")
	said := run(d.se, "new")
	for _, want := range []string{"docs/risk.md: acme/risk@1.0.0 is acme/risk@2.0.0 now", "run se new --yes"} {
		if !strings.Contains(said, want) {
			t.Errorf("the list lacks %q:\n%s", want, said)
		}
	}
	if read("se.yaml") != yaml || read("docs/risk.md") != doc {
		t.Error("the list changed a file")
	}
	said = run(d.se, "new", "--yes")
	if doc = read("docs/risk.md"); !strings.Contains(said, "/se:cfg renew") || read("se.yaml") != yaml ||
		!strings.Contains(doc, "acme/risk@2.0.0") || !strings.Contains(read("docs/risk.history.jsonl"), "acme/risk@1.0.0") {
		t.Errorf("after the yes:\n%s\n%s\n%s", said, read("se.yaml"), doc)
	}
	typed, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": d.proj, "hook_event_name": "UserPromptExpansion",
		"expansion_type": "slash_command", "command_name": "se:cfg", "command_args": "renew", "prompt": "/se:cfg renew"})
	said = d.run(string(typed), d.build(t, "se-hook"), "--harness", "claude")
	said += run(d.se, "new")
	if yaml = read("se.yaml"); !strings.Contains(said, "it was on 0.4.0") || !strings.Contains(yaml, "\n  se: "+releases.This()+"\n") ||
		!strings.Contains(yaml, "      sentinel:\n        tests.quiet: 9 # ours") {
		t.Errorf("after the line of the person:\n%s\n%s", said, yaml)
	}
	if said = run(d.se, "new"); !strings.Contains(said, "nothing is missing") {
		t.Errorf("the second time: %s", said)
	}
}
