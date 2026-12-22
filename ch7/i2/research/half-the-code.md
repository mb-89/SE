# Half the code

Goal: production Go code in se/ goes from 52,778 lines to 26,389 lines or fewer.
The count excludes blank lines, comment lines, generated files, testdata and fixtures.

## Plan per package

This plan is from step 10. The design input (ch7/i2/research/half-design-input.md) and the spike files replace it.

Bottom line: the targets add up to 26,354. This is below the goal of 26,389.
The unwired packages keep their size (9,246 lines; see "Low value, high cost"). All other packages carry the cut:
each goes to 40% of its size at step 10. The move next to each target is how to get there.
The work goes package by package, the largest first. Each package is rewritten fresh from its tests and its
contract, not trimmed. The group plan of step 1 (trimming per group) gave 889 lines and is closed.

| Package | Prod lines now | Target | Move |
|---|---|---|---|
| internal/checks | 4,157 | 1,671 | Merge the two guards: the rules of the old guard (guard.go, programs.go, shell.go, blocklist.go) become rule data for the sentinel in internal/guard. Verdict and findings are rewritten fresh. |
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
A change at a higher level needs stronger evidence. A facet of one requirement (a claim or a story case) needs a
large code gain and a small loss. A whole use case needs a very large gain; a value proposition almost never.
Accepted proposals count in "To reach 26,389" as a separate line, marked "if accepted".

| Level | ID | What changes for the person | Lines gained | Tests and claims that change | Why the gain justifies it |
|---|---|---|---|---|---|
| Requirement facet | LOG1.2 R6 (the log/read filter) | log/read takes the full filter language of items/filter. The refusals "only \"and\" joins terms yet", "brackets are not read yet" and "regular expressions are not read yet" go away. The person can use or, brackets and patterns in a log filter. | About 90 | The filter refusal cases in internal/log/read_test.go change to cases that match. | R6 calls its subset temporary, "until IT3.1 is built". IT3.1 is built (internal/items/filter). One filter language for the log and the items removes the second parser. |
| Requirement facet | C04, ST1 (F11.e, MOD1.13): settings messages and placement | A wrong value or an unknown key in se.yaml or the chat settings is refused in the wording of the Settings element. It is not the wording of state (for example "se.yaml sets x to v; expected: x takes ..." for "x takes true or false"). A module's key under the wrong module in se.yaml is refused, as the Settings element does today; state accepts it now. | 250 to 300 | state/config_test.go (TestUnknownKeyClosest, TestConfigNamesTheWrongWord, TestSettingsAreYAML, TestOldPlaceNotRead), state/seyaml_test.go, the settings lines of the release tests of E8 (push and release). | Two resolvers of one thing, and they already disagree on placement. One resolver removes state's parser, its closest-word search and its text conversion of values. |
| Requirement facet | MF1.1 (the refusal form of a broken module.yaml) | The cause and remedy of a broken module.yaml follow the CUE error, with the field path written as commands[0].purpose. The remedies per field, such as "give X a text", are lost. The example in MF1.1.md changes. | 100 to 150 (about 70 lines of CUE added) | manifest_test.go checks only that the refusal names the field; most cases stay. | A schema that CUE checks replaces a hand-written validator. The loss is the wording of a remedy, for the developer of a module only. |
| Use case | C29 (uses 7, 8, 10, 11), C04 error 3, Q16, CR-7 G2 and G3, E6 b1 | The old guard (checks.Guard) retires; the sentinel (internal/guard) answers every tool call. The sentinel gets a small files rule. It covers writes of Write, Edit, MultiEdit and NotebookEdit and plain shell redirects. It covers them when they go outside the repository or the temp folder, or to se.yaml or .se/sessions/. The person loses the deep reading of what a shell command writes. This reading covers the targets of cp, mv, ln, rsync, tar, curl, wget, find -delete and sed w. It also covers links to outside the repository, and the removal of a folder that holds the settings. It also covers git -C and --work-tree outside the repository, git config --global, and the log of unguarded commands. The push rules for dev and release and the --chat insertion move to the sentinel. | 1,600 to 1,750 | guard_test.go: TestRead (most rows), TestGuardWritingPrograms, TestGuardCopyLinks, TestGuardWholeFolders, TestGuardWritesThroughArguments, TestGuardFollowsFolders, TestGuardGitReadsElsewhere shrink or go with their claims; TestGuardPushDev and TestGuardPushRelease move to the sentinel. | Two guards answer for one action, and the old one is about 45% of the checks area. Against it: the shell-write analysis is a security property that review waves 2 to 5 examined. The integrator does not recommend this proposal unless the person accepts a weaker guard of shell writes. |
| Requirement facet | MOD1.9.2 (H1 to H3, P1), HUB1.4 | The module parts run in the hub daemon's own process, with no module host process. A part that crashes takes the hub down, not only the module host. | About 450 | forward_test.go, the module host tests of the module and cmd suites, TestHostPartsAreTheModulesParts; the MOD1.9.2 claims on process isolation go. | A large gain. Against it: the isolation of faults is lost, and no evidence shows that it is not needed. Not recommended. |
| Requirement facet | VC1.1 B7, SP10 (the kept git cat-file process) | Show and Files start one git process per call, and do not keep one alive. Reads are slower on large trees. | About 190 (and about 85 test lines) | TestKeptStartsOnFirstRead, TestKeptEndsOnClose, TestKeptRestartsOnceWhenItsPipeBreaks; the B7 and SP10 performance claim. | SP10 measured a real speed gain. Not recommended unless a profile shows that the reads do not matter. |
| Requirement facet | VC2.1, VC2.2, VC2.3, records R2 and R3 | The checkpoint, resume, gate push and records of vc, and ServeIssues, retire. No program reaches them today; only their tests do. | About 750 (and about 1,050 test lines) | The tests of these parts in internal/vc. | No program imports them. The person decides whether they are planned function or not. |

