# 5.6 Walk: quality scenarios against the chosen structure

A fresh reviewer walked Q1 to Q21 (there is no Q16; none is backlogged) against the 15 elements and the hub (`elements/blackboxes.md`). The 5.4 records (`records.md`) are the evidence. The trace (`trace.md`) and the budgets (`budgets.md`) give the paths. The walk used direct allocations (`alloc56.json`); the level-by-level trace replaced them.

Importance (Imp) comes from the Why and the phase of each requirement. Difficulty (Diff) is for this structure. The worst come first.

## Ranked table

| Scenario (stimulus, response, measure) | Imp | Diff | Verdict | Carrying records | Sensitivity point |
|---|---|---|---|---|---|
| Q1 A build and a few changes; same quality as a plain agent at lower total effort; three zones | H | H | at risk | DEC-3b, DEC-3c, DEC-3e, DEC-6e, DEC-8f, DEC-8g, DEC-9b, DEC-10e, DEC-10g | DEC-7d with DEC-8d: SE work on every tool call and every file change |
| Q3 An agent session writes; nothing changes outside the installation, the repository or a foreign project; file trees equal | H | H | at risk | DEC-7d, DEC-3d, DEC-7f, DEC-3b | DEC-7d: the hook is the only wall (the OS sandbox was rejected) |
| Q8 Project content leaves the machine; only to the agent and the project's repository | H | M | at risk | DEC-10c, DEC-10d, DEC-2a, DEC-2d, DEC-9d | DEC-10c: findings go public after a pattern scrub alone |
| Q2 Install, "what next", push to dev; 5 min, 30 s, 5 min | H | M | at risk | DEC-4a, DEC-8f, DEC-8g, DEC-9a, DEC-9b, DEC-3b | DEC-8f: the push holds only while test selection keeps the run short |
| Q19 A crash or a wrong step; resume from the last checkpoint; undo or a named fallback | H | M | at risk | DEC-4b, DEC-4c, DEC-6c, DEC-4d, DEC-9a | DEC-4d: the only undo, with a sunset rule that can remove it |
| Q7 An install or update; sources are only SE's repository and official package sources | H | M | at risk | DEC16, DEC-4e | The set of outside tools RUNME installs (DEC-4d, DEC-8c, DEC-9f) |
| Q12 Install on Windows 11 and Ubuntu LTS; both work | H | M | at risk | DEC13, DEC16, DEC-3b, DEC-8a | The same set of outside tools; D1 (no Windows in the build loop) |
| Q17 Add, remove or reorder a component; no other component changes; clean removal | M | H | at risk | DEC16, DEC27, DEC28, DEC-6a | DEC13: SE's logic is one Go binary |
| Q5 A stop, refusal, failure or finding; cause, expectation, remedy, why | M | M | unaddressed | DEC-6f (the why link only) | No design rule carries the four parts |
| Q9 A release, a bless, a verdict, an override; settings listed; who and when recorded | M | M | at risk | DEC-7a, DEC-7c, DEC-9b, DEC-9f, DEC-10d | DEC-10d: logs stay local or in a per-session artifact |
| Q6 SE moves to a new version; projects follow with no manual migration | M | M | at risk | DEC-4e, DEC-6b, DEC-6a | DEC-4e: the template replay merges into hand-edited files |
| Q11 Test SE; 2 min suite, parts alone, contracts, boundaries, stand-ins | M | M | addressed | DEC28, DEC-8g, DEC-8f, DEC27 | DEC28: every outside reach behind a port with a stand-in |
| Q18 3 workers and 2,000 items; Q2 timings hold | M | M | addressed | DEC-4a, DEC-9a, DEC-9c, DEC-9d, A4 | DEC-9a: retests when dev moves under parallel landings |
| Q20 Every operation through the agent and the command line | M | L | unaddressed | DEC-3d, DEC-3a, DEC-7c | DEC-7c: a reserved act never counts from the chat |
| Q4 A newcomer; README on one A4 page; a running session from the README alone | M | L | addressed | DEC16, DEC-6f | DEC16: one RUNME start on both systems |
| Q10 Remove one guardrail; no other guardrail or tool changes | M | L | addressed | DEC-7d, DEC-7f, DEC-6a | DEC-7d: each guard is one block-list entry with its verdict rule |
| Q21 Reads, searches, state queries; served from memory, recomputed on change | M | L | addressed | DEC-4a, DEC-8d, DEC-6d | DEC-4a: the watcher plus hash reconcile |
| Q15 An operation over 1 s; progress at least once a minute | L | M | at risk | DEC-3c, DEC-3e, DEC-3d | DEC-3d: what an MCP tool call shows while it runs |
| Q13 A new harness; no change to the guidance | L | L | addressed | DEC-3a, DEC-3c, DEC-6e, DEC28 | DEC-3c: the new harness speaks ACP, or needs an adapter |
| Q14 Every operation and finding logged; one clock with the transcript | L | L | addressed | DEC-10d, DEC-3e | DEC-3e: the ACP stream and the log are stamped on one machine |

