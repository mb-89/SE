**Gate 6 (Design): first-pass review by an outside reviewer** (8 Dec 2026)

Read: `ch6/method6.md`, `ch6/chapter6.md`, `ch6/sources.md`, `ch6/contracts.py`, `ch6/designs.py`, `ch6/iface.py`, `ch6/check62.py`, `ch6/pages.py`, `ch6/export6.py`, `ch6/evidence/*.py` and `*.out.txt`, `ch5/5.4-records.md`, `ch5/allocation.json`, `ch5/measure.json`, `ch4/functions.json`, `ch4/ch3.json`, `ch4/context-ch1-3.md`, `gate-reviews/gate5-first-pass.md`, `gate-reviews/gate5-answers.md`. I reran all tools on a copy (`/tmp/review6`). `contracts.py`, `designs.py`, `pages.py` and `export6.py` give the same files. `iface.py list` gives the same `iface-list.json`. `iface.py check` gives 32 contracts, 63/63, 0 errors. `check62.py` gives 0 errors and 1 named gap (F20). `trace.py` gives 0 gaps. Four evidence sketches give the same output as their `.out.txt`, with two exceptions (see round 2). Online checks are dated in round 3.

## 1 Form

- Passes. `chapter6.md` (113 lines) is generated from the data, and the design pages are generated from the same data. A newcomer can follow 6.1 and 6.2.
- Each design page lists the contracts the element uses by name only. The implementer of E4 (11 used contracts) must open `index.html` for their text. The goal "one design, the contracts it uses and the tests" asks for them on the page.
- The decisions of 6.1 are in two places: in the contract notes and in `chapter6.md`. This is a generated copy, so it is acceptable.
- Some cover texts are not design statements: E1 Q2 "budget split above", E6 Q1 "budgets above", E7 Q2 "2 min share", E6 F8 "records each finding".

## 2 Verify

Open points of Gate 5 (the person passed 1 and 2; 3 to 18 were carried):

| Gate 5 point | State after chapter 6 |
|---|---|
| 3 A8 `--no-verify` | Open. C18 says the pre-push hook refuses it. Git bypasses the pre-push hook with `--no-verify` (finding 2) |
| 4 Unspiked doubts | Open. Sandbox setting syntax and Copilot hook payloads not tried (author point 5) |
| 5 contextgit | Open. C30 still names contextgit frontmatter. Its DEC6 tripwire ("cannot report what traces to nothing") is already true (finding 12) |
| 6 F20 | Open as a named gap. `trace.py` still counts by ID match and was not fixed |
| 7 Records | Partly closed: lefthook, cocogitto, MADR 4.0, AGENTS.md chosen. K2.5 Copier (DEC3) is in no design |
| 8 Stores | Closed in data: each store has one contract and one owner. But C02 has two writers in fact (E2 work branch, E8 default branch and tags) |
| 9 Allocation gaps | Partly closed, as the author says. Q15 is not on E1, E7 or E8 |
| 10 Q7 allowlist | Open. Vale packages (`styles/`) and skill-creator have no source in C22 |
| 11 Tool count | Open. About 10 outside tools remain (APM, Vale, contextgit, lefthook, cocogitto, just, testmon, Jest, ccusage, Go) |
| 13 Nesting | Partly closed: E5 refuses below depth 3 |
| 14 Hook dialects | Closed: C29 has one adapter per dialect |
| 17 HTML forms | Open (ch3 gap) |

The Gate 5 answers also carry design decisions. Two are not in any design: the tool caches outside the repository (an allowed path or a place in the repository), and the Go-through-uv install route.

