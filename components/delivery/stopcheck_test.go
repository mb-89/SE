// se:template se/go-package 1.0.0

package delivery_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/components/delivery"
)

// The Stop hook's check (docs/fleet.md "Stop hook"), each test ported from tests/test_work_tickets.py's
// test of the Python original of the same name (tests/test_code_templates.py's for the last one).

const (
	stopBranch   = "feat/example-20261112"
	stopRemote   = "https://git.example/owner/repo.git"
	noteTemplate = "---\nname: note\nversion: 1.0.0\nkind: document\ntags: [\"test\"]\nreader: owner\n" +
		"says: \"A note: its risks.\"\napplies:\n  actions: [\"file.write\"]\n  paths: [\"notes/*.md\"]\nrules:\n" +
		"  required: refuse\nfields:\n  - name: risks\n    kind: list\n    required: true\n---\n\n## Risks\n\n" +
		"<!-- risks: One item per risk, or None. -->\n"
	offTemplateNote = "---\nderived_from: {template: note, version: \"1.0.0\"}\n---\n\n# A note\n\n## Risks\n\n"
	onTemplateNote  = offTemplateNote + "- The scan misses a tool.\n"
)

// stopWorld is the machine the stop checks of one test run on: one git sim and one fake for every
// program, SE's checkout these tests run in, and gh not usable until a test signs it in.
type stopWorld struct {
	t    *testing.T
	sim  *gitSim
	runs *fakeRunner
	base string
}

func newStopWorld(t *testing.T) *stopWorld {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SE_ROOT", seRoot(t))
	t.Setenv("PATH", t.TempDir()) // no gh
	delivery.ForgetGh()
	t.Cleanup(delivery.ForgetGh)
	base := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(base); err == nil {
		base = resolved
	}
	return &stopWorld{t: t, sim: newGitSim(t), runs: newFakeRunner(t), base: base}
}

// checkout is a worker's checkout named name on stopBranch, a clone whose origin names the work
// issue's repository, its ticket queue for a work issue unless queue is false (stop_checkout).
func (w *stopWorld) checkout(name string, queue bool) *fixture {
	w.t.Helper()
	origin := filepath.Join(w.base, name, "origin.git")
	w.sim.repo(origin, true)
	root := filepath.Join(w.base, name, "stop")
	r := w.sim.clone(origin, root)
	r.config["user.name"], r.config["user.email"] = "alice", "alice@example.com"
	f := &fixture{t: w.t, sim: w.sim, origin: origin, root: root, checkout: r, runs: w.runs}
	f.commit(map[string]string{"se.toml": identityToml, "base.txt": "base"}, "Base")
	f.git("push", "-q", "origin", "main")
	r.config["remote.origin.url"] = stopRemote
	f.git("checkout", "-q", "-b", stopBranch)
	if queue {
		write(w.t, filepath.Join(root, ".se", "work", "body-read.json"), `{"sha256": "0"}`+"\n")
	}
	return f
}

// pullJSON is a pull request as GitHub's REST API lists it.
func pullJSON(number int, state, head, body string) map[string]any {
	p := map[string]any{"number": number, "state": "open", "merged_at": nil, "body": body, "head": map[string]any{"sha": head}}
	switch state {
	case "MERGED":
		p["state"], p["merged_at"] = "closed", "2026-11-12T10:00:00Z"
	case "CLOSED":
		p["state"] = "closed"
	}
	return p
}

// pullsCall is a listing of pull requests the check asked GitHub for: the head and the state.
type pullsCall struct{ head, state string }

// answerPulls signs gh in and answers its listings of the pull requests of each head by state
// ("open", "all"), none where answers names none: the calls it answered, in order.
func (w *stopWorld) answerPulls(answers map[pullsCall][]map[string]any) *[]pullsCall {
	bin := filepath.Join(w.t.TempDir(), "gh")
	write(w.t, bin, "")
	if err := os.Chmod(bin, 0o755); err != nil {
		w.t.Fatal(err)
	}
	w.t.Setenv("PATH", filepath.Dir(bin))
	delivery.ForgetGh()
	w.runs.on(gh("auth", "status"), func(delivery.Program) delivery.Done { return delivery.Done{} })
	calls := &[]pullsCall{}
	w.runs.on(gh("api"), func(p delivery.Program) delivery.Done {
		u, err := url.Parse(apiPath(p))
		if err != nil || u.Path != "repos/owner/repo/pulls" || u.Query().Get("base") != "main" {
			w.t.Errorf("no fake answers gh %v", p.Argv)
			return delivery.Done{Code: 1, Stderr: "HTTP 404"}
		}
		head := strings.TrimPrefix(u.Query().Get("head"), "owner:")
		call := pullsCall{head, u.Query().Get("state")}
		*calls = append(*calls, call)
		found := answers[call]
		if found == nil {
			found = []map[string]any{}
		}
		data, _ := json.Marshal(found)
		return answered(string(data))
	})
	return calls
}