### Behaviour differences found after a merge

Step 11 (the option grammar table of the old guard) reads three command forms differently. No test covered them.
The integrator keeps step 11 and asks the person to confirm the three cases. Each case now has the reading that git
or the program itself has.
- `rsync --link-dest DIR` (with a space) is now read as a link, as `--link-dest=DIR` was already. The guard reads more.
- A value joined to its short option (`git push -ofoo`) no longer takes the next word as its value too. The next
  word is now read as an argument, as git reads it.
- In a cluster of short options, the guard now reads every letter (`install -dm 755`). The guard reads more.

Step 15 (the sedoc gate on CUE) stopped naming the mark of a wrong criterion key in a candidate that is not the
datum. Step 17 restores it, and the test TestWrongKeyNamesItsMarks now pins it.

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

The implementation stopped after step 19, on the person's order. Nothing more is merged here.
The rest of the plan runs as ten rewrite spikes, RD1.1 to RD1.10, in ch7/i2/research/half-spikes/. Each spike file
stands alone: packages, lines today, target, moves, steps, gates, risks, done, branch and estimate.
The whole plan for the person is in ch7/i2/research/half-design-input.md.
The branches of the helper agents (half-*, half2-*) were local to the cloud container. Their merged steps are in
this branch; the rest of their work is not kept, except as moves in the spike files.

## Steps