Counts: addressed 7, at risk 11, unaddressed 2.

## At risk and unaddressed

### Q1 Efficiency (at risk)
- Path: Agent binding, Process steps, Checks, Items, Log, Learn, Benchmark.
- Savings: on-demand guidance (DEC-6e), test selection (DEC-8f, DEC-8g), blesses that survive a landing (DEC-9b), a 7 to 10 ms hook client (DEC-3b).
- Costs: a hook verdict per tool call (DEC-7d), monitors per change (DEC-8d), checkpoint commits, the ACP adapter (DEC-3c, about 1 s per turn).
- Tradeoff: DEC-7d and DEC-8d help Q3, Q5 and Q10; they add cost to every action, against Q1.
- The measure itself has no instrument yet: I1 is open, and DEC-10g replays only the overhead.
- RAID risk (replaces R9): SE's overhead per turn eats the savings of guidance and test selection. P 3, I 4. Tripwire: the DEC-10g replay shows overhead above the savings for two iterations in a row.

### Q3 Bounds (at risk)
- Path: Agent binding (pre-tool hook, ACP permission) to Process steps (verdict) on the hub.
- With no sandbox and no cage (DEC-7d, DEC-3d), the hook must find the target of every shell command. Redirects, scripts and `python -c` make this hard.
- SE's own tools write outside the two areas by default: the Go build and test cache (DEC-8f), Vale styles (DEC-8c), the jj user config (DEC-4d).
- Q3.b needs the foreign mode in the verdict, but C12 says no element knows which project it runs in.
- Tradeoff: DEC-3d (no cage) helps Q1; it leaves Q3 to the hook alone.
- RAID risk (replaces R5 and R8): the hook misses a shell write target, or an SE tool writes to the user's home. P 3, I 4. Tripwire: the Q3 file-tree comparison finds a changed file outside the bounds.

### Q8 Confidentiality (at risk)
- Path: Hub (machine only), Learn (DEC-10c), Log (DEC-10d), Work queue (issues, DEC-9d), Pages (DEC-2a by email).
- Three channels lie outside Q8's text: public findings (DEC20), issue bodies with design input and output (DEC18), and logs as platform artifacts (DEC-10d).
- Tradeoff: DEC-10c saves the person a read per session (Q1); what the patterns miss can leak (against Q8).
- RAID risk (replaces R7, whose OTel exporter is gone): a private detail leaves through a public finding. P 3, I 4. Tripwire: the DEC20 tripwire, or a sample session contacts a host other than the agent's and GitHub.
- Sends back to chapter 3: Q8 must name the issues and the scrubbed public findings, or the structure must drop them.

