package timeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheVaultOfThePlannedSnapshotIsItsRecording holds the notes obs builds the Timeline from, made
// from the tracked snapshot of planned days, to SE's recording of them (tests/recorded/timeline.txt,
// tests/recorded.py): the manifest, then one note per row in the table's order.
func TestTheVaultOfThePlannedSnapshotIsItsRecording(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "timeline-planned.json"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := LoadSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	files := Vault(s, false)
	order := []string{"manifest.md"}
	for _, row := range Rows(s, false) {
		order = append(order, row.Path)
	}
	var got strings.Builder
	for _, path := range order {
		got.WriteString("=== " + path + "\n" + files[path])
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "recorded", "timeline.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != len(files) || got.String() != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Fatalf("the vault differs from tests/recorded/timeline.txt:\n%s", got.String())
	}
}