| Passes when | Verdict | Evidence |
|---|---|---|
| every step has its inputs and its outputs | pass | 6.1: `iface-list.json` to `contracts.json`; 6.2: pages to `designs.json`, `pages/`, `evidence/` |
| each crossing flow and each store has one contract and one owner; both sides agree (tool) | partial | One contract per flow: yes (rerun). "Both sides agree" is not checked for stores, for contract users, or for versions. A cross-check finds 3 contracts where the contract users and the design `uses` differ: C01 (lists E8, which does not use it; E9 uses it, not listed), C02 (lists E6; E5 uses it, not listed), C15 (E2 uses it, not listed). No contract has a version field (finding 4) |
| each element has a design: owns, constraints, does not do | pass | 9 designs, each with the three parts. `check62.py` checks only `owns`; the other two are present in the data |
| each element with an expensive decision has principle, behaviour, alternatives, evidence | partial | 5 full designs, each with a sketch. E9's sketch needs a transcript that is not in the repository and fails without it. E6's timing line (0.018 s) is in the `.out.txt` but the sketch does not print it. "Iteration 1" results cannot be rerun in E2, E4, E6. E8's sketch is a state walk whose fakes encode the result (finding 7) |
| each allocated requirement is in a design; budgets add up (tools) | partial | 0 errors, Q2 and Q11 add up. The tool checks that a cover string exists, not that it meets the requirement. Q6 is covered by a text that contradicts it (finding 5). F11, F22, F29 are covered in part (finding 13). The Q1 ratio has no owner (finding 11) |
| `tools/trace.py` shows no gaps | pass, weak | 0 gaps. The tool reads ch3 and ch4 only; it does not see chapter 6 |

Step models: 6.1 steps 1, 2, 4 and 5 are followed. Step 3 (usage first, then what crosses with type, units and limits) is followed for usage; limits are mostly missing (finding 4). 6.2 steps 1 to 5 are followed. The depth rule is applied, but it looks only at cost of change, not at doubt about feasibility (finding 14).

## 3 Validate

Is this the right design, against the vision and prior art? Mostly yes. The split into 32 contracts and 9 designs is clear. The full designs are on the right elements: state (E2), registry (E4), guard (E6), landing (E8), miner (E9). The sketches found real faults in iteration 1 (E8 check-then-merge, E2 order, E6 `ls;`). That is the purpose of a cheap medium.

Facts checked online on 8 Dec 2026:
- Claude Code sandbox: macOS, Linux and WSL2; native Windows is not supported; extra write paths go in `sandbox.filesystem.allowWrite`. So on native Windows (a Q12 target) the E6 hook is the only guard. This makes finding 1 high.
- `git push --no-verify`: the git docs say the pre-push hook "is bypassed completely". C18's error line cannot work as written.
- Claude Code `InstructionsLoaded` hook: exists (added in 2.1.64, documented March 2026). It fires for CLAUDE.md and `.claude/rules/*.md`.
- VS Code: the chat customization Diagnostics view and the Agent Debug Log are UI views. The log is not kept across sessions, and the debug views are experimental. I found no program interface. So E3's load ledger for Copilot falls back to C15 (what the step asked for), not what was loaded. F9 is weak on Copilot.
- contextgit: 1.2.0 of 5 Dec 2025 is still the latest. No orphan report is documented.

Prior art: what design descriptions and interface specifications hold, and what this chapter misses.

| Practice | What it holds | In chapter 6? |
|---|---|---|
| Interface control documents (Wikipedia; NASA SE Handbook appendix L) | Identification, data types, units, limits, tolerances, protocols, timing and rates, responsibilities of each side, approval and change history | Partly. Owner, users, usage, errors: yes. Limits, rates, timing, version and change history: mostly no |
| Interface versioning (Google AIP-180) | Rules for what breaks a client (rename, type change, format change, default change), and what needs a new major version | No. No contract has a version or a compatibility rule. The persistent formats (trailers, `se.toml`, `findings.json`, op log, registry manifest, process model) are the decisions most expensive to change |
| Consumer-driven contracts (Pact) | The contract comes from the consumer's tests as request and response examples; the provider verifies them | Partly: each contract has usage examples. The method sends them to chapter 7 as tests. Good |
| Crosscutting concepts (arc42 section 8; Google design docs "cross-cutting concerns") | One place for logging format, error format, security, data model, so that each element does not repeat them | No step. The error format (cause and remedy), the log line, the time format and the severity names repeat in contracts and disagree (finding 9). No threat model for the guard, the hook input or the supply chain |
| Design FMEA (AIAG-VDA, 7 steps) | Structure, function, failure analysis per element and interface, with cause, effect and action | Partly: errors and refusals per contract, behaviour per full design. No failure analysis of concurrency (background runners, hooks and checkpoint at the same time) |
| Pahl & Beitz embodiment, design for X | Checks for safety, production, assembly, maintenance, recycling | Not in the step model. For SE: removal (F17) and upgrade (Q6) are the "recycling" and "maintenance" checks; both are thin |

