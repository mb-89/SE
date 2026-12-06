# Idea mining: quack v4

Source: branch `origin/v4` of `quackitect` (30 August to 8 September, 1,301 commits). Read with `git -C /home/user/mb-89/quackitect show origin/v4:<path>`. The first design documents are only in the root commit: `git show 26c4e7be4:docs/<name>.md`.

Path shorthands:
- `prose`, `toolchain`, `nbl`, `box`, `core`, `l0mod`: under `spec/design_input/`: `prose-under-control.md`, `the-prose-toolchain.md`, `nothing-broken-lands.md`, `one-box-many-agents.md`, `one-core-many-satellites.md`, `level-zero-is-a-module.md`
- `g/<name>`: `spec/guidance/<name>.md` (for example `g/methods/retro`)
- `rat/<name>`: `spec/rationale/<name>.md`
- `proc/<name>`: `spec/processes/<name>.process.yaml`
- `L0`, `L1`, `L2`, `L3`, `xcut`, `outdisc`: `26c4e7be4:docs/` `level-0-design.md`, `level-1-design.md`, `level-2-design.md`, `level-3-design.md`, `cross-cutting-design.md`, `output-discipline-design.md`
- `cloud`, `first`, `hooks`: `src/cage/cloud-runner.md`, `first-turn.md`, `hooks-the-harness-fires.md`
- `params`: `spec/config/parameters.json`

Measured against: concept book chapters 1 to 3, the RAID register (with the debt type), the Backlog, the Modularity proposal and the Methods page (gates judged against the kickoff goals), plus the value propositions Modularity and Without an agent. Ideas mined from v1 to v3, and the person's verdicts on them, are not repeated. Where v4 changed one, only the delta is given.

Verdicts: **adopt**, **adapt**, **reject**. Each idea says whether it **sharpens** something we have (named) or **adds new**. Per the person's rule, "adds new" is rated strictly.

v4 in one paragraph: v4 gave the agent its native tools back and moved the guards into hooks (Level 0). Work became "work tokens" that agents pulled, processes became YAML, and 42 short rationale notes held the arguments. It lasted ten days and had no retro of its own; it turned into v5, whose benchmark later found no quality gain at 11 to 16 times the cost. v4 is most useful for what it measured about itself: sixteen agents on one tree, a battery that was red for reasons nobody pushing had caused, prose that its own rules forbade 4,627 times, and cloud sessions that died before their tools arrived.

---

## The five most valuable ideas for us

### 1. A landing is judged on the commit being landed, against a baseline, and records always land

- **Idea:** The landing gate builds and checks a clean copy of the commit, not the working tree and not a recorded run. Only errors that are new against the default branch block. Records land anyway.
- **Where:** `nbl`; `src/scripts/checks/the-branch-head-builds.mjs`; `params` (`parallel_agents`).
- **In v4:**
  - The battery was red all afternoon, three to six failures at a time, and none belonged to the agent pushing: two fixtures for another operating system, one check that never existed, one file another hand left unformatted. A gate on "any red" would have stopped every push that day, including four fixes.
  - Commit `df31079a` pushed a tree that did not compile, and the engine stayed broken for everyone until a reviewer found it. A gate that read the last recorded run would have passed it, because that run was on the agent's own tree.
  - An uncommitted file made every local check pass while the branch was broken. `go build` also skips `_test.go` files, so half the source went unchecked.
  - Ruling: the push asks the test tool what the change needs and refuses only a result worse than the baseline. Records (claims, work notes, design input, guidance) pass by path, never by a flag the agent can type.
  - **Partly built:** the head-build check worked; the baseline gate stayed open (advisory first? which baseline?).
- **Fit: adopt.**
  - Sharpens F26 and C7. F26 refuses "while an error finding is open"; add: the checks run on a clean checkout of what will land; an error that already stood on the default branch before the change does not block it, it is its own work; records that cannot break a build (decisions, RAID, state) are not held by F26.
  - F27 already scopes tests to the change, so the delta is the gate's input and the baseline for errors that are not test results (a flaky test, another hand's file).
- **Touches:** F26, F27, F29, C7; UC7; R4.

### 2. Each process step is a SIPOC row with its checklist, and a step whose output nothing reads is an orphan

- **Idea:** A process is a short YAML file. Each activity names supplier, input, what it does, output, customer, who does it, the state it moves from and to, and its checklist. A checklist line marked "evidence: required" needs a sentence, not a tick.
- **Where:** `proc/standard`, `proc/trivial`, `proc/note`, `proc/funnel`; `L3` ("SIPOC"); `g/work-token` (rule 11, "A checklist carries institutional knowledge").
- **In v4:**
  - Four processes drove all 238 work tokens. v5 kept the format and grew it to eight processes, so **it worked as a format**.
  - The SIPOC rulings in `L3`: P is every step, not the whole process. A step whose output no later step reads is an orphan, and so is a step whose input has no source. Enablers (guidance, a skill, a tool) are the dependency layer, and a missing enabler is a register issue, not work.
  - The orphan check was **never built**.
- **Fit: adopt.**
  - Sharpens Backlog "SIPOC for the process" with a worked shape, and the person's checklist template (v2 verdict 1): the checklist sits on the step.
  - Gives Backlog "Pruning run" its mechanical half: an orphan output is the first pruning candidate. It is the same signal as the "produced" column of the retro cost table (v3 idea 1).
  - Enablers map onto our RAID dependencies.
