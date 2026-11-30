package publiccheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A check of a --rev records its verdict on that commit's tree in the repository's verdict store,
// which the push of the integration branch needs (scripts/verdicts.py reads it): passed for a clean
// tree, failed for one with a hit; one for a push to another remote than origin records none, as
// its `remote:` terms are not origin's, nor one of no history.
func TestACheckOfARevRecordsItsVerdictOnItsTreeForOriginOnly(t *testing.T) {
	for _, c := range []struct {
		name, content, remote string
		noHistory, recorded   bool
		passed                bool
	}{
		{"clean", "clean\n", "", false, true, true},
		{"a hit", "/" + "home/alice\n", "", false, true, false},
		{"for origin", "clean\n", "origin", false, true, true},
		{"for another remote", "clean\n", "mirror", false, false, false},
		{"of no history", "clean\n", "", true, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			r.commit(map[string]string{"file.txt": c.content}, "Add file.txt")
			if c.remote != "" {
				r.addRemote(c.remote, "https://example.com/owner/"+c.remote+".git")
			}
			out, _ := r.run(Options{Rev: "HEAD", Range: "HEAD^!", Remote: c.remote, NoHistory: c.noHistory})
			tree, _ := r.TreeOf("HEAD")
			commit, _ := r.CommitOf("HEAD")
			data, err := os.ReadFile(filepath.Join(r.dir, ".git", "se-verdicts", "public-check", tree+".json"))
			if !c.recorded {
				if err == nil {
					t.Fatalf("a verdict was recorded:\n%s\n%s", data, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("no verdict recorded: %v\n%s", err, out)
			}
			verdict := "\"passed\": " + map[bool]string{true: "true", false: "false"}[c.passed]
			if !strings.Contains(string(data), verdict) || !strings.Contains(string(data), commit) ||
				!strings.Contains(out, "public-check: verdict recorded on tree "+tree[:12]) {
				t.Fatalf("the verdict\n%s\nwants %s on %s\n%s", data, verdict, commit, out)
			}
		})
	}
}
