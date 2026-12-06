# Idea mining: quack v5

Source: branch `origin/v5` of `quackitect` (8 September to 11 October, 9,859 commits), plus the archive branches `archive/bench-2026-10-10`, `archive/experiment-cleanroom-a`, `-b` and `-c`, `archive/review-2026-10-10` and `archive/audit-tests-2026-10-06`. Read with `git -C /home/user/mb-89/quackitect show <ref>:<path>`.

Path shorthands:
- `bench`: `archive/bench-2026-10-10:RESULTS.md`; `bench-design`: `archive/bench-2026-10-10:DESIGN.md`
- `A-`, `B-`, `C-` + `design`, `eval`, `compare`: `archive/experiment-cleanroom-a|b|c:DESIGN.md`, `EVAL.md`, `COMPARE.md`
- `rat/<name>`: `origin/v5:spec/rationales/<name>.md`
- `di/<name>`: `origin/v5:spec/design_input/<name>.md`
- `review/<group>`: `archive/review-2026-10-10:groups/<group>.md`
- `audit-go`, `audit-goldens`: `archive/audit-tests-2026-10-06:audit/test-audit-go.txt`, `test-audit-goldens-rules.txt`

Measured against: concept book chapters 1 to 3, the RAID register (with the debt type), the Backlog, the Modularity proposal and the Methods page (gates judge against the kickoff goals; mechanical conditions carry their check as code), plus the value propositions Modularity and Without an agent. Ideas mined from v1 to v4, and the person's verdicts on them, are not repeated. Where v5 changed one, only the delta is given.

Verdicts: **adopt**, **adapt**, **reject**. Each idea says whether it **sharpens** something we have (named) or **adds new**. "Adds new" is rated strictly.

v5 in one paragraph: a Go engine behind a VS Code sidebar; "level zero" in the harness (a plugin with doors on every write and command, MCP tools, a stop hook, Vale voice rules); tickets in groups that are branches; processes as routes with evidence forms; a cloud dispatcher; a JavaScript-to-Go migration in slices. It ended with a benchmark on the owner's own closed tickets: no quality gain, 11 to 16 times the cost, 2 to 13 times the time. Three clean-room experiments, built without reading v5, each found that a one-line stopping rule in the prompt matched their own machinery at the scale they could test. A final code review confirmed 92 defects, and a test audit found 95% of fixture lines removable. v5 is most useful for these measurements.

---

## The five most valuable ideas for us

### 1. The baseline for Speed is a plain agent told when to stop

- **Idea:** Every benchmark of SE has a third arm: the plain agent plus one stop line. SE must beat that arm, not the bare agent.
- **Where:** `bench` ("Verdict", "What v5 does with the time and money"); `bench-design` §1 to §6 (the line is `STOP_RULE` in `arms.py`); `B-design` §4 ("The flaw under the error"); `B-eval` ("The stop control"); `C-eval` §3.2.
- **What it did in v5, and how it went:** **Worked as a measurement; it decided v5's fate.**
  - Haiku, 12 tasks: plain 10/12, plain + stop 12/12 at $0.020 and 10 minutes, v5 8/12 at $0.50 and 30 minutes. 10 of 12 v5 sessions ended needing the owner; no plain session did.
  - Sonnet, 5 tasks: the stop arm solved what v5 solved, at a twelfth of the cost and a twentieth of the time.
  - Clean room B first credited its own state card for a win, then ran the stop control: "I measured a missing stopping rule and credited the machinery."
  - The line: "as soon as tests cover every point of the ask and all pass, commit, and end your reply with the line TASK COMPLETE. Do not refactor or polish working code. Commit before every risky change."
- Details worth keeping from `bench-design`:
  - A task is a closed piece of work whose commits form one unbroken run, change code and a test, and stay under 250 lines. The base is the commit before it.
  - The hidden tests are the tests the original work added, run three times on base and solution to drop flaky ones.
  - Where the hidden tests call a new name, every arm gets the same signature note.
  - Per run: hidden tests pass, cost, wall clock, turns, ended needing the owner, files changed outside the true change's folders.
