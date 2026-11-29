package delegation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The Go port of difflib answers as Python's: testdata/difflib.json holds unified_diff's answer for
// random line lists, the large ones past autojunk's 200 lines among them.
func TestTheUnifiedDiffIsPythons(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "difflib.json"))
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		Cases []struct {
			A, B, Diff []string
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil || len(recorded.Cases) == 0 {
		t.Fatalf("no cases: %v", err)
	}
	for n, c := range recorded.Cases {
		got := unifiedDiff(c.A, c.B, "before", "now", 1)
		if len(got) == 0 && len(c.Diff) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.Diff) {
			t.Fatalf("case %d: got\n%q\nPython\n%q", n, got, c.Diff)
		}
	}
}
