package statedir

import (
	"os"
	"strings"
	"testing"
)

// Outside follows a link of the disk into the repository. /proc/self/cwd is one that Linux keeps itself, so the test
// makes none (test.link).
func TestOutsideFollowsALink(t *testing.T) {
	if _, err := os.Readlink("/proc/self/cwd"); err != nil {
		t.Skip("no link that the system keeps itself here")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := Outside("/proc/self/cwd/state", wd, "the state folder"); err == nil || !strings.Contains(err.Error(), "repository") {
		t.Errorf("Outside through a link into the repository: %v; want a refusal", err)
	}
}