What is missing, wrong or out of scope:
- Missing: a version and a compatibility rule per contract, and a migration path for project data (Q6).
- Missing: a crosscutting section (error format, severity names, log line, security of the guard).
- Missing: the sandbox settings (the first line of defence) are not designed anywhere.
- Wrong: C18 `--no-verify`; Q6 cover; C32 against F16 (finding 9).
- Out of scope: none.

Assumptions to log: the VS Code diagnostics stay without a program interface (F9 on Copilot); Claude Code native Windows stays without a sandbox; APM 0.39 format stays stable (DEC2).

## 4 Goals and traces

| Goal or value proposition | Met by | Verdict |
|---|---|---|
| Ch6 goal: the implementer works on one side of an interface | Pages per element with offered contracts; C02 owned paths | partial: used contracts only by name; three contracts disagree with the designs (C01, C02, C15) |
| Ch6 goal: each interface from the user's side | Every contract has usage examples first | met in form; the order (usage before inside) cannot be checked from the files |
| Ch6 goal: hard design work done here | 5 sketches | partial: the hardest parts are not in the sketches: sandbox settings (E6), rework and history rewrite (E2), concurrent landings (E8), migration (E1, Q6) |
| Ch6 goal: just enough | Depth per element with reason | met; E3 and E7 thin is arguable (finding 14) |
| Guidance | E3 C15 step context, C08 corrections (same correction twice is reported) | met in structure; F9 weak on Copilot |
| Guardrails | E6 C29, E8 C18, C32 | at risk: hook guard fails open (finding 1); `--no-verify` refused by nobody (finding 2); C32 lets a warning through (finding 9) |
| Tools | E4 registry (C28), E9 miner (C31) | met; E9 evidence not reproducible |
| Lean output | E6 C30 through contextgit (F31) | at risk: the trace tool cannot find orphans (finding 12) |
| Speed | Q1 per-use parts in E2, E6 constraints; Q2, Q11 add up | partial: the Q1 ratio and both benchmarks have no owner (finding 11) |
| Modularity | E4 registry, Q17 | partial: the registry declares steps and tools only; a component that adds a skill, rule, check or hook writes into E3 or E6 owned folders (finding 10). E9 sends proposals to SE's own repository; private tools do not stay private (finding 8) |
| Without an agent | E4 F34 (C28 CLI, `se mcp`) | partial: HTML forms half has no requirement (Gate 5 point 17) |
| Story 4 foreign project (Q3) | C13 mode; E6 refuses every write in foreign mode | met in design; depends on finding 1 where no sandbox exists |
| Story 6 remove (F17) | E1 C21 uninstall | partial: what "SE alone installed" is, and where it is recorded, is not designed |

## 5 Red team