// noPull answers that the branch has no pull request at all (fake_pull_requests with None).
func (w *stopWorld) noPull() *[]pullsCall { return w.answerPulls(nil) }

// openPull answers pull request 7 of stopBranch open with body (fake_pull_requests).
func (w *stopWorld) openPull(body string) *[]pullsCall {
	return w.answerPulls(map[pullsCall][]map[string]any{{stopBranch, "open"}: {pullJSON(7, "OPEN", "", body)}})
}

// landedPulls answers no open pull request, pull request 7 of stopBranch in state at head (the
// branch's tip where ""), and landing pull request 8 of land/<branch> merged with landing, none
// where it is "" (fake_landed_pull_requests).
func (w *stopWorld) landedPulls(f *fixture, state, landing, head string) *[]pullsCall {
	if head == "" {
		head = f.git("rev-parse", "HEAD")
	}
	answers := map[pullsCall][]map[string]any{{stopBranch, "all"}: {pullJSON(7, state, head, "")}}
	if landing != "" {
		answers[pullsCall{"land/" + stopBranch, "all"}] = []map[string]any{pullJSON(8, "MERGED", "", landing)}
	}
	return w.answerPulls(answers)
}

// landingDescription is a landing pull request's description of work pull request number
// (work_tickets.py `landing_description`).
func landingDescription(number int) string {
	return fmt.Sprintf("Lands u/pull/%d, whose description is the field report.\n\n<!-- se:field-report-in %d -->\n\nRelease-kind: patch\n", number, number)
}

// stopHook runs the stop check as the plugin's hook runs it in root, the hook's JSON on stdin: its
// JSON answer, empty for none (stop_hook).
func stopHook(t *testing.T, root, event string, extra ...string) map[string]any {
	t.Helper()
	payload := map[string]any{"hook_event_name": event, "cwd": root, "stop_hook_active": false}
	for i := 0; i+1 < len(extra); i += 2 {
		payload[extra[i]] = extra[i+1]
	}
	data, _ := json.Marshal(payload)
	var out, errs bytes.Buffer
	if code := delivery.Run("stop-check", nil, bytes.NewReader(data), &out, &errs); code != 0 {
		t.Fatalf("stop-check exits %d: %s", code, errs.String())
	}
	answer := map[string]any{}
	if said := strings.TrimSpace(out.String()); said != "" {
		if err := json.Unmarshal([]byte(said), &answer); err != nil {
			t.Fatalf("stop-check answers no JSON: %q", said)
		}
	}
	return answer
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

func reason(answer map[string]any) string  { s, _ := answer["reason"].(string); return s }
func message(answer map[string]any) string { s, _ := answer["systemMessage"].(string); return s }

func blocked(answer map[string]any) bool { return answer["decision"] == "block" }

// wants fails the test where text lacks any of parts.
func wants(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("%q lacks %q", text, part)
		}
	}
}

// deliveredDescription is a pull request description whose field report passes field-report
// --check at the branch tip.
func deliveredDescription(t *testing.T, f *fixture) string {
	return "Fixes " + frURL + "\n\n" + strings.Replace(completeReport(t), "**Branch tip:** `abc1234`", "**Branch tip:** `"+f.git("rev-parse", "HEAD")+"`", 1)
}

// late commits a file after the delivery.
func (f *fixture) late() { f.commit(map[string]string{"late.txt": "late\n"}, "late") }

func stopCountExists(f *fixture) bool {
	_, err := os.Stat(filepath.Join(f.root, ".se", "work", "stop-refusals.json"))
	return err == nil
}