### Q2 Timings (at risk)
- Path and shares: `budgets.md`. The shares add up with margin (20 % to 33 %).
- The budgets exclude network waits. Q2 measures wall time, so downloads (install), issue reads (what next) and fetch and push (push) count.
- Q2.push gives Checks 173 s, with the whole suite (120 s) as the worst case. A selector miss (DEC25) falls back to the whole suite.
- Tradeoff: each reused outside tool (Vale, jj, git-cliff) saves build effort and adds install downloads.
- RAID risk (replaces R10): network waits and outside installs push a Q2 timing past its limit. P 3, I 3. Tripwire: a timed run with real network exceeds a Q2 limit.
- Open point for chapter 3: do network waits count against Q2?

### Q19 No lost work (at risk)
- Q19.a holds: the checkpoint commit carries the handover to every machine (DEC-4b, DEC-4c), and input hashes mark stale steps (DEC-6c).
- Q19.b rests on jj (DEC-4d). Its sunset rule removes it if it is unused, which would leave Q19.b with no carrier.
- Issue body writes (DEC-9d), pushes to dev (DEC-9a) and settings changes are outside jj's reach; each needs a fallback named before it acts.
- Tradeoff: the sunset rule keeps SE lean (R2) and puts Q19.b at risk.
- RAID risk: a kind of change has no undo and no fallback named first. P 2, I 4. Tripwire: the Q19.b per-kind test finds one, or a sunset review proposes to remove jj.

### Q7 Install sources (at risk)
- RUNME installs Git, gh, jj, Vale and git-cliff, and the Go toolchain for the projects' tests (A6, A23).
- Whether winget and the Ubuntu LTS apt sources hold jj, git-cliff and Vale is an open point.
- Without them, RUNME needs other sources, such as release pages of foreign repositories.
- RAID risk: an outside tool has no official package source on one system. P 3, I 3. Tripwire: the RUNME script holds a source outside the allowed list.
- Sends back to chapter 3: define "official package source".

### Q12 Two systems (at risk)
- The Go binary (DEC13) and the Go hook client (DEC-3b) remove the shell scripts of iteration 1. That part holds.
- The same outside tools must build and run on both systems. DEC-8c already binds Vale to a clean install on both.
- D1 stays: Windows is tested only by the self-test after a release.
- RAID risk (replaces R12): an outside tool fails on one system. P 3, I 3. Tripwire: a tool has no Windows or no Ubuntu build, or the self-test fails on Windows.

### Q17 Components (at risk)
- The trace reaches only the hub (h0); no element carries the setup command's add, remove and reorder.
- DEC13 puts SE's logic in one Go binary. Add or remove then means a rebuild or a switch, not a file change.
- Elements depend on each other (DEC27): Checks needs Items, Settings and Version control. Q17.c names the pair, but removal of infrastructure breaks many.
- Tradeoff: DEC13 helps Q2 and Q12 (one binary to install); it hurts Q17.
- RAID risk (replaces R15): a component cannot be added or removed without a change to the binary or another component. P 3, I 3. Tripwire: the Q17.a test changes a file of another component.
- Sends back to 5.5 and chapter 3: state what a component is (an element, or a content package of templates, guidance and checks).

### Q5 Four parts of every stop (unaddressed)
- The trace reaches Pages and Work queue through d1 only. Stops come from Agent binding (hook refusals), Checks, Installation, Version control and Process steps.
- The finding and verdict message types do not name cause, expectation, remedy and why. RUNME runs outside the hub.
- DEC-6f gives the why link only.
- RAID issue (replaces R11): no design rule makes every stop carry the four parts. P 5, I 3.
- Sends back to 5.5: add the four parts to the finding and verdict design rules, and give RUNME's messages the same form.

### Q9 Accountability (at risk)
- Q9.a holds: settings are items with history (DEC-7a); session overrides are logged (DEC-7c); the release reads project settings.
- Q9.b rests on the log. Logs stay local, or in a private per-session artifact, and never in the repository (DEC-10d).
- Blesses are written into the issue body (DEC-9d); verdicts and overrides are not.
- Who the person is on a page has no proof beyond the machine (DEC-7c, DEC-2a). This is an open point.
- Tradeoff: DEC-10d keeps logs out of the repository (Q8); the who-and-when record is then not shared or durable.
- RAID risk: the who and when of an act on another machine or in an ended cloud session cannot be found. P 3, I 3. Tripwire: the Q9.b inspection with two persons misses an entry.