- **Touches:** Backlog "SIPOC for the process", "Pruning run"; checklist template; F7; C1 (who does a step); RAID (DEP).

### 3. Review in two passes, keep five findings at most, and each finding names its line, its damage and the check that would catch it

- **Idea:** The reviewer first writes every candidate finding, then cuts. A finding stays only with a line it points at, the damage or dead weight, and the check that would catch the class next time. At most five, worst first; the rest is one line "also seen". "Nothing found" is a full answer. One question per change: does this part improve the product?
- **Where:** `g/methods/reviewing` (rules 1, 2, 6, 7, 8, 13); `proc/standard` (activity `verdict`).
- **In v4:**
  - A reviewer built as one careful prompt raised two or three false findings in every eight. Built as two passes, it raised almost none.
  - An agent pushed to find everything found a fifth more, and its signal fell by more than half.
  - The record held 200 review rounds over 67 tokens, one token at eleven. v4 went to one verdict that blocks nothing; each finding becomes a small piece of work.
  - The bar moved from "does it harm?" to "does it improve?", because harmless code passed and filled the tree.
  - **Measured inside v4**, on its own reviewers; the method behind the numbers is not recorded.
- **Fit: adopt.**
  - Sharpens Methods steps 5 to 8. Step 7 gets the three fields per finding; step 8's "agents always find something" gets the cap of five and "nothing found is complete".
  - Sharpens Lean output: a part that cannot say what it improves is a finding.
  - The "check that would catch the class" feeds F23: repeated classes become tools.
- **Touches:** Methods steps 5, 7, 8; Lean output; F23, F31.

### 4. Guidance is bound to steps from both sides, resolved by SE, sent once, and the resolved set is recorded

- **Idea:** A step names the guidance it looks for; a guidance file names where it applies. SE computes the set, never the model. A step may ask for guidance not yet written; a file no step can reach is a defect. The set has a size limit, and an over-broad file fails loudly. No catalogue is loaded and there is no routing hierarchy. What the agent was given goes into the record.
- **Where:** `xcut` §6 ("Guidance binding"); `spec/schemas/guidance.schema.yaml` (`scope`, `out_of_scope` required); `g/engine_design_principles/guidance` (rule 1: only the Actionables are served); `src/engine/standing.go`.
- **In v4:**
  - Ruled in full in `xcut`. Built in one direction only: a work token names its guidance, and the guidance schema makes every file say whom it binds.
  - **Measured and fixed:** every pull carried 1,201 bytes of guidance the agent already had in its prompt, a quarter of each pull answer. After the fix, guidance is sent once per agent and session, never if it is already in the prompt, and a compaction forgets what was sent.
  - `xcut` cites outside work: "a second routing level collapses accuracy outright".
  - Method guidance (what to do at this step) is served; craft guidance (how to write Go) may be picked by the model.
- **Fit: adopt.**
  - Sharpens F8 ("load only the guidance … that step needs") and F9 (which guidance it follows): the recorded set answers F9 exactly.
  - Answers the open tagging issue in the person's v2 verdict 3: tags on both sides, resolved by SE, a reachability check.
- **Touches:** F8, F9, F21, Q14; Modularity ("provides: guidance"); v2 verdict 3.

### 5. When SE's tools are missing at the start, the agent is told so and keeps working; a refusal states a fact, never a policy

- **Idea:** The first message says which SE tools the session holds, or that it holds none and native tools are fine. Guidance never assumes its tools are there. A refusal says what was observed ("the file changed since you read it") and the remedy, never "this is not permitted".
- **Where:** `core` ("Red team"); `l0mod` ("Why this is worth doing"); `first`; `cloud` (rules 3, 4); `L0` (`PreToolUse`, "A refusal reads as a fact"); `rat/the-engine-is-not-the-pipe`.
- **In v4:**
  - Six cloud sessions died at the start, every one on the tool server: a config that named a file the clone lacked, a build on the protocol path, and a handshake that answered fast with the tool list held back, so the harness took an empty tool set.
  - Then sessions that held no SE tools "concluded they could do nothing at all. Nothing had refused them. They had refused themselves, and then spent the session reporting that they were blocked."
  - A refusal about a pipe was worded as one about naming a token; a cloud agent read it as "the engine is refused" and spent several calls on that.
  - `L0` cites a study: policy words in front of a model raised invented policy refusals from 0.25% to 3.95%.
  - v4's fix was to register the tools inside the harness (a plugin), so they exist on turn one. The CLI stayed as a second door.
- **Fit: adopt.**
  - Sharpens F2: the greeting names the SE tools present, or says none are, and what still works.
  - Sharpens Q5: every refusal's cause field states an observed fact.
  - Sharpens the Modularity open point "Both harnesses reach the gateway over local HTTP": the host starts with its first client, which is the same race. Test it: a cold session must list SE's tools on turn one, or say it has none. Add this as a risk to the RAID register until the test passes.
  - Sharpens Without an agent: the CLI is also the fallback when the plugin or gateway fails.
- **Touches:** F2, Q5; Modularity (gateway, host start, hook adapter); value proposition Without an agent; DEP1.

---

## The rest, by theme

### A. Tests, timing and landing (F26 to F30, Q2, Q11, C6)

