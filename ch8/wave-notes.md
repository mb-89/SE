# Notes for the wave reviews (8.3) and change requests (8.4)

## Wave 1
- E9.b6 passes by accident (landed with w1-C04): it looks for "retro" in the session start, and finds `retro_every` in the settings line. Test defect: the case should look for the due-retro sentence. Change request for chapter 7.
- C06 offers only log(); E2 reads the op log through `learn.Logged` (w1-C04). Contract addition to C06: a read of the log lines.
- C37 git: `Commit` adds every change (`add -A`); a settings commit takes other uncommitted files. `Commit` has no date or author, so "since <date>" (C33) is missing.
- C39 harness: a hook event carries no cwd; an absolute `file_path` inside the repository cannot be checked yet (w1-C29).
- `/se-config` with a bad set answers on stdout, exit 0 ("nothing changed"), as C33.e2 asks; C43 would make it a refusal. Align C33 error 2 with C43.
- C37 lists a merge conflict error but no merge, checkout or fast-forward use. The w1-C37 worker adds them to the Go interface (fake, real, contract suite) for `se land` (C18). Change request: add the uses to C37.
- `se land` (w1-C18) runs no Vale prose check. This agrees with the landing rule (prose rules are warnings; landing looks only at error and critical findings). Check that C18 and E8 say so.
- `se land` does not refuse uncommitted changes to tracked files. Decide: refuse, or land only the committed tree.
- Several chat settings share one `SE-Chat-Setting` trailer, joined by ", ".
- `main` and `origin` are fixed names in E8; no contract says where they come from.
- C21.e2 is skipped in real mode: the machine has `claude` on PATH, so a harness is found. The real runner should give the spawned `se` a PATH the case controls (test defect, chapter 7 runner).
- E5 depth check: when `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH` is not set, the order goes through. The harness default decides whether that is right; C20 should say what an unset value means.
- `se decide` writes the file and does not commit; the step tags wait for C25.

## Wave 2
- C36 and C37 gain `Files.In(dir)` and `Git.New(dir)` for `se new` (C41.u3). Change request: add the uses.
- E2 owns `.gitignore` (C41 use 3); designs.json does not list it. Change request on E2's owned paths.
- C05 has no way to close a finding; the worker built `E6.resolve_finding`. Change request: add the use to C05.
- No contract names the rule ids se-003 (op log not written) and se-004 (settings layer changed outside se config).
- C06 error 1: the "since <time>" is kept in a critical finding. Say so in C06.
- Each CLI command logs one line (E4); hooks are not logged per call; `se config set` from the CLI writes two lines.
- fix-C: se.toml is compared with HEAD whenever the op log does not confirm its hash (C04 error 4). `api.Registry` is still filled by init; results/1 stores only totals.
- C37 gains `Git.CommitEmpty` for the empty checkpoint of `se step done` (C42 error 4). Change request.
- The Copilot deny answer (C39.u2) is not built: no Copilot recording in se/tests/events/ (wave 0 Copilot half).
- State does not check that a step's owned paths existed in its checkpoint commit (C42 crosses).
- Rule se-005 is named in no contract. `se state --json` "open" is a string, several steps joined by ", " (C03 shows one).
- C31 does not say whose transcripts `se retro` reads; built as the caller's chat.
- Correction to the wave 2 checkpoint commit: the time was 21:14 to 22:39 UTC (about 1 h 25 min), and the subagent tokens were about 1.78 M (seven workers, one case writer, one review).

## Wave 3
- fix-E: `harness.transcripts` takes `at` (an event's transcript_path) as well as `since`; new registry call `E6.open_findings {rule}` (a read use of C05); op-log sources "learn" (gap line) and "state" (layer logged after a gap). Fold into the contracts at the wave 3 close.
- `rule.<id>.level` takes info, warning, error: the person can lower se-003 and se-004, not set critical. The se-004 default stands for both severities unless the person sets one.
- The Claude Code project folder name ignores Claude Code's shortening of very long paths and symbolic links.
- C43.u4 now fails SE through a broken findings file (CR-6 E3 ripple); the critical finding cannot be kept then.
- fix-F: "SE failed" is rule se-006 (a critical finding on the path "se <command>"; the same command working again closes it); C05 does not name it. Which rules a check tool serves is in no contract (Vale serves doc-003 here). `Harness.Version` reads `CLAUDE_CODE_VERSION`, seen in Claude Code's environment but not documented; Copilot gives none. With a broken findings file every command warns "findings not kept".
- w3-A: `se correct` proposes no check ("proposed check: none"): deriving a check from the words is a model's work; C08 does not say who proposes it. Step guidance is an embedded stand-in (`guidance.json`) until the installation (C01) is built. C27 does not say which chat a person's `se explain` reads; nothing writes the load ledger yet. `se checkpoint` refuses E3's files (`.se/corrections.toml`, AGENTS.md, `docs/decisions/`): no step owns them, yet C07 says the step's checkpoint commits a decision. Change request on C02 or C07: element-owned files that any step may commit.
- w3-B: C37 gains `files`, `tags` and `tag` (change request). C19.u1, C19.u2 and E8.b3 pass in real mode only: the memory runner teaches the programs fake no `go`; an untaught command counts as not implemented. Teach it, or mark them real-only. Not built: the release's own chat with the release agent (CR-1), the `.se/releases/` record, the changelog, reading the RAID register. Without git-cliff the version falls back to the Conventional Commits types, with a warning. Test defects fixed by the integrator: UC7.v1 (an invalid key, no format line, no SE-Setting trailer) and E8.b9 (the landing must be the agent's call).
- w3-C: the reference task of `se bench` runs about 2.5 s, and the memory suite spends that time too (C6: the memory suite is fast; the clock is a port). The hook is timed inside the process (no start of `se`); the checkpoint is timed as one commit in a scratch repository. C09 defines neither "high" (built as impact 4 or more) nor an open status. `se retro` reads the chats, warns that the rest is not built, writes no report. `se mcp` uses only the standard library; one help line per command feeds `se --list` and the MCP tool list.
- C19.u1, C19.u2 and E8.b3 are real-only (the memory fake has no `go`).
- Correction to the wave 3 checkpoint commit: the time was 22:39 to 00:35 UTC (about 2 h), and the subagent tokens were about 2.06 M (six workers, one case writer, one review). Next time take the time from `date -u` before writing the commit.

