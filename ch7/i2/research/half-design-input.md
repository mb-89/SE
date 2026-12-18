# Half the code: design input

## Bottom line

SE has 50,473 lines of production Go code today. The goal is 26,389 or fewer. The start was 52,778.
Steps 1 to 19 removed 2,305 lines. Each step passed all gates.
Ten rewrite spikes (RD1.1 to RD1.10) carry the rest. Together they remove 24,129 lines. Then SE has 26,344
lines, 45 below the goal.
Each spike rewrites a package area fresh from its tests, at 41% of its size. No function may be lost.
The risk is high. The agents of phase 2 rewrote parts of each area, and each agent reported that 41% is not
reachable without a change of what SE does. The spikes test this claim with a full rewrite. A spike that stops
short reports what blocked it.
Some changes of what SE does would remove much code. They are proposals for the person, below. None is made.

## All moves

The unwired packages keep their size: 9,246 lines (see "Low value, high cost"). Every other package goes to 41% of
its size today. The spike files are in ch7/i2/research/half-spikes/.

| Move | What | Prod lines before | Prod lines after | Gain | estimate_min |
|---|---|---|---|---|---|
| Steps 1 to 19 | Trims and first rewrites, merged and pushed (ch7/i2/research/half-the-code.md) | 52,778 | 50,473 | 2,305 | done |
| RD1.1 | Rewrite the hub, the module SDK and the message kit at 41% of their size | 6,305 | 2,616 | 3,689 | 600 |
| RD1.2 | Rewrite the I/O doors at 41% of their size | 5,479 | 2,271 | 3,208 | 600 |
| RD1.3 | Rewrite the guard and its shell reader at 41% of their size | 5,141 | 2,135 | 3,006 | 540 |
| RD1.4 | Rewrite the settings, the registry resolver and the command line at 41% of their size | 4,829 | 2,005 | 2,824 | 480 |
| RD1.5 | Rewrite version control, the work queue and test selection at 41% of their size | 4,804 | 1,995 | 2,809 | 480 |
| RD1.6 | Rewrite the app, the mains, the installer and the process model at 41% of their size | 3,655 | 1,512 | 2,143 | 420 |
| RD1.7 | Rewrite the test runners, the page checks and the benchmark tools at 41% of their size | 3,594 | 1,485 | 2,109 | 420 |
| RD1.8 | Rewrite the document component, the issues sync and the log at 41% of their size | 3,508 | 1,457 | 2,051 | 360 |
| RD1.9 | Rewrite the learning element and the agent binding at 41% of their size | 2,408 | 997 | 1,411 | 300 |
| RD1.10 | Shrink the filter language package to 41% of its size | 1,504 | 625 | 879 | 180 |
| Sum | | 52,778 | 26,344 | 26,434 | 4,380 |

The gains of the spikes are targets, not measured cuts.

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

## Proposals to change what SE does

These are proposals only. The person decides on each. A higher level needs stronger evidence: a facet of one
requirement needs a large gain and a small loss; a whole use case needs a very large gain; a value proposition
almost never. No proposal is counted in the moves above. An accepted proposal makes its spike easier.

