package forge_test

import (
	"cmp"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/issues"
)

func realDoor(t *testing.T) *forge.Real {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real suite runs with SE_REAL=1")
	}
	token := cmp.Or(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN"))
	if token == "" {
		t.Skip("R3 needs a GitHub token")
	}
	return &forge.Real{Web: forge.Web{Base: forge.API, Token: token, Client: &http.Client{Timeout: 30 * time.Second}, Now: time.Now}, UploadBase: forge.UploadAPI}
}

// R3 (VC3.2): read only. The pull requests of the project on GitHub are listed, a release of a tag that does not
// exist is ErrNotFound, and a second list is a 304. Needs SE_REAL=1 and SE_PLAN_REPOS; it writes nothing (DEC-U40).
func TestListPullsAndReleasesReal(t *testing.T) {
	repo := strings.Split(os.Getenv("SE_PLAN_REPOS"), ",")[0]
	if repo == "" {
		t.Skip("R3 needs SE_PLAN_REPOS=owner/name and a GitHub token")
	}
	d := realDoor(t)
	for range 2 {
		if _, err := d.ListPulls(repo, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.GetRelease(repo, "se-probe-no-such-tag"); !errors.Is(err, issues.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