**A1. Timing is measured at the retro, never in the test suite**
- **Where:** `g/software-development/testing` (rules 13, 15); `src/scripts/checks/benchmark.sh`; `26c4e7be4:docs/user-stories.md` ("A missed budget is measured and argued, never quietly raised").
- **In v4:** Nothing in the battery waits on a clock. Time is a benchmark at the retro: two runs on one machine in one sitting, repeated until the noise shows, compared with the last run. Lane times moved by five seconds between runs, "enough to read a wrong conclusion off". A measurement counts only with real output and an exit code the caller read itself: a hook timed at 58 ms had failed on its first line. **Worked:** built and used.
- **Fit: adopt.** Sharpens the verification of Q2 and Q11 ("Test, timed"): a timed test in the suite is flaky by nature, and F27 makes a flaky test an error. Verify them by a benchmark in F22, against the last one on the reference machine. Sharpens I2: a guessed number changes only with a measurement and a reason.
- **Touches:** Q2, Q11, Q15; F22, F27; I2; Methods "Timing budgets".

**A2. A fake is held to the same contract test as the real thing**
- **Where:** `g/software-development/testing` (rules 11, 13).
- **In v4:** "A fake with nothing behind it drifts, so one test drives the real tool." Fakes behave; mocks that script answers were dropped, because a refactor turned them red for nothing. **Unclear.**
- **Fit: adopt** as one line in the Modularity proposal: a component's fake runs the provider's contract tests too.
- **Touches:** Modularity ("its contract tests and its fakes", "A contract"); F29.

### B. Reviews and gates (Methods)

**B1. A finding against the person's own decision becomes a question to the person**
- **Where:** `rat/every-token-names-its-closer`; `L1` ("Closing").
- **In v4:** A reviewer holds delegated authority over quality; the person holds the original authority. So no agent rejects the person's answer. It may open a question, which "has the same practical effect and the honest semantics". **Unclear.**
- **Fit: adopt** as one line in Methods step 7: a finding that contradicts a recorded decision of the person is carried as a question, never fixed.
- **Touches:** Methods step 7; F8 (recorded decisions).

**B2. Content review takes the change; coverage always takes the whole**
- **Where:** `xcut` §7; `L3` ("Delta review"); `outdisc` ("Mechanical checks are transitive. Judgement checks are local").
- **In v4:** Reviewers read the change between two marks. Coverage runs over an index of everything, because a forgotten requirement shows only in the whole set, and an index stays cheap. The engine walks whole chains; a reviewer follows one link. **Ruled, not built.**
- **Fit: adopt.** Sharpens Methods ("a later iteration reviews only what changed"): the scope rule never applies to the trace and coverage checks of gate 3 or F31.
- **Touches:** Methods (review rounds); gate 3; F31; Backlog "Generated applicability matrix".

**B3. Two reviewers who disagree under the same rules have found a gap in the rules**
- **Where:** `L1` ("The crew").
- **In v4:** "Consistency belongs to the rules, not to the reviewer." **Unclear.**
- **Fit: adopt** as one line for the goldfish rounds: a disagreement between goldfish is a finding about the Methods page.
- **Touches:** Methods rounds 2 to 6.

**B4. Judgement may add a refusal, never lift one**
- **Where:** `outdisc` ("The shared architecture", rule 1); `xcut` §4.
- **In v4:** "A model refusing a safe line costs a rewrite. A model approving a bad one is the failure the gate existed to prevent." **Ruled.**
- **Fit: adopt** as a detail of F12 and F26: no agent review clears an error finding; only a fix or the person's switch-off (F11) does.
- **Touches:** F11, F12, F26.

### C. The agent's conduct, guidance and prose (F8, F32, Lean output, Speed)

**C1. The worker thins at the end of a long session, and says it only cut scope**
- **Where:** `g/methods/retro` (rule 12, discussion 12).
- **In v4:** Measured over one long session in fifths: the error rate tripled in the last fifth, while the length of a thought halved from its peak. Six times the agent worried about session length and said it was cutting scope, not rigour. "It cut both and saw one." **Measured once.**
- **Fit: adopt.** Sharpens F21 and F22: report errors and thinking length per fifth of each session. It is evidence for C4 (a fresh worker) and gives a signal for when to hand over.
- **Touches:** F21, F22; C4; A4.

**C2. Ask by the cost of undoing, not by the size of the change**
- **Where:** `g/behaviour` (rule 3).
- **In v4:** Deleting one test file was taken to the person. A system-wide install on their machine was decided in one line, and so was a rule that deleted 22 test files, two of them wanted. "Anything that touches the machine, the record, or somebody else's work" is dear to undo. **Rule only.**
- **Fit: adopt** as an example under F8 ("ask the person for information it lacks") and Q16.
- **Touches:** F8, Q16; v3 F6 ("architecture is whatever is hard to revert").