## Wave 4
- fix-G: Vale's JSON output and exit codes were read from Vale's source; the real Vale binary did not run (the worker's permission system blocked it). A wave 4 integration item: run the real Vale once against the adapter. Landings now run the prose check too (the worker's choice), so a prose rule raised to error blocks a landing; this costs Vale's time in every landing (C18 budget). Without Vale, a file's earlier doc-003 findings stay open.
- fix-I: I/O additions for a change request: C40 `sleep` and `reference` (the bench reference task through the clock), C36 `files.head`, a clock in the real files module (lock timing), C39 `version(chat, at)`. A closed risk is stored in a list below the RAID table (C09 does not say). se.toml is kept out of G8's element-owned files. A correction does not yet become a check: no contract says how such a check is stored or run (C08). MCP checked against the 2025-11-25 lifecycle, tools and base pages, not the full schema; no pagination. Each tool has a component/1 manifest; `registry/` of the project is read too.
- w4-A: `se <step>` keeps its input hash in the op-log line of the run, so "up to date" holds per machine only, and a step that was told to run but never checkpointed reads "up to date" on the next run (as the E4 sketch does). Change request: where the step-target hash lives, and that it counts only after the step's checkpoint. C39 gains `Harness.Export(env)`: Copilot's OpenTelemetry file export through `COPILOT_OTEL_FILE_EXPORTER_PATH` (GitHub docs, OpenTelemetry reference, read 9 Dec 2026). Handing a step to a worker (E5) is not built.
- fix-J: `~<other user>` is allowed and logged, not resolved (a home lookup needs an I/O operation no contract offers). Checkpoints now refuse `.gitignore`, `process/` and `registry/` files too (no step owns them; only the CR-7 G8 files pass): which step commits a change of the process model or a project component? A gap for the gate.
- fix-K: `.vale.ini` has no StylesPath (Vale stops when the folder is missing; git keeps no empty folder). `se new` with no name in a foreign repository makes it an SE project and commits nothing. Vale runs inside the after-tool hook, not in the background (C18 time budget). A link is refused only when the link itself is inside the repository. Not built: running a project component (the manifest does not say how a tool runs, a gap for the gate); files inside tar or zip archives are not read by the guard.
- Close (9 Dec, 02:26 UTC): integration test in real mode, all ready cases pass (memory: 0 fail, 3 skip; real: 0 fail, 0 skip). Time: 00:35 to 02:26. Agent tokens about 2.01 M: 1.48 M for the CR-7 cases, fix-G, fix-H, fix-I, the wave items and the review; 0.52 M for fix-J and fix-K. Wave 5's ready cases (UC4, UC5, UC7) already pass; no item was built for them.

## Wave 5
- Review `ch8/review-w5.md` (covers fix-J, fix-K and the wave 5 cases): 1 critical, 1 error, 4 warnings, 2 info. UC5.v2 and UC5.f3 fixed by the integrator (a real key). The runner checks a list answer; C42.u2 ready and red (no `gates()` call yet).
- fix-L: settings and component manifests are read with BurntSushi/toml v1.6.0 (TOML 1.1, which reads every 1.0 file; no maintained Go library has a 1.0-only mode). `process/model.toml` still has its own reader. The guard logs, and does not refuse, what it cannot see through (`xargs`, `sed -f`, `git apply`, archives unpacked into the root or `.se`). `/se-config reset` clears the chat setting only; the agent's `se config reset` is refused. A settings file that is not valid TOML has no keys: `show` warns, `set` refuses. Gap for the gate: in a foreign project, git commands that write (commit, checkout) are still allowed (E6 says refuse every write; open question 1 to the person). Memory run: 0.12 s (the library decodes each installed manifest).
- Gate preparation, the 40 underspecified cases rechecked against the contracts after CR-5 to CR-8: 11 ready (C29.u1, E4.b4, E4.b5, UC2.f1 pass already; C26.u1, C31.u1, E2.b13, E4.b3, E9.b2, UC2.v1, UC9.f1 red for the right reason), 29 stay manual with the missing fact in each note. Gaps for a change request: C41 keys of `modules.toml` and `io-suites.toml`; C35 the change/1 syntax, its trace data and an open or closed state; the tree argument of C10 `results_for`; the event that starts E9's step-cost extraction.
