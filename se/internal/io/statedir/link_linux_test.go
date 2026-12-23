package statedir

import (
	"os"
	"strings"
	"testing"
)

// Outside follows a link of the disk into the repository. /proc/self/cwd is one that Linux keeps itself, so the test
// makes none (tst-006).
func TestOutsideFollowsALink(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := Outside("/proc/self/cwd/state", wd, "the state folder"); err == nil || !strings.Contains(err.Error(), "repository") {
		t.Errorf("Outside through a link into the repository: %v; want a refusal", err)
	}
}