// test_stop_check_refuses_a_worker_without_a_pull_request_naming_the_commands
func TestStopCheckRefusesAWorkerWithoutAPullRequestNamingTheCommands(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	w.noPull()
	answer := stopHook(t, f.root, "Stop")
	if !blocked(answer) {
		t.Fatalf("no block: %v", answer)
	}
	wants(t, reason(answer), "(1 of 5 in a row)", "Branch feat/example-20261112 has no open pull request to main",
		"field-report --check", "deliver --worktree", "which opens or updates the pull request through kern's GitHub component, gh or none",
		"uv run --no-project python "+filepath.Join(seRoot(t), "scripts", "work_tickets.py"))
}

// test_stop_check_passes_a_worker_whose_pull_request_carries_a_passing_report
func TestStopCheckPassesAWorkerWhosePullRequestCarriesAPassingReport(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	calls := w.openPull(deliveredDescription(t, f))
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
	equal(t, *calls, []pullsCall{{stopBranch, "open"}})
}

// test_stop_check_passes_a_worker_whose_pull_request_was_merged_at_the_branch_tip
func TestStopCheckPassesAWorkerWhosePullRequestWasMergedAtTheBranchTip(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	w.landedPulls(f, "MERGED", "", "")
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
	if stopCountExists(f) {
		t.Error("a pass left the count")
	}
}

// test_stop_check_passes_a_worker_whose_pull_request_its_landing_pull_request_closed
func TestStopCheckPassesAWorkerWhosePullRequestItsLandingPullRequestClosed(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	calls := w.landedPulls(f, "CLOSED", landingDescription(7), "")
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
	equal(t, *calls, []pullsCall{{stopBranch, "open"}, {stopBranch, "all"}, {"land/" + stopBranch, "all"}})
}

// test_stop_check_refuses_a_closed_pull_request_no_landing_took_or_one_behind_the_branch
func TestStopCheckRefusesAClosedPullRequestNoLandingTookOrOneBehindTheBranch(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	w.landedPulls(f, "CLOSED", "", "") // closed unlanded
	wants(t, reason(stopHook(t, f.root, "Stop")), "Branch feat/example-20261112 has no open pull request to main")
	w.landedPulls(f, "CLOSED", landingDescription(6), "") // lands another one
	wants(t, reason(stopHook(t, f.root, "Stop")), "has no open pull request to main")
	landed := f.git("rev-parse", "HEAD")
	f.late()
	w.landedPulls(f, "MERGED", "", landed)
	wants(t, reason(stopHook(t, f.root, "Stop")), "(3 of 5 in a row)",
		"Pull request #7 of branch feat/example-20261112 landed at "+landed[:12], "commits after it are not delivered", "deliver --worktree")
}

// test_stop_check_refuses_a_report_that_fails_the_check_or_lags_the_branch
func TestStopCheckRefusesAReportThatFailsTheCheckOrLagsTheBranch(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	w.openPull("Fixes the issue, no report")
	wants(t, reason(stopHook(t, f.root, "Stop")), "holds no field report")
	w.openPull(deliveredDescription(t, f))
	f.late()
	wants(t, reason(stopHook(t, f.root, "Stop")), "(2 of 5 in a row)", "a commit after delivery needs the check and the delivery again")
}

// test_stop_check_without_gh_judges_by_the_recorded_pull_request_and_else_fails_open
func TestStopCheckWithoutGhJudgesByTheRecordedPullRequestAndElseFailsOpen(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	answer := stopHook(t, f.root, "Stop")
	if blocked(answer) {
		t.Fatalf("refused without gh: %v", answer)
	}
	wants(t, message(answer), "cannot judge", "gh is not usable")

	description := filepath.Join(t.TempDir(), "description.md")
	write(t, description, "Fixes it\n")
	code, _, errs := run(t, "stop-check", "--pull", "7", "--pr-description", description, "--worktree", f.root)
	if code != 1 || !strings.Contains(errs, "the Stop hook would refuse") {
		t.Fatalf("--pull exits %d: %s", code, errs)
	}
	if !blocked(stopHook(t, f.root, "Stop")) {
		t.Fatal("the recorded pull request without a report passes")
	}

	write(t, description, deliveredDescription(t, f))
	code, out, errs := run(t, "stop-check", "--pull", "7", "--pr-description", description, "--worktree", f.root)
	if code != 0 || !strings.Contains(out, "the Stop hook passes") {
		t.Fatalf("--pull exits %d: %s%s", code, out, errs)
	}
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
	if stopCountExists(f) {
		t.Error("a pass did not reset the count")
	}
	// docs/fleet.md "Late push": the delivery without gh records its Branch tip as deliver does
	recorded := delivery.LoadDelivered(filepath.Join(f.root, ".se", "work"))
	if recorded == nil || recorded.Branch != stopBranch || recorded.Tip != f.git("rev-parse", "HEAD") {
		t.Errorf("delivered tip %+v", recorded)
	}
	kept := read(t, filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord))
	if !strings.HasPrefix(kept, "{\n  \"number\": 7,\n  \"branch\": \""+stopBranch+"\",\n  \"body\": \"Fixes ") || strings.Contains(kept, "\\u003c") || !strings.Contains(kept, "minor \\u2014 adds") {
		t.Errorf("the answer file is not as json.dumps writes it:\n%s", kept)
	}
}

