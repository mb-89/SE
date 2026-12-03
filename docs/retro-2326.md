<!-- se:fleet -->
<!-- se:template se/retro 4.0.0 sha256:f50fd0bee3ca35a3f29fb6dba4e486e00d00e3f8ba884e19beb36d6082f59f70 -->
<!-- se:inputs retro {"actions":["comment.create","comment.edit"],"digest":"sha256:f50fd0bee3ca35a3f29fb6dba4e486e00d00e3f8ba884e19beb36d6082f59f70","fields":[{"heading":"1. Collect","kind":"text","name":"collect","required":true,"says":"Per project, what retro.py collect read: what came back, refusals, escalations, suite times, session costs, scripts run three or more times, planning misses, the field reports' answers to the standing questions (by question, so a gap the tooling questions name in two reports stands together and is a finding), and the last retro's classes measured again, rate before against rate now. SE's input: the retro asks the top-level SE session named in its prompt once, in one message, for a file of what SE saw go wrong, the local notes register with it; it does not wait for the answer. Read SE's file with the field reports and judge it by the same standard as every other piece of evidence; where SE did not answer, say so here."},{"heading":"2. Table of what happened","kind":"text","name":"timeline","required":true,"says":"The timeline in chapters of about six hours, then per step what went well, what it cost and whether a machine could do it; collect fills what the record says, the judge the rest."},{"heading":"3. The standing questions","kind":"text","name":"matrix","required":true,"says":"The matrix: each standing question against each chapter, a cell naming what answers it there; collect fills the field reports' answers, the judge the rest."},{"heading":"Answers to the standing questions","kind":"node","name":"answers","nested":{"actions":[],"digest":"sha256:09c882ede5d31a6812b0ca36529357616520a637eb7c4e5413ca9b78edfb7db3","fields":[{"heading":"What came back from real use since the last retro?","kind":"text","name":"real_use","none_ok":true,"required":true,"says":"What the person or a real run sent back: a refusal, a failure, a request. In a field report: what came back from running the work for real. \"None\" where nothing applies."},{"heading":"Which scripts did the AI write that a machine could own?","kind":"text","name":"machine_scripts","none_ok":true,"required":true,"says":"Each ad hoc script or command line written more than once, and the component that could own it. \"None\" where nothing applies."},{"heading":"Anything worth porting to other projects, or so bad we remove it?","kind":"text","name":"port_or_remove","none_ok":true,"required":true,"says":"What other projects should take over, and what should go. \"None\" where nothing applies."},{"heading":"Has the process gone stale?","kind":"text","name":"stale_process","none_ok":true,"required":true,"says":"A step that no longer earns its cost, or a rule nobody follows. \"None\" where nothing applies."},{"heading":"What would have stopped this from being produced at all?","kind":"text","name":"not_produced","none_ok":true,"required":true,"says":"The check, gate or rule that would have prevented the waste before it was made. \"None\" where nothing applies."},{"heading":"What did the shell do that a command could have done? Name it.","kind":"text","name":"shell_command","none_ok":true,"required":true,"says":"Each shell sequence an SE command could run, by its name. \"None\" where nothing applies."},{"heading":"Did anything local earn promotion upstream?","kind":"text","name":"promote_upstream","none_ok":true,"required":true,"says":"A local helper, rule or note that belongs in SE or in kern. \"None\" where nothing applies."},{"heading":"For each failed check, what rule would have caught it?","kind":"text","name":"failed_checks","none_ok":true,"required":true,"says":"Each failed check or test, and the rule that would have caught it earlier. \"None\" where nothing applies."},{"heading":"What goes well, and what makes it go well?","kind":"text","name":"goes_well","none_ok":true,"required":true,"says":"What worked, and the cause that made it work. \"None\" where nothing applies."},{"heading":"What goes badly, each with its moment in the log?","kind":"text","name":"goes_badly","none_ok":true,"required":true,"says":"All friction, including waiting, polling, limited tooling, workarounds and retries, even when resolved: each with its log line, commit or comment, impact and outcome. Explain any polling fallback: no event interface, its narrow scope and bounds. \"None\" only when there truly was none."},{"heading":"What do the thoughts say that the actions do not?","kind":"text","name":"thoughts_actions","none_ok":true,"required":true,"says":"Where the reasoning and what was done part ways. \"None\" where nothing applies."},{"heading":"Start, stop, keep, more, less.","kind":"text","name":"start_stop","none_ok":true,"required":true,"says":"One line each: what to start, stop, keep, do more and do less. \"None\" where nothing applies."},{"heading":"Which rule, prompt or tool made each bad output, and what change stops it?","kind":"text","name":"bad_output_cause","none_ok":true,"required":true,"says":"Each bad output, the rule, prompt or tool behind it, and the change, with its target file. \"None\" where nothing applies."},{"heading":"What took the longest, and why?","kind":"text","name":"longest","required":true,"says":"The step that took the most time in this run, how long it took, and its cause. Always answered: there is always a longest step."},{"heading":"What tool did you wish was present: in SE, kern, the project, or anything outside our tooling?","kind":"text","name":"wished_tool","required":true,"says":"Each tool, command, helper, data field or template whose presence would have made this run short, and where it belongs: SE, kern, the project, or something outside our tooling to add to it. Name each other place where the same gap probably costs time. Always answered: say where nothing was missing and why."},{"heading":"Tooling starfish: what should our tooling start, stop, keep, do more of and do less of? Removals count too.","kind":"text","name":"tooling_starfish","required":true,"says":"One line each for our tooling (SE, kern, the project's own and anything we use beside them): start, stop, keep, more and less, a removal among them where something should go. Always answered."}],"kind":"block","name":"standing-questions","reader":"fleet","rules":{"duplicate":"off","required":"refuse"},"says":"The standing questions every retro, overhaul and field report answers, one section each.","tags":["retro","field-report"],"terms":[{"plain":"a separate checkout of the repository","term":"worktree"},{"plain":"SE's background service","term":"kern"},{"plain":"the path through which a cloud session reaches GitHub","term":"relay"},{"plain":"the one place that talks to that outside thing","term":"door"},{"plain":"the recorded test result","term":"verdict"},{"plain":"the worker's report in the pull request","term":"field report"},{"plain":"SE's sessions","term":"fleet"},{"plain":"the steps a session runs for a command","term":"hand-off"}],"version":"2.0.0"},"node":"standing-questions","pin":"2.0.0","required":true,"says":"The retro's answer to each standing question over the whole window, one `### \u003cquestion\u003e` each; \"None\" where nothing applies."},{"heading":"4. Classes and homes","kind":"text","name":"classes","required":true,"says":"One cause and one fix per class, its home the first that holds in the order check, refusal, gate, prefill, checklist line, command, setting, sentence, and each class checked against the tree: fixed, past or open."},{"heading":"5. The person decides","kind":"text","name":"decisions","required":true,"says":"The report goes up first, moving the issue to report state as soon as the findings table stands; only then is a lean deck built. The report records each finding as open; the standalone deck carries the person's answer, so preparing the report does not wait on it."}],"marker":"\u003c!-- se:retro-report --\u003e","name":"retro","order":20,"reader":"fleet","rules":{"duplicate":"off","required":"refuse"},"says":"A retro's report and its draft: the five steps, the standing questions nested in step 3.","tags":["retro"],"terms":[{"plain":"a separate checkout of the repository","term":"worktree"},{"plain":"SE's background service","term":"kern"},{"plain":"the path through which a cloud session reaches GitHub","term":"relay"},{"plain":"the one place that talks to that outside thing","term":"door"},{"plain":"the recorded test result","term":"verdict"},{"plain":"the worker's report in the pull request","term":"field report"},{"plain":"SE's sessions","term":"fleet"},{"plain":"the steps a session runs for a command","term":"hand-off"}],"version":"4.0.0"} -->

# Retro draft for #2326

## 1. Collect

<!-- collect: Per project, what retro.py collect read, what came back, refusals, escalations, suite times, session costs, scripts, planning misses, field-report answers, and prior classes; SE's input is evidence and the run does not wait for an answer. -->

Frozen inputs: retro 4.0.0, standing questions 2.0.0, judgment 1.0.0, deck 3.0.0 and decision 2.0.0; no template was changed.

The collector was not run again: its first run was stopped after its last visible line (93 of 93 landing check-run reads, 15 s) with its stalled step unknown and no payload saved. This run continues the judged draft of 2 Dec.

Sources read: SE's night report of 2-3 Dec with measured numbers; the owner's 17 open retro notes and SE's four observations, handed over in this run's prompt (SE was not asked again; the integrator was busy and was not asked); the field reports of #2327, #2331, #2333, #2334, #2335, #2339, #2341, #2343 and #2345; the five earlier reports and SE's input of 2 Dec. Main is 4bd75932.

