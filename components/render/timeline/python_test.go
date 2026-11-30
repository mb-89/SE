package timeline_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"se/components/render/timeline"
)

// testdata/python holds what timeline.py wrote, recorded once from it: GitHub's answers it read
// (graphql.json), the snapshots it saved from them without and with [timeline] ages, the notes it
// built from each (vault*.json: their paths in Python's order and their text) and obs's core
// configuration it wrote. The Go build reads the same answers and writes the same bytes.

type recording struct {
	Repositories map[string]map[string]any `json:"repositories"`
	Refused      map[string]string         `json:"refused"`
}

func readPython(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "python", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func recorded(t *testing.T) *fakeGitHub {
	t.Helper()
	var r recording
	if err := json.Unmarshal(readPython(t, "graphql.json"), &r); err != nil {
		t.Fatal(err)
	}
	github := newGitHub(r.Repositories)
	github.refuse = map[string]error{}
	for name, reason := range r.Refused {
		github.refuse[name] = &timeline.ReadError{Reason: reason}
	}
	for _, data := range r.Repositories {
		if _, ok := data["pulls"]; !ok {
			data["pulls"] = []any{}
		}
	}
	return github
}

func TestAReadWritesTheSnapshotTimelinePyWrote(t *testing.T) {
	for _, c := range []struct {
		ages bool
		file string
	}{{false, "snapshot.json"}, {true, "snapshot-ages.json"}} {
		s, err := timeline.Read(context.Background(), []string{"o/a", "o/b", "o/c"}, recorded(t).post, now, c.ages)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := string(s.JSON()), string(readPython(t, c.file)); got != want {
			t.Errorf("%s differs:\n%s", c.file, got)
		}
	}
}

func TestASnapshotTimelinePyWroteIsWrittenAgainByteForByte(t *testing.T) {
	for _, file := range []string{"snapshot.json", "snapshot-ages.json", "../timeline-planned.json"} {
		data := readPython(t, file)
		s, err := timeline.LoadSnapshot(data)
		if err != nil {
			t.Fatal(err)
		}
		want := string(data)
		if file == "../timeline-planned.json" {
			want = want[:len(want)-1] // the fixture ends in a newline json.dumps does not write
		}
		if got := string(s.JSON()); got != want {
			t.Errorf("%s differs:\n%s", file, got)
		}
	}
}

func TestTheNotesAreTheBytesTimelinePyBuilt(t *testing.T) {
	for _, c := range []struct {
		ages            bool
		snapshot, vault string
	}{{false, "snapshot.json", "vault.json"}, {true, "snapshot-ages.json", "vault-ages.json"}} {
		s, err := timeline.LoadSnapshot(readPython(t, c.snapshot))
		if err != nil {
			t.Fatal(err)
		}
		var want struct {
			Order []string          `json:"order"`
			Files map[string]string `json:"files"`
		}
		if err := json.Unmarshal(readPython(t, c.vault), &want); err != nil {
			t.Fatal(err)
		}
		got := timeline.Vault(s, c.ages)
		for path, text := range want.Files {
			if got[path] != text {
				t.Errorf("%s %s differs:\n got  %q\n want %q", c.vault, path, got[path], text)
			}
		}
		if len(got) != len(want.Files) {
			t.Errorf("%s: %d notes, Python built %d", c.vault, len(got), len(want.Files))
		}
		var paths []string
		for _, row := range timeline.Rows(s, c.ages) {
			paths = append(paths, row.Path)
		}
		same(t, c.vault+" order", append([]string{"manifest.md"}, paths...), want.Order)
	}
}

func TestEveryRepositoryRefusedFailsTheRead(t *testing.T) {
	_, err := timeline.Read(context.Background(), []string{"o/c"}, recorded(t).post, now, false)
	var refused *timeline.ReadError
	if !errors.As(err, &refused) || err.Error() != "o/c: GitHub refused the read: Could not resolve to a Repository with the name 'o/c'." {
		t.Fatalf("%v", err)
	}
}