### Q6 Migration (at risk)
- DEC-4e replays template changes from the answers file. Its own back-check says hand edits conflict and need a merge.
- DEC-6b pins each use, so an update changes nothing until a use is re-resolved. That part holds.
- RAID risk (restates R6): a project with an edited template file gets a merge conflict on update. P 3, I 4. Tripwire: the update and fallback test stops on a conflict.

### Q20 Agent and command line (unaddressed)
- MCP tools and the CLI both come from the one registry (DEC-3d, IF4.b). That part holds.
- DEC-7c refuses a reserved act (bless, project setting) from the chat. Q20's test runs every operation through the agent too.
- RAID issue: Q20 conflicts with DEC22 and F64 for reserved acts. P 5, I 2.
- Sends back to chapter 3: Q20 must except reserved acts.

### Q15 Progress (at risk)
- The ACP stream (DEC-3c, DEC-3e) now shows what a child session does while it runs. That part holds.
- The allocation puts progress in the Process steps registry, but Process steps' "Does" does not name it.
- A long MCP tool call (DEC-3d), such as tests or landing, shows progress only if the harness passes it on. RUNME runs before the hub exists.
- RAID risk (replaces R14): a long operation shows nothing for a minute in the agent's chat. P 3, I 2. Tripwire: the Q15 slow-operation test through a real harness.
- Sends back to 5.5: name progress reporting in Process steps' "Does".

## Risk themes

| Theme | Scenarios | What it is |
|---|---|---|
| T1 Outside tools at install | Q2, Q7, Q12, Q3 | Each reused tool (Vale, jj, git-cliff, gh, the Go toolchain) adds downloads, a source, a build per system and writes to the home folder. |
| T2 Guards ride on the harness | Q1, Q3, Q15 | With no sandbox and no cage, every guard and every progress message passes the hook or the ACP stream; each adds cost per action. |
| T3 Records outside the repository | Q8, Q9, Q19 | Logs stay local or in artifacts, the plan and blesses live in issues, findings go public. Where a record lives decides privacy, accountability and undo. |
| T4 Undefined units | Q5, Q6, Q17 | The component, the migration unit and the stop message have no defined form in the structure. |

## Non-risks
- DEC-3b: the Go hook client costs 7 to 10 ms per call and runs on both systems.
- DEC28 with Version control as the one Git port: every outside reach has a port and a stand-in (Q11.d to Q11.f, Q13).
- DEC-4a with DEC-8d: the warm index and watcher carry Q21, Q2.next and Q18.
- DEC-7f: an override lets one action through and the guard stands again (Q3, Q10).
- DEC-4b with DEC-4c: the checkpoint commit carries the handover to every machine (Q19.a).
- DEC-7a: settings are items with history in the repository (Q9.a).
- DEC-3c with DEC-3e: one observation source on one clock (Q14), and one adapter per harness (Q13).
- DEC-6e with DEC-3a: guidance names no harness; the plugin is generated per harness (Q13).
- DEC-8e and DEC-8g: trace and contracts come from what exists; nobody keeps link tables (Q11.c).

## RAID changes proposed
- Risks that replace iteration 1 entries: Q1 (R9), Q3 (R5, R8), Q8 (R7), Q2 (R10), Q12 (R12), Q17 (R15), Q6 (R6), Q15 (R14).
- New risks: Q19, Q7, Q9.
- New issues: Q5 (for R11), Q20.
- Close: R13 (Q13 addressed), R16 (Q4 addressed), R17 (Q11 addressed; the Q11.suite budget tracks it).

## Fitness test candidates for chapter 7