- **The hook guard fails open.** The E6 principle collects write targets from a list of known writers. A program not on the list is allowed and not logged as unguarded. I ran the iteration 2 sketch on more commands. Allowed: `cd /etc && echo x > hosts`, `tar -xf a.tar -C /etc`, `dd of=/etc/x`, `cp -t /etc a`, `unzip a.zip -d /etc`, `rsync a /etc/`, `echo x >| /etc/x`, `truncate -s0 /etc/x`, `ln -s /etc e; echo x > e/hosts`, `find / -delete`, `git push --no-verify`. Refused in error: `cp /tmp/a .` and `mkdir -p .` (the repository root is "outside"), `ls 2>/dev/stderr`. The "17 of 17" set was written by the same author as the guard. On native Windows (Claude Code without sandbox) this guard is the only one, and Copilot on Windows runs PowerShell, which the design does not parse.
- **Nobody refuses `--no-verify`.** C18 gives it to the pre-push hook, which `--no-verify` skips. E6's sketch allows it. This is half of the Gate 5 kill criterion.
- **State from trailers cannot show rework.** E2's state is the set of steps with a trailer. A change that starts again at 6.1 (the 6.1 skip rule) leaves 6.2 "done". A squash merge or a rebase by the person removes trailers. A new SE version that renames a step breaks the history. The sketch does not run the empty-repository case (`state(d) if False`), and it does not show that a repeatable step stays repeatable.
- **Two sources for the step graph.** E2's process model (`process/`) and E4's registry (`needs`, `inputs`) both hold step order and inputs. They can drift.
- **Machine-local files in the repository.** `.se/results/`, `.se/load-ledger`, `.se/op.log`, `.se/step.log`, `.se/findings.json` are owned paths inside the project. No design says which are committed and which are ignored. Background writers (Vale, test runner, hooks) can write while E2 runs a checkpoint commit. C06 puts the op log "in the installation's data folder"; E9 owns `.se/op.log` in the project; C01 says the installation is read-only for all but E1.
- **SE claims files a project may already own.** E3 owns `AGENTS.md` and `docs/decisions/`; E4 owns `justfile`; E8 owns `lefthook.yml` and `cog.toml`. A project can already have these, or use husky or pre-commit. "No other element changes them" says nothing about the person's own files.
- **E8 landing under concurrency.** The sketch has no second landing between check and push, no rejected push, no moved remote. "Fast-forward main" is local; the remote can differ. The 4 of 5 min is printed, not measured.
- **E9 evidence.** The claimed result ("snapshot, snapshot, copy, 4 times: a real tool proposal") is not in the output. The output shows `db_list -> db_list -> Bash:S=<path>`, which is the shell assignment noise that the design says to drop. The sketch does not drop it. The input transcript is not kept.
- **Contract formats leak outside tools.** C30's standard is contextgit frontmatter, written into project files. A move to OpenFastTrace (the DEC6 fallback) changes every project file. This is against the Gate 5 rule "each outside dependency small and behind one interface".
- Kill criterion: on a platform without an OS sandbox (Claude Code on native Windows), the E6 hook design cannot refuse a write outside the repository by a plain shell command (`cd /etc && ...`) or a `git push --no-verify`, even after a fix within the hook model. Then Q3 and Q16 are not met there, and the Windows target needs WSL2 or a sandbox as a precondition.

## 6 Steelman the opposite

The opposite choice: skip the separate design pass for a software target, and design only the persistent formats. All nine elements live in one Go binary. Several of the 32 contracts are in-process calls (C13 `mode()`, C15 `step_context()`, C16, C17, C19 `tests_for()`) or internal stores (C11). Writing them as interface control documents with owners, users and refusals costs much and adds little; a Go interface and its test do the same. The sources say it too: with an expressive target language, code is as cheap a medium as pseudocode, and the Python sketches are spikes in all but name, which the method excludes ("Not here: spikes"). Each sketch is thrown away, and chapter 8 writes the Go code again. The decisions that are truly expensive to change after the build are the formats that projects carry in their history: commit trailers, `se.toml`, `findings.json`, the op log, the registry manifest, the process model, and the outside dialects (hook payloads, sandbox settings, APM). Those have no schema and no version in this chapter. A design pass of one page per format, with a schema, a version and a migration rule, plus a walking skeleton of E2, E6 and E8 in Go with contract tests, would give stronger evidence (real timing, real git, real hooks in both harnesses) for less effort, and would close Q6.