**C3. Stop rules in the guidance: a concern is a note, two comparisons are enough, and "good enough" is set before starting**
- **Where:** `g/behaviour` (rules 1, 2, 4); `g/software-development/refactoring` (rule 10); `g/work-token` (rule 7).
- **In v4:** Comparing A with B and taking neither happened a dozen times in one day, once for four rounds. The fixes: write the concern where it is triaged and go on; after two honest comparisons, pick one; name the target number before an optimisation and stop when it is reached; do what was asked and nothing beside it. **Prose only in v4.** v4 also built the opposite, a stop hook that refused stops without a claim (see Rejected). The v5 benchmark later found that a one-line stop rule in the prompt was what helped (12 of 12 Haiku tasks, at the lowest cost).
- **Fit: adopt** as examples under UC4 and the capture lane (v1 E1), and as the "done when" of a work step: done when every point of the ask has a passing test.
- **Touches:** UC4; F8; Lean output; Speed; v2 B3 verdict (escalation ladder).

**C4. A rule a program can check is a check, and the tree teaches louder than the prompt**
- **Where:** `prose` ("Why the rules do not hold", "What the guidance is for").
- **In v4:** 59 rules stood against 4,627 examples of what they forbade, because "an agent reads the tree before it writes". Templates and the engine wrote the faults themselves: 1,756 comment lines and 5,115 repeated sentences. Two rules linked to files that did not exist. Of 161 guidance rules, about 25 were already gates, about 62 could be lints, about 4 a formatter, and about 70 needed a person. **Measured; the fix was planned in 26 tokens and carried into v5.**
- **Fit: adopt.** Sharpens F32 and Backlog "Templates as tools": before F32 switches on in a project, fix the templates and tools that emit the fault, then the existing text (v1 H5, "at zero debt"). Delta to v1 G3: generators first.
- **Touches:** F32; Backlog "Templates as tools"; retired-words verdict (v1).

**C5. Tooling for F32: Vale with the OpenSTE word list, jscpd for repeated sentences, pattern rules first**
- **Where:** `toolchain`; `outdisc` ("Mechanical is two tiers", "The word list"); `spec/config/voice-rules.json` (`$omitted`).
- **In v4:**
  - Vale (vale-cli, Go) holds a rule in a few lines of YAML, including part-of-speech rules such as the passive. `vale fix --apply` fixes in batch, and its JSON carries the fix for an editor. It reads Go comments only partly.
  - OpenSTE is an MIT word list for the same job as ASD-STE100, whose dictionary may not be passed on. A licensed copy found on the machine wins.
  - jscpd found 29.9% duplicated lines in the work tokens and none in the rationales.
  - Two tiers: pattern rules have no false positives and ship at once. Word-list and part-of-speech rules waited: a first run gave 726 findings, about 200 real.
  - The word "just" stayed off the list: it was wrong four times in five.
  - **Spiked and measured.**
- **Fit: adopt** as design input for the F32 monitor. Sharpens Q7 (install only from official sources) for the word list, and the retired-words verdict: a word with two meanings is measured before it goes on the block list.
- **Touches:** F32, Q7; v3 A6 (false-positive budget).

**C6. Say what is; a negative only for a refusal, a limit or a warning**
- **Where:** `g/voice` (rule 8); `prose` (3,679 antithesis constructions counted).
- **In v4:** Counted, ruled, and moved into the linter plan. **Unclear.**
- **Fit: adopt** as one more list item in F32.
- **Touches:** F32.

**C7. The person's words go into the record verbatim, and so does a diagnosis**
- **Where:** `g/driving-the-engine` (§2); `L0` (`UserPromptSubmit`, "Record the human turn in the log"); `cloud` (rule 6).
- **In v4:** The engine copied what the person said from the transcript into the log, word for word, because "the log holds every agent call and nothing the human said: the answers without the questions". Two cloud sessions summarised a diagnosis, and both cut the line that mattered. **Built.**
- **Fit: adopt.** Sharpens F8 ("record each decision the person makes"): the record quotes the person, taken mechanically from the transcript. Sharpens F21 and Q14: the person's messages are in the log.
- **Touches:** F8, F21, Q14.

**C8. Measure, then explain: when SE fails, run its diagnosis before reading its source**
- **Where:** `cloud` (rule 5); `AGENTS.md` ("Building and running").
- **In v4:** A session explained a failure from the source of an older build; the fix it asked for was already in the tree. A whole attempt was lost. An engine built the wrong way "comes up looking healthy" with half its parts dead; that cost an hour. `RUNME.sh --diagnose` compares the built programs with their source. **Built.**
- **Fit: adopt.** Sharpens Q5: the remedy of a critical finding (SE itself failed) is SE's diagnosis command. Sharpens F2 and F18: the diagnosis names the versions actually running.
- **Touches:** Q5, F2, F18; F10 (critical).

### D. Delegation and parallel work (C1 to C4, A4, "Later, and must slot in")

**D1. A helper hands back a tenth of what it read**
- **Where:** `params` (`helper_ratio` 10:1, `helper_floor_bytes` 6,000); `L0` (`SubagentStop`).
- **In v4:** "A helper that returns what it read has saved you nothing." A ratio, not a ceiling, so a small job is not punished; a floor for helpers that read nothing. **Built as a parameter; effect not measured.**
- **Fit: adopt** as a measure, not a block. Sharpens C2 and the person's v3 C2 verdict ("delegate when the work is its own context and only its result is needed"): F21 logs bytes read and returned per delegation; F22 reports the helpers above the ratio.
- **Touches:** C2; F21, F22.