// test_stop_check_never_refuses_without_a_work_issue_queue_or_for_other_agents
func TestStopCheckNeverRefusesWithoutAWorkIssueQueueOrForOtherAgents(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", false)
	w.noPull()
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 { // SE's or a person's session
		t.Fatalf("judged: %v", answer)
	}
	if err := os.MkdirAll(filepath.Join(f.root, ".se", "work", "todo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 { // a queue, but for no work issue
		t.Fatalf("judged: %v", answer)
	}
	outside := filepath.Join(w.base, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if answer := stopHook(t, outside, "Stop"); len(answer) != 0 { // no checkout at all
		t.Fatalf("judged: %v", answer)
	}

	worker := w.checkout("worker", true)
	if answer := stopHook(t, worker.root, "SubagentStop", "agent_type", "Explore"); len(answer) != 0 {
		t.Fatalf("judged: %v", answer)
	}
	if answer := stopHook(t, worker.root, "SubagentStop"); len(answer) != 0 { // an unnamed sub-agent
		t.Fatalf("judged: %v", answer)
	}
	if !blocked(stopHook(t, worker.root, "SubagentStop", "agent_type", "se:worker")) {
		t.Fatal("a worker sub-agent passed undelivered")
	}
	worker.git("checkout", "-q", "main")
	if answer := stopHook(t, worker.root, "Stop"); len(answer) != 0 { // the integration branch: no worker's
		t.Fatalf("judged: %v", answer)
	}
}

// test_stop_check_refuses_at_most_its_cap_in_a_row
func TestStopCheckRefusesAtMostItsCapInARow(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	write(t, filepath.Join(f.root, "se.toml"), "[stop]\nrefusals = 2\n")
	w.noPull()
	wants(t, reason(stopHook(t, f.root, "Stop")), "(1 of 2 in a row)")
	wants(t, reason(stopHook(t, f.root, "Stop")), "(2 of 2 in a row)")
	released := stopHook(t, f.root, "Stop")
	if blocked(released) {
		t.Fatalf("refused past its cap: %v", released)
	}
	wants(t, message(released), "refused 2 times in a row; the turn may end undelivered")
	wants(t, reason(stopHook(t, f.root, "Stop")), "(1 of 2 in a row)") // counted afresh
	if err := os.Remove(filepath.Join(f.root, "se.toml")); err != nil {
		t.Fatal(err)
	}
	if n, err := delivery.StopRefusals(f.root); n != 5 || err != nil { // built in
		t.Errorf("built in %d, %v", n, err)
	}
	write(t, filepath.Join(f.root, "se.toml"), "[stop]\nrefusals = true\n")
	if _, err := delivery.StopRefusals(f.root); err == nil || !strings.Contains(err.Error(), "must be a positive whole number") {
		t.Errorf("a bad cap passes: %v", err)
	}
}

// test_under_copilot_the_stop_check_never_refuses_and_names_what_is_undelivered: each refusal is
// a model turn the person pays for (docs/copilot.md "What a session costs"), so under Copilot, by
// the session hook's host field or a camelCase payload, the check only advises.
func TestUnderCopilotTheStopCheckNeverRefusesAndNamesWhatIsUndelivered(t *testing.T) {
	for _, marked := range [][]string{{"se_host", "copilot"}, {"sessionId", "s1"}} {
		t.Run(marked[0], func(t *testing.T) {
			w := newStopWorld(t)
			f := w.checkout("one", true)
			w.noPull()
			for range 7 {
				answer := stopHook(t, f.root, "Stop", marked...)
				if blocked(answer) {
					t.Fatalf("refused under Copilot: %v", answer)
				}
				note := message(answer)
				if !strings.HasPrefix(note, "se Stop hook, advice only under Copilot ([copilot] refuse_stop = true refuses)") {
					t.Fatalf("no advice: %q", note)
				}
				wants(t, note, "Branch feat/example-20261112 has no open pull request to main")
			}
			if stopCountExists(f) {
				t.Error("advice counted")
			}
		})
	}
}

// test_under_copilot_refuse_stop_true_brings_the_refusal_back_and_a_bad_value_keeps_the_guard
func TestUnderCopilotRefuseStopTrueBringsTheRefusalBackAndABadValueKeepsTheGuard(t *testing.T) {
	for _, setting := range []string{"true", `"yes"`} {
		t.Run(setting, func(t *testing.T) {
			w := newStopWorld(t)
			f := w.checkout("one", true)
			w.noPull()
			write(t, filepath.Join(f.root, "se.toml"), "[copilot]\nrefuse_stop = "+setting+"\n")
			answer := stopHook(t, f.root, "Stop", "se_host", "copilot")
			if setting == "true" {
				if !blocked(answer) {
					t.Fatalf("no refusal: %v", answer)
				}
				wants(t, reason(answer), "(1 of 5 in a row)")
			} else {
				if blocked(answer) {
					t.Fatalf("a bad value refused: %v", answer)
				}
				wants(t, message(answer), "advice only under Copilot")
			}
		})
	}
}

// test_under_claude_code_the_copilot_setting_changes_nothing
func TestUnderClaudeCodeTheCopilotSettingChangesNothing(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	w.noPull()
	for _, text := range []string{"", "[copilot]\nrefuse_stop = false\n"} {
		write(t, filepath.Join(f.root, "se.toml"), text)
		os.Remove(filepath.Join(f.root, ".se", "work", "stop-refusals.json"))
		wants(t, reason(stopHook(t, f.root, "Stop")), "(1 of 5 in a row)")
	}
}

// test_stop_check_judges_the_hook_kern_hands_it_as_the_one_on_stdin
func TestStopCheckJudgesTheHookKernHandsItAsTheOneOnStdin(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", true)
	w.noPull()
	payload, _ := json.Marshal(map[string]any{"hook_event_name": "Stop", "cwd": f.root, "stop_hook_active": false})
	code, out, errs := run(t, "stop-check", "--hook", string(payload))
	if code != 0 {
		t.Fatalf("stop-check exits %d: %s", code, errs)
	}
	var fromKern map[string]any
	if err := json.Unmarshal([]byte(out), &fromKern); err != nil {
		t.Fatalf("no JSON: %q", out)
	}
	os.Remove(filepath.Join(f.root, ".se", "work", "stop-refusals.json"))
	equal(t, fromKern, stopHook(t, f.root, "Stop"))
	if !blocked(fromKern) {
		t.Fatalf("no block: %v", fromKern)
	}
	// The session hook's own call answers the same, in its process.
	os.Remove(filepath.Join(f.root, ".se", "work", "stop-refusals.json"))
	said, exit := delivery.StopCheck(payload, &bytes.Buffer{})
	equal(t, exit, 0)
	equal(t, said, out)
}

// test_stop_check_holds_an_unusable_gh_a_while_and_a_usable_one_for_the_process
func TestStopCheckHoldsAnUnusableGhAWhileAndAUsableOneForTheProcess(t *testing.T) {
	w := newStopWorld(t)
	bin := filepath.Join(t.TempDir(), "gh")
	write(t, bin, "")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(bin))
	usable := false
	asked := 0
	w.runs.on(gh("auth", "status"), func(delivery.Program) delivery.Done {
		asked++
		if usable {
			return delivery.Done{}
		}
		return delivery.Done{Code: 1}
	})
	w.runs.on(gh("api", "rate_limit"), func(delivery.Program) delivery.Done { return delivery.Done{Code: 1} })
	clock := time.Unix(1000, 0)
	t.Cleanup(delivery.StopClock(func() time.Time { return clock }))
	equal(t, []bool{delivery.StopGhUsable(), delivery.StopGhUsable()}, []bool{false, false})
	equal(t, asked, 1)
	usable = true
	clock = clock.Add(delivery.StopGhUnusableFor)
	equal(t, delivery.StopGhUsable(), true)
	equal(t, asked, 2)
	equal(t, delivery.StopGhUsable(), true) // a pass holds for the process
	equal(t, asked, 2)
}

// subagentTranscript is a sub-agent's transcript: its prompt, then one Bash call per command.
func subagentTranscript(t *testing.T, path, prompt string, commands ...string) string {
	entries := []any{map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": prompt}}}
	for _, command := range commands {
		entries = append(entries, map[string]any{"type": "assistant", "message": map[string]any{"role": "assistant",
			"content": []any{map[string]any{"type": "tool_use", "name": "Bash", "input": map[string]any{"command": command}}}}})
	}
	var b strings.Builder
	for _, entry := range entries {
		data, _ := json.Marshal(entry)
		b.Write(data)
		b.WriteByte('\n')
	}
	write(t, path, b.String())
	return path
}

// test_stop_check_judges_a_worker_sub_agent_in_the_worktree_its_prompt_names
func TestStopCheckJudgesAWorkerSubAgentInTheWorktreeItsPromptNames(t *testing.T) {
	w := newStopWorld(t)
	worktree := w.checkout("worktree", true)
	session := w.checkout("session", false) // the hook's cwd
	other := w.checkout("other", true)
	w.noPull()
	transcript := subagentTranscript(t, filepath.Join(w.base, "agent.jsonl"), "Work issue #5. Your worktree: "+worktree.root+".",
		"cat "+filepath.Join(other.root, ".se", "work", "todo", "1.md"))
	answer := stopHook(t, session.root, "SubagentStop", "agent_type", "se:worker", "agent_transcript_path", transcript)
	if !blocked(answer) {
		t.Fatalf("no block: %v", answer)
	}
	wants(t, reason(answer), "--worktree "+worktree.root)
	if !stopCountExists(worktree) || stopCountExists(other) {
		t.Error("counted in the wrong checkout")
	}
}

// test_stop_check_judges_a_worker_sub_agent_in_the_queue_its_transcript_last_touched
func TestStopCheckJudgesAWorkerSubAgentInTheQueueItsTranscriptLastTouched(t *testing.T) {
	w := newStopWorld(t)
	first := w.checkout("first", true)
	last := w.checkout("last", true)
	session := w.checkout("session", false)
	w.noPull()
	transcript := subagentTranscript(t, filepath.Join(w.base, "agent.jsonl"), "Work issue #5, no path named.",
		"uv run python scripts/work_tickets.py status --worktree "+first.root, "ls "+filepath.Join(last.root, ".se", "work", "todo"), "git status")
	answer := stopHook(t, session.root, "SubagentStop", "agent_type", "worker", "agent_transcript_path", transcript)
	wants(t, reason(answer), "--worktree "+last.root)
	// QUEUE_TOUCH's own cases: `--worktree <path>`, and a `.se/work` path whose next character is no
	// word character, `.` or `-`.
	touched := subagentTranscript(t, filepath.Join(w.base, "touched.jsonl"), "no path", "cat "+filepath.Join(first.root, ".se", "workers")+" "+
		filepath.Join(last.root, ".se", "work-x"), "run --worktree="+first.root)
	equal(t, delivery.TranscriptCheckout(touched), first.root)
}

// test_stop_check_falls_back_to_the_cwd_and_says_why_it_cannot_judge_a_worker_sub_agent
func TestStopCheckFallsBackToTheCwdAndSaysWhyItCannotJudgeAWorkerSubAgent(t *testing.T) {
	w := newStopWorld(t)
	cwd := w.checkout("cwd", true)
	w.noPull()
	transcript := subagentTranscript(t, filepath.Join(w.base, "agent.jsonl"), "Work in /nowhere/at/all.", "ls /tmp")
	event := []string{"agent_type", "se:worker", "agent_transcript_path", transcript}
	if !blocked(stopHook(t, cwd.root, "SubagentStop", event...)) {
		t.Fatal("no block in the cwd")
	}
	session := w.checkout("session", false)
	note := message(stopHook(t, session.root, "SubagentStop", event...))
	wants(t, note, "cannot judge the worker sub-agent's delivery", "neither its prompt nor its transcript names a checkout", session.root)
	missing := []string{"agent_type", "se:worker", "agent_transcript_path", filepath.Join(w.base, "gone.jsonl")}
	wants(t, message(stopHook(t, session.root, "SubagentStop", missing...)), "cannot judge")
}

// claimedCheckout is a checkout, no worker's, whose origin/main holds the template note claiming
// notes/*.md (none of its own where claims is false, so SE's, which claim no path outside .se/);
// notes/a.md untracked (claimed_checkout).
func (w *stopWorld) claimedCheckout(name, note string, claims bool) *fixture {
	f := w.checkout(name, false)
	files := map[string]string{"se.toml": identityToml}
	if claims {
		files["templates/note.md"] = noteTemplate
	}
	id := f.commit(files, "templates")
	f.checkout.refs["refs/remotes/origin/main"] = id
	write(w.t, filepath.Join(f.root, "notes", "a.md"), note)
	return f
}

// test_claimed_files_off_template_refuse_stop_push_and_check_files, its stop part (push's and
// check-files' stay in Python).
func TestClaimedFilesOffTemplateRefuseStop(t *testing.T) {
	w := newStopWorld(t)
	f := w.claimedCheckout("one", offTemplateNote, true)
	answer := stopHook(t, f.root, "Stop")
	if !blocked(answer) {
		t.Fatalf("no block: %v", answer)
	}
	wants(t, reason(answer), "(1 of 5 in a row)", "notes/a.md (note): Risks: empty", "se templates draft --path <file>")
	advice := stopHook(t, f.root, "Stop", "se_host", "copilot")
	if blocked(advice) || !strings.HasPrefix(message(advice), "se Stop hook, advice only under Copilot") {
		t.Fatalf("no advice: %v", advice)
	}
	wants(t, message(advice), "notes/a.md (note): Risks")
}

// test_claimed_files_on_template_let_stop_push_and_check_files_through, its stop part.
func TestClaimedFilesOnTemplateLetStopThrough(t *testing.T) {
	w := newStopWorld(t)
	f := w.claimedCheckout("one", onTemplateNote, true)
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
}

// test_no_template_claiming_a_path_answers_stop_and_push_as_before, its stop part.
func TestNoTemplateClaimingAPathAnswersStopAsBefore(t *testing.T) {
	w := newStopWorld(t)
	f := w.claimedCheckout("one", offTemplateNote, false)
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
	if stopCountExists(f) {
		t.Error("a pass left the count")
	}
}

// test_claimed_files_are_read_from_origin_so_a_branch_cannot_drop_its_templates
func TestClaimedFilesAreReadFromOriginSoABranchCannotDropItsTemplates(t *testing.T) {
	w := newStopWorld(t)
	f := w.claimedCheckout("one", offTemplateNote, true)
	if err := os.Remove(filepath.Join(f.root, "templates", "note.md")); err != nil {
		t.Fatal(err)
	}
	if !blocked(stopHook(t, f.root, "Stop")) {
		t.Fatal("the branch dropped its templates")
	}
}

// test_claimed_files_join_a_workers_undelivered_refusal_and_an_error_lets_the_turn_end
func TestClaimedFilesJoinAWorkersUndeliveredRefusalAndAnErrorLetsTheTurnEnd(t *testing.T) {
	w := newStopWorld(t)
	f := w.claimedCheckout("one", offTemplateNote, true)
	write(t, filepath.Join(f.root, ".se", "work", "body-read.json"), `{"sha256": "0"}`+"\n")
	w.noPull()
	wants(t, reason(stopHook(t, f.root, "Stop")), "has no open pull request to main", "notes/a.md (note): Risks")

	t.Cleanup(delivery.ClaimedFilesFail(errors.New("the templates broke")))
	other := w.claimedCheckout("other", offTemplateNote, true)
	answer := stopHook(t, other.root, "Stop")
	if blocked(answer) || !strings.HasPrefix(message(answer), "se Stop hook: cannot check the claimed files") {
		t.Fatalf("an error refused: %v", answer)
	}
}

// test_stop_check_and_push_check_nothing_where_the_integration_branch_shares_no_merge_base, its
// stop part: SE's code templates claim carried paths in every project, so the stop check reads the
// changes; a checkout with no origin/<integration branch> to compare with yet passes, and CI's
// check job holds its pull request to its base.
func TestStopCheckChecksNothingWhereTheIntegrationBranchSharesNoMergeBase(t *testing.T) {
	w := newStopWorld(t)
	f := w.checkout("one", false)
	delete(f.checkout.refs, "refs/remotes/origin/main")
	write(t, filepath.Join(f.root, "scripts", "free.py"), "print(1)\n")
	if answer := stopHook(t, f.root, "Stop"); len(answer) != 0 {
		t.Fatalf("not passed: %v", answer)
	}
}