The steelman does not overturn the chapter. For a field other than software, the separate cheap medium is right, and the method is meant for any field. The contracts also fixed real faults in the 5.5 data (eight corrections). But it argues for two changes: put the persistent formats and their versions first in 6.1, and allow the target language as the cheap medium for software when the sketch is kept as the first test.

## Findings

| # | Finding | Impact | Difficulty | Blocking |
|---|---|---|---|---|
| 1 | E6 hook guard fails open: unknown programs are allowed and not logged; `cd`, `-C`, `-t`, `-d`, `of=`, `>|`, symlinks, `--no-verify` pass; repository root and `/dev/stderr` refused in error; no PowerShell. The 17/17 set is the author's own (`ch6/evidence/e6_guard.py`, `designs.py` E6 principle). On native Windows it is the only guard. Fix: unknown programs count as unguarded, track `cd`, add the missing forms, test a set the designer did not write | H | L | yes |
| 2 | C18 errors: "Push with --no-verify -> refused by the pre-push hook" is not possible (git bypasses the hook); no element refuses it; E6 sketch allows it. Give it to C29 (E6) | M | L | no |
| 3 | First line of defence not designed: no sandbox settings (allowed paths, tool caches from the Gate 5 answers, Windows fallback) in E1 or E6; C29 names the sandbox without a version; no evidence | M | M | no |
| 4 | Contracts have no version and no compatibility rule; limits, rates and timing mostly missing; persistent formats (trailers, `se.toml`, `findings.json`, op log, registry, process model) have no schema. `iface.py check` claims "both ends ... same contract and version" but checks no version | M | M | no |
| 5 | Q6 cover in E1 ("keeps each project on its pinned SE version until the person upgrades it") contradicts Q6 ("bring every SE project to that version without manual migration"); no migration design; K2.5 Copier (DEC3) in no design | M | M | no |
| 6 | "Both sides agree" is not checked for stores or users: C01, C02, C15 users differ from the design `uses`; C02 has two writers in fact (E2, E8) | M | L | no |
| 7 | Design evidence not fully reproducible or not probative: E9 needs a transcript not kept and its stated result is not in its output (the output shows the noise the design says to drop); E6 timing line not printed by the sketch; iteration 1 not rerunnable (E2, E4, E6); E8 fakes encode the result and omit concurrent landings and rejected pushes; E2 empty-repository case disabled | M | L | no |
| 8 | E9 / C31 sends accepted proposals as issues to SE's own repository: against Q8 (project content only to the agent and the project repository) and the Modularity need "private tools stay private"; F24 says SE builds the tool, the design waits for a release | M | L | no |
| 9 | Severity names disagree: contracts use refuse and warn (C04, C05), requirements use info, warning, error, critical (F10, F16, F26); C32 blocks a release only on a refuse finding, E8 and F16 on an open warning | M | L | no |
| 10 | Modularity (Q17): the registry declares only steps and tools; a component that adds a skill, rule, check or hook must write into E3 or E6 owned folders; the step graph is held twice (E2 `process/`, E4 registry) | M | M | no |
| 11 | Q1 ratio (80 % of a plain agent) and both benchmarks of the Gate 5 answers have no owner element and no contract; C12 note says E7 times against the reference task, E7's design does not | M | L | no |
| 12 | F31 rests on contextgit, whose DEC6 tripwire is already true (no orphan report; 1.2.0 of 5 Dec 2025 still latest); C30 makes its frontmatter the format in project files, against the Gate 5 rule "each outside dependency behind one interface" | M | L | no |
| 13 | Covers are present but partial: F11 (only rules, not guidance, tools, all guardrails, session scope), F22 (branch cleanup, RAID conditions run), F29 bullet 3 (contract tests shield users) and "in doubt, not affected" against C19's "run all its tests", F8 template gap finding; `check62.py` checks only that a string exists | M | L | no |
| 14 | Depth rule looks only at cost of change, not at doubt: E3 is thin but F9 on Copilot has no readable load source (VS Code diagnostics are UI only); E7 is thin but F29's contract rule is own logic | L | L | no |
| 15 | E2 state cannot show rework (a redone 6.1 leaves 6.2 done) or survive squash, rebase or a renamed step; a repeatable step is not shown to stay repeatable | M | M | no |
| 16 | Machine-local files in the project (`.se/results/`, `.se/load-ledger`, `.se/op.log`, `.se/step.log`): committed or ignored not stated; background writers against the checkpoint commit; C06 puts the op log in the installation data folder, E9 owns `.se/op.log`, C01 makes the installation read-only | M | L | no |
| 17 | Owned paths can collide with the person's files (`AGENTS.md`, `docs/decisions/`, `justfile`, `lefthook.yml`, `cog.toml`); no rule for a file that already exists | L | L | no |
| 18 | Method: no crosscutting step (error format, log line, severity names, security of the guard and the hook input); no version or change control in the 6.1 output; "spike" against "design evidence" not defined | M | L | no |
| 19 | Data drift: the eight 6.1 corrections stay only in contract notes; `ch4/functions.json` and `ch5/measure.json` still hold the old flows (`iface.py list` still reports three multi-writer stores); C12 exists only to cover a removed flow (author point 2) | L | L | no |
| 20 | Gate 5 points 4, 6, 10, 11, 17 still open (unspiked sandbox syntax and Copilot payloads; `trace.py` ID match not fixed; Vale packages and skill-creator outside the allowlist; tool count; HTML forms); `trace.py` does not read chapter 6, so its Passes-when line proves nothing about design | L | L | no |
| 21 | C26 pushes after each checkpoint; F5 and E2's cover say at every gate | L | L | no |
| 22 | Form: design pages list used contracts by name only; some covers are not design statements ("budgets above", "2 min share") | L | L | no |

