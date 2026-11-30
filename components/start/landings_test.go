package start_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/git"
	"se/components/start"
)

// The SE landings check with (docs/start.md "The SE landings check with"): the SE a session runs
// against the newest release, the one line that brings it current, and that line run from an SE
// 13 checkout; on the git simulation, the release's bootstrap.sh the programs' fake.

// thirteen is an SE checkout at 13.2.0, a clone of SE's remote, which has since released 24.0.0.
func thirteen(t *testing.T) (*sim, string) {
	base, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("HOME", filepath.Join(base, "home"))
	t.Setenv("USERPROFILE", filepath.Join(base, "home"))
	s := newSim(t)
	upstream := s.repo(seRemote)
	s.release(upstream, "13.2.0", nil)
	se := filepath.Join(base, "se")
	s.clone(seRemote, se)
	s.release(upstream, "24.0.0", nil)
	return s, se
}

func landingWorld(run start.Run) start.World {
	return start.World{Run: run, Env: func(string) string { return "" }}
}

func landing(t *testing.T, se, root string) start.Landing {
	return start.LandingOf(ctx, landingWorld(nil), se, root, filepath.Join(t.TempDir(), "local.toml"))
}

func TestAnSEOlderThanTheNewestReleaseIsRefusedWithTheLineThatInstallsIt(t *testing.T) {
	_, se := thirteen(t)
	got := landing(t, se, "")
	at := filepath.ToSlash(se)
	install := "git -C " + at + " fetch --depth 1 origin tag v24.0.0 && git -C " + at + " checkout v24.0.0 && bash " + at + "/scripts/bootstrap.sh --binary"
	equal(t, start.InstallLine(se, start.Version{24, 0, 0}), install)
	if !got.Older() {
		t.Fatal(got)
	}
	equal(t, got.Line(), "SE 13.2.0 runs here, older than 24.0.0, the newest release, which every landing checks with; "+
		"what passes here can be refused at review, so bring it current first: run: "+install)
}

func TestAnSEAtTheNewestReleaseIsCurrentAndOneWhoseReleasesCannotBeReadIsNotCompared(t *testing.T) {
	s, se := thirteen(t)
	s.release(s.urls[seRemote], "13.2.1", nil) // a release below the newest changes nothing
	s.fetchAll(s.repos[se], s.urls[seRemote])
	s.move(s.repos[se], s.urls[seRemote].tags["v24.0.0"])
	got := landing(t, se, "")
	if got.Older() {
		t.Fatal(got)
	}
	equal(t, got.Line(), "SE 24.0.0 runs here; landings check with the newest release, 24.0.0")
	s.fail["ls-remote"] = "fatal: unable to access"
	got = landing(t, se, "")
	if got.Older() || !strings.HasSuffix(got.Line(), "could not be read (cannot reach "+seRemote+": fatal: unable to access), so it is not compared") {
		t.Fatal(got.Line())
	}
}

func TestADevelopmentCheckoutOfSEOlderThanTheNewestReleaseMergesTheIntegrationBranch(t *testing.T) {
	s, se := thirteen(t)
	s.repos[se].branch = "work-branch" // SE's own checkout on a work branch
	got := landing(t, se, se)
	if !got.Older() {
		t.Fatal(got)
	}
	at := filepath.ToSlash(se)
	if !strings.HasSuffix(got.Line(), "bring it current first: merge the newest integration branch into it, run: "+
		"uv run --no-project python "+at+"/scripts/work_tickets.py sync --worktree "+at) {
		t.Fatal(got.Line())
	}
}

func TestTheInstallLineRunFromAnSE13CheckoutPlacesTheNewestReleaseWithItsBinary(t *testing.T) {
	_, se := thirteen(t)
	equal(t, version(t, se), "13.2.0")
	bin := filepath.Join(os.Getenv("HOME"), ".se", "bin")
	var ran []string
	// bootstrap.sh --binary as the release's own script: it places the binary its tree pins.
	bootstrap := func(_ context.Context, dir string, argv []string) (string, string, int, error) {
		ran = append(ran, strings.Join(argv, " "))
		if len(argv) != 3 || argv[0] != "bash" || argv[2] != "--binary" {
			return "", "", 1, errors.New("unexpected command")
		}
		tree := filepath.Dir(filepath.Dir(filepath.FromSlash(argv[1])))
		placed := filepath.Join(bin, "se-"+version(t, tree))
		if err := os.MkdirAll(bin, 0o755); err != nil {
			return "", "", 1, err
		}
		return "", "", 0, os.WriteFile(placed, []byte("se"), 0o755)
	}
	for _, step := range start.InstallSteps(se, start.Version{24, 0, 0}) {
		if step[0] == "git" {
			if _, err := git.Run(ctx, filepath.FromSlash(step[2]), step[3:]...); err != nil {
				t.Fatal(step, err)
			}
			continue
		}
		if _, said, code, err := bootstrap(ctx, se, step); code != 0 || err != nil {
			t.Fatal(step, said, err)
		}
	}
	equal(t, version(t, se), "24.0.0")
	equal(t, ran, []string{"bash " + filepath.ToSlash(se) + "/scripts/bootstrap.sh --binary"})
	if _, err := os.Stat(filepath.Join(bin, "se-24.0.0")); err != nil {
		t.Fatal(err)
	}
	if got := landing(t, se, ""); got.Older() {
		t.Fatal(got.Line())
	}
}