**D2. More agents on one tree do not scale; a second tree does**
- **Where:** `box`; `params` (`parallel_agents`); `rat/workers-share-one-tree`.
- **In v4:** Sixteen agents on one tree for an afternoon. Claims never collided, but every shared thing failed for everyone: a half-done edit broke every agent's build three times; a whole-tree commit deleted two files; a hand-built commit silently reverted another agent's work, and two more agents then built on the revert; the shared binary went backwards. With ten agents the branch did not compile for an hour. Ruling: one of each role, "separate instances preferred to more agents on one tree". **Measured.**
- **Fit: adopt.** Evidence for C3 and A4. Sharpens "Later, and must slot in": when fleets come, each worker gets its own tree (a worktree or a box), never a shared one.
- **Touches:** C3, A4; chapter 1 "Later, and must slot in".

**D3. A timeout is never ambiguous: a command is safe to repeat, or says whether it applied**
- **Where:** `box` ("Four. One lane, and a timeout that is not a failure").
- **In v4:** Twice a call that reported a timeout had in fact landed. The agent retried, a constant was declared twice, and the build failed for everyone. "An agent that retries a timeout is doing the right thing and gets punished for it." **Measured; fix declined with the parallel setup.**
- **Fit: adopt.** Sharpens the gateway contract in the Modularity proposal and Q5: every command is idempotent, or its answer to a retry says whether the first call applied. It holds with one agent too.
- **Touches:** Modularity (SE gateway, "A contract"); Q5; F33.

**D4. Identity comes from the harness, never from the agent**
- **Where:** `rat/every-call-carries-an-identity`; `rat/an-actor-is-a-session`; `L0` (`SubagentStart`).
- **In v4:** Subagent reviewers held work under one name while the hook saw another, so every command was refused, `ls` included, and one closed a token it had not read. An unknown identity is recorded, not refused, so a harness that names agents differently still works. **Failed, then built.**
- **Fit: adopt** for the hook adapter: findings, refusals and log lines key on the harness's session and agent ids; an unknown id is logged, not refused.
- **Touches:** Modularity (hook adapter); F21, Q14; DEP4.

**D5. A question only the person can settle skips the chain**
- **Where:** `L1` ("The assignment graph").
- **In v4:** Otherwise "an answer only the human can give is relayed through N walkers, each spending tokens to conclude it cannot answer". **Ruled.**
- **Fit: adopt** as a detail of the escalation ladder (v2 B3 verdict): failures climb one step at a time; a preference or a business decision goes straight to the SE agent, and from it to the person.
- **Touches:** escalation ladder; C1.

### E. Records, decisions and the register

**E1. A decision records what it cost and when to revisit it (delta to v1 E2 and v3 E1)**
- **Where:** `spec/rationale/*.md` (42 notes: decided, why, costs, revisit when); `spec/schemas/rationale.schema.yaml`; `proc/funnel` (`ready_when` required).
- **In v4:** Each note says what was given up and the conditions that would make it wrong, for example "a harness lets an agent set its own identity field". The parked-idea store requires "ready when" as a condition, never a date: "Every store of ideas turns into a graveyard … what saves it is that each item says what would make it worth reading again." **The form held:** v5 kept it as "what would make it wrong", and its funnel was used and closed many times. No evidence that a condition was ever checked by anything.
- **Fit: adapt.** Two fields on DEC entries in the RAID register: "costs" and "revisit when". The overhaul (F25) reads the revisit conditions. This may also explain v3 E1, which the person did not understand: "revisit when" is that trigger, written as a condition on the decision.
- **Touches:** RAID register (DEC1 and later decisions); F25; Backlog (v1 E2 "ready when").

**E2. The register admits only what depends on the outside world; an unknown is work**
- **Where:** `outdisc` ("The register").
- **In v4:** "Agents filed every unknown as a risk" (v3 ended with 482 entries). Ruled: a risk names something outside our control; an assumption we can check is a probe; an issue we can fix is work; a decision belongs only when its effects reach beyond its own scope. **Ruled.**
- **Fit: adopt** as the example table under the Methods card "RAID register", which already says "what touches the outside world". A3, A5 and A6 are probes, so each also needs a piece of work.
- **Touches:** Methods "RAID register"; A3, A5, A6.

**E3. Each claim says how it is known: measured, read at a place, or inferred**
- **Where:** `outdisc` ("What needs a source"); `core` ("A cloud box reaches that host … an inference from the network allowlist and never a measurement"); `L0` ("Three claims in this session's research were already wrong by the time they were read").
- **In v4:** One word per claim in findings, reports and verdicts. The inferred claim about the cloud network was wrong, and the record contradicted it. **Ruled; used in prose.**
- **Fit: adapt.** Sharpens our "Guess:" lines and the numbers marked * (I2): generalise the mark to reports, retros and research outputs, one word each.
- **Touches:** I2; F22; Methods (gate preparation).

**E4. A closed item says how: done, became (with its successors), or dropped (with a reason)**
- **Where:** `L1` ("Dispositions"); `proc/*` (`dispositions`).
- **In v4:** v3 lost 25 tokens that closed without saying what became of them; they "were found by accident". **Built.**
- **Fit: adopt** for Backlog items and work steps. Sharpens F7 ("say the work is done when nothing is open").
- **Touches:** F7; Backlog page.

