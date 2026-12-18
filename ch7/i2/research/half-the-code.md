# Half the code

Goal: production Go code in se/ goes from 52,778 lines to 26,389 lines or fewer.
The count excludes blank lines, comment lines, generated files, testdata and fixtures.

## Plan per package

Bottom line: the targets add up to 26,354. This is below the goal of 26,389.
The unwired packages keep their size (9,246 lines; see "Low value, high cost"). All other packages carry the cut:
each goes to 40% of its size at step 10. The move next to each target is how to get there.
The work goes package by package, the largest first. Each package is rewritten fresh from its tests and its
contract, not trimmed. The group plan of step 1 (trimming per group) gave 889 lines and is closed.

| Package | Prod lines now | Target | Move |
|---|---|---|---|
| internal/checks | 4,157 | 1,671 | Merge the two guards: the rules of the old guard (guard.go, programs.go, shell.go, blocklist.go) become rule data for the sentinel in internal/guard; verdict and findings rewritten fresh. |
| internal/hub | 3,412 | 1,371 | One router for the daemon and the fakes; supervise rewritten fresh; routes read from module.yaml. |
| internal/items/filter | 2,097 | 843 | Rewrite the interpreter fresh: functions and methods as one table, one value type. |
| internal/items | 1,968 | 1,968 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/state | 1,819 | 731 | One settings resolver: state.Schema and Layers fold into settings.Resolve. |
| internal/sedoc | 1,762 | 708 | The write gate validates with CUE (cue.Value.Validate) instead of field-by-field checks. |
| internal/io/vcs | 1,734 | 697 | One git command table for Real; the fake rewritten fresh on one commit graph. |
| internal/testsel | 1,480 | 594 | One test runner for test and check runs; the Go adapter rewritten fresh. |
| internal/vc | 1,472 | 591 | Merge with work/*: one package for the version control element; ids and records as data. |
| internal/issues | 1,350 | 542 | Write rules D6 to D15 as one table; the fake host shares the real host's logic. |
| internal/learn | 1,125 | 452 | Rewrite fresh: one log reader for retro and the miner. |
| internal/resolve | 1,082 | 434 | Manifests validated by a CUE schema; module.yaml read by one decoder. |
| internal/cli | 1,007 | 404 | One generic flag and answer path driven by the manifests. |
| internal/settings | 1,004 | 403 | One resolver (with state); components plan as data. |
| internal/templates | 936 | 936 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/install | 833 | 334 | Install, upgrade, repair and remove as one plan-and-apply loop. |
| internal/io/programs | 796 | 320 | Real and Fake share one command model; Windows parts kept small. |
| internal/learn/notes | 787 | 787 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/process | 786 | 315 | The process model read straight from CUE into Go values (cue Decode). |
| internal/items/values | 761 | 761 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/app | 755 | 303 | Collapse the layer: the hook and command switch becomes a table from the manifests. |
| tests/runner | 740 | 297 | Rewrite fresh: one case runner for the real and the fake runs. |
| internal/io/files | 734 | 295 | Real and Fake behind one path model; fake on testing/fstest where it fits. |
| internal/work | 708 | 284 | Merge with vc and work/plan, work/state: one element package. |
| internal/process/guards/shell | 668 | 268 | One lexer for both guards (merged with checks/shell.go). |
| internal/land | 615 | 247 | Merge into release: one push-and-release path. |
| tests/pages | 608 | 244 | The page rules as data read by one checker. |
| internal/msg | 543 | 218 | Generate the message types from contracts.cue (generated lines reported apart). |
| tests/contracts | 535 | 215 | Generate the contract test cases from contracts.cue by one generator. |
| cmd/se | 529 | 212 | Collapse with app: the main only wires doors. |
| internal/pages/view | 506 | 506 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/help | 503 | 503 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/module | 497 | 199 | One join path for module programs and host parts. |
| tools/benchmark/run | 474 | 190 | Rewrite fresh on the module SDK; refusals from one builder. |
| internal/log | 461 | 185 | One store and one filter, the filter shared with items/filter. |
| internal/io/osdoor | 458 | 184 | One lock and one process helper per system. |
| internal/pages/data | 449 | 449 | Unwired: kept at its size (see "Low value, high cost"). |
| tools/benchmark/replay | 442 | 177 | Share the run package's reader. |
| internal/agent/notes | 439 | 439 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/checks/boundary | 422 | 169 | One walker and one rule table. |
| internal/pages/review | 419 | 419 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/process/vale | 408 | 408 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/testkit/fakehub | 399 | 160 | The fake hub is the hub's in-memory router (merged). |
| internal/mcp | 381 | 153 | Tools generated from the registry by one loop. |
| internal/io/harness | 369 | 148 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/pages/frame | 368 | 368 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/msg/contract | 360 | 144 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/testkit/cost | 359 | 144 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/vc/worktree | 354 | 354 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/io/localdoor | 353 | 141 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/work/state | 348 | 139 | Rewrite fresh from its tests and contract at 40% of its size. |
| tests/cases/casegen | 345 | 138 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/guidance | 341 | 137 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/io/forge | 337 | 135 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/checks/trace | 321 | 321 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/guard | 298 | 119 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/agent/bridgehead | 295 | 118 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/pages/review/comments | 289 | 289 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/msg/kit | 286 | 114 | Rewrite fresh from its tests and contract at 40% of its size. |
| tests/sandbox | 239 | 96 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/io | 239 | 96 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/private | 231 | 231 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/agent/typed | 200 | 80 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/agent | 177 | 71 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/io/clock | 177 | 71 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/io/statedir | 173 | 69 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/agent/plugin | 172 | 69 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/io/watch | 163 | 163 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/agent/statusbar | 157 | 63 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/learn/retro | 152 | 61 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/tools | 144 | 57 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/release | 138 | 55 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/work/push | 137 | 137 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/io/logfile | 132 | 53 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/api | 101 | 40 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/testsel/part | 94 | 37 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/work/plan | 93 | 37 | Rewrite fresh from its tests and contract at 40% of its size. |
| cmd/se-hub | 90 | 36 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/checks/designinput | 80 | 80 | Unwired: kept at its size (see "Low value, high cost"). |
| internal/io/releases | 71 | 28 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/agent/start | 70 | 28 | Rewrite fresh from its tests and contract at 40% of its size. |
| cmd/se-hook | 64 | 25 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/io/browser | 64 | 64 | Unwired: kept at its size (see "Low value, high cost"). |
| cmd/runme | 62 | 24 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/agent/doors | 60 | 24 | Rewrite fresh from its tests and contract at 40% of its size. |
| tools/benchmark/replay/cmd/se-replay | 55 | 22 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/pages/save | 54 | 54 | Unwired: kept at its size (see "Low value, high cost"). |
| tests/contracts/write | 45 | 18 | Rewrite fresh from its tests and contract at 40% of its size. |
| tests/cases/casegen/write | 37 | 14 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/delegate | 35 | 14 | Rewrite fresh from its tests and contract at 40% of its size. |
| tests/fake | 31 | 12 | Rewrite fresh from its tests and contract at 40% of its size. |
| tests/sandbox/reset | 25 | 10 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/runme | 16 | 6 | Rewrite fresh from its tests and contract at 40% of its size. |
| . | 7 | 2 | Rewrite fresh from its tests and contract at 40% of its size. |
| process/templates | 7 | 7 | Unwired: kept at its size (see "Low value, high cost"). |
| process | 6 | 2 | Rewrite fresh from its tests and contract at 40% of its size. |
| std | 3 | 1 | Rewrite fresh from its tests and contract at 40% of its size. |
| tools/benchmark | 2 | 0 | Rewrite fresh from its tests and contract at 40% of its size. |
| internal/pages | 2 | 2 | Unwired: kept at its size (see "Low value, high cost"). |
| Sum | 51,889 | 26,354 | |

## Low value, high cost

These parts give no function to the person or the agent today: no SE program starts them. Only their own tests and
the contract tests reach them. They stay in the code. The person decides on each.
The counts are production lines at step 10. Each part also has its own tests.

### Packages that no program imports

| Package | Lines | Who uses it | What is lost without it |
|---|---|---|---|
| internal/items | 1,968 | Its tests; internal/pages/view | The warm index of the Markdown items (IT1). It is the base of the items queries, the pages and help. |
| internal/templates | 936 | items, help, checks/designinput | The item template model (PS2.1): templates in CUE with @extends chains. |
| internal/learn/notes | 787 | Its tests | Note capture and the store choice (LN1.1, LN1.2): notes/add. |
| internal/items/values | 761 | items | The named values of items (IT2.1): derived values and links. |
| internal/pages/view | 506 | Its tests | One content per template item in three modes (PG1.4). |
| internal/help | 503 | Its tests | The element Help (EX1.1): help/ask answers. `se help` says "not built yet" today. |
| internal/pages/data | 449 | Its tests | The page server and snapshots (PG1.2). |
| internal/agent/notes | 439 | Its tests | The notes artifact port of the Agent binding (AB7). |
| internal/pages/review | 419 | Its tests | The review mechanism of every page (PG3.1). |
| internal/process/vale | 408 | Its tests | The prose rules that a tool can decide, with Vale (CK4.1). |
| internal/pages/frame | 368 | pages/data, pages/review, pages/view | The page frame: an obs vault to one HTML page (PG1.1). |
| internal/vc/worktree | 354 | Its tests | A fresh worktree for a worker in one step (WE1.1). |
| internal/checks/trace | 321 | Its tests | The design branch of the trace (CK2.1): the value trace/current. |
| internal/pages/review/comments | 289 | pages/data, pages/review | The comments of a page. |
| internal/private | 231 | learn/notes | The private check (PC1): removes private data before a note leaves. |
| internal/io/watch | 163 | Its tests | The file watcher door (IT1.2). |
| internal/work/push | 137 | Its tests | The worker's claim of a package branch (WQ4.1). |
| internal/checks/designinput | 80 | Its tests | The design input check (DI1.1). |
| internal/io/browser | 64 | Its tests | The browser door (AT1.5 merge port). |
| internal/pages/save | 54 | Its tests | How a page gives its answers back (PG1.3). |
| process/templates, internal/pages | 9 | templates | Embedded template files and the package doc. |
| Sum | 9,246 | | |

### Functions that only tests call, in packages that a program imports

These counts are from the group agents' reports. They are estimates to within about 10 lines.

| Function or part | Lines | Who uses it | What is lost without it |
|---|---|---|---|
| internal/settings/components.go (component install plan, se.lock, pins) | 586 | Its tests | The planned component installer of ST1.5. |
| tools/benchmark/run (benchmark/run, benchmark/history) | 474 | Its tests | The benchmark module; module.yaml declares its commands, but no program serves them. |
| issues.Once, issues.Fake, Publisher.Serve and Raw, log.Notes, Log.AppendRaw, Module.Raw, plan.Read, Template.Render | about 600 | Tests of issues, vc, forge, work | The plan publisher as a hub service, and parts of the log and work modules on the hub. Part of it (Fake, Once) is the test host of other packages. |
| internal/agent/transcript.go (Read, PerStep, LogLines, Usage) | about 150 | Its tests | The transcript reader of AB2.4 (step measures from transcripts). |
| resolve.Complete, OldTools, ParseOldTools, Correct, Reload, BuiltinPlan; cli.Parse | about 170 | Their tests | Completion, old-tool names, corrections and reload of the registry. |
| settings.ReadProject, settings.Writer.Write | about 45 | Their tests | The settings writer (app/work.go has its own copy, writeSettings). |
| process.Cache, NewCache, filesKey | about 35 | Its test | The process model cache (M9). |
| Sum | about 2,060 | | |

## Proposed changes to what SE does

These are proposals only. The integrator does not make them; the person decides on each.
A change at a higher level needs stronger evidence: a facet of one requirement (a claim or a story case) needs a
large code gain and a small loss; a whole use case needs a very large gain; a value proposition almost never.
Accepted proposals count in "To reach 26,389" as a separate line, marked "if accepted".

| Level | ID | What changes for the person | Lines gained | Tests and claims that change | Why the gain justifies it |
|---|---|---|---|---|---|
| None yet. | | | | | |

## New dependencies

A mature library may replace a hand-built part that is large and used heavily, where the library very likely does
the work better. Libraries that SE uses already (CUE, NATS) come first. A library does not replace a small part
of about 200 lines or less. Each new dependency gets a row here.

| Dependency and version | What it replaces | Lines removed | Why it is better than ours |
|---|---|---|---|
| None yet. | | | |

## Generated code

Code that a generator writes does not count toward the goal. The generator's own lines count.
The generated size is given here once, as information.

| Generator | Output | Generated lines |
|---|---|---|
| None yet. | | |

## How the work continues

Phase 1 (steps 1 to 10) trimmed duplication and dead code in eight groups. It is closed.
Phase 2 rewrites one package at a time, the largest wired package first: internal/checks, then internal/hub,
internal/items/filter, internal/state and so on down the plan table. A package is rewritten fresh from its tests and
its contract, to its target. Each package is one step or a few small steps; each step is pushed when it is green.
An agent may do one package in its own work tree; the integrator merges and gates it.
If this session stops: start from the last pushed commit, and take the next package of the plan table that is still
above its target.
The gate is: gofmt, go vet for Linux and Windows, se test --all before each commit, verify65.py "errors 0", and the
tree-wide boundary test TestTodaysTree, which se test selects only when its own file changes. The gate script adds
a line to that test file for the run and removes it after. A gate log with "0 selected" is a failure.
Each merge into the branch runs the full suite: the gate marks every test file for the run (FULL=1), so se test
selects all of them, with TestTodaysTree and the contract tests.
Two tests fail already on the baseline in the cloud container: TestNoDaemonStillTakes and TestElementSuitesHubOff.

## Steps

| Step | What was removed or merged | Prod before | Prod after | Test before | Test after |
|---|---|---|---|---|---|
| 0 | Baseline on claude/happy-tesla-va0d5i-night. | 52,778 | 52,778 | 50,504 | 50,504 |
| 1 | Removed five functions that nothing calls, also no test: install.File, install.Installed, msg.sortedKeys, resolve.Owner, Benchmark.Advice. | 52,778 | 52,742 | 50,504 | 50,504 |
| 2 | Group app: one shared start package for se, se-hub, se-hook and runme (environment, home, own path, hub doors, daemon run); guard calls shell.Program instead of its copy; vale names its sentence struct once; guidance keeps one corrections struct. | 52,742 | 52,629 | 50,504 | 50,504 |
| 3 | Group learn: standard library sorts and contains instead of hand-written helpers; one JSON walk in agent/notes; one session-start source parse in bridgehead; statusbar.Refresh takes the notes (RefreshNotes gone); shared format, api-call and RAID readers in learn; shared aria helpers in tests/pages. | 52,629 | 52,531 | 50,504 | 50,504 |
| 4 | Group work: two helpers carry the lock, find and log of the fake issue host; work/plan uses the state labels of issues; one ask check in log; sedoc uses maps.Keys, a generic getter and the JSON Pointer reader; one commit reader in work; private uses slices and utf8. | 52,531 | 52,401 | 50,504 | 50,504 |
| 5 | Group state: one step lookup for checkpoints, steps and se change add; one layer merge in settings.Resolve; cli calls resolve.Distance; cli.Timer is an alias of resolve.Timer. | 52,401 | 52,376 | 50,504 | 50,504 |
| 6 | Reverted the shared start package of step 2. It used os outside a main, which the boundary rule (AT1.5 B10) refuses: TestTodaysTree failed. The step 2 gate did not select that tree-wide test; the gate now always runs it. | 52,376 | 52,460 | 50,504 | 50,504 |
| 7 | Group checks: one Go-file walker and one finding builder in boundary; standard library key sorts in verdict; one remedies helper in land; one change tracker and one state hash in testsel/background; land uses testsel.Brief. | 52,460 | 52,362 | 50,504 | 50,504 |
| 8 | Group io: one three-way merge and one commit reader in the vcs fake and real; one exit-code reader in programs; one lock helper in osdoor; one dialect for real and fake harness; statedir and logfile use files.Replace and files.Create; forge Get reads through the page cache; dead Taught and Writer.Err removed; shared lookups in vc. vc/worktree kept as before: os.DevNull breaks the boundary rule. | 52,362 | 52,159 | 50,504 | 50,504 |
| 9 | Group items: the Bases lexer places each token at once, so the second placing pass is gone; standard maps helpers and one Markdown path filter in items; one findings-union writer (templates.Union) for items and templates; one link replacer in items/values. | 52,159 | 52,025 | 50,504 | 50,504 |
| 10 | Group hub (steps 1 to 4 of the hub agent, still running): one in-memory router for the fake hub and the static router; one way to open a bus; one join of a module program; one NATS subscribe; one token rule for the daemon and the fake hub. | 52,025 | 51,889 | 50,504 | 50,504 |
| 11 | checks (phase 2): the old guard's per-program option parsers (writers, curl, wget, tar, unzip, sed, sort, uniq, links, rsync, prefixes, git subcommands) became one grammar table and one option reader (options.go). Full suite green. Readability choice: the grammar table puts two or three short map entries on one line; it is data, and one entry per line would add about 25 lines without making it clearer. | 51,889 | 51,502 | 50,504 | 50,504 |
| 12 | io (phase 2): the vcs fake rewritten on one commit graph with full ref names; worktree.go folded into it. The contract test's adapter reads the new ref names (no check removed). Full suite green. | 51,502 | 51,408 | 50,504 | 50,502 |
| 13 | flow (phase 2): the Go test adapter of testsel rewritten with the contract shortcut folded in (contract.go gone); work reads vc/read answers through one decoder; the work/state writer has one read loop. Full suite green. | 51,408 | 51,264 | 50,502 | 50,502 |
| 14 | state (phase 2): one read of a settings layer for the chat file and se.yaml; the config verbs as one switch. Full suite green. | 51,264 | 51,181 | 50,502 | 50,502 |
| 15 | sedoc (phase 2): the write gate validates a document with CUE instead of field-by-field checks; the JSON Patch code rewritten. Full suite green. | 51,181 | 51,109 | 50,502 | 50,502 |
| 16 | hub (steps 5 and 6 of the hub agent): small clones in module, hub, kit, fakehub and mcp; hub.Kept replaces fakehub's copy of keptBus. Full suite green. | 51,109 | 51,076 | 50,502 | 50,502 |