| Level | ID | What changes for the person | Lines gained | Tests and claims that change | Why the gain justifies it |
|---|---|---|---|---|---|
| Requirement facet | LOG1.2 R6 (the log/read filter) | log/read takes the full filter language of items/filter. The refusals "only \"and\" joins terms yet", "brackets are not read yet" and "regular expressions are not read yet" go away: the person can use or, brackets and patterns in a log filter. | About 90 | The filter refusal cases in internal/log/read_test.go change to cases that match. | R6 calls its subset temporary, "until IT3.1 is built". IT3.1 is built (internal/items/filter). One filter language for the log and the items removes the second parser. |
| Requirement facet | C04, ST1 (F11.e, MOD1.13): settings messages and placement | A wrong value or an unknown key in se.yaml or the chat settings is refused in the wording of the Settings element, not of state (for example "se.yaml sets x to v; expected: x takes ..." for "x takes true or false"). A module's key under the wrong module in se.yaml is refused, as the Settings element does today; state accepts it now. | 250 to 300 | state/config_test.go (TestUnknownKeyClosest, TestConfigNamesTheWrongWord, TestSettingsAreYAML, TestOldPlaceNotRead), state/seyaml_test.go, the settings lines of the release tests of E8 (push and release). | Two resolvers of one thing, and they already disagree on placement. One resolver removes state's parser, its closest-word search and its text conversion of values. |
| Requirement facet | MF1.1 (the refusal form of a broken module.yaml) | The cause and remedy of a broken module.yaml follow the CUE error, with the field path written as commands[0].purpose. The remedies per field, such as "give X a text", are lost. The example in MF1.1.md changes. | 100 to 150 (about 70 lines of CUE added) | manifest_test.go checks only that the refusal names the field; most cases stay. | A schema that CUE checks replaces a hand-written validator. The loss is the wording of a remedy, for the developer of a module only. |
| Use case | C29 (uses 7, 8, 10, 11), C04 error 3, Q16, CR-7 G2 and G3, E6 b1 | The old guard (checks.Guard) retires; the sentinel (internal/guard) answers every tool call. The sentinel gets a small files rule: writes of Write, Edit, MultiEdit and NotebookEdit and plain shell redirects outside the repository or the temp folder, or to se.yaml or .se/sessions/. The person loses the deep reading of what a shell command writes: the targets of cp, mv, ln, rsync, tar, curl, wget, find -delete and sed w; links to outside the repository; the removal of a folder that holds the settings; git -C and --work-tree outside the repository; git config --global; and the log of unguarded commands. The push rules for dev and release and the --chat insertion move to the sentinel. | 1,600 to 1,750 | guard_test.go: TestRead (most rows), TestGuardWritingPrograms, TestGuardCopyLinks, TestGuardWholeFolders, TestGuardWritesThroughArguments, TestGuardFollowsFolders, TestGuardGitReadsElsewhere shrink or go with their claims; TestGuardPushDev and TestGuardPushRelease move to the sentinel. | Two guards answer for one action, and the old one is about 45% of the checks area. Against it: the shell-write analysis is a security property that review waves 2 to 5 examined. The integrator does not recommend this proposal unless the person accepts a weaker guard of shell writes. |
| Requirement facet | MOD1.9.2 (H1 to H3, P1), HUB1.4 | The module parts run in the hub daemon's own process, with no module host process. A part that crashes takes the hub down, not only the module host. | About 450 | forward_test.go, the module host tests of the module and cmd suites, TestHostPartsAreTheModulesParts; the MOD1.9.2 claims on process isolation go. | A large gain. Against it: the isolation of faults is lost, and no evidence shows that it is not needed. Not recommended. |
| Requirement facet | VC1.1 B7, SP10 (the kept git cat-file process) | Show and Files start one git process per call, and do not keep one alive. Reads are slower on large trees. | About 190 (and about 85 test lines) | TestKeptStartsOnFirstRead, TestKeptEndsOnClose, TestKeptRestartsOnceWhenItsPipeBreaks; the B7 and SP10 performance claim. | SP10 measured a real speed gain. Not recommended unless a profile shows that the reads do not matter. |
| Requirement facet | VC2.1, VC2.2, VC2.3, records R2 and R3 | The checkpoint, resume, gate push and records of vc, and ServeIssues, retire. No program reaches them today; only their tests do. | About 750 (and about 1,050 test lines) | The tests of these parts in internal/vc. | No program imports them. The person decides whether they are planned function or not. |

## Behaviour differences found after a merge

Step 11 (the option grammar table of the old guard) reads three command forms differently. No test covered them.
The integrator keeps step 11 and asks the person to confirm the three cases. Each case now has the reading that git
or the program itself has.
- `rsync --link-dest DIR` (with a space) is now read as a link, as `--link-dest=DIR` was already. The guard reads more.
- A value joined to its short option (`git push -ofoo`) no longer takes the next word as its value too. The next
  word is now read as an argument, as git reads it.
- In a cluster of short options, the guard now reads every letter (`install -dm 755`). The guard reads more.

Step 15 (the sedoc gate on CUE) stopped naming the mark of a wrong criterion key in a candidate that is not the
datum. Step 17 restores it, and the test TestWrongKeyNamesItsMarks now pins it.