**E5. A field stays only while something reads it**
- **Where:** `rat/a-field-is-read-or-gone`; `rat/a-note-is-written-for-its-readers`.
- **In v4:** The token had 28 fields; 11 served a reviewer who was gone, and others repeated each other. A new field lands with the code that reads it. A flag that is off is not written, because "a reader who skips lines skips the true one". **Built.**
- **Fit: adopt.** Sharpens Backlog "Templates as tools" and Lean output for templates: each field names its reader. Delta to v1 C3 (each section says why).
- **Touches:** Backlog "Templates as tools"; Lean output; Methods "Requirement record".

**E6. What belongs to one machine stays off git: who is working now, times and names**
- **Where:** `rat/the-hold-is-engine-state`; `rat/the-token-carries-no-time`; `g/behaviour` (rule 13).
- **In v4:** A holder's name written into the note outlived its session and put "a dead hand on live work". A time on a shared record says when somebody was at their desk. **Built.**
- **Fit: adopt** as a detail of F5 and Q8: the repository holds what travels; liveness and dated logs stay on the machine. Open: F22 then reads only the logs of the machine it runs on.
- **Touches:** F5, F21, F22, Q8, Q14.

### F. Templates, generated files and working without an agent

**F1. A generated file follows its source on every change, says it is generated, and a write to it is refused**
- **Where:** `rat/one-source-projected-everywhere`; `L0` ("The one hard refusal"); `AGENTS.md`.
- **In v4:** v3 placed files during install, so they were right just after an install and drifted after. v4 made generation one mechanism, driven by data, re-run when a source changes. The one write v4 refused outright was a write to a generated file, and the refusal names the source. "The same rules written out three times agree for about a month." **Built.**
- **Fit: adopt.** Sharpens Modularity step 5 ("SE builds the local plugin"): rebuild on any change of a package's files, not only at install, and refuse edits to the generated plugin, naming the source.
- **Touches:** Modularity (plugin, step 5); Backlog "Templates as tools".

**F2. A file SE writes is read back before it lands**
- **Where:** `rat/the-record-refuses-what-it-cannot-read-back`; `rat/a-chapter-opened-twice-is-a-departure`.
- **In v4:** Three losses on save, found only when a reader missed the text: a second line of a criterion, the rest of a block after a heading inside it, and a whole chapter buried by a second one with the same heading. The fix renders, parses back with the same reader, and refuses a mismatch. **Built.**
- **Fit: adopt** as one line in Backlog "Templates as tools": SE renders the file, reads it back, and refuses when the two differ.
- **Touches:** Backlog "Templates as tools"; F33.

**F3. Allowed values are short notes, and the check and the suggestion read the same list**
- **Where:** `xcut` §4d ("Note schemas").
- **In v4:** Templates are generated from the schema; each field carries the description the author sees; each allowed value is a note that says what it means, and that note is also its guidance. "Suggesting from usage propagates a typo forever." **Ruled, partly built.**
- **Fit: adapt.** Sharpens Backlog "Templates as tools" ("The schema and the check come from one source"): RAID types, requirement kinds and phases each get one short note.
- **Touches:** Backlog "Templates as tools"; RAID scales; Methods "Requirement record".

**F4. Traces: one graph, typed edges, a hash per field**
- **Where:** `xcut` §4c, §4e; `26c4e7be4:docs/field-report-2026-08-29-render-and-invalidation.md`.
- **In v4:** Each edge type declares three facts: authored or derived, hashed or not, propagates or not. Every view is a filter over one graph by edge type. A node has two hashes, its own and one that folds in what it depends on, so a neighbour's cosmetic edit does not spread. A hash per field means adding a tag does not make a design suspect. The field report found v3 invalidating everything on every request. **Ruled; the report's fixes were listed, not measured.**
- **Fit: adopt** as design input for Part II. Sharpens Backlog "Filterable traces", F31, and the change cone (v1 idea 4, "keeping the ripple small").
- **Touches:** Backlog "Filterable traces"; F31; v1 B3, B4.

**F5. The "Without an agent" test runs with no model, and a command without a human path fails loudly**
- **Where:** `xcut` §1, §2.
- **In v4:** "v3 held the principle by intention and it decayed … the agent path can always ship without the human path, and nothing fails when it does." **Ruled.**
- **Fit: adopt.** Sharpens the value proposition Without an agent: its measure is a story walked end to end by a person with the CLI and the forms, with no model. Our gateway already makes the CLI from the same definition as the MCP tool, so the check is cheap. Fits v2 A7 (executable stories).
- **Touches:** value proposition Without an agent; Modularity (SE gateway); stories.

**F6. An MCP tool only where a native tool cannot carry the argument**
- **Where:** `L0` (governing rule 6, "Why this layer exists").
- **In v4:** Natives came back because v3's 41 replacement tools cost about 29,300 tokens a turn. What stayed in MCP needed an argument a native tool has no field for. **Built.**
- **Fit: adopt** as the rule for which gateway commands become MCP tools. The rest are CLI commands run through the native shell and seen by the hook.
- **Touches:** Modularity (SE gateway, deferred loading); Speed.

### G. Harness and host (IF1, DEP1, DEP4, Q13, Modularity)

**G1. Guardrails rest only on what both harnesses offer**
- **Where:** `L0` (governing rule 8, "Part 2 — the optionals").
- **In v4:** Events only one harness fires are optimisations, never load-bearing. Three of nineteen optional events were adopted. **Ruled.**
- **Fit: adopt** as one line in DEP4 and Q13. Delta to v3 D2 (tiers per mechanism).
- **Touches:** DEP4, Q13, IF1.