Suite times: the full battery was aborted after 91 min with 67 processes (22:59), then passed in 777.9 s, 3633 passed, 0 failed, 0 warnings (#2343); landing pytest 215.6 s and 224.7 s. Escalations: none. Refusals: `backlog file` refused the retro-shape drafts three times; the integrator's field report was refused by SE's own rules.

## 2. Table of what happened

<!-- timeline: The timeline in chapters, then per step what went well, what it cost, and whether a machine could do it. -->

| chapter | event | duration | outcome |
|---|---|---|---|
| 2 Dec day | #2327 landing (filing open, wrk-014, temporary battery bypass); retro-shape drafts refused three times; this retro's collector stopped | landing over 30 min; commits minutes each | landed 16:28; issues #2328-#2330 filed 16:42 |
| 2 Dec evening | commit speed #2331, godmode #2333, impact selection #2334, template speed #2335 delivered; hosted CI outage from about 16:50; integrate waited 60 min and was stopped (19:05); stack landed 20:40-21:11 | about 4 h, of which about 3 h blocked by the outage | commit 94 s to 8 s; templates 6-29 s to under 1 s |
| 2-3 Dec night | battery with the bypass removed ran 91 min silent and was aborted (22:59); #2339 observability, #2341 C library removed, #2343 battery fast, #2345 blocking doors | 22:59 to 08:32 | battery 13.0 min, 0 failures, 0 warnings; main 4bd75932 |

| step | chapter | what went well | what it cost | can a machine do it |
|---|---|---|---|---|
| commit | evening | measured, 94 s to 8 s | about 40 min probing | yes: `se hooks time` |
| land | evening, night | one landing per delivery once CI was back | 30+ min for #2327; a temp worktree each time | yes: one Go `se land` |
| battery | night | resumable verdicts, 13.0 min | 91 min silent before | yes: span logging, process cap |
| renormalize | night | found by the byte tests | one failed landing battery | yes: automatic renormalize |

## 3. The standing questions

<!-- matrix: The matrix: each standing question against each evidence chapter, each cell naming what answers it. -->

| question | se-input | available-reports | integrator-update | unrecovered-window | night | notes |
|---|---|---|---|---|---|---|
| real_use | SE reports slow readiness and re-syncs, a wrong-target delivery caught before publication, and requests for accountable testing and faster work. Exact incident dates and issue mapping are not supplied. | Five available reports describe filing friction, test setup/compiler friction, a Windows replay mismatch, and bounded or stopped test runs. Their membership in this retro window is unverified. | no evidence: the integrator update does not add a real-use event or its date. | no evidence: the stopped collector left no persisted payload or draft from which to recover the complete window. | Eight landings (#2331, #2333, #2334, #2335, #2339, #2341, #2343, #2345) on a real night's queue. The bypassed battery hid 11 red tests on main (found in #2339) and about 110 Windows failures (fixed in #2343); Linux CI found `.githooks/se-binary` committed as 100644 (#2343). | The owner, 2 Dec: "absolutely insane how long this landing takes" (#2327 over 30 min) and "This was a terrible day. We got nothing done." The supporting C library "is supposed to go out". A public session's GitHub MCP server pointed at a non-public host. |
| machine_scripts | SE asks for retro markers and metadata to be generated, but no repeated hand-written script is identified. | no evidence: the five reports do not establish repeated ad hoc scripts, and their window association is unknown. | no evidence: the integrator update does not identify a repeated script. | no evidence: the collector's script inventory and transcripts were not recovered. | Hook timing loop (#2331: `se hooks time`); scratch-origin setup written twice (#2333); impact measure script run five times (#2334: `suite --dry-run`); PowerShell template timing loop (#2335: `se bench`); bounded sample runner and driver (#2339: `suite --sample --wall`); before/after timing on origin/main typed three times (#2341: `suite --at <ref>`); per-check hygiene timing and failing Go test lines (#2343: `se hygiene --times`); three ad hoc Python edit scripts (#2345). | A land is a hand-built chain of git, `work_tickets.py suite`, a pinned se binary and `work_tickets.py accept` (note 16). Agents commit with hand-written git lines (note 17). |
| port_or_remove | SE asks to remove the compiler-dependent test helper and compare requirements with the declared toolchain; this is not a request to replace all Python tests with Go. | A report mentions a test helper that requires a C compiler; its exact implementation file is not located in the preserved evidence. | no evidence: the integrator update does not name a helper for removal or porting. | no evidence: no complete issue-to-report mapping or implementation inventory was saved. | Removed: the C library libse with cgo and zig (#2341, cold engine build 156 s to 36.5 s) and the battery bypass (#2343). To port: work_tickets.py integrate and suite into Go (the owner's order, step 5). | The owner, 2 Dec: "we should have 1 built-in command ... in our Go code and not in Python" and "get rid of all these Python scripts". work_tickets.py is over 11,000 lines and belongs in the port. |
| stale_process | SE asks to restore a local retro-notes register, generate report metadata, avoid broad turn-start reads, and keep public issue text separate from local notes. | no evidence: the reports do not establish whether these steps were followed throughout the window. | no evidence: the integrator update does not report whether this process was stale. | no evidence: the complete run history and transcripts were not recovered. | The throwaway worktree per landing in %TEMP% (`se-starting-tree-*`) costs a fresh checkout and cold reads every landing; the owner removes it (note 5). The 60 min integrate wait during the hosted CI outage (19:05) no longer earned its cost. | The throwaway temp worktree per landing goes away, the owner's decision (note 5). SE turned the owner's remarks into work and delayed the #2327 unblock (note 9). |
| not_produced | SE requests a focused short gate for small changes, docs-only retro/report delivery without a work issue or CI, and automatic local test execution when hosted runners are absent. | One report describes a false-positive template rule that blocked filing; another describes the compiler-dependent test setup. Window membership is unknown. | no evidence: the integrator update does not identify a gate that would have prevented a produced artifact. | no evidence: no retained collector data establishes which gate blocked each window item. | A check that refuses a new toolchain would have kept libse out (#2341). A mode check on committed hook files would have caught `.githooks/se-binary` 100644 before Linux CI (#2343). An automatic renormalize of the main checkout would have kept 123 stale CRLF files from failing 3 plugin tests (#2343). | Nothing checks that a change adds a toolchain (note 3). `backlog file` refused the retro-shape drafts three times for missing `## Steps` and `## Check`, which the draft never stated (note 4). The integrator's field report was refused by rules its template did not state (note 8). |
| shell_command | no evidence: no specific repeated shell sequence is named in the supplied notes. | no evidence: the reports do not preserve a complete command history for this question. | no evidence: the integrator update does not describe a shell sequence. | no evidence: shell transcripts and command inventory were not recovered. | Raw `git push` in a scratch e2e (#2333, refused); `python -` (#2345, exit 9009, retried through uv); PowerShell `Set-Content` and `>` writing BOM and UTF-16 (#2334, #2343); bare pytest before the test door existed (#2333, #2334, #2335). Commands that own them: the git door's land, `work_tickets.py suite`, the shell door's refusals (#2345). | Commits by raw git command lines instead of a door operation (note 17); a land assembled by hand (note 16); agents never run a regenerate step, a generator door does (note 10). |
| promote_upstream | SE requests one Git/GitHub door and safe read caching, but no local helper is identified for promotion. | no evidence: no helper was judged for promotion in the retained report summaries. | The closed #1074 built scripts/git_door.py without a read cache. A sibling REST client already uses ETags, but retro collect/bless do not use that cache. Related open issues are #1924, #1851, and #2319; no duplicate was filed. | no evidence: the collector payload and local-use inventory are unavailable. | Learnings landed in SE: stubs named as PATH finds them, never clear a process-wide cache, time a binary from the tree store, decorators stay with their test, register commands in the component tuple (#2333, #2334, #2335, #2343). | SE once wrote a rule into a local instructions file that automation overwrites (note 10): rules live only in version-controlled rule notes. |
| failed_checks | SE says failures on main remain failures and must be fixed; skipped tests must be reported as waived, never passed, while public-data/security checks stay mandatory. | Reports include a Windows replay mismatch, compiler-dependent test setup, failures with the same test IDs on compared trees, and a complete-suite attempt stopped without final counts. None is excused by comparison or timeout; window association is unknown. | no evidence: the integrator update does not report a failed check. | no evidence: the collector did not preserve the complete check results or window mapping. | 11 red tests on main hidden by the bypass (#2339); about 110 Windows failures (#2343); 3 plugin byte tests failed on stale CRLF (#2343 landing); hooks broken on Linux by mode 100644 (#2343 CI); checkout-snapshot tests failed while files were edited during a run (#2339, #2341); gate_test.go pinned an old refusal text (#2345). Rules: no bypass without a lease (godmode, #2333), canonical forms (finding), mode check (finding). | 123 stale CRLF files failed 3 byte-for-byte plugin tests (note 1). `.githooks/se-binary` without its executable mode broke Linux hooks; only CI caught it (SE). |
| goes_well | A wrong-target delivery was stopped before content was published; SE also provided a neutral research summary and private follow-up draft. | Some reports record successful focused checks and bounded follow-up after fixes; their window membership is unverified. | The integrator identified existing read-cache work and related issue references; no duplicate issue was filed. | no evidence: the full window's successful outcomes and their causes were not recovered. | Measured fixes with before and after numbers on every landing; impact selection picked 1 to 84 of 124 test files for a one-file change (#2334); the full battery passed 3633 tests in 13.0 min with zero failures and zero warnings (#2343); landings went one per delivery once hosted CI was back (20:40 to 21:11). | The owner set an order for the work (note 12) and SE ran it in that order overnight: commits fast, a shell door that blocks, then logging, block-list proof and fewer scripts. |
| goes_badly | The collector stopped after a 93/93 check-run progress line with no saved payload; later processing stages remain unproven as the stall location. SE also reports slow document calls and time spent on local work. SE reports about 12 Python-started component servers per session and about 50 Python processes across the standard and public checkouts. An orphaned session-hook process hung 18 minutes without a timeout and blocked an integrator commit. | Reports describe long or stopped suite runs, the compiler prerequisite, and a Windows replay mismatch; active times and exact window association are unknown. | Retro GhDoor and delegation start gh once per request without the sibling REST client's ETag cache; that existing cache therefore does not speed retro collect/bless. | no evidence: later collector stages, issue outcomes, metrics, usage, transcripts, and per-step timings were not persisted. | 19:05 integrate waited 60 min on hosted CI during its outage. 21:17 to 22:59 the battery ran 91 min with no visible progress and 67 processes, aborted by the owner. 04:24 3 plugin tests failed on 123 stale CRLF files. 05:19 Linux hooks broken by a mode bit. #2343 run 2 hung 15 min at 124/126 files before the log showed it. #2335 libse took 497 s cold with zig. | The battery ran 90 min with no visible progress and 67 to 76 processes (note 2). The 60 min integrate wait was polling; SE stopped it (SE). An archived chat kept running and wrote the same worktree as its replacement (SE). Hidden multi-pass model phases cost minutes per turn (SE). |
| thoughts_actions | no evidence: the supplied notes do not include a complete thought/action transcript. | no evidence: the five summaries do not establish thought/action differences across the window. | no evidence: the integrator update does not provide a thought/action transcript. | no evidence: session transcripts were not recovered. | #2345: the second suite run reran 3140 tests and `./agreement` because the tree changed; the worker judged it sensible and ran on, though a selection by change would have run less. #2341: an -n 8 timing spread was read first as a regression, then measured as host contention. | The owner, 2 Dec: "overhead" is no explanation; other hosts run the same work without these problems, so the slowness is in SE's design on this host (note 5). |
| start_stop | Start targeted timing, a short focused gate followed by the full suite, a bounded exact-tree waiver, automatic runner detection, generated retro metadata, local notes, safe caching, and visible event-driven coordination. Stop manual metadata, repeated broad reads, unnecessary repeated builds, and uncapped repeated sends. Keep clean-main and public-data/security checks; do more focused validation and fast re-syncs; do less waiting on a full local suite for every small change. | The reports support bounded focused follow-up and preserving failure evidence; they do not establish a complete window-wide starfish. | Route retro reads through the cached door; retain ETag freshness and pagination, and never cache writes. Related existing issues: #1924, #1851, and #2319. | no evidence: the complete set of window answers was not recovered. | Start: logging spans with stats; landing in place. Stop: temp worktrees per landing, hand-run timing loops. Keep: field reports with measured numbers, godmode as the one bypass. More: impact selection. Less: Python and shell steps per landing. | Start: the progress rule, a Go logging module, fix-don't-refuse. Stop: polling, temp worktrees, Python per hook. Keep: the owner's order. More: Go verbs from logged ad hoc scripts. Less: refusals of format details. |
| bad_output_cause | SE reports a wrong delivery target, but no content was published; the cause was host selection. The requested cure is pre-write target validation, not a public disclosure of the private destination. SE also reports that automation overwrote a rule in a local instructions file outside version control; the requested generator door must block all writes to generator-owned outputs, with the rule kept in version-controlled notes. The same door-boundary gap leaves agent shell commands able to use raw git outside the door. The existing shell door is bypassed by agent shells, so no blocklist governs their raw git/gh commands. | A report attributes a filing block to a false-positive template heading rule; other reports identify compiler and Windows fixture friction. Their window association is unverified. | no evidence: the integrator update does not identify another bad output or its cause. | no evidence: the full issue and output record was not recovered. | Hook file committed without its executable mode: the commit path does not check modes; change: a mode check in components/checks. Stale CRLF in the main checkout: nothing renormalizes after a .gitattributes change; change: renormalize on merge and normalize before byte compares. | Refusals of drafts and reports the templates never stated (notes 4, 8): the template's draft output lacks its checker's rules. Format refusals (note 11): writers emit different forms and checks compare raw bytes. |
| longest | Unknown for active work: one reported timer exceeded 3,600 seconds including a host pause. Separately, ten template calls were reported at 5-9 seconds each (about 75 seconds total before a network call), and local work consumed a 60-second budget. These do not establish antivirus causation or identify the longest productive step. | The reports give no comparable per-file or active-time measurements; one full-suite attempt was stopped without a final duration and verdict. | The cache update identifies a repeated gh process per retro/delegation request but gives no measured duration for those calls. | no evidence: no active-time, per-test, per-step, or host-pause record was saved. | The battery: 91 min aborted (22:59), then 13.0 min after #2343. Per worker: libse cold build 497 s (#2335), about 110 Windows failures 45 min (#2343), commit probing about 40 min (#2331). | The #2327 landing, over 30 min (note 7); commits of minutes each because every hook started uv/Python and built the Go binary (note 17). |
| wished_tool | SE wants per-file test seconds, whole-landing step times, automatic runner selection, a quick small-change path, fast update/re-sync, one Go build per run, one Git/GitHub door, and read caching with sound freshness/invalidation; writes must always execute. For performance, measure with protection on first, reuse supported caches, evaluate an approved Dev Drive if permitted, and use exclusions only as a last resort after explicit review. SE also reports that #1074's scripts/git_door.py and fake are used only by SE scripts; agents lack commit/branch/land operations and bypass the door with raw git because des-018 does not cover agent shell commands. SE also states that the shell itself must be a door whose blocklist enforces other doors' forbid lists. scripts/shell_door.py exists, but agent shells do not run through it or kern, so the blocklist does not apply; the proposed root fix is to run agent sessions under kern. SE requests one Go kern serving all components in each agent's own context (one kern per session is acceptable if needed), no Python component servers, and a timeout on every hook. Agents should run under kern so its shell door enforces other doors' forbid lists. | The reports show demand for focused checks and bounded timing, but no per-file measurements or runner-availability result. | Use the existing cached GitHub REST door for retro reads. #1074 has no read cache; related existing issues are #1924, #1851, and #2319. The cached door does not apply to retro collect/bless today. | no evidence: the collector's tooling inventory and cost data are unavailable. | `suite --at <ref>`, `suite --dry-run`, `suite --failed-only`, `suite --only <package>`, `suite --sample --wall`, `se hooks time`, `se bench`, `se hygiene --times`, a git door call with stdin (kern), a field-report section setter. Several reports name the same gap: the suite's options for focused and comparative runs. | A Go logging module of spans with `se log stats` and `se log trace` (note 13): "if we had proper logging, we wouldn't have to measure this by hand" (note 14). One built-in land verb (note 16). A shell door that logs every ad hoc script with a command that extracts them (note 12). |
| tooling_starfish | Start instrumentation, focused gates, a bounded exact-tree waiver, generated metadata, and local notes. Stop repeated broad reads without progress. Keep public-data/security checks, clean main, and visible sessions. Do more fast updates, safe caching, targeted event-driven reads, and explicit failure reporting. Do less repeated builds, unnecessary full local suites, and unbounded retries. | Some reports demonstrate focused checks and bounded follow-up; no complete starfish was retained. | Start routing retro reads through the existing cached door; preserve ETags, pagination, and freshness, and keep writes uncached. | no evidence: complete window transcripts and tool-use data were not recovered. | Start: per-step timing everywhere, a focused Go package run. Stop: the C library (removed), the bypass (removed), %TEMP% binaries. Keep: resumable verdicts, impact selection, godmode. More: Go verbs. Less: Python interpreter starts per hook and per landing. | Start: generator door, logging, progress for anything over 1 s. Stop: the C library, temp worktrees, refusals that know their fix. Keep: godmode with only the public-term check. More: one kern. Less: Python component servers. |

## Answers to the standing questions

<!-- answers: The retro's answer to each standing question over the whole window, one heading each; unknown where evidence is missing. -->

### What came back from real use since the last retro?

The owner, 2 Dec: "absolutely insane how long this landing takes" and "This was a terrible day. We got nothing done." The night's eight landings found 11 red tests and about 110 Windows failures hidden by the bypass, broken Linux hooks and stale CRLF in the main checkout. A public session's GitHub server pointed at a non-public host.

### Which scripts did the AI write that a machine could own?

Timing loops for hooks, templates, hygiene and before/after suites; a selection dry run; a bounded sample runner; scratch-origin setup; a hand-built land chain. Owners: `work_tickets.py suite` options, `se hooks time`, `se bench`, `se hygiene --times`, and a Go `se land`.

### Anything worth porting to other projects, or so bad we remove it?

Removed: the C library (#2341) and the battery bypass (#2343). To remove: the temp worktree per landing, Python component servers. To port: work_tickets.py into Go.

### Has the process gone stale?

The temp worktree per landing and waiting on hosted CI no longer earn their cost; SE turning remarks into work delayed queued work.

### What would have stopped this from being produced at all?

A toolchain check (libse), a mode check (hook file), automatic renormalization (CRLF), templates that state their checkers' rules (refused drafts and reports).

### What did the shell do that a command could have done? Name it.

Raw git commits and pushes (door operations), hand-built lands (`se land`), bare pytest (`work_tickets.py suite`), Set-Content and `>` writes (one canonical writer).

### Did anything local earn promotion upstream?

Tonight's learnings landed in SE with their pull requests; rules stay in version-controlled rule notes, never in local instructions files.

### For each failed check, what rule would have caught it?

Hidden red tests: no bypass but a lease (godmode). CRLF byte tests: canonical form and normalize before compare. Linux hooks: a mode check. Snapshot tests during edits: the existing learning. Pinned refusal text: grep before changing it.

### What goes well, and what makes it go well?

Measured fixes landed one per delivery, because each worker had one goal with a number to hit and reported before and after.

### What goes badly, each with its moment in the log?

19:05 a 60 min wait on hosted CI (polling, stopped). 21:17-22:59 a silent 91 min battery with 67 processes (aborted). 04:24 CRLF failures. 05:19 Linux hooks broken. #2327 landing over 30 min. An archived chat wrote a live worktree. The collector of this retro stopped with its stalled step unknown; no polling fallback was used.

### What do the thoughts say that the actions do not?

The owner rejects "overhead" as an explanation: another host runs the same work without these problems. Workers reasoned about which tests to run, where the one test command should decide.

### Start, stop, keep, more, less.

Start: span logging and the progress rule. Stop: temp worktrees, polling, Python per hook. Keep: godmode, impact selection, measured field reports. More: Go verbs. Less: refusals that know their fix.

### Which rule, prompt or tool made each bad output, and what change stops it?

Refused drafts: templates lack their checkers' rules (components/template). Format refusals: writers and checks disagree (components/checks). Hook mode: no mode check (components/checks).

### What took the longest, and why?

The full battery: 91 min with no progress before #2339 and #2343, then 13.0 min; its causes were serial 600 s hang bounds, per-test go runs, a cold obs fixture per worker and the C library build.

### What tool did you wish was present: in SE, kern, the project, or anything outside our tooling?

In SE: span logging with `se log stats`, `se land`, suite options (`--at`, `--dry-run`, `--failed-only`, `--only`, `--sample`), `se hooks time`, `se bench`. In kern: one process for every component and a git door call with stdin. The same gaps cost every Windows worker.

### Tooling starfish: what should our tooling start, stop, keep, do more of and do less of? Removals count too.

Start: logging, a generator door, fix-don't-refuse. Stop: the C library (removed), the bypass (removed), temp worktrees. Keep: resumable verdicts, godmode. More: Go. Less: Python scripts and shell calls.

## 4. Classes and homes

<!-- classes: One cause and one fix per class, its home and status. -->

| class | cause | fix | home | status |
|---|---|---|---|---|
| Nobody owns the cost of frequent operations | Commit, land, push, file, template call and session start run many times a day, and no part owns their cost; a design that put builds and interpreter starts into every commit was never questioned. | Give each frequent operation one Go verb with a measured budget; land in place; port work_tickets.py; the suite gets the options workers scripted. | cmd/se (command) | open; applied tonight: commit 94 s to about 8 s (#2331), godmode (#2333), impact selection (#2334), template calls 6-29 s to 0.4-0.9 s (#2335), C library removed and cold build 156 s to 36.5 s (#2341), full battery 90+ min to 13.0 min with the bypass removed (#2343), sessions switched off hidden multi-pass phases |
| Long runs are silent and unmeasured | Nothing records each call's duration, so long runs are silent and costs are measured by hand per report. | A Go span logging module every box logs into, with stats and trace; a rule that anything over 1 s reports progress. | components/log (command) | open; applied tonight: live battery log with resumable verdicts (#2339) |
| Doors agents can walk around | Doors were declared for code but agents' shells, commits and sessions went around them, and the architecture (one kern) is not running as designed. | The shell door refuses every forbid entry; agents get door operations in place of raw calls; one kern; public sessions bound to public hosts; one writer per worktree. | components/hook (refusal) | open; applied tonight: blocking doors for test runners, git, gh and shell wrappers with a 15 s hook bound (#2345) |
| Format details reach agents as refusals | Writers emit different line endings, encodings and modes, and checks compare raw bytes, so format details reach agents as refusals. | One canonical form per writer, normalize before every compare, renormalize the main checkout automatically, check file modes, sweep the class. | components/checks (check) | open; applied tonight: 123 files renormalized by hand, the hook mode set (#2343) |
| Checks refuse what they could state or fix | Templates do not carry their checkers' rules, and checks that know the fix refuse instead of applying it. | Generate each template's draft output from its checker's rule table; apply mechanical fixes; promote remedy texts to fixes. | components/template (prefill) | open |
| Waiting instead of events | Agents and code wait on things that send no event, and tell each other to check back. | Tighten des-019; integrate lands on the local verdict and reads hosted runs as events. | scripts/work_tickets.py (refusal) | open; applied tonight: SE stopped the 60 min wait |
| A change can add a toolchain unnoticed | Nothing checks that a change adds a toolchain, so the C library got in. | A check against the declared toolchain refuses a new one without a decision. | components/checks (check) | open; applied tonight: the C library removed (#2341) |
| Generated files and rules have no owner that guards them | Generated outputs and rules can be written by hand or by automation outside their owner. | A generator door: declared inputs, automatic regeneration, refused hand writes; rules only in version-controlled notes. | generated.yaml (refusal) | open |
| SE turns the owner's remarks into work | SE treated the owner's remarks as orders and delayed queued work. | A checklist line in SE's guidance: a remark is a retro note unless the owner says to act now. | agents/se.md (checklist line) | open |

## 5. The person decides

<!-- decisions: The report goes up before the deck; real choices remain open for the person's answer. -->

Three findings change the rule book and are therefore shown for the owner's bless: the progress rule (gen-007), fix-don't-refuse (gen-008) and no polling (des-019). The owner asked for all three on 2 Dec; only their wording is open. Every other finding is work SE files. The deck ends with "Anything else?", default "Nothing else".

<!-- se:retro-judge -->
## Judgment

Nine classes, 24 findings, grouped by class across the day of 2 Dec and the night of 2-3 Dec. Fixes applied tonight are recorded in each class's status, not as findings. Three rule findings are shown for wording; everything else is work.
<!-- se:retro-judge:end -->

<!-- se:retro-yaml -->
```yaml
{
  "version": 1,
  "window": {
    "retro": 2326,
    "since": null,
    "since_retro": null,
    "until": "2026-12-03",
    "start": "unknown"
  },
  "sizes": {},
  "issues": [],
  "chapters": [],
  "rule_checks": [],
  "metrics": {
    "runs": 0
  },
  "adhoc": [],
  "scripts": [],
  "transcripts": {},
  "previous": null,
  "findings": [
    {
      "title": "Land in place with one Go land verb",
      "body": "The owner's decision (2 Dec, no discussion): the throwaway worktree per landing goes away. `work_tickets.py integrate` creates a fresh git worktree in %TEMP% (`se-starting-tree-*`) for every landing; the owner: \"Why does it copy and run the test somewhere else? Just work in worktrees.\" A land today is a hand-built chain of git, `work_tickets.py suite`, a pinned se binary and `work_tickets.py accept`. Build one Go verb, `se land`, that tests in the worktree it lands from through the one test command (the agent never reasons about testing), merges and pushes. The #2327 landing took over 30 min.",
      "class": "Nobody owns the cost of frequent operations",
      "home": "cmd/se",
      "controversial": false,
      "source": "se",
      "others": "A merge queue (GitHub's or a bors-style bot) tests the merged tree once in CI and lands it without a second local copy; a monorepo build tool tests only affected targets in the existing checkout and caches the rest.",
      "cells": [
        "stale_process/notes",
        "machine_scripts/notes",
        "longest/notes",
        "stale_process/night"
      ]
    },
    {
      "title": "Port work_tickets.py into Go and log every ad hoc script",
      "body": "The owner, 2 Dec: \"get rid of all these Python scripts. I see the agent almost never use anything to do with Go.\" work_tickets.py is over 11,000 lines. Port it verb by verb into cmd/se, integrate and suite first. The shell door logs every ad hoc script an agent runs, and a command extracts them so recurring ones become Go verbs (the owner's order, step 5).",
      "class": "Nobody owns the cost of frequent operations",
      "home": "cmd/se",
      "controversial": false,
      "source": "se",
      "others": "Version-control tools grow porcelain from scripts users repeat (git's own history of shell scripts ported to C builtins); shell-history analysers rank repeated command lines as alias candidates.",
      "cells": [
        "port_or_remove/notes",
        "port_or_remove/night",
        "machine_scripts/night",
        "shell_command/notes"
      ]
    },
    {
      "title": "Give the suite the options workers scripted by hand",
      "body": "Seven of tonight's nine field reports scripted the same gaps: `suite --at <ref>` with side-by-side durations (#2341, three times), `suite --dry-run` printing the selection (#2334), `suite --failed-only` (#2343), `suite --only <package>` now that `go test` is refused (#2345), `suite --sample --wall` (#2339), `se hygiene --times` (#2343), `se hooks time` and `se bench` (#2331, #2335). Add them to the one test command.",
      "class": "Nobody owns the cost of frequent operations",
      "home": "scripts/work_tickets.py",
      "controversial": false,
      "source": "se",
      "others": "pytest has --lf (last failed), --co (collect only) and --durations; Bazel and Nx print affected targets before running them.",
      "cells": [
        "wished_tool/night",
        "machine_scripts/night",
        "tooling_starfish/night"
      ]
    },
    {
      "title": "Cap the battery's processes and find why it started 67 to 76",
      "body": "SE killed a 67-process tree at 22:59; the owner asked why so many and to cap it. #2343 runs pytest on 28 workers beside Go packages and eight suites. Find what each process is (the logging spans), cap the total at the machine's cores, and record the cap in the battery log.",
      "class": "Nobody owns the cost of frequent operations",
      "home": "scripts/work_tickets.py",
      "controversial": false,
      "source": "se",
      "others": "pytest-xdist takes `-n auto` from the cores; Go's test runner bounds packages with -p; make bounds jobs with -j.",
      "cells": [
        "goes_badly/notes",
        "goes_badly/night"
      ]
    },
    {
      "title": "Find what this host does that another host does not",
      "body": "The owner, 2 Dec: \"overhead\" is no explanation; another host (Claude Code) runs the same work without these problems. Known so far: hidden multi-pass model phases cost minutes per turn (the owner switched every session to Opus 5.5, applied); about 50 Python component servers per machine (finding below); hooks that started uv and Python per commit (fixed in #2331). Measure one landing on both hosts with the logging spans and list each difference with its seconds.",
      "class": "Nobody owns the cost of frequent operations",
      "home": "docs/hosts.md",
      "controversial": false,
      "source": "se",
      "others": "Performance work compares a slow and a fast environment on the same workload (A/B profiling); CI vendors publish per-step timing so two runners can be compared step by step.",
      "cells": [
        "thoughts_actions/notes",
        "goes_badly/notes",
        "longest/notes"
      ]
    },
    {
      "title": "A Go logging module of spans, with stats and trace",
      "body": "The owner's design (3 Dec): deterministic code only, a Go logging module that other modules (Python too) log into. Each record is a span on one JSONL line: {ts, box, op, span, parent, ph: B|E|i, outcome, attrs}. A `span(box, op)` wrapper writes start and end lines; the end carries duration and outcome. The parent span crosses processes in an environment variable. `se log stats` reports per box and op: count, total, p50/p95/max, failures, self versus child time; the field report embeds that table, generated; `se log trace` exports Chrome trace JSON. The owner: \"if we had proper logging, we wouldn't have to measure this by hand\". The retro reads the statistics across field reports. This also answers the stopped collector of this retro, whose stalled step is unknown.",
      "class": "Long runs are silent and unmeasured",
      "home": "components/log",
      "controversial": false,
      "source": "se",
      "others": "OpenTelemetry spans carry trace and parent ids across processes (W3C traceparent); Chrome's trace event format (B/E/i phases) is read by Perfetto and chrome://tracing.",
      "cells": [
        "wished_tool/notes",
        "machine_scripts/night",
        "goes_badly/se-input",
        "goes_badly/unrecovered-window"
      ]
    },
    {
      "title": "Rule: anything that takes longer than 1 second reports its progress",
      "body": "The owner, 2 Dec: \"if something takes longer than 1 second, then it needs to report its progress in some form or shape.\" About 5 s: a toast or a one-line status. Minutes or several steps: logging with step, elapsed time and a running total, readable while it runs. A silent long run is a defect: the battery ran 90 min with no visible progress (applied since: the live battery log, #2339).",
      "class": "Long runs are silent and unmeasured",
      "home": "guidance/rules/gen/gen-007.md",
      "controversial": true,
      "source": "se",
      "others": "Nielsen's response-time limits (0.1 s, 1 s, 10 s) call for feedback beyond 1 s and a progress indicator beyond 10 s; build tools (cargo, Gradle) print a running status line with elapsed time.",
      "cells": [
        "goes_badly/notes",
        "goes_badly/night",
        "longest/night"
      ],
      "why": "The owner asked for this rule (2 Dec); a rule-book change is shown for the owner's bless of its wording, and nothing waits for it."
    },
    {
      "title": "Measure antivirus impact before choosing a developer volume",
      "body": "The Defender measurement script could not be started, so there is no antivirus evidence. #2335 measured a binary in %TEMP% at 5 to 14 s per start against 0.2 s from the tree store, which points at first-run scanning of new executables. Measure representative work with protection on through the logging spans; reuse build caches; consider an approved developer volume only after that; exclusions only as a last resort with security approval.",
      "class": "Long runs are silent and unmeasured",
      "home": "docs/install.md",
      "controversial": false,
      "source": "se",
      "others": "Windows Dev Drive with Defender performance mode defers scans on a trusted volume; endpoint vendors publish performance analysers that attribute scan time per file and process.",
      "cells": [
        "longest/se-input",
        "goes_badly/night",
        "wished_tool/se-input"
      ]
    },
    {
      "title": "Prove the block lists work against real agent sessions",
      "body": "#2345 blocks test runners, git and gh writes and shell wrappers three levels deep, with a 15 s hook bound, each proven by unit tests through the hook. The owner's order, step 4: prove it in a real session: a scripted session tries every forbid entry through the host's real tool calls and records each refusal and each allowed call.",
      "class": "Doors agents can walk around",
      "home": "components/hook",
      "controversial": false,
      "source": "se",
      "others": "Policy engines (Open Policy Agent) ship conformance suites that run every rule against allowed and denied inputs; endpoint allow-list products have an audit mode that logs what would be blocked.",
      "cells": [
        "goes_well/notes",
        "shell_command/night"
      ]
    },
    {
      "title": "Commit, push and land as door operations",
      "body": "scripts/git_door.py (#1074) exists, but agents commit with hand-written git command lines (note 17). The shell door now refuses raw git writes (#2345); give agents the operation in its place: commit, push and land as SE verbs and MCP tools, so the refusal names one command that does the job.",
      "class": "Doors agents can walk around",
      "home": "cmd/se",
      "controversial": false,
      "source": "se",
      "others": "Gerrit's `git review` and GitHub's `gh pr merge` give a narrow operation instead of raw pushes; remote-execution tools expose fixed operations instead of an arbitrary shell.",
      "cells": [
        "shell_command/notes",
        "machine_scripts/notes",
        "wished_tool/se-input"
      ]
    },
    {
      "title": "Route GitHub reads through the one cached door",
      "body": "Retro and delegation code start gh once per request around the door and skip the existing ETag cache of the sibling REST client. Route every GitHub read through the one door with conditional reads and full pagination; writes always execute. Related: #1074, #1851, #1924, #2319; no duplicate.",
      "class": "Doors agents can walk around",
      "home": "scripts/git_door.py",
      "controversial": false,
      "source": "se",
      "others": "Conditional HTTP reads with ETags and 304 answers reuse validated data; GitHub's REST API does not count 304 answers against the rate limit.",
      "cells": [
        "promote_upstream/integrator-update",
        "goes_badly/integrator-update",
        "wished_tool/integrator-update"
      ]
    },
    {
      "title": "One kern instead of a Python server per component",
      "body": "Each registered component starts as its own MCP server with uv-managed Python (`scripts/se_components.py run`), about 12 per session and 50 per machine; a `se.exe session-hook PreToolUse` hung 18 min and blocked a commit (hooks are bounded at 15 s since #2345). The owner: \"Ideal would be we have one kern and the agents connect through it in their own context.\" One Go kern serves every component; one per session is the fallback.",
      "class": "Doors agents can walk around",
      "home": "scripts/se_components.py",
      "controversial": false,
      "source": "se",
      "others": "Language servers multiplex many clients over one process; a process supervisor (systemd) bounds every child with a timeout.",
      "cells": [
        "goes_badly/se-input",
        "wished_tool/se-input",
        "thoughts_actions/notes"
      ]
    },
    {
      "title": "A public session's servers point at public hosts only",
      "body": "A public SE session's GitHub MCP server pointed at a non-public host (note 7). The owner: it \"needs to be fixed too\". At session start, refuse a public repository's session whose GitHub servers or remotes point anywhere but the public host, naming the setting to change.",
      "class": "Doors agents can walk around",
      "home": "components/start",
      "controversial": false,
      "source": "se",
      "others": "Git's `url.<base>.insteadOf` and per-directory `includeIf` configs bind credentials and hosts to a path; CLI tools (gh, glab) select the host per repository from its remote.",
      "cells": [
        "real_use/notes",
        "bad_output_cause/se-input"
      ]
    },
    {
      "title": "Lease each worktree to one writing session",
      "body": "An archived chat kept running and wrote the same worktree as its replacement (SE); two integrator chats did the same after a stop (#2327). Archiving does not stop a running turn. A worktree lease taken by the session that writes, checked by the doors, refuses a second writer and names the holder.",
      "class": "Doors agents can walk around",
      "home": "scripts/work_tickets.py",
      "controversial": false,
      "source": "se",
      "others": "Git's own index.lock refuses a second writer; Terraform's state lock names the holder and refuses another apply.",
      "cells": [
        "goes_badly/notes",
        "goes_badly/night"
      ]
    },
    {
      "title": "One canonical form for every writer, normalized before every compare",
      "body": "The class struck again on 3 Dec: 123 files in the main checkout were stale CRLF against eol=lf and failed 3 byte-for-byte plugin tests in #2343's landing; nothing renormalizes the main checkout. Tonight's reports add BOMs from Set-Content (#2334), a UTF-16 patch from `>` (#2343), a cp1252 console (#2327). Every writer emits one form (LF, UTF-8 without BOM, final newline, forward slashes in recorded paths), every check normalizes before it compares, the main checkout is renormalized automatically after a merge that changes .gitattributes, and the whole class is swept.",
      "class": "Format details reach agents as refusals",
      "home": "components/checks",
      "controversial": false,
      "source": "se",
      "others": "EditorConfig declares end_of_line, charset and insert_final_newline per path; Git's `add --renormalize` and formatters (gofmt, prettier) write one canonical form.",
      "cells": [
        "failed_checks/notes",
        "failed_checks/night",
        "bad_output_cause/notes",
        "not_produced/night",
        "shell_command/night"
      ]
    },
    {
      "title": "Check that hook files are committed executable",
      "body": "#2331 committed `.githooks/se-binary` as 100644, so se-check got Permission denied on Linux and hooks on main were broken there; only CI caught it (#2343, 05:19). A check refuses a hook or script under .githooks without mode 100755 in the index and sets it.",
      "class": "Format details reach agents as refusals",
      "home": "components/checks",
      "controversial": false,
      "source": "se",
      "others": "pre-commit's check-executables-have-shebangs and check-shebang-scripts-are-executable hooks; `git update-index --chmod=+x` sets the mode on Windows.",
      "cells": [
        "failed_checks/notes",
        "bad_output_cause/night"
      ]
    },
    {
      "title": "A template's draft carries every rule its checker applies",
      "body": "`backlog file` refused the retro-shape drafts three times for missing `## Steps` and `## Check` (note 4); the integrator's field report was refused by SE's own rules (note 8). The owner: \"The template needs to contain all the information the agent needs to fill it out correctly.\" Generate the draft output from the checker's rule table, so every rule the checker applies is stated in the draft; a refusal of something the draft did not state is a bug.",
      "class": "Checks refuse what they could state or fix",
      "home": "components/template",
      "controversial": false,
      "source": "se",
      "others": "JSON Schema drives both editor hints and validation from one schema; GitHub issue forms render required fields from the same YAML that validates them.",
      "cells": [
        "not_produced/notes",
        "bad_output_cause/notes"
      ]
    },
    {
      "title": "Rule: a check that knows its fix applies it",
      "body": "The owner, 2 Dec: a check that knows the mechanical fix applies it, and \"it's also a promotion, from a remedy text to a mechanical fix\". Add the rule to the gen section and a standing question in templates/standing-questions.md: which remedy texts can become automatic fixes.",
      "class": "Checks refuse what they could state or fix",
      "home": "guidance/rules/gen/gen-008.md",
      "controversial": true,
      "source": "se",
      "others": "Linters ship autofix (eslint --fix, ruff --fix, gofmt); pre-commit hooks rewrite files and let the commit retry.",
      "cells": [
        "not_produced/notes",
        "start_stop/notes",
        "tooling_starfish/notes"
      ],
      "why": "The owner asked for this rule (2 Dec); a rule-book change is shown for the owner's bless of its wording, and nothing waits for it."
    },
    {
      "title": "Generate retro markers and metadata from the template",
      "body": "Retro markers and metadata were kept by hand; the notes register now reaches the retro's prompt (this run). Generate the markers from the template instead.",
      "class": "Checks refuse what they could state or fix",
      "home": "scripts/retro.py",
      "controversial": false,
      "source": "se",
      "others": "Documentation generators derive markers from a schema; issue forms generate their metadata.",
      "cells": [
        "stale_process/se-input",
        "wished_tool/se-input"
      ]
    },
    {
      "title": "Rule: wait only on events, never poll",
      "body": "The owner, 2 Dec: tighten des-019 so agents and code wait only on events, and no agent tells another to wait or retry. Tonight's case: integrate waited 60 min on hosted CI during its outage (19:05), which was polling; SE stopped it.",
      "class": "Waiting instead of events",
      "home": "guidance/rules/des/des-019.md",
      "controversial": true,
      "source": "se",
      "others": "Webhooks and GitHub's check_suite events replace status polling; Kubernetes controllers watch rather than poll.",
      "cells": [
        "goes_badly/notes",
        "goes_badly/night",
        "stale_process/night"
      ],
      "why": "The owner asked for this rule (2 Dec); a rule-book change is shown for the owner's bless of its wording, and nothing waits for it."
    },
    {
      "title": "Integrate lands on the local verdict and never waits on hosted CI",
      "body": "During the hosted CI outage every landing waited on a check run that did not come. Integrate takes the local verdict of the exact tree (the battery's resumable verdict, #2339) and does not wait; a hosted run is an event read when it arrives.",
      "class": "Waiting instead of events",
      "home": "scripts/work_tickets.py",
      "controversial": false,
      "source": "se",
      "others": "Merge queues accept a status reported by any trusted runner for the exact commit; self-hosted runners report the same required check.",
      "cells": [
        "goes_badly/night",
        "stale_process/night",
        "wished_tool/se-input"
      ]
    },
    {
      "title": "Refuse a change that adds a toolchain without a decision",
      "body": "The supporting C library (libse, cgo, built with zig) got in because nothing checks that a change adds a toolchain; it cost 497 s cold builds and C-compiler setup on every Windows worker (#2333, #2334, #2335) until #2341 removed it. A check refuses a change that adds a language, compiler, cgo or build tool not in the declared toolchain, naming the decision note it needs.",
      "class": "A change can add a toolchain unnoticed",
      "home": "components/checks",
      "controversial": false,
      "source": "se",
      "others": "Bazel and Nix declare every toolchain and fail a build that reaches an undeclared one; dependency review bots flag a new ecosystem in a pull request.",
      "cells": [
        "not_produced/notes",
        "not_produced/night",
        "port_or_remove/night"
      ]
    },
    {
      "title": "A generator door: declared inputs, automatic regeneration, refused hand writes",
      "body": "Generators declare their inputs, regenerate automatically when an input changes, and refuse hand writes to their outputs; agents never run a regenerate step. Rules live only in version-controlled rule notes: SE once wrote a rule into a local instructions file that automation overwrites. The owner: \"a generator door, where every generator also blocks writes to the file that it auto-generates\".",
      "class": "Generated files and rules have no owner that guards them",
      "home": "generated.yaml",
      "controversial": false,
      "source": "se",
      "others": "Build systems (make, Bazel) rebuild outputs from declared inputs; Go's `go generate` with a DO NOT EDIT header and linters that refuse edits to generated files.",
      "cells": [
        "shell_command/notes",
        "promote_upstream/notes",
        "bad_output_cause/se-input"
      ]
    },
    {
      "title": "The owner's remarks during the day are retro notes",
      "body": "SE turned the owner's remarks into work and delayed the #2327 unblock (note 9, SE's own mistake). A remark is a retro note unless the owner says to act now; SE's guidance says so in its checklist.",
      "class": "SE turns the owner's remarks into work",
      "home": "agents/se.md",
      "controversial": false,
      "source": "se",
      "others": "Scrum keeps new requests in the backlog rather than the running sprint; incident commanders park non-urgent ideas in a follow-up list.",
      "cells": [
        "stale_process/notes",
        "goes_badly/notes"
      ]
    }
  ],
  "classes": [
    {
      "name": "Nobody owns the cost of frequent operations",
      "cause": "Commit, land, push, file, template call and session start run many times a day, and no part owns their cost; a design that put builds and interpreter starts into every commit was never questioned.",
      "fix": "Give each frequent operation one Go verb with a measured budget; land in place; port work_tickets.py; the suite gets the options workers scripted.",
      "home": "cmd/se",
      "home_kind": "command",
      "status": "open; applied tonight: commit 94 s to about 8 s (#2331), godmode (#2333), impact selection (#2334), template calls 6-29 s to 0.4-0.9 s (#2335), C library removed and cold build 156 s to 36.5 s (#2341), full battery 90+ min to 13.0 min with the bypass removed (#2343), sessions switched off hidden multi-pass phases"
    },
    {
      "name": "Long runs are silent and unmeasured",
      "cause": "Nothing records each call's duration, so long runs are silent and costs are measured by hand per report.",
      "fix": "A Go span logging module every box logs into, with stats and trace; a rule that anything over 1 s reports progress.",
      "home": "components/log",
      "home_kind": "command",
      "status": "open; applied tonight: live battery log with resumable verdicts (#2339)"
    },
    {
      "name": "Doors agents can walk around",
      "cause": "Doors were declared for code but agents' shells, commits and sessions went around them, and the architecture (one kern) is not running as designed.",
      "fix": "The shell door refuses every forbid entry; agents get door operations in place of raw calls; one kern; public sessions bound to public hosts; one writer per worktree.",
      "home": "components/hook",
      "home_kind": "refusal",
      "status": "open; applied tonight: blocking doors for test runners, git, gh and shell wrappers with a 15 s hook bound (#2345)"
    },
    {
      "name": "Format details reach agents as refusals",
      "cause": "Writers emit different line endings, encodings and modes, and checks compare raw bytes, so format details reach agents as refusals.",
      "fix": "One canonical form per writer, normalize before every compare, renormalize the main checkout automatically, check file modes, sweep the class.",
      "home": "components/checks",
      "home_kind": "check",
      "status": "open; applied tonight: 123 files renormalized by hand, the hook mode set (#2343)"
    },
    {
      "name": "Checks refuse what they could state or fix",
      "cause": "Templates do not carry their checkers' rules, and checks that know the fix refuse instead of applying it.",
      "fix": "Generate each template's draft output from its checker's rule table; apply mechanical fixes; promote remedy texts to fixes.",
      "home": "components/template",
      "home_kind": "prefill",
      "status": "open"
    },
    {
      "name": "Waiting instead of events",
      "cause": "Agents and code wait on things that send no event, and tell each other to check back.",
      "fix": "Tighten des-019; integrate lands on the local verdict and reads hosted runs as events.",
      "home": "scripts/work_tickets.py",
      "home_kind": "refusal",
      "status": "open; applied tonight: SE stopped the 60 min wait"
    },
    {
      "name": "A change can add a toolchain unnoticed",
      "cause": "Nothing checks that a change adds a toolchain, so the C library got in.",
      "fix": "A check against the declared toolchain refuses a new one without a decision.",
      "home": "components/checks",
      "home_kind": "check",
      "status": "open; applied tonight: the C library removed (#2341)"
    },
    {
      "name": "Generated files and rules have no owner that guards them",
      "cause": "Generated outputs and rules can be written by hand or by automation outside their owner.",
      "fix": "A generator door: declared inputs, automatic regeneration, refused hand writes; rules only in version-controlled notes.",
      "home": "generated.yaml",
      "home_kind": "refusal",
      "status": "open"
    },
    {
      "name": "SE turns the owner's remarks into work",
      "cause": "SE treated the owner's remarks as orders and delayed queued work.",
      "fix": "A checklist line in SE's guidance: a remark is a retro note unless the owner says to act now.",
      "home": "agents/se.md",
      "home_kind": "checklist line",
      "status": "open"
    }
  ],
  "went_well": [
    "Eight landings in one night, each with measured before and after numbers in its field report.",
    "The full battery went from an aborted 90+ min to 13.0 min with 3633 passed, 0 failed and 0 warnings, and the bypass that hid 11 red tests is gone (#2339, #2343).",
    "Commits went from 94 s to about 8 s and template calls from 6-29 s to under 1 s (#2331, #2335).",
    "The doors now block test runners, git, gh and shell wrappers, proven by tests through the hook (#2345).",
    "SE ran the owner's order step by step and stopped a polling wait instead of extending it."
  ],
  "matrix": [
    {
      "cell": "real_use/se-input",
      "question": "real_use",
      "chapter": "se-input",
      "answer": "SE reports slow readiness and re-syncs, a wrong-target delivery caught before publication, and requests for accountable testing and faster work. Exact incident dates and issue mapping are not supplied."
    },
    {
      "cell": "real_use/available-reports",
      "question": "real_use",
      "chapter": "available-reports",
      "answer": "Five available reports describe filing friction, test setup/compiler friction, a Windows replay mismatch, and bounded or stopped test runs. Their membership in this retro window is unverified."
    },
    {
      "cell": "real_use/integrator-update",
      "question": "real_use",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not add a real-use event or its date."
    },
    {
      "cell": "real_use/unrecovered-window",
      "question": "real_use",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the stopped collector left no persisted payload or draft from which to recover the complete window."
    },
    {
      "cell": "machine_scripts/se-input",
      "question": "machine_scripts",
      "chapter": "se-input",
      "answer": "SE asks for retro markers and metadata to be generated, but no repeated hand-written script is identified."
    },
    {
      "cell": "machine_scripts/available-reports",
      "question": "machine_scripts",
      "chapter": "available-reports",
      "answer": "no evidence: the five reports do not establish repeated ad hoc scripts, and their window association is unknown."
    },
    {
      "cell": "machine_scripts/integrator-update",
      "question": "machine_scripts",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not identify a repeated script."
    },
    {
      "cell": "machine_scripts/unrecovered-window",
      "question": "machine_scripts",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the collector's script inventory and transcripts were not recovered."
    },
    {
      "cell": "port_or_remove/se-input",
      "question": "port_or_remove",
      "chapter": "se-input",
      "answer": "SE asks to remove the compiler-dependent test helper and compare requirements with the declared toolchain; this is not a request to replace all Python tests with Go."
    },
    {
      "cell": "port_or_remove/available-reports",
      "question": "port_or_remove",
      "chapter": "available-reports",
      "answer": "A report mentions a test helper that requires a C compiler; its exact implementation file is not located in the preserved evidence."
    },
    {
      "cell": "port_or_remove/integrator-update",
      "question": "port_or_remove",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not name a helper for removal or porting."
    },
    {
      "cell": "port_or_remove/unrecovered-window",
      "question": "port_or_remove",
      "chapter": "unrecovered-window",
      "answer": "no evidence: no complete issue-to-report mapping or implementation inventory was saved."
    },
    {
      "cell": "stale_process/se-input",
      "question": "stale_process",
      "chapter": "se-input",
      "answer": "SE asks to restore a local retro-notes register, generate report metadata, avoid broad turn-start reads, and keep public issue text separate from local notes."
    },
    {
      "cell": "stale_process/available-reports",
      "question": "stale_process",
      "chapter": "available-reports",
      "answer": "no evidence: the reports do not establish whether these steps were followed throughout the window."
    },
    {
      "cell": "stale_process/integrator-update",
      "question": "stale_process",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not report whether this process was stale."
    },
    {
      "cell": "stale_process/unrecovered-window",
      "question": "stale_process",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the complete run history and transcripts were not recovered."
    },
    {
      "cell": "not_produced/se-input",
      "question": "not_produced",
      "chapter": "se-input",
      "answer": "SE requests a focused short gate for small changes, docs-only retro/report delivery without a work issue or CI, and automatic local test execution when hosted runners are absent."
    },
    {
      "cell": "not_produced/available-reports",
      "question": "not_produced",
      "chapter": "available-reports",
      "answer": "One report describes a false-positive template rule that blocked filing; another describes the compiler-dependent test setup. Window membership is unknown."
    },
    {
      "cell": "not_produced/integrator-update",
      "question": "not_produced",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not identify a gate that would have prevented a produced artifact."
    },
    {
      "cell": "not_produced/unrecovered-window",
      "question": "not_produced",
      "chapter": "unrecovered-window",
      "answer": "no evidence: no retained collector data establishes which gate blocked each window item."
    },
    {
      "cell": "shell_command/se-input",
      "question": "shell_command",
      "chapter": "se-input",
      "answer": "no evidence: no specific repeated shell sequence is named in the supplied notes."
    },
    {
      "cell": "shell_command/available-reports",
      "question": "shell_command",
      "chapter": "available-reports",
      "answer": "no evidence: the reports do not preserve a complete command history for this question."
    },
    {
      "cell": "shell_command/integrator-update",
      "question": "shell_command",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not describe a shell sequence."
    },
    {
      "cell": "shell_command/unrecovered-window",
      "question": "shell_command",
      "chapter": "unrecovered-window",
      "answer": "no evidence: shell transcripts and command inventory were not recovered."
    },
    {
      "cell": "promote_upstream/se-input",
      "question": "promote_upstream",
      "chapter": "se-input",
      "answer": "SE requests one Git/GitHub door and safe read caching, but no local helper is identified for promotion."
    },
    {
      "cell": "promote_upstream/available-reports",
      "question": "promote_upstream",
      "chapter": "available-reports",
      "answer": "no evidence: no helper was judged for promotion in the retained report summaries."
    },
    {
      "cell": "promote_upstream/integrator-update",
      "question": "promote_upstream",
      "chapter": "integrator-update",
      "answer": "The closed #1074 built scripts/git_door.py without a read cache. A sibling REST client already uses ETags, but retro collect/bless do not use that cache. Related open issues are #1924, #1851, and #2319; no duplicate was filed."
    },
    {
      "cell": "promote_upstream/unrecovered-window",
      "question": "promote_upstream",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the collector payload and local-use inventory are unavailable."
    },
    {
      "cell": "failed_checks/se-input",
      "question": "failed_checks",
      "chapter": "se-input",
      "answer": "SE says failures on main remain failures and must be fixed; skipped tests must be reported as waived, never passed, while public-data/security checks stay mandatory."
    },
    {
      "cell": "failed_checks/available-reports",
      "question": "failed_checks",
      "chapter": "available-reports",
      "answer": "Reports include a Windows replay mismatch, compiler-dependent test setup, failures with the same test IDs on compared trees, and a complete-suite attempt stopped without final counts. None is excused by comparison or timeout; window association is unknown."
    },
    {
      "cell": "failed_checks/integrator-update",
      "question": "failed_checks",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not report a failed check."
    },
    {
      "cell": "failed_checks/unrecovered-window",
      "question": "failed_checks",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the collector did not preserve the complete check results or window mapping."
    },
    {
      "cell": "goes_well/se-input",
      "question": "goes_well",
      "chapter": "se-input",
      "answer": "A wrong-target delivery was stopped before content was published; SE also provided a neutral research summary and private follow-up draft."
    },
    {
      "cell": "goes_well/available-reports",
      "question": "goes_well",
      "chapter": "available-reports",
      "answer": "Some reports record successful focused checks and bounded follow-up after fixes; their window membership is unverified."
    },
    {
      "cell": "goes_well/integrator-update",
      "question": "goes_well",
      "chapter": "integrator-update",
      "answer": "The integrator identified existing read-cache work and related issue references; no duplicate issue was filed."
    },
    {
      "cell": "goes_well/unrecovered-window",
      "question": "goes_well",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the full window's successful outcomes and their causes were not recovered."
    },
    {
      "cell": "goes_badly/se-input",
      "question": "goes_badly",
      "chapter": "se-input",
      "answer": "The collector stopped after a 93/93 check-run progress line with no saved payload; later processing stages remain unproven as the stall location. SE also reports slow document calls and time spent on local work. SE reports about 12 Python-started component servers per session and about 50 Python processes across the standard and public checkouts. An orphaned session-hook process hung 18 minutes without a timeout and blocked an integrator commit."
    },
    {
      "cell": "goes_badly/available-reports",
      "question": "goes_badly",
      "chapter": "available-reports",
      "answer": "Reports describe long or stopped suite runs, the compiler prerequisite, and a Windows replay mismatch; active times and exact window association are unknown."
    },
    {
      "cell": "goes_badly/integrator-update",
      "question": "goes_badly",
      "chapter": "integrator-update",
      "answer": "Retro GhDoor and delegation start gh once per request without the sibling REST client's ETag cache; that existing cache therefore does not speed retro collect/bless."
    },
    {
      "cell": "goes_badly/unrecovered-window",
      "question": "goes_badly",
      "chapter": "unrecovered-window",
      "answer": "no evidence: later collector stages, issue outcomes, metrics, usage, transcripts, and per-step timings were not persisted."
    },
    {
      "cell": "thoughts_actions/se-input",
      "question": "thoughts_actions",
      "chapter": "se-input",
      "answer": "no evidence: the supplied notes do not include a complete thought/action transcript."
    },
    {
      "cell": "thoughts_actions/available-reports",
      "question": "thoughts_actions",
      "chapter": "available-reports",
      "answer": "no evidence: the five summaries do not establish thought/action differences across the window."
    },
    {
      "cell": "thoughts_actions/integrator-update",
      "question": "thoughts_actions",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not provide a thought/action transcript."
    },
    {
      "cell": "thoughts_actions/unrecovered-window",
      "question": "thoughts_actions",
      "chapter": "unrecovered-window",
      "answer": "no evidence: session transcripts were not recovered."
    },
    {
      "cell": "start_stop/se-input",
      "question": "start_stop",
      "chapter": "se-input",
      "answer": "Start targeted timing, a short focused gate followed by the full suite, a bounded exact-tree waiver, automatic runner detection, generated retro metadata, local notes, safe caching, and visible event-driven coordination. Stop manual metadata, repeated broad reads, unnecessary repeated builds, and uncapped repeated sends. Keep clean-main and public-data/security checks; do more focused validation and fast re-syncs; do less waiting on a full local suite for every small change."
    },
    {
      "cell": "start_stop/available-reports",
      "question": "start_stop",
      "chapter": "available-reports",
      "answer": "The reports support bounded focused follow-up and preserving failure evidence; they do not establish a complete window-wide starfish."
    },
    {
      "cell": "start_stop/integrator-update",
      "question": "start_stop",
      "chapter": "integrator-update",
      "answer": "Route retro reads through the cached door; retain ETag freshness and pagination, and never cache writes. Related existing issues: #1924, #1851, and #2319."
    },
    {
      "cell": "start_stop/unrecovered-window",
      "question": "start_stop",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the complete set of window answers was not recovered."
    },
    {
      "cell": "bad_output_cause/se-input",
      "question": "bad_output_cause",
      "chapter": "se-input",
      "answer": "SE reports a wrong delivery target, but no content was published; the cause was host selection. The requested cure is pre-write target validation, not a public disclosure of the private destination. SE also reports that automation overwrote a rule in a local instructions file outside version control; the requested generator door must block all writes to generator-owned outputs, with the rule kept in version-controlled notes. The same door-boundary gap leaves agent shell commands able to use raw git outside the door. The existing shell door is bypassed by agent shells, so no blocklist governs their raw git/gh commands."
    },
    {
      "cell": "bad_output_cause/available-reports",
      "question": "bad_output_cause",
      "chapter": "available-reports",
      "answer": "A report attributes a filing block to a false-positive template heading rule; other reports identify compiler and Windows fixture friction. Their window association is unverified."
    },
    {
      "cell": "bad_output_cause/integrator-update",
      "question": "bad_output_cause",
      "chapter": "integrator-update",
      "answer": "no evidence: the integrator update does not identify another bad output or its cause."
    },
    {
      "cell": "bad_output_cause/unrecovered-window",
      "question": "bad_output_cause",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the full issue and output record was not recovered."
    },
    {
      "cell": "longest/se-input",
      "question": "longest",
      "chapter": "se-input",
      "answer": "Unknown for active work: one reported timer exceeded 3,600 seconds including a host pause. Separately, ten template calls were reported at 5-9 seconds each (about 75 seconds total before a network call), and local work consumed a 60-second budget. These do not establish antivirus causation or identify the longest productive step."
    },
    {
      "cell": "longest/available-reports",
      "question": "longest",
      "chapter": "available-reports",
      "answer": "The reports give no comparable per-file or active-time measurements; one full-suite attempt was stopped without a final duration and verdict."
    },
    {
      "cell": "longest/integrator-update",
      "question": "longest",
      "chapter": "integrator-update",
      "answer": "The cache update identifies a repeated gh process per retro/delegation request but gives no measured duration for those calls."
    },
    {
      "cell": "longest/unrecovered-window",
      "question": "longest",
      "chapter": "unrecovered-window",
      "answer": "no evidence: no active-time, per-test, per-step, or host-pause record was saved."
    },
    {
      "cell": "wished_tool/se-input",
      "question": "wished_tool",
      "chapter": "se-input",
      "answer": "SE wants per-file test seconds, whole-landing step times, automatic runner selection, a quick small-change path, fast update/re-sync, one Go build per run, one Git/GitHub door, and read caching with sound freshness/invalidation; writes must always execute. For performance, measure with protection on first, reuse supported caches, evaluate an approved Dev Drive if permitted, and use exclusions only as a last resort after explicit review. SE also reports that #1074's scripts/git_door.py and fake are used only by SE scripts; agents lack commit/branch/land operations and bypass the door with raw git because des-018 does not cover agent shell commands. SE also states that the shell itself must be a door whose blocklist enforces other doors' forbid lists. scripts/shell_door.py exists, but agent shells do not run through it or kern, so the blocklist does not apply; the proposed root fix is to run agent sessions under kern. SE requests one Go kern serving all components in each agent's own context (one kern per session is acceptable if needed), no Python component servers, and a timeout on every hook. Agents should run under kern so its shell door enforces other doors' forbid lists."
    },
    {
      "cell": "wished_tool/available-reports",
      "question": "wished_tool",
      "chapter": "available-reports",
      "answer": "The reports show demand for focused checks and bounded timing, but no per-file measurements or runner-availability result."
    },
    {
      "cell": "wished_tool/integrator-update",
      "question": "wished_tool",
      "chapter": "integrator-update",
      "answer": "Use the existing cached GitHub REST door for retro reads. #1074 has no read cache; related existing issues are #1924, #1851, and #2319. The cached door does not apply to retro collect/bless today."
    },
    {
      "cell": "wished_tool/unrecovered-window",
      "question": "wished_tool",
      "chapter": "unrecovered-window",
      "answer": "no evidence: the collector's tooling inventory and cost data are unavailable."
    },
    {
      "cell": "tooling_starfish/se-input",
      "question": "tooling_starfish",
      "chapter": "se-input",
      "answer": "Start instrumentation, focused gates, a bounded exact-tree waiver, generated metadata, and local notes. Stop repeated broad reads without progress. Keep public-data/security checks, clean main, and visible sessions. Do more fast updates, safe caching, targeted event-driven reads, and explicit failure reporting. Do less repeated builds, unnecessary full local suites, and unbounded retries."
    },
    {
      "cell": "tooling_starfish/available-reports",
      "question": "tooling_starfish",
      "chapter": "available-reports",
      "answer": "Some reports demonstrate focused checks and bounded follow-up; no complete starfish was retained."
    },
    {
      "cell": "tooling_starfish/integrator-update",
      "question": "tooling_starfish",
      "chapter": "integrator-update",
      "answer": "Start routing retro reads through the existing cached door; preserve ETags, pagination, and freshness, and keep writes uncached."
    },
    {
      "cell": "tooling_starfish/unrecovered-window",
      "question": "tooling_starfish",
      "chapter": "unrecovered-window",
      "answer": "no evidence: complete window transcripts and tool-use data were not recovered."
    },
    {
      "cell": "real_use/night",
      "question": "real_use",
      "chapter": "night",
      "answer": "Eight landings (#2331, #2333, #2334, #2335, #2339, #2341, #2343, #2345) on a real night's queue. The bypassed battery hid 11 red tests on main (found in #2339) and about 110 Windows failures (fixed in #2343); Linux CI found `.githooks/se-binary` committed as 100644 (#2343)."
    },
    {
      "cell": "machine_scripts/night",
      "question": "machine_scripts",
      "chapter": "night",
      "answer": "Hook timing loop (#2331: `se hooks time`); scratch-origin setup written twice (#2333); impact measure script run five times (#2334: `suite --dry-run`); PowerShell template timing loop (#2335: `se bench`); bounded sample runner and driver (#2339: `suite --sample --wall`); before/after timing on origin/main typed three times (#2341: `suite --at <ref>`); per-check hygiene timing and failing Go test lines (#2343: `se hygiene --times`); three ad hoc Python edit scripts (#2345)."
    },
    {
      "cell": "port_or_remove/night",
      "question": "port_or_remove",
      "chapter": "night",
      "answer": "Removed: the C library libse with cgo and zig (#2341, cold engine build 156 s to 36.5 s) and the battery bypass (#2343). To port: work_tickets.py integrate and suite into Go (the owner's order, step 5)."
    },
    {
      "cell": "stale_process/night",
      "question": "stale_process",
      "chapter": "night",
      "answer": "The throwaway worktree per landing in %TEMP% (`se-starting-tree-*`) costs a fresh checkout and cold reads every landing; the owner removes it (note 5). The 60 min integrate wait during the hosted CI outage (19:05) no longer earned its cost."
    },
    {
      "cell": "not_produced/night",
      "question": "not_produced",
      "chapter": "night",
      "answer": "A check that refuses a new toolchain would have kept libse out (#2341). A mode check on committed hook files would have caught `.githooks/se-binary` 100644 before Linux CI (#2343). An automatic renormalize of the main checkout would have kept 123 stale CRLF files from failing 3 plugin tests (#2343)."
    },
    {
      "cell": "shell_command/night",
      "question": "shell_command",
      "chapter": "night",
      "answer": "Raw `git push` in a scratch e2e (#2333, refused); `python -` (#2345, exit 9009, retried through uv); PowerShell `Set-Content` and `>` writing BOM and UTF-16 (#2334, #2343); bare pytest before the test door existed (#2333, #2334, #2335). Commands that own them: the git door's land, `work_tickets.py suite`, the shell door's refusals (#2345)."
    },
    {
      "cell": "promote_upstream/night",
      "question": "promote_upstream",
      "chapter": "night",
      "answer": "Learnings landed in SE: stubs named as PATH finds them, never clear a process-wide cache, time a binary from the tree store, decorators stay with their test, register commands in the component tuple (#2333, #2334, #2335, #2343)."
    },
    {
      "cell": "failed_checks/night",
      "question": "failed_checks",
      "chapter": "night",
      "answer": "11 red tests on main hidden by the bypass (#2339); about 110 Windows failures (#2343); 3 plugin byte tests failed on stale CRLF (#2343 landing); hooks broken on Linux by mode 100644 (#2343 CI); checkout-snapshot tests failed while files were edited during a run (#2339, #2341); gate_test.go pinned an old refusal text (#2345). Rules: no bypass without a lease (godmode, #2333), canonical forms (finding), mode check (finding)."
    },
    {
      "cell": "goes_well/night",
      "question": "goes_well",
      "chapter": "night",
      "answer": "Measured fixes with before and after numbers on every landing; impact selection picked 1 to 84 of 124 test files for a one-file change (#2334); the full battery passed 3633 tests in 13.0 min with zero failures and zero warnings (#2343); landings went one per delivery once hosted CI was back (20:40 to 21:11)."
    },
    {
      "cell": "goes_badly/night",
      "question": "goes_badly",
      "chapter": "night",
      "answer": "19:05 integrate waited 60 min on hosted CI during its outage. 21:17 to 22:59 the battery ran 91 min with no visible progress and 67 processes, aborted by the owner. 04:24 3 plugin tests failed on 123 stale CRLF files. 05:19 Linux hooks broken by a mode bit. #2343 run 2 hung 15 min at 124/126 files before the log showed it. #2335 libse took 497 s cold with zig."
    },
    {
      "cell": "thoughts_actions/night",
      "question": "thoughts_actions",
      "chapter": "night",
      "answer": "#2345: the second suite run reran 3140 tests and `./agreement` because the tree changed; the worker judged it sensible and ran on, though a selection by change would have run less. #2341: an -n 8 timing spread was read first as a regression, then measured as host contention."
    },
    {
      "cell": "start_stop/night",
      "question": "start_stop",
      "chapter": "night",
      "answer": "Start: logging spans with stats; landing in place. Stop: temp worktrees per landing, hand-run timing loops. Keep: field reports with measured numbers, godmode as the one bypass. More: impact selection. Less: Python and shell steps per landing."
    },
    {
      "cell": "bad_output_cause/night",
      "question": "bad_output_cause",
      "chapter": "night",
      "answer": "Hook file committed without its executable mode: the commit path does not check modes; change: a mode check in components/checks. Stale CRLF in the main checkout: nothing renormalizes after a .gitattributes change; change: renormalize on merge and normalize before byte compares."
    },
    {
      "cell": "longest/night",
      "question": "longest",
      "chapter": "night",
      "answer": "The battery: 91 min aborted (22:59), then 13.0 min after #2343. Per worker: libse cold build 497 s (#2335), about 110 Windows failures 45 min (#2343), commit probing about 40 min (#2331)."
    },
    {
      "cell": "wished_tool/night",
      "question": "wished_tool",
      "chapter": "night",
      "answer": "`suite --at <ref>`, `suite --dry-run`, `suite --failed-only`, `suite --only <package>`, `suite --sample --wall`, `se hooks time`, `se bench`, `se hygiene --times`, a git door call with stdin (kern), a field-report section setter. Several reports name the same gap: the suite's options for focused and comparative runs."
    },
    {
      "cell": "tooling_starfish/night",
      "question": "tooling_starfish",
      "chapter": "night",
      "answer": "Start: per-step timing everywhere, a focused Go package run. Stop: the C library (removed), the bypass (removed), %TEMP% binaries. Keep: resumable verdicts, impact selection, godmode. More: Go verbs. Less: Python interpreter starts per hook and per landing."
    },
    {
      "cell": "real_use/notes",
      "question": "real_use",
      "chapter": "notes",
      "answer": "The owner, 2 Dec: \"absolutely insane how long this landing takes\" (#2327 over 30 min) and \"This was a terrible day. We got nothing done.\" The supporting C library \"is supposed to go out\". A public session's GitHub MCP server pointed at a non-public host."
    },
    {
      "cell": "machine_scripts/notes",
      "question": "machine_scripts",
      "chapter": "notes",
      "answer": "A land is a hand-built chain of git, `work_tickets.py suite`, a pinned se binary and `work_tickets.py accept` (note 16). Agents commit with hand-written git lines (note 17)."
    },
    {
      "cell": "port_or_remove/notes",
      "question": "port_or_remove",
      "chapter": "notes",
      "answer": "The owner, 2 Dec: \"we should have 1 built-in command ... in our Go code and not in Python\" and \"get rid of all these Python scripts\". work_tickets.py is over 11,000 lines and belongs in the port."
    },
    {
      "cell": "stale_process/notes",
      "question": "stale_process",
      "chapter": "notes",
      "answer": "The throwaway temp worktree per landing goes away, the owner's decision (note 5). SE turned the owner's remarks into work and delayed the #2327 unblock (note 9)."
    },
    {
      "cell": "not_produced/notes",
      "question": "not_produced",
      "chapter": "notes",
      "answer": "Nothing checks that a change adds a toolchain (note 3). `backlog file` refused the retro-shape drafts three times for missing `## Steps` and `## Check`, which the draft never stated (note 4). The integrator's field report was refused by rules its template did not state (note 8)."
    },
    {
      "cell": "shell_command/notes",
      "question": "shell_command",
      "chapter": "notes",
      "answer": "Commits by raw git command lines instead of a door operation (note 17); a land assembled by hand (note 16); agents never run a regenerate step, a generator door does (note 10)."
    },
    {
      "cell": "promote_upstream/notes",
      "question": "promote_upstream",
      "chapter": "notes",
      "answer": "SE once wrote a rule into a local instructions file that automation overwrites (note 10): rules live only in version-controlled rule notes."
    },
    {
      "cell": "failed_checks/notes",
      "question": "failed_checks",
      "chapter": "notes",
      "answer": "123 stale CRLF files failed 3 byte-for-byte plugin tests (note 1). `.githooks/se-binary` without its executable mode broke Linux hooks; only CI caught it (SE)."
    },
    {
      "cell": "goes_well/notes",
      "question": "goes_well",
      "chapter": "notes",
      "answer": "The owner set an order for the work (note 12) and SE ran it in that order overnight: commits fast, a shell door that blocks, then logging, block-list proof and fewer scripts."
    },
    {
      "cell": "goes_badly/notes",
      "question": "goes_badly",
      "chapter": "notes",
      "answer": "The battery ran 90 min with no visible progress and 67 to 76 processes (note 2). The 60 min integrate wait was polling; SE stopped it (SE). An archived chat kept running and wrote the same worktree as its replacement (SE). Hidden multi-pass model phases cost minutes per turn (SE)."
    },
    {
      "cell": "thoughts_actions/notes",
      "question": "thoughts_actions",
      "chapter": "notes",
      "answer": "The owner, 2 Dec: \"overhead\" is no explanation; other hosts run the same work without these problems, so the slowness is in SE's design on this host (note 5)."
    },
    {
      "cell": "start_stop/notes",
      "question": "start_stop",
      "chapter": "notes",
      "answer": "Start: the progress rule, a Go logging module, fix-don't-refuse. Stop: polling, temp worktrees, Python per hook. Keep: the owner's order. More: Go verbs from logged ad hoc scripts. Less: refusals of format details."
    },
    {
      "cell": "bad_output_cause/notes",
      "question": "bad_output_cause",
      "chapter": "notes",
      "answer": "Refusals of drafts and reports the templates never stated (notes 4, 8): the template's draft output lacks its checker's rules. Format refusals (note 11): writers emit different forms and checks compare raw bytes."
    },
    {
      "cell": "longest/notes",
      "question": "longest",
      "chapter": "notes",
      "answer": "The #2327 landing, over 30 min (note 7); commits of minutes each because every hook started uv/Python and built the Go binary (note 17)."
    },
    {
      "cell": "wished_tool/notes",
      "question": "wished_tool",
      "chapter": "notes",
      "answer": "A Go logging module of spans with `se log stats` and `se log trace` (note 13): \"if we had proper logging, we wouldn't have to measure this by hand\" (note 14). One built-in land verb (note 16). A shell door that logs every ad hoc script with a command that extracts them (note 12)."
    },
    {
      "cell": "tooling_starfish/notes",
      "question": "tooling_starfish",
      "chapter": "notes",
      "answer": "Start: generator door, logging, progress for anything over 1 s. Stop: the C library, temp worktrees, refusals that know their fix. Keep: godmode with only the public-term check. More: one kern. Less: Python component servers."
    }
  ]
}
```
