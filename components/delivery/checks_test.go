// se:template se/go-package 1.0.0

package delivery_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"se/components/delivery"
)

func checkRun(name, status, conclusion string) map[string]any {
	run := map[string]any{"name": name, "status": status, "conclusion": nil, "html_url": "https://ci.example/" + name}
	if conclusion != "" {
		run["conclusion"] = conclusion
	}
	return run
}

// checksHost answers pull request 7, its head f…f, and the head's check runs, one list per read.
func checksHost(f *fixture, polls ...[]map[string]any) *int {
	f.signedIn()
	reads := 0
	f.runs.on(gh("api"), func(p delivery.Program) delivery.Done {
		switch path := apiPath(p); {
		case path == "repos/owner/repo/pulls/7":
			return answered(`{"head": {"sha": "` + strings.Repeat("f", 40) + `"}}`)
		case strings.HasPrefix(path, "repos/owner/repo/commits/"+strings.Repeat("f", 40)+"/check-runs"):
			reads++
			list := []map[string]any{}
			if len(polls) > 0 {
				list = polls[min(reads, len(polls))-1]
			}
			for i, run := range list {
				run["id"] = i + 1
			}
			data, _ := json.Marshal(map[string]any{"check_runs": list})
			return answered(string(data))
		}
		return delivery.Done{Code: 1, Stderr: "no such path"}
	})
	return &reads
}

func TestChecksReportsEachPollAndPassesOnceEveryNamedRunPassed(t *testing.T) {
	f := newFixture(t, "")
	var waited []int
	t.Cleanup(delivery.NoWait(&waited))
	checksHost(f, []map[string]any{checkRun("kern-platforms (windows)", "queued", ""), checkRun("docs", "completed", "success")},
		[]map[string]any{checkRun("kern-platforms (windows)", "completed", "success"), checkRun("docs", "completed", "failure")})
	code, out, errs := f.run("checks", "7", "--name", "kern-platforms", "--repo", "git.example/owner/repo", "--worktree", f.root)
	f12 := strings.Repeat("f", 12)
	want := fmt.Sprintf("checks: 0 of 1 done on %s (poll 1/%d); waiting %d s for kern-platforms (windows)\n"+
		"checks: kern-platforms (windows) success (https://ci.example/kern-platforms (windows))\n"+
		"checks: passed on %s, 1 check run(s)\n", f12, delivery.CheckPolls, delivery.CheckPollSeconds, f12)
	if code != 0 || out != want {
		t.Fatalf("checks exits %d and says\n%s%s\nwant\n%s", code, out, errs, want)
	}
	if len(waited) != 1 || waited[0] != delivery.CheckPollSeconds {
		t.Fatalf("checks waited %v", waited)
	}
}

func TestChecksFailsAtTheFirstRunThatConcludesOtherwiseAndWhenTimeRunsOut(t *testing.T) {
	f := newFixture(t, "")
	var waited []int
	t.Cleanup(delivery.NoWait(&waited))
	checksHost(f, []map[string]any{checkRun("check", "in_progress", ""), checkRun("lint", "completed", "failure")})
	code, out, _ := f.run("checks", "7", "--repo", "git.example/owner/repo", "--worktree", f.root)
	if want := "checks: lint concluded failure (https://ci.example/lint)\nchecks: failed on " + strings.Repeat("f", 12) + "\n"; code != 1 || out != want {
		t.Fatalf("checks exits %d and says\n%s", code, out)
	}
	f = newFixture(t, "")
	checksHost(f)
	code, out, _ = f.run("checks", "7", "--polls", "2", "--repo", "git.example/owner/repo", "--worktree", f.root)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 1 || !strings.HasSuffix(lines[0], fmt.Sprintf("waiting %d s for none started", delivery.CheckPollSeconds)) ||
		lines[len(lines)-1] != "checks: not finished on "+strings.Repeat("f", 12)+" within 2 polls" {
		t.Fatalf("checks exits %d and says\n%s", code, out)
	}
}

// The repository is the argument, else the machine-local [trackers] entry of the checkout, else
// origin's; with none, the refusal names the three.
func TestChecksResolvesItsRepository(t *testing.T) {
	f := newFixture(t, "")
	write(t, delivery.LocalConfigPath(), "[trackers]\nmain = \"git.example/owner/repo\"\n")
	checksHost(f, []map[string]any{checkRun("check", "completed", "success")})
	if code, out, errs := f.run("checks", "7", "--worktree", f.root); code != 0 || !strings.Contains(out, "checks: passed") {
		t.Fatalf("checks of the configured tracker exits %d: %s%s", code, out, errs)
	}
	write(t, delivery.LocalConfigPath(), "")
	if code, _, errs := f.run("checks", "7", "--worktree", f.root); code != 1 || !strings.Contains(errs, "No repository: pass --repo [HOST/]OWNER/REPO, configure a tracker, or add a git remote origin") {
		t.Fatalf("checks without a repository exits %d: %s", code, errs)
	}
}