**G2. Copilot support decays when nobody drives it**
- **Where:** `hooks` (the Copilot column, all "not measured"); `l0mod` (order item 9, "copilot leaves the tree").
- **In v4:** No Copilot hook was ever registered, so nothing was measured, and Copilot was then dropped by ruling: "this tree targets Claude". **Failed.**
- **Fit: adopt** as evidence for DEP1 and DEP4, and as a detail of IF1's verification: the demonstration in both harnesses runs at every release (F15), not once. Consider a higher probability for DEP4.
- **Touches:** IF1, DEP1, DEP4; F15.

**G3. The host does not rely on sessions ending cleanly**
- **Where:** `L0` (`SessionStart` "Reap zombie sessions"; `SessionEnd`).
- **In v4:** "Most sessions do not end cleanly." Session end is a best-effort shortcut; the guarantee is reaping dead sessions at each start, with a heartbeat. **Built.**
- **Fit: adopt.** Sharpens the Modularity host ("stops when the last client is gone"): count clients by heartbeat and reap dead ones.
- **Touches:** Modularity (host, diagram 5).

**G4. A contract call has a deadline, and a provider that hangs counts as crashed**
- **Where:** `core` ("Red team": "A registry is a new failure mode"; rules 3 and 4; "Deployment is not architecture").
- **In v4:** v4's own red team: "A satellite that registers a capability and then wedges is worse than a process that is plainly absent. Every capability now needs a version, a deadline and a health rule." Also: bulk data never crosses the bus; a missing provider degrades the call. **The red team won; the core was deferred.**
- **Fit: adopt** as details of the Modularity proposal:
  - every bus request has a deadline; a provider that misses it gets the same critical finding as "A crashing component";
  - large data travels as a file path, never in a message;
  - "a package never names another one" is held by a check in SE's own suite.
  - Open: what Resolve does when a needed contract has no provider.
- **Touches:** Modularity ("A contract", "A crashing component", step 3 Resolve).