- **Fit:**
  - **Adopt.** One prompt line explains the only quality gain anyone measured; a benchmark without it credits SE for that line.
  - **Sharpens** A2 (the fair baseline is plain + stop rule; reword the entry), Q1 (measured against that arm), I1 (a recipe for picking past work, which the person's v3 verdict said was missing).
  - **Touches:** Q1, A2, I1; the measures of Speed, Lean output (files outside the ask) and Guardrails (owner stops); F25 (an overhaul proves a switch-off on the same set).

### 2. A refusal of honest work is a defect: count refusals, and test hooks with a real agent

- **Idea:** Every refusal is logged with its rule. The retro samples them and counts the false ones. Each false refusal becomes a regression test. A hook refuses only where it cannot misread the call; elsewhere it warns. Hooks are tried in a real agent session, not only in unit tests.
- **Where:** `B-compare` ("What level zero cost this session"); `C-design` §2.2 ("Hooks give feedback; gates give guarantees") and §10 item 2; `C-eval` §3.2 and §5 item 4; `bench` ("What v5 does with the time and money"); `A-compare` ("the doors eight times").
- **What it did in v5, and how it went:** **Failed in v5; the fix worked in clean room C.**
  - v5 Haiku sessions averaged 6.9 door refusals and 15.5 stop-hook blocks. One capped run kept resending evidence because the field wanted the word `green` and `go test` printed `ok`.
  - Clean rooms run inside v5 were refused commits, test runs and their reviewer's test runs; one branch the owner asked for could not be committed at all. B's verdict: "a guard that blocks honest work costs more than the cheat it stops."
  - Clean room C's first hooks refused six harmless commands in two real sessions (`2>/dev/null` read as a write). 70 unit tests had passed them. Each is now a regression test, and the hook false-positive rate became a standing metric.
- **Fit:**
  - **Adopt.** It is the measured cause of v5's cost, and the fix is cheap.
  - **Sharpens** F28 (which setting to choose: refuse only where the hook cannot misread), F22 (the retro reports refusals by rule, and the false share), R2 (false refusals measure scar tissue) and R3 (its mirror: honest work blocked).
  - Evidence for the open point in the person's v4 A1 verdict: a real-agent test of the hooks belongs in the release battery, which needs the C6 exception.
- **Touches:** F28, F22, F25, C6; R2, R3; DEP4.

### 3. When SE is down, the agent's tools pass with a loud finding; only landing and release fail closed

- **Idea:** If the host, a monitor or a hook fails or times out, the agent's call goes through and SE reports a critical finding with the next answer. The landing check (F26) and the release (F16) never pass unseen: if they cannot run, they refuse, naming the cause.
- **Where:** `B-design` §2 "Failure handling" ("hooks fail open … claims fail closed"); `C-design` §2.2; `rat/the-cage-refuses-while-down`; `bench` ("Failures, task by task", `proc-empty-argv-never-starts`); `di/copilot` ("Hook timeout can fail open in cloud").
- **What it did in v5, and how it went:** **Failed in v5; worked in both clean rooms.**
  - v4 had ruled that a box with no engine is neither guarded nor blocked. v5 reversed it: the cage refused every guarded call while its index was down, so "a loud fault gets fixed". The note named its own risk: "a cloud box nobody watches".
  - The benchmark hit exactly that: the write door answered "starting" on seven calls, and the session stopped after two minutes with the test written and the fix not applied.
  - Clean rooms B and C both let hooks pass when their store was down and kept gates closed; no failure from that is recorded.
  - Copilot's cloud hooks pass on a timeout anyway.
- **Fit:**
  - **Adopt.** This is the "boot sequence that degrades properly" the person asked for in the v4 verdict.
  - **Sharpens** F10 (a critical finding blocks nothing and reaches the agent and the person), F26 and F16 (they fail closed, with a Q5 remedy), DEP4 (Copilot's fail-open becomes the designed behaviour), Modularity "A crashing component".
- **Touches:** F10, F16, F26, Q5; DEP4; Modularity (host, hook adapter).

### 4. Scaffolding for a move is debt, and its repayment is its deletion

- **Idea:** When a part moves from old to new (a port, a new contract major, an SE upgrade), it moves in slices: build, shadow, switch, delete. Comparison tests, shadow paths and removal guards get a debt entry when they are built. Its trigger is the switch; its repayment is the delete. A check flags scaffolding that still stands after its switch is on.
- **Where:** `di/the-migration-runs-in-slices` ("How a slice moves"); `rat/the-migration-runs-beside`; `rat/one-implementation-survives`; `rat/tests` §4 and §5; `audit-go` ("Totals"); `audit-goldens` (A1 row 1, A2).
- **What it did in v5, and how it went:** **The slices worked; the delete step failed.**
  - Twelve phases moved, each behind one owner switch. Shadow rows logged every mismatch between old and new, and one commit rolled a switch back.
  - At the audit, every switch was on and every switch-over ticket closed, yet the twin goldens, shadow replays and removal guards still ran. About 15,400 of 16,181 fixture lines (95%) and 5,900 lines of JavaScript twins could go.
  - One golden over live file sizes changed in 57 commits, 29 of them only recounts.
  - v5's own lesson: "A rule over every phase holds where a done-when line slipped."
- **Fit:**
  - **Adopt.** It gives the new debt type its commonest case and a mechanical check (the person's rule on conditions as code).
  - **Sharpens** RAID (debt), F31 (a comparison test traces to its debt entry, not to a requirement, and leaves with it), Q6 (moving projects between SE versions), Modularity (the component in development that takes over its subjects for one session is the shadow stage).
- **Touches:** RAID debt; F31, F25, Q6; Modularity.

### 5. Done names the ask, and done means stop (delta to v4 C3)

- **Idea:** A step's goal names the ask itself, never a proxy for it: "the tests are a floor, not the target". When the ask is met, the session stops. It proposes the next item and never starts it unasked.
- **Where:** `B-design` ("What the first measurement changed"); `B-eval` ("v2 to v4"); `bench` (Verdict point 6, the growth table); `rat/pull`; `rat/cloud` §14 ("One session, one branch"); `rat/working` §3 to §5.
- **What it did in v5, and how it went:** v4 C3 adopted a stop rule as prose. v5 measured both halves.
  - **The goal names the ask.** In clean room B, "make the tests pass" made the agent's own tests the target, and a rule they missed was dropped in 3 of 3 chains. With the ask named in the goal, 1 of 6. **Worked, small n.**
  - **Stop at the end.** Every Sonnet v5 session in the benchmark took up another ticket after its own closed (four from the backlog, one it minted), at 11% to 29% of its cost. A cloud box stayed on a closed group and worked five tickets for two hours; they merged unread. v5's fix (a closed group hands out nothing; one session, one branch) is **unmeasured**.
  - v5 also closed its list of reasons to stop at three: a person opens a discussion, a mistake here is dear to undo, the ask is complete. "An open list of reasons to stop grows one reason at a time."
- **Fit:**
  - **Adopt** as the delta to v4 C3.
  - **Sharpens** F7 and UC3 (SE proposes, never starts), F8 and UC4 (inside an ask, carry on to its end without asking), Lean output.
- **Touches:** F7, F8; UC3, UC4; Lean output; v4 C3 verdict.

---

## The rest, by theme

### A. Measuring SE (Q1, I1, F22)

**A1. Credit a fix only if the logs show it fired**
- **Where:** `C-eval` §3.2 ("Did the fix help?").
- **In v5:** After a fix, sessions fell by 30%, but the new brief line never triggered in those runs, so the gain was noise. "Attribute through the logs (did the mechanism fire?), not only through totals." **Worked as a method.**
- **Fit: adopt.** Sharpens the retro's scoring of the last retro's changes (v1 E4, v4 H2) in F22: first check the change fired, then compare rates.

**A2. Measure a reviewer on planted faults before trusting it**
- **Where:** `A-eval` §1 and §2 (sensitivity table).
- **In v5:** The simulation showed that the reviewer's catch rate decides everything: with a weak reviewer and a careful agent, the gated route bought nothing. A run with planted defects was named the first study to run, and never run. **Unclear.**
- **Fit: adapt.** Sharpens the Methods review rounds (goldfish): verify them once on a document with known, planted faults. F32 already does this for prose rules ("a document that breaks each rule").

**A3. Kill sessions at random points to test recovery**
- **Where:** `B-eval` ("The relay experiment"); `C-eval` §3.2 (fault-injected variant).
- **In v5:** Turn caps cut sessions mid-step; hand-over then carried every C ticket to green. **Worked.**
- **Fit: adopt.** Sharpens the verification of F5 ("a session killed after a step loses nothing"): kill it mid-step too.

### B. Guardrails, monitors and refusals (F10, F11, F12, F26, F28)

**B1. A rule refuses only where fixing it changes meaning; form faults wait for the landing**
- **Where:** `di/the-warnings-feed-a-refactorer`; `rat/working` §10; `rat/design-review` §6.
- **In v5:** Sessions rewrote one file again and again to clear a form warning, one round trip each; one ticket went through five drafts on a prose line. The rule became: a form warning stands, work goes on, and the push clears the list once. A refactoring helper running beside the session was built and then removed by the owner. **Worked for the rule; the helper failed.**
- **Fit: adopt the criterion.** Sharpens F10 (which severity a rule gets) and F26: a fault a mechanical rewrite can fix is a warning, not an error. Reject the helper.

**B2. Every monitor rule ships with a breach that must fire**
- **Where:** `rat/reviewing` §5 and §6.
- **In v5:** A Vale rule with a runtime error printed nothing, and the linter reported "The rules pass" with every rule off. A broken plugin passed because nothing validated it. **Failed twice in two days.**
- **Fit: adopt.** Sharpens F10: a rule that errors raises a critical finding, never a pass, and each rule's test feeds it a breach. Generalizes F32's verification to every monitor.

**B3. The agent must not be able to act as the person (delta to v2 H2)**
- **Where:** `review/hooks-and-v1-hold-the-line` (findings 2, 5, 6).
- **In v5:** The bless and the "person" flag were guarded by doors, yet the review found that an unauthenticated loopback API let the agent bless and run person-only verbs. **Failed; high severity.**
- **Fit: adopt.** Sharpens F11, F12 and Q9: a switch-off record counts only if it came through a channel the agent cannot drive. Relevant to the Modularity open point "both harnesses reach the gateway over local HTTP".

### C. Tests and the suite (F27, F29, F31, C6, Q11)

**C1. The suite times every case on every run, and the retro compares**
- **Where:** `rat/effect` §5 and §7.
- **In v5:** The battery grew from 90 seconds to 11 minutes across four branches, and nobody saw it, because no run kept its time. 200 Vale processes started at once turned green cases red. The check now times each part and keeps the slowest cases. **Worked once built.**
- **Fit: adopt.** Sharpens Q11 and F22, and fits the v4 A1 verdict (time is read at the retro, never asserted in a test). Every generation measured its suite too late (lessons, pattern 3).

**C2. A test reads a fixture, never the live tree**
- **Where:** `audit-goldens` A1 rows 1 and 6; `review/tests-and-ci-hold` finding 3.
- **In v5:** A golden held the Ask of every real ticket (5,208 lines). A size golden pinned live line counts and churned 57 commits. A test reading the checkout's live branches always skipped in CI. **Failed.**
- **Fit: adopt.** Sharpens F27 ("different results on unchanged inputs") and C6: a test over the live tree changes with every edit.

**C3. One behaviour, one test, at the outermost interface**
- **Where:** `rat/tests` §1 and §2; `rat/testing` §11; `audit-go` findings 11, 13, 15.
- **In v5:** The same verbs were asserted at the module and at the command line, in Go and in JavaScript; each pair failed together, and fixes reached one copy. **Measured by the audit.**
- **Fit: adopt.** Sharpens F31: report two tests of one behaviour at one level. Fits the CLI of Without an agent: the command line is the outermost interface.

**C4. The executable story is a Markdown file of CLI calls (delta to v2 A7 and v4 F5)**
- **Where:** `di/examples-are-the-tests`; `rat/examples`; `origin/v5:spec/examples/`.
- **In v5:** One file is tutorial, story, doc and test: prose between shell blocks, each block asserting a behaviour, no golden output. The suite runs it with git, clock and model faked; a person runs it live in a scratch clone. A feature without an example is a finding. **Unclear:** 17 examples, written in v5's last five days.
- **Fit: adapt.** Sharpens Without an agent, UC10 and the adopted executable stories: the story's steps become CLI calls a person and the suite both run.

**C5. A new test is seen failing on its own assertion first; a build error is no red**
- **Where:** `di/the-agent-pulls-tickets` ("The test verb"); `C-design` §10 item 1; `review/branches-and-pull-report-truly` finding 1; `rat/testing` §5; `B-design` ("What the first measurement changed").
- **In v5:** The test verb told `assertion` from `build`, and the review still found it calling a compile failure an assertion (high). v5 agents wrote code, then tests that passed on their first run: "each artifact records the implementation". Clean room B froze tests after red, and that blocked honest repair in 8 of 24 chains. **Mixed.**
- **Fit: adapt.** Sharpens F29: the test tool records whether a new test was seen red on an assertion, and warns if not. Never freeze tests.

**C6. A swallowed error reported as success was the commonest defect**
- **Where:** `review/*` (for example `branches-and-pull-report-truly` 2, 8, 9, 17; `checks-and-index-read-right` 9, 19; `edits-and-files-hold` 6, 10; `tickets-keep-their-chapters` 2, 8, 13).
- **In v5:** About one in five of the 92 confirmed defects ignored an error and then reported success: a close that never closed, a push never checked, a failed read written as empty. **Failed.**
- **Fit: adopt.** Sharpens Q5 with a mechanical check on SE's own Go code (an unchecked-error lint), as Backlog "Developer stakeholder" asks.

### D. Reviews and gates (Methods steps 5 to 8)

**D1. A fail stands on four grounds only**
- **Where:** `rat/design-review` §2; `B-design` ("the reviewer gold-plates"); `B-eval` (v3, v4 rounds).
- **In v5:** One design went round its review five times, four of them on craft. The owner named the grounds a fail stands on: a broken approach, an unmet goal, a goal that makes no sense, a clash with another part. Everything else goes to the builder. Clean room B saw the same: four escalations came from reviewers rejecting edge cases the ask never named; "reject naming each rule of the ask the code breaks" fixed it. **Worked.**
- **Fit: adopt.** Sharpens Methods step 8 ("fail, only when the work is broken at its core") with the four grounds. It fits the person's way of handling noisy reviewers: no repeated rounds.

**D2. Each finding is reproduced by a second agent before it counts**
- **Where:** `archive/review-2026-10-10:README.md`; every finding in `review/*` carries a "Verifier" paragraph.
- **In v5:** 12 area reviewers; a skeptic checked each finding: 106 reviewed, 92 confirmed, many lowered in severity with the reason. **Worked.**
- **Fit: adapt.** Sharpens Methods step 7 for code red-teams: a finding reaches the person only after a second agent reproduced it.

**D3. Done for what a person sees is judged where the person sees it**
- **Where:** `rat/tickets` §7.
- **In v5:** A sidebar count closed on a test over a fake; the owner then found the wrong number. A `view:` line now makes the owner's view the last step. **Unclear.**
- **Fit: adopt** as an example under UC7 and the executable stories.

### E. The agent's conduct and scope (F7, F8, Lean output, "Later")

**E1. Agent-made follow-ups get one generation**
- **Where:** `rat/dispatch-stays-mechanical` §4; `di/the-cloud-runs-itself` ("Feature groups and fix groups").
- **In v5:** A feature group's follow-ups went into one fix group; whatever the fix group left went to the person, "so the chain ended at the owner". **Unclear:** the first live run bundled the whole loose backlog.
- **Fit: adapt.** Sharpens the capture lane and triage (v1 E1, E2) and Lean output: a follow-up of a follow-up goes to the person.

**E2. An unwatched box decides, and writes its assumption beside the answer**
- **Where:** `rat/cloud` §6 to §10.
- **In v5:** A box parked on a person step released the branch with nothing done; the next box met the same step and did the same. A question from a box "costs the branch its whole session"; the merge review catches a wrong call for one review. **Worked as a rule.**
- **Fit: adopt** for "Later, and must slot in" (cloud delegation), as a detail of the autonomy slider and of v4 C3 ("disagree and commit").

### F. State, handover and sessions (F5, F6)

**F1. The hand-over note is written at every step, not at the end**
- **Where:** `B-eval` ("v1: the first design, measured"); `B-compare` ("handover").
- **In v5:** Agents ended a session with a hand-over twice; sessions ended without one 66 times, because a turn cap fires no Stop hook and the agent does not know its budget. A note required on every claim was never older than the last step. **Worked.**
- **Fit: adopt.** Sharpens F5: the one or two lines for the next session are part of the state each step records.

**F2. A step counts as recorded only once it is pushed**
- **Where:** `C-design` §2.4 and §10 item 8.
- **In v5:** A session ran submit on an unpushed commit, was refused, and was then cut. The next session read the hand-over, pushed and passed in five turns. **Worked.**
- **Fit: adopt.** Sharpens F5 and F6 ("continue on any machine"): "in the repository" means on the remote.

**F3. After a reset, SE says loudly what is already done**
- **Where:** `C-eval` §3.2 ("Two design gaps").
- **In v5:** Two successor sessions redid a review their brief already showed as ticked. The brief now opens with "THE GATE IS ALREADY SATISFIED … run done now". **Unclear:** never triggered in the re-run.
- **Fit: adopt** as a detail of F6 (report where the work stands).

### G. Modularity and the gateway

**G1. The caller sets its wait**
- **Where:** `rat/a-caller-sets-its-wait`.
- **In v5:** A pull, the check and a retro each ran past a hook's patience; an earlier design handed long calls a handle, and agents spent turns polling it. Ruling: one kind of call; within the caller's wait it answers the result; past it, "still running" with the fraction done and the time spent; the late result arrives in the next turn. **Ruled for the target design; effect unmeasured.**
- **Fit: adopt.** Sharpens Q15 and the SE gateway's command contract (Modularity).

**G2. Each value on the bus carries its revision**
- **Where:** `rat/the-processes-speak-nats` §3.
- **In v5:** NATS delivers at most once; a subscriber that sees a gap in revisions reads the value again, so a loss costs one round trip. **Ruled.**
- **Fit: adopt** as one line in Modularity "A contract".

**G3. Liveness comes from the work loop, never from a timer beside it**
- **Where:** `rat/every-part-holds-a-lease`.
- **In v5:** A heartbeat on a timer beside a hung loop reads as alive. **Ruled.**
- **Fit: adopt** as a delta to v4 G4 (a hanging provider counts as crashed), in Modularity "A crashing component".

**G4. Files that change together with no import between them are a hidden dependency**
- **Where:** `origin/v5:spec/funnel/the-retro-reads-the-structure.md`.
- **In v5:** One of ten structure rules computed from the index, imports and git history, with no model. **Never built.**
- **Fit: adapt.** Sharpens the Modularity measure "changes that span components": git history computes it.

### H. Smaller details, one line each

- **H1. Example pairs sit beside the rules that failed.** None for a rule that holds, one per recorded failure, several for a rule that fails every session (`rat/guidance` §12). Adopt for guidance; it matches the person's preference for examples over rules.
- **H2. A prose rule held in four runs of five, a door in every run** (`di/the-agent-pulls-tickets`, "Guidance rides the step"). Evidence only, for R2 and the Guardrails proposition; it must be weighed against item 2's cost.
- **H3. The agent never types a result SE can compute.** A capped benchmark run kept resending `tests: green` because the engine wanted that word (`bench`). Confirms the v2 checklist verdict (mechanical items are marked by the engine).
- **H4. A hook never installs.** v5 re-ran the full install inside the Stop hook after every turn (`review/tests-and-ci-hold` finding 1). Adopt as a detail of F3 and the hook adapter.
- **H5. Say the commit, never "up to date".** Two cloud sessions said they were current and were not (`rat/cloud` §15). Adopt under F6.
- **H6. Agent-set priorities inflate.** Agents marked 83 tickets `now` and 42 anything else; v5 collapsed the marks to one meaning, "work stops here" (`rat/tickets` §14). Adopt as a caution for the RAID P and I that SE proposes (our "Guess" lines).
- **H7. A retro re-checks each finding against the tree before it files a ticket.** A retro's own session fixed a dozen of the faults it named (`rat/verifying` §1; `rat/classifying` §12). Adopt under F22.

---

## Rejected, and why

- **Doors on every write and command, each naming its ticket** (`rat/working` §13; `di/the-write-door`): already rejected as the v3 cage and the v4 write door. The benchmark prices it: 25.6 harness calls and 6.9 refusals per Haiku session.
- **A stop hook that holds the turn until a listed reason fits** (`origin/v5:spec/design_output/stop.md`): rejected in v4. The benchmark measured 15.5 blocks per Haiku session.
- **The full check, plus a cold clone probe, on every commit** (`bench`, "The full check"): it ran 19.5 times per Haiku session and separated nothing: every tree that passed its hidden tests also passed the full check, in every arm. Our F29 runs affected tests at landing and the full suite at release.
- **The cage refuses while its engine is down** (`rat/the-cage-refuses-while-down`): replaced by top idea 3.
- **The hand that meets a red owns it** (`rat/cloud` §11): in the benchmark, a load-dependent Vale timeout led one session to rewrite three harness files on a one-verb task. Under our rule the landing still needs green; the cure is no timing in tests (v4 A1 verdict) and a switch-off on the person's word (F11).
- **Time budgets per call asserted in the test battery** (`di/level-two`, "Time budgets"): conflicts with the v4 A1 verdict; tests never read the wall clock.
- **Golden files over real output, and twin implementations compared by goldens** (`audit-goldens`): 95% removable. See top idea 4 and C2.
- **Freezing tests after red** (`B-design`, `C-design`): it blocked honest repair in 8 of 24 chains. See C5.
- **A reviewer that fixes within its own commit** (`di/level-two`, "Gates"): "a reviewer who edits is an author" (`A-compare`); our trivial fixes stay with the author (Methods step 7).
- **An event log in SQLite with leases, epochs and a supervisor tick** (`B-design` §2, `C-design` §3): built for fleets and crashed boxes. We run one worker (C3); our state lives in the repository (F5, IF3). Kept for "Later" if fleets come.
- **A re-anchor line every 25 tool calls** (`B-design` §1): never measured on its own, and no failure it fixed was recorded.
- **A phone-first inbox** (all three clean rooms): the phone lane is rejected (v1); lettered questions with a proposed answer cover the decision format.
- **The VS Code sidebar, the tree-view editor and the terminal window as product surfaces** (`di/the-tree-view-editor`, `di/the-window-holds-every-tab`): the same lesson as the v1 to v3 renderers. SE's documentation as HTML stays, per the v1 verdict.
- **Tickets, groups as branches, the dispatcher and fix groups as an engine** (`di/the-agent-pulls-tickets`, `di/the-cloud-runs-itself`): the machinery the benchmark priced at 11 to 16 times. The pieces worth keeping are E1 and E2.

## The person's verdicts (6 Dec)

- **B2 Every monitor rule ships with a breach that must trigger it:** obvious; a rule without a clear trigger is useless.
- **C5 A new test is seen failing first:** that is test-driven development, the way we build: test first, see it fail, implement, clean up. It belongs to design output (Part II).
- **C4 The executable story as Markdown of CLI calls:** partly. The story stays on the left; on the right sits the evidence of how to run it, as Markdown that renders as a slideshow with the calls in it.
- **A3 Kill sessions at random points:** a recovery benchmark, run with the other benchmarks in the overhaul.
- **G2 Each value on the bus carries its revision:** yes, as "when it last changed", so the other side can react to a change.
- **C6 Swallowed errors reported as success:** do not swallow errors.
- **F2 A step counts as recorded only once it is pushed:** adapted. SE pushes at every gate, not in between, because a push runs the battery; work between two gates may be lost, which is acceptable (now in F5).
- **F3 After a reset, SE says what is already done:** adapted. A reset is a compaction or a clear: SE writes a handover before it and reads the handover after it, then reports what is done and where work goes on (now in F5 and F6).
- **Top five:** accepted (6 Dec): the plain agent with a stopping rule as the speed baseline; a refusal of honest work is a defect; when SE is down, tools pass with a critical finding and only landing and release refuse; migration scaffolding is debt, repaid by deleting it; done names the ask, and done means stop. Where each goes in the book is decided later.
- Other ideas: no verdict yet.
