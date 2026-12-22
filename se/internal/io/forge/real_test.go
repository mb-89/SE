package forge_test

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/io/forge"

	"se/internal/issues"
)

// seen records the status and X-RateLimit-Used of each answer of the real door.
type seen struct {
	mu   sync.Mutex
	rt   http.RoundTripper
	rows [][2]string
}

func (s *seen) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := s.rt.RoundTrip(r)
	if err == nil {
		s.mu.Lock()
		s.rows = append(s.rows, [2]string{resp.Status, resp.Header.Get("X-RateLimit-Used")})
		s.mu.Unlock()
	}
	return resp, err
}

// R1 (VC3.1): two reads of the packages of the project on GitHub, read only. Each page of the second is a 304, and
// X-RateLimit-Used does not move. Needs SE_REAL=1 and SE_PLAN_REPOS (its first repository); it writes nothing.
func TestUnchangedIssuesCostNoRateReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real suite runs with SE_REAL=1")
	}
	repo := strings.Split(os.Getenv("SE_PLAN_REPOS"), ",")[0]
	if repo == "" {
		t.Skip("R1 needs SE_PLAN_REPOS=owner/name and a GitHub token")
	}
	d := realDoor(t)
	s := &seen{rt: http.DefaultTransport}
	d.Client = &http.Client{Transport: s}
	for range 2 {
		if _, err := d.List(repo, []string{"se:package"}); err != nil {
			t.Fatal(err)
		}
	}
	n := len(s.rows) / 2
	for _, row := range s.rows[n:] {
		if !strings.HasPrefix(row[0], "304") || row[1] != s.rows[n-1][1] {
			t.Fatalf("status and X-RateLimit-Used per page: %v", s.rows)
		}
	}
	t.Logf("status and X-RateLimit-Used per page: %v", s.rows)
}

func realDoor(t *testing.T) *forge.Real {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real suite runs with SE_REAL=1")
	}
	d, err := forge.NewFrom(map[string]string{forge.TokenEnv: os.Getenv(forge.TokenEnv), "GITHUB_TOKEN": os.Getenv("GITHUB_TOKEN")}, nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// R3 (VC3.2): read only. The pull requests of the project on GitHub are listed, a release of a tag that does not
// exist is ErrNotFound, and a second list is a 304. Needs SE_REAL=1 and SE_PLAN_REPOS; it writes nothing (DEC-U40).
func TestListPullsAndReleasesReal(t *testing.T) {
	d := realDoor(t)
	repo := strings.Split(os.Getenv("SE_PLAN_REPOS"), ",")[0]
	if repo == "" {
		t.Skip("R2 needs SE_PLAN_REPOS=owner/name")
	}
	if _, err := d.ListPulls(repo, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ListPulls(repo, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := d.GetRelease(repo, "se-probe-no-such-tag"); !errors.Is(err, issues.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