**G5. A session cannot prove the plugin it just installed; a fresh start without a model turn can**
- **Where:** `l0mod` ("Changing the engine under yourself").
- **In v4:** A plugin loads once per process, so the installing session never sees it. The planned probe started the harness with `claude --init-only`, which spends no model call, and checked a line the plugin stamped. "Nothing is removed until that script is green." Deleting `.claude/settings.local.json` took effect at once, mid-turn. **Unverified even in v4** (whether the plugin's start event fires on that path).
- **Fit: adapt.** A detail of the verification of F2, F3 and v2's adopted canary (F4): after an update, a fresh harness start proves SE loads. Check that the flag exists first.
- **Touches:** F2, F3; Modularity (step 5 Install); v2 F4 verdict.

### H. Smaller details, one line each

- **H1. Read transcripts in slices, one reader per slice.** The log says what happened, the transcript says why; the same failure found in several slices is a property, not an anecdote. `g/methods/retro` §5. Adopt as a detail of F21 and F22, which read only times and commands today.
- **H2. Record why a dropped improvement was dropped, and judge a guidance change by the failure rate on both sides of its commit.** `g/methods/retro` §4. Adopt as a delta to v1 E4 (F22).
- **H3. Rank a fix by how little it asks of anyone: a check, a refusal, a gate, a prefill, and a sentence last.** `g/methods/retro` §8. Adopt as a delta to v3 A1 (F23).
- **H4. A retro reports themes with counts, and says what it could not do.** `g/methods/retro` §11. Adopt as a delta to v3 A4 (F22).
- **H5. Two kinds of stop: now, or finish what is in hand and take nothing new.** `params` (`finish_up`). Adopt as a variation of UC2 ("stop without finishing").
- **H6. Answer the person in the chat; the record holds a copy.** A cloud session answered only into the record, which the person never read. `cloud` §9. Adopt as a detail of F8 and F19.
- **H7. Reading and reporting are never refused.** If every action needs a rule to allow it, a broken rule leaves the agent unable even to say so. `rat/the-floor-is-look-and-shout`; `L0` ("The floor"). Adopt as a detail of F28 and F29: no refusal covers reading or reporting.
- **H8. Discovery skips on doubt and says so; a check never passes on doubt; ambiguity is reported.** `xcut` §3. Adopt for Modularity step 1 Find (an unreadable remote is skipped with a note) and F10.
- **H9. A harness-facts table tells "silent" from "not measured".** An unmeasured cell drawn as silence argued for removing an event nobody had watched. `hooks`. Adopt as a detail of v3 D1 (harness limits as data).
- **H10. A research report says what it checked and what not, which hypotheses failed, the one measurement that would settle it, and what it does not establish.** `26c4e7be4:docs/field-report-2026-08-29-render-and-invalidation.md`; `claims-relay-trial.md` (probes cheapest first, stop at the first failure, "already measured, do not repeat"). Adapt as the output shape of the researcher worker in C1.
- **H11. A refusal that is found again and again means its reason was not findable.** `rat/a-hook-is-taken-only-when-level-0-owns-the-decision` ("revisit when a refused event is proposed a second time"). Adopt as one line in F25: an idea rejected twice gets its reason written where it is met.

**Already ours** (v4 confirms; one line each):
- Correct what is unambiguous, refuse what the agent must decide (`L0` rule 5): F33.
- "Every entry … what breaks if we do not do it. An entry that cannot fill the fourth column is not admitted"; it cut the optional events from twelve to three (`L0`): our requirement "Why" field.
- Make context rebuildable from the record rather than preserved across compaction (`L0` `PreCompact`): F5, F6.
- One worker per role at a time (`params` `parallel_agents`): C3.
- A refusal names what is open and the call that takes it (`rat/a-refusal-is-a-menu`): Q5.
- A claim about behaviour lives next to the behaviour; v3's prose described mechanisms that did not exist (`xcut` §8): Methods "One point of truth", "No forward assertions".
- A bug found while working is fixed at once when it is small (`g/backlog` rule 5): v3 C5.
- A number something else answers is never written down (`g/voice` rule 13): v1 H1.

---

## Rejected, and why

- **The write door and the other refusals of native tools** (`rat/a-write-names-its-token`, `rat/a-todo-is-a-sub-token`, `g/driving-the-engine` rules 6 to 12): every write named a token through `se_apply`; Write, Edit, Bash, Grep and the harness's to-do list were refused. This is the v3 cage again in smaller pieces. v4 itself recorded that "a shell command that only reads is refused beside the ones that write", and v5's clean-room test found that "a guard that blocks honest work costs more than the cheat it stops".
- **Claim, then stop: a stop hook that refuses a stop without a stated reason** (`g/driving-the-engine` rules 3 to 5; `L0` `Stop`): it took many fix commits on 6 September alone ("stop and pull disagree", the stop tests rewritten). The v5 benchmark found that telling the agent when to stop helps (C3); making stopping harder works against it. Story 2 says "stop whenever you like".
- **"Say how many rules you read" at the end of the first turn** (`first`): a lighter reading proof. The person rejected the attest ritual (v1) and the recital (v3); F2's greeting suffices.
- **Refusing a re-read of an unchanged file, and clamping read sizes in the hook** (`L0` `PreToolUse`): a new guard with no measurement behind it, and it gives wrong answers after a compaction unless every reset is caught. The harness already handles reads.
- **Work tokens, claims across boxes, buckets per branch, and the staffing gate** (`L1`; `box` "Five"; `rat/a-cloud-box-writes-refs-heads-and-nothing-else`): built for parallel fleets on many machines. We run one worker (C3). The claims ref could not even be pushed from a cloud box, and the staffing gate made a session spawn eleven reviewers to buy the right to write a file.
- **Levels 0 to 3 with forbidden words per level, and factories that emit drawn state machines** (`L0`, `L2`, `L3`): the same engine-walked machines that v3's measurements rejected. Kept from them: the SIPOC rulings (top idea 2).
- **"God mode" and "unbind" by pressing a button five times** (`params` `unbind`): a global off switch. Our F11 switches off one named rule, visibly and on record (F12, Q9).
- **Rejection kept apart from failure** (`L0` `PostToolUseFailure`): the person rejected v2 D1; warning, error and critical cover it.
- **"A compression lists what it cut"** (`g/voice` rule 14): the person rejected v2 D3.
- **Reader presets** (`outdisc` "Audience presets"): rejected for v1 ("not missed").
- **A worktree per agent on one box** (`box` "The proposal"): v4 declined it itself once it ran one agent per role. For later fleets see D2.
- **A core with a run-time registry, and splitting the index out** (`core`): v4's own red team showed neither prevented any measured failure. Our Modularity proposal already has the star shape; what is worth taking is in G4.

## The person's verdicts (6 Dec)

- **1 Judge a landing against a baseline:** rejected. A landing is green relative to its rules: if the rule is no errors, no errors; if no warnings, no warnings. Landing with errors means switching guardrails off (F11).
- **2 Each process step is a SIPOC row with its checklist:** adopt, everywhere: every step with inputs and outputs is modelled as SIPOC, including the steps of the concept book.
- **3 Review in two passes, at most five findings:** rejected. Agents tend to always find something; we handle that by not repeating review rounds.
- **4 Guidance bound to steps from both sides, sent once, recorded:** adopt, with a limit: "send once" holds only where SE can inject the guidance, since weak models may not read it otherwise. The record resets on compaction or a clear.
- **5 Tools missing at start:** SE already does this better. Needed: a boot sequence that degrades properly on errors.
- **A1 Timing out of the suite:** adapt. Tests that are slow or costly (timing, end to end, possibly with an agent) run only in the full battery at release; a failure there triggers an overhaul. Tests never read the wall clock: time comes through a timing I/O component on the bus (later). Settled: C6 holds for every test run during work; a test that cannot meet it (end to end, timed, or with a model) is marked suite-only. The release suite runs every suite-only test plus every test without a passing result for its current inputs (F15); a failed suite-only test starts an overhaul.
- **C2 Ask by the cost of undoing:** adopt. An architectural decision is one that is hard to undo or touches many systems; a big change can still be trivial.
- **C3 Stop rules:** adopt as disagree and commit: a concern becomes a note and work goes on; before a push, no local note may stay open; each is followed up, for example in the field report. Details later.
- **E3 Each claim says how it is known:** collect for now; it needs a claims system, and we must not add systems carelessly.
- **The stop hook that refuses stops without a reason:** rejected for now; not needed in practice.
- Other ideas in this file: no verdict given.