## Proposed verdict

**Pass once blocking point 1 is closed, with no second review.** The chapter is sound at its core. Every step has its outputs. The tools reproduce, and the data and pages regenerate the same. The full designs sit on the right elements, and the cheap iterations found real faults before the build. To close 1: change the E6 principle so that any program it cannot read is "unguarded" (logged in an SE project, refused in a foreign one); track `cd`; add the missing write forms and `git push --no-verify`; rerun the sketch on a command set not written by the designer, with the timing printed by the sketch. Findings 2, 6, 7, 9 and 11 are cheap and should be closed in the same pass. Findings 3, 4, 5 and 15 belong together (formats, versions, migration, sandbox settings) and can go to the next pass of 6.1 as open points. The rest are open points for chapters 7 and 8.

Sources (all read on 8 Dec 2026): [Claude Code sandboxing](https://code.claude.com/docs/en/sandboxing); [Claude Code hooks reference](https://code.claude.com/docs/en/hooks); [InstructionsLoaded docs issue](https://claudeissues.com/issue/30573-docs-hooks-reference-is-missing-the-instructionsloaded-hook-event); [git push --no-verify, documented](https://lore.kernel.org/all/20130522121714.GB7707@redhat.com/T/) and [git-push docs](https://git-scm.com/docs/git-push); [VS Code troubleshooting (Diagnostics view)](https://code.visualstudio.com/docs/agents/agent-troubleshooting/troubleshooting); [VS Code chat debug view](https://code.visualstudio.com/docs/copilot/chat/chat-debug-view); [contextgit on PyPI](https://pypi.org/project/contextgit/); [Interface control document](https://en.wikipedia.org/wiki/Interface_control_document); [NASA SE Handbook appendix L, IRD outline](https://www.nasa.gov/reference/appendix-l-interface-requirements-document-outline/); [Google AIP-180 backwards compatibility](https://google.aip.dev/180); [Pact docs](https://docs.pact.io/); [arc42 section 8, crosscutting concepts](https://docs.arc42.org/section-8/); [AIAG-VDA seven-step FMEA](https://umbrex.com/resources/frameworks/automotive-mobility-frameworks/aiag-vda-seven-step-fmea/).