| Scenario | Measure | How a tool checks it |
|---|---|---|
| Q2, Q18 | Install 5 min, what next 30 s, push 5 min; at 3 workers and 2,000 items | Timed suite-only tests on a generated project; each element's share from `budgets56.yaml` as a sub-timer |
| Q3 | No changed file outside the bounds | Snapshot the home folder and a foreign project before and after a scripted session; diff the trees |
| Q5 | Four parts on every stop | Contract test on the finding and verdict message types: four fields present, the why link resolves; a scan of RUNME's messages |
| Q7 | Only allowed install sources | Static scan of the RUNME script's sources against an allow list |
| Q8 | Content goes only to allowed hosts | A scripted session behind a recording proxy; any other host fails |
| Q10 | One guard removed alone | Per guard: remove its entry in a fixture; only that guard's tests change |
| Q11 | 2 min suite, parts alone, contracts, boundaries | Timed suite; each element's tests with the others removed; the contract collector; a Go analyzer that flags process, network, file and clock calls outside boundary packages |
| Q14 | One clock | Replay test: log and transcript stamps of the same event agree |
| Q15 | Progress each minute after 1 s | A slow fake operation; count progress events |
| Q17 | Add, remove, reorder alone; clean removal | Setup command on a sample component; diff the other components' files; tree after removing all |
| Q19 | Resume and undo | Stop a worker mid package and resume; per kind of change, undo or a fallback named first |
| Q20 | Every operation on both paths | Registry coverage: each registry operation has an MCP tool and a CLI command |
| Q21 | Warm index, reads from memory, recompute on change | The three Q21 tests, with file reads counted by the file boundary's stand-in |
| Q6 | No manual migration | Update and fall back a sample project, one with an edited template file |
| Q12 | Both systems | The suite on Windows and Ubuntu; blocked by D1 and DEC15 (no CI) until a Windows machine joins the build loop |

Q1 (judged in three zones), Q4 (a print and a newcomer), Q9.b (inspection with two persons) and Q13 (analysis) need a person.

## Send-backs
- To 5.5: the four parts of a stop in the finding and verdict design rules (Q5); progress reporting in Process steps (Q15); the component unit and how the setup command adds one (Q17).
- To chapter 3: Q8 must name issues and scrubbed public findings; Q20 must except reserved acts; Q7 must define "official package source"; Q2 must say whether network waits count; Q17 must say what a component is.
- To 4.4 and 5.1: none.

## The person's answers

These answers replace the reviewer's verdicts where they differ.

- **Q1 Efficiency: addressed, no risk.** The hook verdict is a deterministic check against the block list, in milliseconds. The monitors run in the language server on the warm model, in memory. They block nothing, and their warnings come with the next answer. A risk needs a reason why such small mechanical calls would eat the savings; the walk gives none. R9 is not replaced. The fitness test measures the overhead per action. The open point stays the missing benchmark instrument (I1).
- **Q3 Bounds: accepted risk.** The pre-tool hook stays the only wall, with no sandbox. Most work runs in cloud boxes, which bound the agent by design. Tripwire: the first write outside the bounds; then sandboxes are discussed.
- **Outside tools in the home folder (T1):** each tool that allows it keeps its cache in an untracked folder under the project root (for example the Go build cache). A tool that does not allow it writes to the home folder; that is accepted.
- **Q8 Confidentiality: accepted.** Q8's text names the issues and the scrubbed public findings (chapter 3). The pattern scrub is the only check; a check by hand is not wanted.
- **Trace: no level jumps.** A requirement reaches an element through a function, or through a design rule of chapter 4. The nine citation gaps are fixed in the 4.1 model (`ch4/i2/v2/model.py`). The direct allocations are gone.
- **Send-backs closed (CR-16).** Q5 and Q20 are addressed: the 5.5 rules for every element carry the four parts of a stop, and Q20 now excepts reserved acts. The chapter 3 and 5.5 send-backs above are applied. Counts after CR-16: addressed 10 (Q1, Q5 and Q20 added), at risk 10, unaddressed 0.
