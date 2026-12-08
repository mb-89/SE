package checks

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// Finding 5 of the wave 1 review: the open findings of a deleted file are removed when a check meets it.
func TestDeletedFileHasNoFindings(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	_ = tree.Seed(findingsPath, []byte(`{"format": "findings/1", "findings": [`+
		`{"rule": "des-004", "path": "ch6/contracts.json", "severity": "error", "cause": "c", "remedy": "r"},`+
		`{"rule": "des-004", "path": "other/contracts.json", "severity": "error", "cause": "c", "remedy": "r"}]}`))
	x := sio.IO{Files: tree, Harness: harness.NewFake(nil), Env: map[string]string{}}
	if _, ok, err := checkFile(x, "", "ch6/contracts.json"); !ok || !errors.Is(err, sio.ErrNotFound) {
		t.Fatalf("%v %v", ok, err)
	}
	b, _ := tree.Read(findingsPath)
	if strings.Contains(string(b), "ch6/contracts.json") || !strings.Contains(string(b), "other/contracts.json") {
		t.Fatalf("%s", b)
	}
}

// Finding 10 of the wave 1 review (C13): in a foreign project the prose check keeps no finding.
func TestProseInForeignProject(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default})
	_ = tree.Seed("notes/a.md", []byte("A.\n"))
	x := sio.IO{Files: tree, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}}
	if a := Check(x, []string{"notes/a.md"}); a.Kind != cli.Critical {
		t.Fatalf("%+v", a)
	}
	if _, err := tree.Read(findingsPath); err == nil {
		t.Fatal("kept a finding in a foreign project")
	}
}
