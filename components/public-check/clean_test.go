package publiccheck

import (
	"path/filepath"
	"testing"

	"github.com/dlclark/regexp2"
)

// A blob without a content hit is kept clean and neither read nor matched again, even unread; a
// blob with a hit is matched on every run, and other patterns key another store.
func TestACleanStoreSkipsOnlyBlobsWithoutAContentHit(t *testing.T) {
	patterns := []Pattern{{Label: "term", Regex: regexp2.MustCompile("secret", 0), Accept: always}}
	path := filepath.Join(t.TempDir(), "clean")
	first := loadClean(path)
	report := &Report{}
	scanFiles([]File{{Path: "a.txt", Data: []byte("plain"), Sha: "aaa"}, {Path: "b.txt", Data: []byte("a secret"), Sha: "bbb"}},
		patterns, nil, report, false, first)
	if len(report.Hits) != 1 || !first.clean("aaa") || first.clean("bbb") {
		t.Fatalf("hits %v, clean aaa %t, clean bbb %t", report.Hits, first.clean("aaa"), first.clean("bbb"))
	}
	first.save()
	again := loadClean(path)
	report = &Report{}
	scanFiles([]File{{Path: "a.txt", Sha: "aaa"}, {Path: "b.txt", Data: []byte("a secret"), Sha: "bbb"}},
		patterns, nil, report, false, again)
	if len(report.Hits) != 1 || report.Files != 2 {
		t.Fatalf("the second run: hits %v of %d files", report.Hits, report.Files)
	}
	other := []Pattern{{Label: "term", Regex: regexp2.MustCompile("plain", 0), Accept: always}}
	if cleanKey(patterns) != cleanKey(patterns) || cleanKey(patterns) == cleanKey(other) {
		t.Fatalf("keys %q and %q", cleanKey(patterns), cleanKey(other))
	}
}
