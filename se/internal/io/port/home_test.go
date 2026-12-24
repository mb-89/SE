package port

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// On Windows the home folder is USERPROFILE, whatever HOME says.
func TestHome(t *testing.T) {
	both := map[string]string{"HOME": "/h", "USERPROFILE": "/u"}
	for _, c := range []struct {
		goos, want string
		env        map[string]string
	}{
		{"linux", "/h", both},
		{"darwin", "/h", both},
		{"windows", "/u", both},
		{"linux", "/u", map[string]string{"USERPROFILE": "/u"}},
		{"windows", "/h", map[string]string{"HOME": "/h"}},
		{"windows", "", nil},
	} {
		if got := HomeOn(c.goos, c.env); got != c.want {
			t.Errorf("%s %v: %q; want %q", c.goos, c.env, got, c.want)
		}
	}
}

// SE chooses between HOME and USERPROFILE in one place, so that each program of SE finds the same installed SE.
func TestOnlyHomeReadsUserprofile(t *testing.T) {
	own := regexp.MustCompile(`\["USERPROFILE"\]`)
	for _, top := range []string{"../../../internal", "../../../cmd"} {
		err := filepath.WalkDir(top, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || d.Name() == "home.go" {
				return err
			}
			b, err := os.ReadFile(p)
			if own.Match(b) {
				t.Errorf("%s reads USERPROFILE itself; use Home", p)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