| Step | What was removed or merged | Prod before | Prod after | Test before | Test after |
|---|---|---|---|---|---|
| 0 | Baseline on claude/happy-tesla-va0d5i-night. | 52,778 | 52,778 | 50,504 | 50,504 |
| 1 | Removed five functions that nothing calls, also no test: install.File, install.Installed, msg.sortedKeys, resolve.Owner, Benchmark.Advice. | 52,778 | 52,742 | 50,504 | 50,504 |
| 2 | Group app: one shared start package for se, se-hub, se-hook and runme (environment, home, own path, hub doors, daemon run). Guard calls shell.Program instead of its copy. Vale names its sentence struct once; guidance keeps one corrections struct. | 52,742 | 52,629 | 50,504 | 50,504 |
| 3 | Group learn: standard library sorts and contains instead of hand-written helpers. One JSON walk in agent/notes; one session-start source parse in bridgehead. statusbar.Refresh takes the notes (RefreshNotes gone). Shared format, api-call and RAID readers in learn; shared aria helpers in tests/pages. | 52,629 | 52,531 | 50,504 | 50,504 |
| 4 | Group work: two helpers carry the lock, find and log of the fake issue host. work/plan uses the state labels of issues; one ask check in log. sedoc uses maps.Keys, a generic getter and the JSON Pointer reader; one commit reader in work; private uses slices and utf8. | 52,531 | 52,401 | 50,504 | 50,504 |
| 5 | Group state: one step lookup for checkpoints, steps and se change add; one layer merge in settings.Resolve. cli calls resolve.Distance; cli.Timer is an alias of resolve.Timer. | 52,401 | 52,376 | 50,504 | 50,504 |
| 6 | Reverted the shared start package of step 2. It used os outside a main, which the boundary rule (AT1.5 B10) refuses: TestTodaysTree failed. The step 2 gate did not select that tree-wide test; the gate now always runs it. | 52,376 | 52,460 | 50,504 | 50,504 |
| 7 | Group checks: one Go-file walker and one finding builder in boundary; standard library key sorts in verdict; one remedies helper in internal/land. There is one change tracker and one state hash in testsel/background; internal/land uses testsel.Brief. | 52,460 | 52,362 | 50,504 | 50,504 |
| 8 | Group io: one three-way merge and one commit reader in the vcs fake and real; one exit-code reader in programs. One lock helper in osdoor; one dialect for real and fake harness. statedir and logfile use files.Replace and files.Create. forge Get reads through the page cache. Dead Taught and Writer.Err are removed. Shared lookups in vc. vc/worktree kept as before: os.DevNull breaks the boundary rule. | 52,362 | 52,159 | 50,504 | 50,504 |
| 9 | Group items: the Bases lexer places each token at once, so the second placing pass is gone. Standard maps helpers and one Markdown path filter in items. One findings-union writer (templates.Union) for items and templates; one link replacer in items/values. | 52,159 | 52,025 | 50,504 | 50,504 |
| 10 | Group hub (steps 1 to 4 of the hub agent, still running): one in-memory router for the fake hub and the static router. One way to open a bus; one join of a module program; one NATS subscribe; one token rule for the daemon and the fake hub. | 52,025 | 51,889 | 50,504 | 50,504 |
| 11 | checks (phase 2): one grammar table and one option reader (options.go) replace the old guard's per-program option parsers. These were for writers, curl, wget, tar, unzip, sed, sort, uniq, links, rsync, prefixes, git subcommands. Full suite green. Readability choice: the grammar table puts two or three short map entries on one line. It is data, and one entry per line would add about 25 lines without making it clearer. | 51,889 | 51,502 | 50,504 | 50,504 |
| 12 | io (phase 2): the vcs fake rewritten on one commit graph with full ref names; worktree.go folded into it. The contract test's adapter reads the new ref names (no check removed). Full suite green. | 51,502 | 51,408 | 50,504 | 50,502 |
| 13 | flow (phase 2): the Go test adapter of testsel rewritten with the contract shortcut folded in (contract.go gone). work reads vc/read answers through one decoder; the work/state writer has one read loop. Full suite green. | 51,408 | 51,264 | 50,502 | 50,502 |
| 14 | state (phase 2): one read of a settings layer for the chat file and se.yaml; the config verbs as one switch. Full suite green. | 51,264 | 51,181 | 50,502 | 50,502 |
| 15 | sedoc (phase 2): the write gate validates a document with CUE instead of field-by-field checks; the JSON Patch code rewritten. Full suite green. | 51,181 | 51,109 | 50,502 | 50,502 |
| 16 | hub (steps 5 and 6 of the hub agent): small clones in module, hub, kit, fakehub and mcp; hub.Kept replaces fakehub's copy of keptBus. Full suite green. | 51,109 | 51,076 | 50,502 | 50,502 |
| 17 | sedoc and issues: one argument struct and one read path for the four sedoc requests; slices idioms in issues. The gate again names the mark of a wrong criterion key as unknown, as before step 15. That is the walk of the old gate, run once after the CUE passes. The new test TestWrongKeyNamesItsMarks pins it. Proposals added to the log: settings wording, manifest refusals, retiring the old guard, the log/read filter. | 51,076 | 51,083 | 50,502 | 50,525 |
| 18 | checks: one rule signature and one files-list lookup in the guard. Full suite green. | 51,083 | 51,066 | 50,525 | 50,525 |
| 19 | items/filter rewritten: one Node struct instead of nine node types. There is one regexp lexer and one Pratt parser for the Bases and short forms, and one table of about 45 functions and methods. Full suite green, with the 50,000-item cost test. Readability choice: Node.Kind is a string and Kids is indexed, documented in a table on Node. Behaviour changes on malformed filters only. A wrong arity is now a run error (it was false). Run-error texts, which are never shown, changed. Odd record values are normalized through JSON. | 51,066 | 50,473 | 50,525 | 50,526 |
