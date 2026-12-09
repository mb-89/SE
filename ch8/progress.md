# Build progress (8.1 hand-in notes; one entry per item, newest last)

## w1-C43 (walking skeleton; C43 answers and refusals)
- Built: `cli.Answer` (E4, `se/internal/cli/`), the one C43 form for every element: `cli.Result(..).Warn(..)` exit 0,
  `cli.Refuse` exit 2, `cli.Fail` exit 1, `cli.Stub` ("se: not implemented", exit 3) for a part not built yet;
  `Answer.Hook` answers a hook event through the harness module. `cli.Closest` gives the closest names (edit distance,
  a swap of two letters is one edit). `app.Run` dispatches through the `commands` table (names from the contracts;
  nil = not built; a name that starts with a digit is a step, not built). Elements built only as far as the C43 cases
  need: `state.Mode` (E2), `testsel.Test` (E7: no-selector warning only), `checks.Check` (E6: Vale on the person's
  Markdown, critical finding in `.se/findings.json` when Vale cannot run), `checks.Guard` (E6: `git push --no-verify`).
- Next worker: grow an element by giving its command a function in `app.commands`, and return `cli.Stub` from any
  path not built yet so other cases skip instead of fail. C29.u7 now fails (it skipped before): the guard refuses,
  but logging the refusal needs C06 `log()` of E9 (`se/internal/learn/`), outside this item's paths.

## w1-C29 with w1-C06 (hook path guard; operation log)
- Built: `learn.Log` (E9, C06): appends `time<TAB>source<TAB>operation<TAB>result[<TAB>details]` to `.se/op.log`
  (first line `# format: op-log/1`, time RFC 3339 UTC from the clock), registered as the call `E9.log`.
  `checks.Guard` (E6, C29): `split`/`expand` (shell.go) parse a line into simple commands (quotes, escapes, `$VAR`
  from the line and the environment, redirects, `$( )`); `read` strips env/timeout/nohup/nice, refuses
  `git push --no-verify` and `git -c core.hooksPath` (rule A8), finds the replaced commands (`replaced`, setting
  `step.<id>.manual`, default allow = warning), marks any other program unguarded (logged; refused in a foreign
  project). Each refusal is logged with `rule=<id>`. `checks.After`: findings of the changed file (Write, Edit) to
  the agent. `checks.checkFile` runs `fileRules` (des-004 so far) at the level in force and keeps the findings.
  `state.Setting` (C04): chat file beats `se.toml` beats the reader's default (small TOML reader, no hash check).
- Next worker: the guard answers "not implemented" for a redirect to a file, the programs in `notBuilt` (writing
  programs with target forms, and `se` itself for `se config set`) and the Write and Edit tools: add the target
  reading there. A hook event carries no cwd and the files module refuses absolute paths in the repository, so an
  absolute `file_path` cannot be checked yet (I/O module change). `cli.Answer.Hook` now passes warnings as context.

## w1-C04 with w1-C33 (settings; the person's /se-config)
- Built: the key schema in `state` (E2): each element declares the keys it reads with their defaults (`Settings`
  maps in checks, learn, delegate; `app` init hands them to `state.Declare`); the value type comes from the default,
  the string values from `choices` (level, manual). `state.Setting(x, chat, key)` gives `Value{value, scope}`; chat
  "" is the release read (Q9). It is registered as the call `E2.setting`. A layer counts only when the file is as
  `se config` wrote it (`learn.Logged`: the last op-log line with `<path> sha256=<hex>`) or, for se.toml, as at
  HEAD; else the layer is skipped and the error wraps `api.ErrNotImplemented` (the critical finding is C04 error 4).
  `state.Config` (`se config show|set`), `state.Typed` (UserPromptExpansion `se-config`, words split by
  `cli.Fields`, never shell; a refusal there answers "nothing changed" with the cause on stdout), `state.Start`
  (session start: project settings off default with the `SE-Reason` trailer of the commit that set them). The
  guard refuses `se config set` (rule C04) with `state.PersonOnly`.
- Next worker: `state.Start` answers "not built" when it has nothing to list (C25 mode, state and next step are
  not built). The critical finding of a layer changed outside `se config` needs E6's report_finding (C05).
  `/se-config reset` is not built. se.toml is rewritten flat (dotted keys, sorted): comments are lost.

## w1-C02, w1-C10, w1-C18 (checkpoint; test results; landing: stuck)
- Built: `state.Checkpoint` (E2, C02: `se checkpoint --step <id>`): mode first (foreign refused), the step from the
  process model, every changed file must be in the step's owned paths (else refused with the owning step or
  element), no change refused ("has no output"), then one commit `step <id>` with `SE-Step:` and `SE-Version:`
  (`state.Version`). `state.Model` (C42) answers the model of the E2 evidence sketch (kickoff, 6.1, 6.2, 6.3, notes)
  when the project has no `process/model.toml`; reading that file answers `ErrNotImplemented` (C42 cases).
  `testsel.ResultsFor` (E7, C10), call `E7.results_for {tree}`: reads `.se/results/<tree>.json` (results/1, fields of
  C10 use 1); none -> "no results for <tree>; run se test". Nothing writes results yet.
- Stuck, C18.u1 (`se land`): the C37 Go interface (`sio.Git`) has no merge, no checkout and no way to move the
  default branch ref, so E8 cannot merge main into a temporary tree, fast-forward main, or leave HEAD on the
  landing commit. This is an I/O module change (se/internal/io/, outside the item's paths). Proposal: add to
  `sio.Git` `Merge(ref, message string, trailers map[string]string) (id string, conflicts []string, err error)`
  (C37 error "merge conflict -> the conflicting paths"), `Checkout(branch string) error` (the fake has one) and
  `FastForward(branch, id string) error`, with fake, real and contract suite. No land code written.
- Design gap: no contract fixes the real process model; the built-in default is the evidence sketch's model, which
  the cases assume. The real model should come from the installation (C01) or `process/model.toml`.

## w1-C37 with w1-C18 (git merge, checkout, fast-forward; `se land`)
- Built: `sio.Git` gains `Remotes`, `Checkout(ref)` (a branch, or a commit id: detached HEAD), `Merge(ref, message,
  trailers) (id, conflicts, err)` (always a merge commit; on a conflict nothing changes and it answers the paths; with
  nothing to merge an error) and `FastForward(branch, id)` (only a branch that is not checked out, only forward).
  Fake: commits have parents, `Log` gives every ancestor newest first, a merge works on whole files (a file both
  sides changed is a conflict, where git may merge the lines). Real: `git merge --no-ff`, `merge --abort` on a
  conflict, `merge-base --is-ancestor` + `update-ref`. Three new C37 suite cases (remotes, land, conflict).
- `land.Land` (E8, C18): mode, work branch, nothing-to-land check, then checks out main's commit (the temporary
  tree), merges the work branch with `SE-Landing: <n+1>` and `SE-Chat-Setting: k=v[, k=v]` (state.ChatSettings),
  refuses on a conflict, runs `checks.Blocking` (E6: file rules on the changed files, then the open error and
  critical findings) and `testsel.For` (E7: no tests yet; a language with a selector answers not built), then
  fast-forwards main, checks out main (HEAD shows the landing) and pushes main to `origin` if it exists. Any
  refusal checks the work branch out again; main is untouched. A refused push answers a refusal with git's text.
- Next worker: landing runs no Vale prose check (C18.u1 has notes/a.md and no Vale; Vale findings are warnings,
  which a landing does not read). Uncommitted tracked changes are not refused: they ride into the merged tree's
  checks but not into the merge commit (the git port cannot tell tracked from untracked changes). Several chat
  settings share one `SE-Chat-Setting` trailer, joined by ", " (the trailers map has one value per key; C32 must
  split it). The default branch is the constant `main`, the remote `origin`: no contract names where they come from.
  Change request still open: add merge, checkout, fast-forward and remotes to C37's uses.

## w1-C07, w1-C20, w1-C21 (se decide; delegate depth check; se install harness check)
- Built: `guidance.Decide` (E3, C07, new package `se/internal/guidance/`): `se decide <title>` writes
  `docs/decisions/NNNN-<slug>.md`, NNNN one above the highest number there, from a MADR 4.0 template in the code
  (frontmatter `format: madr/4`, `status: proposed`, the date from the clock). It does not commit. `delegate.Delegate`
  (E5, C20, call `E5.delegate {order}`): refuses when `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH` in the environment is
  below 3; the rest answers not implemented. `install.Install` (E1, C21, new package `se/internal/install/`):
  `install.Found` runs `claude --version` and `copilot --version`; none answers -> refused "install Claude Code or
  Copilot first: <Claude Code setup link> or <Copilot CLI install link>"; else not implemented.
- Next worker: the decision carries no step tags yet (E3 guidance binding needs the current step, C25 not built), and
  the options of C07.e1 have no input (case manual). The template should come from the installation (C01) once
  E1 installs files. With the variable unset, the depth check passes (the harness default is not known to SE).
- Test environment: C21.e2 needs no `claude` on PATH. This machine has `/opt/node22/bin/claude`, so in real mode
  the case skips (a harness is found, the rest is not built); with that folder off PATH it passes.

## fix-1 with fix-2 (wave 1 review findings 1, 4, 5, 12; finding 6 stuck)
- Built: `files.Local` (the local entries of C41's table) and `files.IsLocal`. The git module counts them as ignored
  with or without a .gitignore: `Changed`, the new `Untracked` and `Commit` (real: `:(exclude)` pathspecs; fake:
  filtered) never name or commit them, so the checkpoint's owned-path check and every commit leave them out
  (finding 4). `se land` refuses a tracked change that is not committed (staged or not) before any checkout:
  "changes not committed: <paths>; remedy: commit them with se checkpoint --step <id>, or undo them, then se land".
  Untracked files take no part: the landing's changed files are the merged tree's minus the untracked ones (1).
  `checks.Blocking` answers only findings on the landing's changed files, and removes the findings of a changed
  file that is gone; `checkFile` removes the findings of a deleted file it meets (5). `cli.Refuse`, `Fail` and
  `Warn` keep the first line that is not blank; `git.Line(err)` picks git's meaningful line (the remote's reason of
  a refused push, else the first line that is not a hint, a warning or "To <url>") (12).
- Stuck, finding 6 (E2 commits on the default branch): a refusal on `main` makes passing cases fail. C02.u2, E2.b4
  (`se checkpoint`) and C33.u2 (`/se-config set --project`) commit on `main`: their `se_project` setup makes `main`
  and no work branch (tried: 6 cases fail, C02.e1/e3/C16.e1 too when the check runs before the others). The E2
  design also has `se new` make "a first checkpoint" on the new repository's only branch. Change request: the cases
  check out a work branch (as C18.u1 does), and C02 adds the error and says what `se new` commits. Proposed text:
  "se: refused: on main: only se land writes the default branch; remedy: git checkout -b <work branch>, then
  se checkpoint --step <id>". Not built.
- Change requests: C37 gains `git.untracked()` and says that the C41 local paths count as ignored; C43 says that a
  program's text with several lines gives its first meaningful line.
- Next worker: the git fake has no index, so a new file that is staged but not committed is untracked there and
  tracked in real git. `Commit` still takes every other change (finding 2).

## fix-A (wave 2: CR-5 git, landing and checkpoint; D1 to D4, D7, D8, D16)
- Built: C37 `sio.Git`: `Commit(message, trailers, paths)` commits only the named paths (real: `add -A -- <paths>`,
  then `commit --only`; what else is staged stays staged), never a local path; `Trailers` is an ordered list (`Get`
  gives the first value); `Commit` has `Date` and `Author` ("name <email>"); `DefaultBranch()` (D7); `Show(ref,
  path)`. C36 `Files.Append(path, line, by)` (real: `O_APPEND`, one write). Suite cases for both, fake and real.
  E9's op log appends only. E2: checkpoint and `set --project` refused on the default branch (not in a repository
  with no commits); both commit only their paths; a set on a layer changed outside se config starts from HEAD's
  se.toml or empty and warns with the dropped change. E8: default branch and remote from `DefaultBranch`, one
  `SE-Chat-Setting` per setting, "N files have uncommitted changes", a failed push is a warning, no remote is said.
- Contract gaps (not changed): C37 lists no read of a file at a ref; D2 (start from HEAD's se.toml) needs it, so
  `Git.Show` is built: change request. C37 use 8 says "else init.defaultBranch"; the module takes it only when that
  branch exists (else a machine's global setting points the landing at a branch the repository lacks): confirm.
- Next worker: the git fake dates a commit by its `Clock` field (nil: 1 Jan 2026). The memory runner does not set
  it (`m.git.Clock = m.clock` in tests/memory_test.go, outside my paths), so C33.u4 "since 8 Dec" needs that line.

## fix-B (wave 2: hooks, settings and decisions; D9, D14, CR-5 D17; review findings 7 to 10)
- Built: `se decide "<title>" --option A --option B` (fewer than two refused; options listed in the record).
  A bad `/se-config` (unknown key, bad value, unknown verb) is a C43 refusal (exit 2, stderr); `reset` still not
  built. Session start: "since <commit date>" from the setting's commit, and "a retro is due" from
  `learn.RetroDue` (last `SE-Landing` number against `learn.retro_every` and the reports in docs/retros/).
  `sio.Answer.Event` carries the event kind: the context of a tool event goes out as Claude Code
  `hookSpecificOutput.additionalContext` JSON (9). An unknown payload (also a tool event with no tool name) is
  allowed and logged "unknown hook payload" in an SE project (8). Guard (7): unique starts of `--no-verify`,
  `GIT_CONFIG_KEY_n`/`GIT_CONFIG_PARAMETERS` with core.hooksPath (line, `env`, `export`, environment),
  `git config core.hooksPath <value>`, and writes to se.toml or .se/sessions/ by redirect, `sort -o`, `uniq in
  out` (rule C04); other write targets still answer not built. Mode first (10): `se config set`, `se decide` and
  the prose check write nothing in a foreign project. Memory runner: `m.git.Clock = m.clock`.
- Case defect: UC5.f1 (wave 5, passed by chance) wants the closest keys on stdout; D14 and C33.e2/e3 make a bad
  `/se-config` a refusal on stderr, so UC5.f1 now fails (the closest keys are in the stderr line). Change request:
  UC5.f1 checks `stderr_contains ".level"` and exit 2.
- Next worker: the Write and Edit tools before a call are still not built in the guard (C04.e3 needs the target
  check there; `settingsWrite` in checks/guard.go does it for shell). The retro count assumes one report file per
  retro in docs/retros/ (no contract fixes how SE finds the last retro).

## fix-C (wave 2: harness port, stored formats, real runner; CR-5 D5, D6, D10, D11, D13; findings 11, 15, 16, 19, 20, 23, 24, 25)
- Built: C39 `Harness.Caller(env)` ({chat, by}: `SE_CHAT_ID` set -> the agent's call with that chat, else the
  person's; `SE_CALLER` is no longer read) and `Harness.SpawnDepth(env)` (`CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH`,
  unset or not a number counts as 1), `Event.Cwd`; suite cases for fake and real. Only `internal/io/harness` names
  those variables; the elements pass `x.Env`. `E9.logged {path}` -> `{sha256}` (null for none). `state.Model`: the
  project's `process/model.toml` (process/1, `[[step]]` tables), else the installed model (`state/model.toml`,
  embedded in `se`). `E2.step {id}`. Landing line from E6's report (`checks.Blocking` -> `Report{Found, Blocking}`,
  warnings counted) and E7 (`tests P/S`: the selection, `results_for` of the merge commit when it selects tests).
  C41: `state.CheckFormat` (newer major refused with `state.Newer`, older read) in the settings, findings, results
  and model readers; rule `se-002` (E6, level error) finds a missing format line on the paths of C41's table
  (`checks/formats.json`). Session start answers exit 0 with nothing. No schema global: `state.Schema` is passed
  (`app.schema()`, `checks.Settings()`, ...), `state.Read(x, schema, chat)` reads the layers once per call; se.toml is
  compared with HEAD (`git.Show` of that one file) only when the op log does not confirm its hash. Replaced commands:
  `checks/replaced.json`. Real runner: the spawned `se` gets PATH = the fakes, `se`, and links to git and go.
- Cases: C06.u2, C20.e2, C42.u4 pass; also C42.u1 and C41.e1. C21.e2 runs (passes) in real mode.
- Now failing (skipped before): C25.u1, E2.b1, E2.b3. Finding 20 makes an empty session start exit 0, so these
  cases of the C25 part of session start (mode, state, next step: not built) fail instead of skip.
- Choice to review (finding 25): the brief says "compare with HEAD only when the hash is unknown"; C04 error 4 says a
  pull or checkout of a committed se.toml is not flagged, so a known hash that differs is compared with HEAD too.
- Left: `api.Registry` is still filled by package `init` (the test runner calls `api.Call`); `E2.setting` is now
  registered by `app`. `Event.Cwd` is not used yet (an absolute `file_path` under cwd could now be checked).
  results/1 still holds totals, not one result per test and input hash (C10). Copilot halves of caller and spawn
  depth wait for wave 0.

## w2-C05, w2-C04, w2-C41, w2-C06 (findings; settings guard and changed layers; stored formats; op-log failure)
- Built: E6 `checks.ReportFinding` (call `E6.report_finding`): a remedy is required ("finding needs a remedy"), one
  of the four severities, SE projects only; the same rule, path and line reported again while open stays as first
  reported. `checks.Resolve` (call `E6.resolve_finding`) closes a reporter's finding. `se findings --open`:
  "N open (1 error, 2 warning)", then one line each; findings/2 refused (C41). The guard refuses Write, Edit and
  MultiEdit on se.toml or .se/sessions/ (rule C04, logged). E2: a layer changed outside se config is skipped with a
  critical finding (rule se-004, E2.setting answers the default with no error); a good read or a new set closes it.
  E9: `learn.Log` that cannot write keeps a critical finding (rule se-003) "op-log not written since <time>" (first
  failure kept); the next line written closes it. E4: each CLI command in an SE project logs one line
  (`cli.Answer.Log` adds details: a landing refused by findings logs `findings=N rule=<id>`). `se state` is still a
  stub, but passes on E6's open critical findings as warnings (stderr; the C43 stand-in now prints warnings).
  `se new <name>`: repository, se.toml, .gitignore with C41's local paths, first commit with `SE-Version:`.
- I/O change (change requests for C36, C37): `Files.In(dir)` (the module of a folder of the repository, same
  rules) and `Git.New(dir)` (git init on init.defaultBranch, else main); fake, real and suite cases. `.gitignore`
  added to E2's owned paths in `files.Default` (designs.json E2 "owns" lacks it, C41 use 3 says E2 writes it).
- Contract gaps (not changed): C05 has no way to close a reported finding (built `E6.resolve_finding`); the rule
  ids se-003 and se-004 are named in no contract. C06 error 1 says where the warning shows, not where the time is
  kept: it is the critical finding. Hook calls are not logged per call (only refusals and unguarded commands), so
  `se config set` from the CLI logs two lines (E2's with the hash, E4's for the command).
- Also green now: C18.e2, C18.u2, E2.b9, E2.b14, E6.b11. Next worker: the guard still answers "not built" for
  Write and Edit on other paths (outside the repository, foreign project). When C03 builds `se state`, keep
  `state.State`'s warnings.

## w2-C42 with C03, C25, w2-C39 (process model state; se state; session start; hook refusal; no transcript)
- Built: `state.ReadStatus` (E2, C03, C42): state from the `SE-Step:` trailers of HEAD's history and the model; a
  trailer the model does not know maps through `renamed_from`, else it is not counted and one warning finding
  (rule `se-005`, path process/model.toml) names the ids (closed when none is left). A step is open when its owned
  files differ (`Git.Changed`) from its last checkpoint (not done: from the newest checkpoint, else the root
  commit), uncommitted files included; an open step is not done. "5.3 done before its input 5.2"; next = earliest
  step not done whose inputs are done (repeatable steps never block and are never proposed; none: "next: done").
  "not pushed" when the branch's commit is not on its remote. Foreign project: state from nothing. `se state`
  ("done: 4.1-4.4, ...; open: ..; next: <id> <name>", then early steps, changed files of each open step, not
  pushed), `se state --json`. Session start: "mode: SE", the state lines, then settings and retro; logs
  `se_version` and the harness dialect. `se step done <id> --reason <why>`: work branch, step in the model, an owned
  path there, then an empty commit with `SE-Step`, `SE-Version`, `SE-Reason`. E4: `se --list` from the model
  (steps, then tools); `se <id>` is a step only when the model has it (else unknown, closest of tools and steps).
  Guard: Write/Edit/MultiEdit outside the repository (the event's cwd, where se runs) refused (rule Q16).
  `se retro` (E9): the caller's chat transcript must exist, else the C39 refusal; Copilot only on PATH: not built.
- I/O change (change request C37): `Git.CommitEmpty(message, trailers)` (real: `commit --allow-empty --only`, what
  is staged stays staged); fake, real, suite case. Also fixed a flaky git suite case (map order of `New`).
- Gaps (not changed): no Copilot recording in se/tests/events/, so C39.u2's Copilot deny output is not built (Claude
  Code only). C42 "owned paths existed in that commit" is not checked in the state. C03's JSON `open` is a string;
  several open steps are joined by ", ". C31 does not say whose transcripts a person's `se retro` reads (built: the
  caller's chat). Rule `se-005` is named in no contract. The guard does not resolve symbolic links yet.
- Also green now: C03.u1, C03.u2, C03.e1, C26.e1, C28.u2, C31.e1, E2.b5, E2.b6, E4.b1.

## fix-D (wave 3: review w2 findings 1, 2, 3, 4, 13; runner R1, R2)
- Built: C39 `Harness.SetCaller(chat, env)`: the session start (`state.Start`, every mode) appends
  `export SE_CHAT_ID=<chat>` (shell-quoted) to the file `CLAUDE_ENV_FILE` names (none set: nothing) (1). Guard: reads
  `sh|bash|zsh|... -c <line>` and `eval` (nested up to 8), strips `exec`, `command`, `sudo`, `xargs`, `time`, ... with
  the options that take a value (`env -u` unsets, `env -S` splits) (1). C36 `Files.Rel(p)` (absolute path in the
  repository -> relative, anything else "<p> is outside the repository"); `Rules.Repo` (Real: Root made absolute);
  After and the guard use it (2). C36 `Files.Write` is atomic (temp file + rename) and `Files.Update(path, by,
  change)` changes a file under a lock (real: an O_EXCL lock file in the system temp folder, stale after 10 s);
  findings.json changes only through it (3). `git.Top(dir)`; `cmd/se` roots every module at the top folder, and
  `sio.IO.At(dir)` re-roots at a hook event's `cwd` (app.hook) (4). onDefault refuses with no branch checked out and
  with no default branch known (as `se land`); a repository with no commit still passes (13).
- Runner: the chat step runs `se hook SessionStart` (session_id = chat id, CLAUDE_ENV_FILE outside the repository)
  and gives the file's variables to `by: agent` runs and api calls (as the agent unless `by: person`); hooks get none;
  a prompt's session_id is the chat id; `{root}` in an event is the run's cwd; no SE_CALLER. The commit step leaves
  out C41's local paths (as se new's .gitignore): the session start now writes `.se/op.log` before commit steps, and
  E8.b10 failed with the op log tracked on the work branch.
- Counts: memory and real both 133/4/29 before, 135/2/29 after (C29.a1, C43.a1 green; C03.u3, C04.e5 are fix-E's).
- Change requests: C36 gains `update` and `rel`, and says a write is whole; C39 gains `set_caller` (the write to
  CLAUDE_ENV_FILE) and `sio.IO.At`. A harness with no CLAUDE_ENV_FILE leaves the agent's calls as the person's
  (silent; the guard still refuses the wrapped forms).
- Next worker: the atomic write leaves a `.<name>.tmp-*` file next to the target for a moment; it is not in C41's
  local paths. Symbolic links are not resolved: an event cwd through a link (macOS /var) makes an absolute path
  outside. The session start answer has no line break at its end (pre-existing).

## fix-E (wave 3: CR-6 E1, E2, E3, E7, E8, E9, E11; review w2 findings 5, 6, 7, 8, 9, 18)
- Built: `se state --json` gives `open` as a list when more than one step is open (E8). A session start with a chat
  and no `CLAUDE_ENV_FILE` warns (`harness.ErrNoEnvFile`); `cli.Answer.Hook` now also prints a hook's warnings on
  stderr in the C43 form (E11). E2 reads a layer as: logged hash -> used; else project layer as at HEAD -> used, and
  when the last commit that changed it has no `SE-Setting` trailer a warning se-004 names that commit (E2, f9); else
  the log cannot tell (se-003 open, or a gap line after the layer's last logged write) -> used, and E2 logs the layer's
  hash ("settings read after an op-log gap") so a later hand change shows again (f5); else critical se-004. E9: the
  next written line after a failure writes a gap line, then closes se-003 (E7). Landing: open errors on the changed
  files plus every open critical finding anywhere (E1, f6). C39 `Harness.Transcripts(since, at)` (fake, real, suite):
  Claude Code's `<CLAUDE_CONFIG_DIR or ~/.claude>/projects/<repository path, every non-alphanumeric as ->` and the
  folder of `at`, an event's `transcript_path` (`Event.Transcript`; the session start logs it as `transcript=`);
  `se retro` reads every chat since the date of the last commit that changed docs/retros/, then answers not built (f7).
  Guard: targets of cp, mv (and its sources), ln, install, rsync (last argument, a folder destination, `-t`), tee,
  sed -i, dd of=, truncate, rm, shred, and `cd` before a redirect or a writer, for se.toml and .se/sessions/ (f8).
  Rules se-001 to se-005 in E6's `levels` with `rule.<id>.on/level`; `ReportFinding` applies them (off: not kept; a
  level the person set replaces the reporter's severity) through `state.Peek` (a settings read that reports nothing,
  so no loop); the same finding with another severity replaces the open one. se-001 (Vale missing) is a warning:
  `se check <md>` answers the finding, exit 0 (f18, E3). Runner: setup step `transcript` (memory: the fake's chats;
  real: HOME in the case's harness folder).
- Case defect (now failing, passed before): C43.u4 uses a missing Vale as its "SE failed" path; CR-6 E3 makes that a
  warning (and with E1 a critical se-001 would block every landing on a machine without Vale, against C18 "a missing
  tool of a warning-level rule does not stop it"). Change request: C43.u4 needs another SE failure (fix-F finding 14
  makes every `cli.Fail` keep a critical finding). Manual C21.u3 still says "prose rules now report a critical finding".
- Counts: memory and real both 135/3/29 before, 137/1/29 after (C03.u3, C04.e5, C39.u6 green; C43.u4 red, above).
- Contract notes (not changed): C39 transcripts takes `at` as well as `since`. `rule.<id>.level` takes info, warning,
  error, so the person can lower se-003 and se-004 but not set critical; the se-004 default level stands for both
  severities unless the person sets one. New registry call `E6.open_findings {rule}` (C05 read use; E9 reads se-003).
  Op-log sources "learn" (gap line) and "state" (layer logged after a gap) are new. C31.e2 can be ready now.
- Next worker: the project folder name ignores Claude Code's shortening of very long paths and symbolic links (git
  gives the real path). A gap lets an unlogged chat-file change through once, at the first read after the repair.
  The guard reads settings targets only; other targets of the writers still answer not built.

## fix-F (wave 3: review w2 findings 10, 11, 12, 14, 16, 17, 20, 21, 22; CR-6 E3 se-001 severity)
- Built: reads stay reads (16): `state.Read`, `state.ReadStatus` and `learn.Log` write no finding; they give
  `api.Finding` values (no severity = close), the command adds them to its answer (`cli.Answer.Report`) and app
  applies them with `checks.Apply` (one locked change, and no lock or write when nothing changes). A layer read after
  an op-log gap gives its hash for the command's log line (`Layers.Logs`). `state.Peek` is gone. One op-log line
  per command (22): a command that logs its own line (se config set, with the hash) sets `Answer.Logged`. No global
  state (17): no `init`; app builds the commands and the calls (`sio.IO.Calls`, `app.Call` for the runners);
  `files.Default()`, `files.Local()`, `programs.List()` are functions; a cmd/se test fails on any `init` or exported
  map or slice variable. SE failed (14): every "se: critical" keeps se-006 critical on path "se <command>"; the
  command that works again closes it. Checkpoints (12): a trailer commit counts only when it holds an owned path
  (`git.show`; for an owned folder, a file a commit of its history changed); `se step done` needs the output committed.
  Formats (11): a newer process model is a refusal (exit 2); the op log reader and writer read its format line
  (format check now `api.CheckFormat`). TOML (10): a set changes only its key's line; inline tables and arrays over
  several lines are read. Harness version (20): new C39 `Harness.Version(env)` (Claude Code: `CLAUDE_CODE_VERSION`),
  logged as `harness_version=` (unknown when unset). Closest keys (21): a whole command only when one reading is
  certain. se-001: the strictest level in force of the rules the tool serves (Vale: doc-003), unless the person set
  rule.se-001.level; none of them on: no finding.
- Counts: memory and real both 138/0/29 before and after.
- Contract gaps (not changed): C05's own rules lack one for "SE failed" (C43 use 4): built as se-006, its path names
  the command, not a file. C39 lacks a harness version: `Harness.Version` reads `CLAUDE_CODE_VERSION`, seen in Claude
  Code's environment, not documented; Copilot gives none. No contract lists which rules a check tool serves: Vale
  serves doc-003 (`checks.served`). The calls registry rides in `sio.IO.Calls` (E9 reads E6's open se-003 through it).
- Next worker: a hook logs a line only when its answer has details (a gap hash); the gap hash of a check's own
  settings read is not logged (the next command logs it). With a broken or newer findings file every command warns
  "findings not kept". `se step done` answers "has no committed output" (was "has no output").

## w3-C08, w3-C14, w3-C15, w3-C27, w3-C25 (E3 guidance: corrections, house rules, step context, explain; C25.e1)
- Built (`se/internal/guidance/`): `se correct "<words>"` (C08) keeps `[[correction]]` id/words in
  `.se/corrections.toml` (corrections/1, appended under the file lock; other keys stay), ids `c-NNN` one above the
  highest; the same words again (letter case, blanks, end stop do not count) answer "c-NNN already kept; ..." and
  log `repeated=c-NNN` (DEC4 tripwire). `se house-rules` (C14): refused in a foreign project; adds the SE line
  "Run `se state` first in each session." to AGENTS.md after the person answers y (C25.e1); a file that holds it is
  left as it is. `E3.step_context {step}` (C15): the step must be in `state.Model` (else "no step 6.9 in the process
  model; steps: <closest>"); the notes with its tag come from the embedded `guidance/guidance.json`. `se explain`
  (C27): no `.se/load-ledger` -> refused "no load ledger for this session; remedy: explain works from the next step
  on; ..."; a ledger there answers not built. E4: a command gets `cli.Term` (stdin and stdout); `Term.Confirm` asks.
- Counts: memory and real both 138/0/30 before (the brief said 29), 145/0/23 after.
- Gaps (not changed): the check a correction becomes is a model's work: SE answers "proposed check: none" and keeps
  no check; with no check the on/off state of C08 error 1 is not read. `guidance.json` stands in for the installed
  notes and their step tags (C01 not built); the project's own skills/ and rules/ and the decisions' step tags are not
  read. C27 does not say which chat a person's `se explain` reads, and nothing writes the ledger yet. The house rules
  from the code and the history are the agent's part (C14.u1 eval); SE only writes its line.
- Next worker: E3's committed files (`.se/corrections.toml`, AGENTS.md, docs/decisions/) are in no step's owned
  paths, so `se checkpoint` refuses them ("owner is E3 Guidance"), though C07 says the step's checkpoint commits a
  decision. No contract says who commits them: change request for C02 or C07.

## w3-C17, w3-C19, w3-C32 (E6 check forms; E7 test selection; E8 release)
- Built: `se check --changed` (files changed since the newest `SE-Step` commit, else the first commit), `se check --all`
  (`checks.Tree`: HEAD's files and the changes since), `--release` (chat "": project settings and defaults, Q9); a path
  is made relative with `Files.Rel`, outside -> refused. `checks.Paths` checks many files (prose answers
  `ErrNotImplemented` when Vale runs: reading Vale is still not built). E7 (`testsel`): one adapter per language behind
  the programs module: Go (`go list -deps -test -json=...`, test binary deps, `go/parser` counts `TestXxx`, `go test
  -json -count=1`, per test a hash of the files it builds from), pytest-testmon (`--testmon -q -rA`, node ids) and Jest
  (`--ci --json --passWithNoTests --changedSince=<base>`). `Select` / `All` keep `.se/results/<tree>.json` (results/1
  with `tests: [{id, result, inputs}]`); `se test`'s tree is HEAD's id, plus `-<hash>` of the changes. `se land` asks
  E7 to run the affected tests of the merged tree, reads them back with `ResultsFor` (wave 1 finding 11) and refuses a
  failed test (E8.b3 green in real mode). `se release` (`land.Release`): mode, no uncommitted change, last version tag
  on HEAD's history, E6 checks the whole tree with project settings, E7 runs the release suite, any open warning or
  worse -> "no tag: N open findings: ..." (F16), then the default branch, then the report and `Tag? [y/N]`; yes makes
  an annotated tag `v<version>` with the report as record and pushes it to the remote. Version: `git-cliff
  --bumped-version` when it runs, else Conventional Commits types since the last tag (warning); first release 0.1.0.
- I/O change (change request C37): `Git.Files(ref)`, `Git.Tags()`, `Git.Tag(name, message)` with fake, real and suite
  cases. C38 fake: a command nobody taught still says "not taught: <cmd>" and now wraps `sio.ErrNotImplemented`, so an
  element meeting it answers "not implemented" (memory world has no `go`).
- Counts: memory 145/0/23 -> 155/1/12; real 145/0/23 -> 158/1/9. Memory skips C19.u1, C19.u2 and E8.b3 (the memory
  runner teaches no `go`; change request: teach it or mark them real-only). No case that passed before fails.
- Case defects: UC7.v1 (wave 5, now fails) writes `rule.doc-003 = "off"` (no such key; C04 has `rule.doc-003.on =
  false`), no format line, committed by hand: se-002 error and se-004 warning stop the release before the report.
  Change: `format = "settings/1"`, `rule.doc-003.on = false`, commit with `SE-Setting`/`SE-Reason` trailers. E8.b9
  runs `se land` as the person, so the chat setting is not in force and the landing is refused; it passes because the
  release (on the work branch) still names des-004. It needs `"by": "agent"` on the land step (checked by hand: then
  the landing goes through and the release on main refuses with des-004).
- Gaps (not changed): the release's own chat with the release agent (CR-1), the record in `.se/releases/` and the
  changelog are not built; high risks: no `docs/raid.md` -> none, a register -> not implemented (C09 reader). R4 says
  the release suite runs a language with no selector; SE has no runner for it (Rust: no cargo adapter), so the release
  warns. F15's reuse of a passing result for the same inputs and F27's error finding for a failed test are not built
  (no rule id; `se test` warns). testmon and Jest keep their own selection key: no input hash. `.testmondata` and
  `.pytest_cache` are not C41 local paths. Go: one module at the root; embed and cgo files are not in the hash.

## w3-C09, w3-C31, w3-C28 (E9 RAID register, bench, retro reads; E4 se mcp; runner real_only)
- Built: `se raid add <risk|assumption|issue|dependency> "<entry>" --p --i --tripwire --fallback --source` (C09):
  docs/raid.md (raid/1: front matter `format: raid/1`, one Markdown table with C09's eight columns, `\|` in a cell),
  ids per type R/A/I/D one above the highest, source the caller's chat or "person"; a risk needs --p and --i (1 to 5),
  impact 4 or more needs a tripwire. `learn.HighRisks` reads it now: risks with impact 4 or more go to the release
  report. `se bench` (C31 use 3): a fixed CPU reference task (FNV chain, about 2.5 s here), then hook (parse + answer
  of a PreToolUse Bash event, in process), checkpoint (one commit with SE-Step in a scratch repository
  `.se/bench/repo`), Vale (`checks.Vale` on `.se/bench/sample.md`) and trace (not built: "not timed"), each scaled
  to the 2 s reference; over a limit or not timed is a warning; each run kept in `.se/bench/<time>.json` (bench/1).
  `se retro` with transcripts: "retro N: M chats, K transcript entries since ..." and a warning that the rest is
  not implemented; no report is written, so the retro stays due. `se mcp` (C28 use 3, standard library only): MCP
  stdio, one JSON-RPC 2.0 message per line; initialize (2025-06-18, 2025-03-26, 2024-11-05), ping, tools/list,
  tools/call (`arguments.args`, a string list, run through `app.Run`, so each call logs its line). The command
  table now carries one help line per command (`tool{help, run}`): `se --list` and the MCP descriptions use it;
  MCP serves the built commands but mcp and hook. Runner: case field `"real_only": true` (skipped in memory,
  "real-only"), in README.
- Counts: memory 156/0/12 -> 161/0/7; real 159/0/9 -> 164/0/4 (C09.u1, C09.e1, C31.u3, C31.e2, C28.u3 green).
- Gaps (not changed): C09 does not say what a "high" risk is (built: impact 4 or more, the tripwire bar) or whether
  entries close (no status column: every risk counts as open), nor the id prefix of the other types. C31 use 3 does
  not say what each use times: the hook is timed in process (no process start), the checkpoint as its commit in a
  scratch repository (the project's history stays as it is). E9 does not use C38, so Vale runs through E6
  (`checks.Vale`); app wires the uses and their Q1 limits. The reference task is CPU only; its size is a guess at
  "about 2 s on a normal machine" (2.5 s on this 2.1 GHz cloud core). The memory suite now spends that time too.
- Next worker: set `real_only` on C19.u1, C19.u2 and E8.b3. `se bench --agent` and the retro's proposals, cleanup,
  overhaul and report are wave 4/5. The MCP server has no resources or prompts, and a call gets no stdin (a
  question such as release's Tag? reads no answer, so it is no).

## fix-G (wave 4: review w3 findings 1, 2, 3, 4; CR-7 G1, G4, G7)
- Built: `se mcp` runs every tools/call with `agentHarness` (app/mcp.go): the caller is the agent, so `se config
  set` there is refused as C04 error 2 (1, G1). E6 Vale adapter (checks/vale.go): `vale --output=JSON <file>` through
  the programs module; exit 0 or 1 -> each alert of the path map is a finding of the prose rule doc-003 at its level
  in force (warning now), line, cause "<Check>: <Message>", remedy from Suggestions or the action (replace, remove,
  else rewrite), with Vale's link; exit 2 (its JSON error on stderr), unreadable output or missing -> se-001 at the
  strictest level of the rules the adapter serves (`served`, G7). Vale that did not run leaves the open prose findings
  of the file as they are (C32.e1); a deleted Markdown file drops its findings. The landing now runs the same per-path
  checks (`checks.Paths`), so a prose rule raised to error stops a landing (2). E7 `All` gives se-007 warnings ("tests
  not run: ...", on the language's first file) for a language with no runner and for a runner that did not run; the
  release closes the open se-007 and applies the new ones before it reads the open findings; the record says "tests
  not run: rust" and no "release suite" for them (3, G4). C36: the files module compares real paths: an absolute path
  and the repository, installation and temp roots are resolved through symbolic links (real: `filepath.EvalSymlinks`
  of the longest existing part, dangling links followed; fake: `Fake.Link`); suite case in fake and SE_REAL=1 (4).
- Counts: memory 161/6/8 -> 163/4/8; real 164/6/5 -> 166/4/5 (pass/fail/skip). C28.u4 and C32.e2 green in both
  modes; none lost. Still red: C02.u3, C09.e2, C29.u9, C39.u11 (other wave 4 items).
- Next worker: a Write or Edit inside the repository that is not a settings file still answers "not implemented"
  (exit 3) in the guard: finding 13 (fix-H, G2). A Vale run replaces every open doc-003 finding of the file, also one
  another reporter gave (findings do not name their reporter). The memory world teaches no `vale`: its "not taught"
  is a Vale that did not run (se-001 warning), as on a machine without Vale. `se test --all` names the languages that
  did not run as warnings only; se-007 is kept by the release. The MCP caller has no chat (the harness gives the
  server none), so a tools/call reads no chat layer.

## fix-H (wave 4: review w3 findings 5, 6, 7, 8, 11, 12, 13, 22; CR-7 G2, G3)
- Built: guard (13, G2): every tool call gets an answer, never "not implemented": Bash, and Write, Edit, MultiEdit,
  NotebookEdit by their target; any other tool (Read, Grep, MCP), an input it cannot read, a line it cannot parse and
  PostToolUse on any tool but Write/Edit/MultiEdit are allowed and logged "unguarded: <tool>" (SE project only). The
  shell reader gives the written files (redirects, the writers plus touch, mkdir, rmdir, chmod, chown, chgrp); `se` is
  read. Writes (22, G3): in the repository allowed (settings area refused, C04), outside it only in the temp folder or
  the harness's folders (Claude Code `CLAUDE_CONFIG_DIR`, `~/.claude`), else Q16; foreign project: a write in the
  repository refused (E6.b2), outside allowed; no repository: allowed. Parser (6): `<`, `<&`, `<<<` are reads;
  here-document bodies skipped; `( )`, `{ }`, if/then/do words read; `<( )` unguarded. Relative paths (5): new
  `sio.IO.Dir` (process cwd; a hook's event cwd) and `IO.Path`; `se check` takes paths from there; a missing path is
  a refusal with the nearest files. Gone files (8): `checks.Gone`: `se check --all` and the release also check the
  paths of open findings whose file is gone, so their findings close. Release (12): "not on main" before any check.
  Unreadable stored files (11): `api.Unreadable`, `api.Format`, `api.AsRefusal`: RAID register, corrections file
  and process model with no or another format line or a bad line are refusals (exit 2), no se-006. Git (7): `-z`
  output for ls-tree, diff, ls-files, log; `--no-renames`, so a rename names both paths.
- I/O change (change requests): C36 `files.within(p, dirs)` (temp folder or dirs, real paths); C39
  `harness.folders(env)`; `sio.IO.Dir`. Suite cases in fake and real.
- Counts: memory 163/4/8 -> 167/3/5; real 166/4/5 -> 170/3/2 (pass/fail/skip). Green now: C29.u8, C29.u9, E6.b1,
  E6.b2; none lost. Still red: C02.u3, C09.e2, C39.u11 (other items).
- Readings to confirm (not changed): G3 "allows and logs" with no repository or in a foreign project: SE keeps no op
  log there (C13), so nothing is logged. G3 covers writes; an unguarded shell command with no repository is still
  refused (C29 use 4: no repository is foreign). Finding 12: every refusal that needs no check comes first and
  changes nothing; a release refused by findings or failed tests keeps the findings it names (C32.e1 assumes so) and
  E7's results of the suite that ran (C36 has no delete). Finding 11: the refusing command reports no se-002 (C41
  error 1); `se check` of the file does.
- Next worker: a `cd` inside `( )` still counts after it; `$( )` and `<( )` are not read inside (unguarded).
  TestFailureKeepsACriticalFinding now fails SE with a folder where docs/raid.md must be. Every Read or Grep call in
  an SE project now adds an op-log line.

## fix-I (wave 4: CR-7 G6, G8, G9; review w3 findings 10, 14 to 21, 23 to 25)
- Built: checkpoint commits a changed file an element owns and no step owns (G8; not se.toml: only se config commits
  it). `se raid close <id> --reason` (G9): a "## Closed" list below the table ("- R46 closed <date> by <who>: <why>");
  `se raid add` inserts its row after the table; open high risks only in the release. `Harness.Version(chat, at)`
  (G6): the `version` field of the newest transcript entry (the event's transcript_path, else the chat's), else
  unknown; CLAUDE_CODE_VERSION is not read. C40 Clock gains `Sleep` and `Reference` (the bench's processor task; the
  fake moves 2 s and does no work) (10). `se mcp`: 2025-11-25 first, -32600/-32602 and tool errors as the 2025-11-25
  specification says, no answer to responses and notifications (14). Tools from the component registry: one
  component/1 manifest each in `internal/app/registry/` (embedded), the project's `registry/*.toml` next to them;
  `commands()` only maps names to functions (15). Foreign session start: "mode: foreign: ...", nothing else (16).
  C36 `Files.Head(path, first, by)`: a new file made with its first line in one step; the op log reads only its first
  line (17). No package-level variables but errors, regexps, replacers and embedded strings/FS; the test checks all
  (18). `files.Real.Clock`; lock waits and ages by it, token in the lock file, stale lock broken under a ".break" lock
  (19). se-006 already matched G5 (20). Go adapter: every go.mod folder, `go -C <module>` (23). E3.step_context
  writes the chat's load ledger (ledger/1); `se explain` reads it (24, part). Guard: git checkout/restore/rm/mv of a
  settings file refused (25).
- I/O changes (change requests): C40 `clock.sleep`, `clock.reference`; C36 `files.head`; files.Real takes a clock;
  C39 `harness.version(chat, at)`.
- Left (finding 24): the check a correction becomes (C08 "proposed check: gen-001") is a model's work, and its on/off
  state (C08 error 1) needs E6 to declare a correction's rule keys from `.se/corrections.toml`: no contract says how a
  correction's check is stored or run. The ledger from Claude Code's InstructionsLoaded hook needs a wave-0 recording.
- Gaps (not changed): C09 does not fix how a closed entry is stored (raid/1 keeps eight columns; the closed list is
  SE's choice). G8 does not say whether se.toml counts (kept out). MCP: pagination is not used (one page); not checked
  against the full 2025-11-25 schema.ts. The registry's inputs/outputs/needs are names only; MCP tools still take one
  `args` list (E4 inputs are files, not arguments).
- Counts (pass/fail/skip): memory 167/3/5 -> 170/0/5, run 2.55 s -> 0.05 s; real 170/3/2 -> 173/0/2. Green now:
  C02.u3, C09.e2, C39.u11; none lost.
- Next worker: a project component answers "not implemented" (exit 3): running project tools is not built.

## w4-E4, w4-E9 (E4.b2 step targets; E9.b7 Copilot OpenTelemetry export)
- Built: `se <step>` is the step target of the process model (app/target.go; C42, E4 keeps no copy of the graph).
  Inputs: the owned paths of its input steps (a folder: every file below it). Hash: sha256 of one line per input
  file, "<path> sha256=<hex>" or "<path> missing", so names and contents count. Same hash as the last run that
  worked -> "6.1 Interfaces: up to date (inputs unchanged since its last run)"; else the run lets the integrator do
  the step (C2): "6.1 Interfaces: run (inputs ch6/goals.md): write ch6/contracts.json, then se checkpoint --step
  6.1", exit 0. Arguments to a step target are refused. Handing the step to E5 is not built.
- Where the hash is kept: E4 names no place. Not the checkpoint trailers: a step has no checkpoint before its first
  run, and a run with no output cannot make one (C02 error 1), so E4.b2 (two runs, no checkpoint between) could
  not pass. It rides in the op-log line of the run (detail `inputs=<hex>`, C06; C41 notes "a value last changed is
  read ... from the op log for local ones"); `learn.Last(x, op, key)` reads the newest "ok" line of the operation.
  So "up to date" is per machine, and a foreign project (no op log) always runs. Change request: E4 or C42 should
  name the store (a `SE-Inputs` trailer on the step's checkpoint would add a committed record once a step is done).
- E9: C39 `Harness.Export(env)` (I/O change, change request): the file `COPILOT_OTEL_FILE_EXPORTER_PATH` names
  (Copilot CLI's OpenTelemetry file export; setting it turns the export on and selects the file exporter; no default
  file: GitHub Docs, "OpenTelemetry reference", https://docs.github.com/en/copilot/reference/enterprise-administrators/opentelemetry-reference,
  read 9 Dec 2026). Unset, or no regular file there -> `ErrNoExport` "no session log: no Copilot OpenTelemetry file
  export (COPILOT_OTEL_FILE_EXPORTER_PATH names no file); check the harness log setting". `se retro` with Copilot
  as the only harness refuses with it (exit 2); with an export it still answers not implemented (reading the
  export's spans is not built). Suite case in fake (`Fake.Exports`) and SE_REAL=1.
- Counts (pass/fail/skip): memory 170/0/5 -> 172/0/3 (0.06 s); real 173/0/2 -> 175/0/0. E4.b2, E9.b7 green in both;
  none lost.
- Next worker: a step target counts a run that answered "run" as built, as the E4 evidence sketch does: a second
  `se 6.1` before the step's checkpoint says "up to date". Copilot's export can rotate into numbered archives
  (`COPILOT_OTEL_FILE_EXPORTER_MAX_BYTES`); only the named file is looked for.

## fix-J (wave 4: review w4 findings 1, 2, 3, 4; CR-8 H1)
- Built: release (1): `land.NoChat` gives the release a caller with no chat; `se release` runs whole with it (app.Run
  too, so the answer's findings are kept at project levels); `checks.apply(x, chat, ...)` keeps a settings read's
  findings at the levels of the chat the check ran with (`se check --release` reads none). Package test sets
  se-007/se-004 off and to info through `/se-config` in a chat: the release still refuses. Guard (2): `expand`
  resolves a leading `~` and `~<USER or LOGNAME>` to HOME; bare `cd` goes to HOME; `env -C`/`--chdir` and
  `sudo -D`/`--chdir` move the command's folder (its redirects stay in the shell's); `git -C` moves git's folder: a
  writing git subcommand there is a write when outside the repository (Q16); in the repository only the settings
  check holds, as before. A cd whose folder cannot be read now makes later relative writes unguarded. Fixed on the
  way: `strip` took any word of the letters s, h, m, d (`sh`) as a timeout duration. Step target (3, H1): new
  `state.Inputs` (the hash moved from app); `se checkpoint` and `se step done` write `SE-Inputs: <hash>`;
  `Status.Inputs` holds the trailer of each step's latest checkpoint, `Status.UpToDate` and `Status.Waiting` decide;
  the "run" answer names input steps not done. No hash in the op log; `learn.Last` removed. Checkpoint (4): only
  AGENTS.md, `.se/corrections.toml` and `docs/decisions/` go outside the step's paths; owner table unchanged.
- Counts (pass/fail/skip): memory 171/5/3 -> 174/2/3 (0.07 s); real 174/5/0 -> 177/2/0. Green now: C02.u4, C42.u5,
  E4.b2; none lost. Still red: C25.u3, C28.u5 (fix-K).
- Readings to confirm (not changed): `~<other user>` is unguarded (allowed, logged): resolving it needs a home
  lookup in an I/O module (C36 or C39), which no contract offers. A step whose own outputs changed after its
  checkpoint is still "up to date" when its inputs match (C42 use 5 names only the checkpoint and the input steps).
  `se step done` writes SE-Inputs too (it is a checkpoint). A person's file in `cli/` is refused naming its owner
  "E4 Registry and CLI" (the owner table; CR-8 gate question). `.gitignore`, `process/`, `registry/` and the other
  element paths are now refused by a checkpoint too (C02 error 3; G8 lists only the three).
- Next worker: TestReleaseChecksWithProjectSettings seeds a chat file by hand, which C04 error 4 discards (no
  logged write), so it never tested a chat layer; set chat settings with `state.Typed` (as TestReleaseIgnoresTheChat).

## fix-K (wave 4: review w4 findings 5 to 17; CR-8 H2 to H5)
- Built: Vale (5, 12): a runtime error is one line ("E100 [.vale.ini not found] Runtime error: no config file
  found", Vale 3.9.1's stderr JSON); remedy `se new` when .vale.ini is missing, else "fix .vale.ini as Vale says";
  missing Vale stays `se install --repair`. Remedies follow Vale 3.9.1's actions (no Suggestions field): replace,
  remove, suggest/spellings ("fix the spelling of"), edit (regex, trim, trim_left, trim_right, truncate, split).
  `.vale.ini` (6, H2): owner E6 in the files table; `checks.Start` writes it; `se new <name>` commits it; `se new`
  with no name in a repository writes only what is missing (se.toml, the missing .gitignore lines, .vale.ini) and
  commits nothing. After (7, 8): PostToolUse runs `checks.Paths` (Vale on prose) and logs nothing. Guard (9, 10,
  13): the settings are the root's se.toml and .se/sessions/ (paths placed through `Files.Rel`); curl, wget, tar,
  unzip and find (-delete, -fprint; -exec stays unguarded) are read (checks/programs.go); a link in the repository
  to outside it is refused (Q16); `( )` restores the folder and the variables. Foreign start (11, H3): "mode:
  foreign project: SE refuses the agent's writes here until se new"; no repository says writes are allowed. Files
  (14): the real module makes a folder only when it writes. Retro (15, H4; 17): names the harness versions of the
  chats ("unknown" for none); with Copilot next to Claude Code a warning says why Copilot's chats are left out.
  Registry (16, H5): manifests read by `state.TOML` (the se.toml reader; arrays over lines) and `state.Strings`.
- Choices: `.vale.ini` names no StylesPath (Vale 3.9.1 stops with E100 when that folder is missing, and Git keeps
  no empty folder); `se new` with no name is the form "se new in an SE project" and also turns a foreign
  repository into an SE project (the start message names it); it commits nothing (C02: no commit on the default
  branch but the first). Vale runs in the PostToolUse hook itself, not in the background. A link is refused only
  when it lies in the repository (a link in the temp folder stays allowed). In a folder the guard cannot follow,
  any se.toml or .se/sessions/ target is still refused. find -delete takes the settings when its folder holds them
  and its -name tests match "se.toml" or "chat.toml".
- Counts (pass/fail/skip): memory 174/2/3 -> 176/0/3 (0.08 s); real 177/2/0 -> 179/0/0. C25.u3, C28.u5 green.
- Gaps (not changed): running a project component still answers not implemented (16: the manifest says nothing
  about how a tool runs). The word rules in styles/ (F32) are not built; when they come, .vale.ini needs StylesPath
  and `se new` does not change an existing file. tar and unzip extract into a folder: the files inside the archive
  are not read (an archive holding se.toml is not refused). The retro reads versions with `Harness.Version(chat,
  "")`, the project folder only (not the folder of a hook's transcript_path).

## fix-L (wave 5: review w5 findings 1, 2, 3, 4, 5, 7, 8)
- Built: guard (1): git init's folder and --separate-git-dir, --work-tree, --git-dir, GIT_WORK_TREE, GIT_DIR,
  config --global (GIT_CONFIG_GLOBAL, else ~/.gitconfig), --system, --file, and --output are targets (git.go);
  sed's w and W commands and the w flag of s (sedScript); time -o; install -d; `~` after the first `=` and after
  `:` in a word `NAME=...`, as bash expands it (`dd of=~/x`). Unguarded (allowed, logged): sed -f, sed e, xargs
  before a program that is not read-only, git apply (not --check, --stat, --cached), git grep -O, tar -I and
  --to-command, rg --pre, sort --compress-program, wget -e, curl -K. Foreign se new (2): the guard and
  `state.New` refuse the agent's se new (shell and se mcp) in a foreign repository; the person's still works.
  Whole folders (3): rm, mv sources, rsync --delete and --remove-source-files, git stash --all, git clean -d -x/-X
  and shell patterns (`rm *.toml`, `.s*`) that reach se.toml or .se/sessions/ are refused (C04); tar and unzip
  extraction, wget -r, rsync of a folder's contents and cp -r of `<dir>/.` or -T into the root or .se are
  unguarded. Links (4): cp -s, -l (and long forms) and rsync --link-dest read as links. TOML (5): se.toml and
  the manifests are read with github.com/BurntSushi/toml v1.6.0 (`state.TOML`); set still edits one line and
  writes the file whole when the edit does not give the wanted keys. git -C reads (7): branch, tag, remote,
  config and stash in their list forms, and the git subcommands that only read (now known). Reset (8):
  `/se-config reset <key>` removes the key from the chat layer, logged with the hash; the agent's reset is
  refused like its set.
- Choices: the library reads TOML 1.1.0 (a superset of 1.0; neither maintained Go library has a 1.0-only mode;
  it passes toml-test 1.1.0, 897 tests run in a scratch copy). A layer that is no TOML has no keys: show warns
  "<p> is no TOML 1.0 (<library error>)", set refuses with remedy "fix <p>, or undo the change"; the se-004
  findings are as before. Reset has no --project form (C33 names no scope for it; a project value changes with
  set --project). A folder write whose files the guard cannot name is logged, not refused (C29: what the guard
  cannot read is unguarded); a removal of a folder that holds the settings is refused. The agent's se new <name>
  in a foreign repository is refused too (a write in the repository); with no repository it is allowed.
- Counts (pass/fail/skip): memory 176/0/3 -> 176/0/3 (TestCases 0.06 s -> 0.12 s: the library decodes each
  embedded manifest per run); real 179/0/0 -> 179/0/0. No case changed.
- Gaps (not changed): process/model.toml keeps its own line reader (C42; not in this item). The files inside an
  archive are not read. git -c with a command (core.pager, alias) is not read (malice). In a foreign project a git
  command that writes in the repository (commit, checkout) is still allowed (E6: every write; not in the review).
- Next worker: the git readers are in checks/git.go; `trees` (removals) and `fills` (unnamed files) in
  checks/programs.go; `named` and `reaches` match shell patterns against the settings paths.

## w5-B (w5-C42, w5-C26, w5-C31, w5-E9, w5-UC9, w5-E2, w5-UC2, w5-E4: C42.u2, C26.u1, C31.u1, E9.b2, UC9.f1, E2.b13, UC2.v1, E4.b3)
- Built: `E2.gates` (C42 use 2, `state.Gates`/`GatesCall`): the gate ids in model order. Gate push (C26 use 1):
  `se checkpoint` and `se step done` of a gate push the work branch to the remote `DefaultBranch` names; the answer
  ends "; pushed to origin"; a refused push is a warning, the checkpoint stays local and `se state` says "not
  pushed". Handover (E2 b13, F5; state/handover.go): SessionEnd with reason clear writes docs/handover.md
  (handover/1: "Open step: ... Done: ... Next: ...", from the state) and commits it alone, message "handover",
  trailer SE-Version only; on the default branch it is written, not committed, with a warning; foreign: nothing.
  Session start (F6): "last handover (docs/handover.md):" and the note without its front matter, after the state;
  a note with no or another format line is a warning. Letter case (E4 b3, F33): an unknown command that is one
  tool or step in another letter case runs as that one, with "se: corrected: STATE -> state" first on stdout.
  Retro (C31 use 1, E9 b2, UC9 f1; learn/miner.go): the miner of the E9 principle and its evidence sketch; header
  "retro N: R repeated sequences, P tool proposals, 0 rules to switch off; accept each?" on the terminal, one
  `[y/N]` per proposal (one buffered reader), then the report: chats, entries, harness versions, the sequences,
  the accepted proposals, the refusals of the op log since the last retro with a sample of 3, "Anything else?"
  last. A transcript line that is not JSON: a warning that names the chat, and the retro works from the rest.
- I/O change (C39, change request): `SessionEnd` -> kind "session-end", its reason in `Event.Args`; `Transcripts`
  keeps a chat with no entry that has a time whole (its time is not known; before, a chat of unreadable lines
  was dropped, so the retro could not name it). Suite cases in fake and SE_REAL=1.
- Choices: verb = the tool; a shell call is "Bash:<command> <first argument>", a word with "/" or "~" or a leading
  "." is "<path>", a leading `cd <dir> &&` and NAME=value words dropped, the command cut at the first of ;|&<>();
  an MCP tool is its own name. Sequences are counted within a chat at each start (overlapping); repeated = seen at
  least twice, proposal = at least 3 times (E9); one verb repeated is no sequence; a run inside a longer sequence
  seen as often is left out. Rules to switch off: always 0 (no source is settled). The handover commit has no
  SE-Step (it would mark the open step done, C42). PreCompact is not wired (the E2 principle names it; no case).
- Not built (the retro's warning says so): proposal files, the report in docs/retros/ (so the retro stays due:
  an uncommitted report there would make later checkpoints refuse, C02 use 3 lists no docs/retros/, and no
  contract says who commits it), cleanup of worktrees and branches (C37 has no worktree_remove/branch_delete in
  sio.Git), RAID conditions with code, debts, overhaul. "Anything else?" reads no answer.
- Counts (pass/not built/fail): memory 180/1/7 -> 188/0/0 (3 real-only skipped; TestCases 0.13 s); real
  183/1/7 -> 191/0/0. None lost.
- Next worker: `python3 ch8/build.py brief w5-UC2` (and w5-UC9) crashes: a use-case item has no element (None).
  A transcript file the real module cannot open is still skipped without a word (C39 Transcripts).

## fix-M (prose review 8.5, findings 46 to 59: the text that `se` shows its users)
- Built: `se help`, `se --help` and `se -h` answer the `se --list` text (exit 0); `--help` or `-h` after a known tool
  or step gives "usage: <line>" and what it is for (app.usage). The usage line is the part of the component's help
  after ": se " (the list shows the part before it); no new manifest key. `se --list` starts with a usage line, pads
  the names to one width, shows what each step writes, and marks change, install, trace, upgrade and version "(not
  built yet)". Step labels (`state.Step.Label`): the id alone when the name is the same word ("next: kickoff");
  6.3 is now "Design summary". The session start leaves out a handover note that only repeats the state.
- Rewritten answers: no concept-book ids in answers or in the files se new writes (guard F28 and C04, se.toml settings,
  bench Q1, format remedies C41, F13, E10, "(E6 Checks; Vale 3)"); config names the wrong word ("unknown option
  --help for show"); the CLAUDE_ENV_FILE warning (harness.ErrNoEnvFile) in one clause, one remedy; the landing names
  its warnings ("1 warning (se-001 in ch6/goals.md), 0 of 0 selected tests pass") and "not pushed: no remote", as the
  tag does; se-001 says "Vale is not installed"; the release report is one line per part, then "Tag? [y/N]"; se check
  names a nearest file only when it is close (`cli.Near`), else the usage; remedies with no action are gone (bench
  names a use not built yet in its result, without a warning; retro and explain name an action).
- Held back by ready cases (fragment kept): "(A8)" in the --no-verify refusal (C18.e3, C29.u2, C43.u6); 6.1 stays
  "Interfaces" (C42.u4); the landing keeps " on main: checks 0 error" and "no error finding" (C18.u1); explain keeps
  "explain works from the next step on", now in the cause (C27.e1); the Copilot warning keeps "OpenTelemetry" on
  stderr (E9.b7). Finding 52: C43 fixes "; remedy: " in a warning, so a warning keeps a remedy that names an action.
- Counts (pass/not built/fail): memory 188/0/0 (3 real-only skipped) -> 188/0/0; real 191/0/0 -> 191/0/0. Same ids.
- Next worker: a hook answer with a warning prints it twice on stderr, and the harness's copy has no line end
  ("...; remedy: start the chat againse: warning: ...", cli.Answer.Hook). An unknown option of a known command still
  answers "not implemented" in land, findings, bench --agent (only --help gives the usage).

## fix-N (CR-9 K1 to K4: foreign projects and owned paths; C25.u3, E6.b2, E6.b3)
- Built: the guard (`checks.Guard`) does not fire outside an SE project (foreign, or no repository): every call is
  allowed, exit 0, and nothing is written (no op log, no findings); the foreign branches of the guard (C13 refusals,
  `noRepo`, `reading.news`) are gone. PostToolUse already kept no finding there; a package test now holds it. The
  session start in a foreign project says "mode: foreign project: SE follows the house rules and writes nothing of
  its own here; se new makes it an SE project"; with no repository "mode: foreign: not a Git repository; SE writes
  nothing of its own here; se new <name> starts an SE project". The agent's se new is allowed in a foreign project
  (shell and `se mcp`; `state.ForeignNew` removed). `files.Default` lists only the designs' `owns` paths: a file in
  cli/, checks/ and the other code folders has no owner, so a checkpoint refuses it with "its owner is no step".
- Choices: in a foreign project the guard allows also what it refuses in an SE project (`git push --no-verify`, a
  write to se.toml, a write outside the repository): C29 use 9 says every call. The bench's scratch commit moved
  from learn/bench.txt (no longer owned) to docs/retros/bench.txt (E9), in .se/bench/repo only.
- Counts (pass/fail/skip): memory 185/3/0 (3 real-only skipped) -> 188/0/0; real 188/3/0 -> 191/0/0. None lost.
- Checked by hand (built binary, scratch repository with no se.toml): the hooks answer exit 0 with no output and no
  file; the agent's `se new demo` and the `new` tool of `se mcp` work; checkpoint, land and house-rules still refuse.
- Next worker: `se new <name>` with no Git identity fails as "cannot commit in demo (Author identity unknown; remedy:
  ..." (the git message's first line is cut; the closing parenthesis is lost). The checkpoint's ownerOf now names
  "no step" for a person's file in a code folder; C02 has no case for that text.

## fix-O (CR-9 review findings 1, 3 and 4: no repository is foreign, the se new remedy, silent unhandled hooks)
- Built: `state.Mode(x sio.IO)` is "SE" only in a Git repository with se.toml at its root (C13 error 1): a folder
  with se.toml and no repository is foreign, so the guard does not fire there and SE writes no file (no op log).
  `state.InRepo` (git Branch is not ErrNoRepo) replaces the three copies of that test. `state.Foreign(x, cause,
  instead)` is the refusal of every SE writer outside an SE project, and `state.NewRemedy` its se new: "se new makes
  this repository an SE project" in a foreign repository, "se new <name> starts an SE project" with no repository
  (checkpoint, step done, land, release, house-rules, decide, correct, raid, bench, config and /se-config set and
  reset). Outside an SE project a hook event SE does not handle (PreCompact, UserPromptSubmit, a typed command
  that is not /se-config) answers exit 0 with no output; in an SE project it still answers "not implemented".
- Choices: learn.Bench and learn.Raid take the remedy as a string ("" in an SE project) in place of the bool: learn
  cannot import state. Mode reads se.toml first and asks git only when it is there, so a foreign call spawns no git.
  checks.ReportFinding (an api call) keeps its plain error "foreign project: SE keeps no findings here" (no remedy
  in an api error). Package tests that build an SE project in memory now give it a Git repository.
- Package tests (red before): app TestNoRepositoryIsForeign, TestForeignWritersNameSeNew, TestForeignUnhandledHooks;
  checks TestGuardForeign also with se.toml and no repository; cmd/se TestSubfolder (SE_REAL=1) with that folder.
- Counts (pass/fail/skip): memory 188/0/3 -> 188/0/3 (3 real-only); real 191/0/0 -> 191/0/0. Same ids.
- Next worker: no case runs with no repository or sends a refused-in-SE line in a foreign project (review finding 5,
  second half; waits for the gate). Finding 2 (which repository decides the mode of a target) is open.

## fix-P (CR-10 L1, L2: the landing and the typed command cannot be bypassed; C29.u10, C29.u11)
- Built: a git command that writes the default branch is the hand-started step `land` (`se land` replaces it), so
  `step.land.manual` allows it with a warning (default) or refuses it, as `step.test.manual` does. The map is data in
  `checks/replaced.json` (`default_branch`: a git subcommand, after git's own options, counts only when it writes the
  default branch). The guard reads which branches each git command writes (`checks.landed`): a push's destinations
  (every refspec form, `+`, `:main`, `--delete`, globs; `--all`, `--branches`, `--mirror`; no refspec = the branch
  checked out), commit, merge, pull, rebase, cherry-pick, revert, am and a reset to a commit on the branch checked out,
  `git branch -f/-m/-c`, `update-ref`, `checkout -B`, `switch -C`, `fetch <r> x:main`. It follows `git checkout` and
  `git switch` through the line. The default branch is `sio.Git.DefaultBranch` (as `se land`). `se hook` in a Bash
  call (also through env, sh -c, eval, exec, a path) is refused, rule C29.
- Choices: revert, am, checkout -B, switch -C and fetch into the branch count too (a commit or a move of it, C29 use
  10). `git reset <one word>` that is not HEAD counts as a move (the guard cannot tell a path from a commit; `--` or
  two words is a path reset). `git checkout <one word>` is read as a branch switch; `git checkout -` leaves the branch
  unknown (not the default). git in a folder outside the repository (`-C`) is not read. No default branch known: no
  landing check (`se land` refuses then). Not read: push.default=matching, `update-ref --stdin`.
- Package tests (red before): checks TestGuardLanding (75 lines, allow-warn and refuse), TestGuardLandingDefault,
  TestGuardLandingForeign, TestGuardSeHook. By hand with the built binary (scratch SE project, bare remote, PreToolUse
  events, chat c1 with /se-config set step.land.manual refuse): every form exit 2 naming se land, op log
  rule=step.land.manual; default: exit 0 with the warning; `se land` still lands and pushes; foreign repository silent.
- Counts (pass/fail/skip): memory 188/2/3 -> 190/0/3 (3 real-only); real 191/2/0 -> 193/0/0. Only C29.u10, C29.u11 changed.
- Next worker: the rejected-push remedy of `se land` ("fix what the remote names, then git push origin main",
  land.go) now leads to a warned or refused command (review findings 5, 10). C29.u10 and C29.u11 have kind "cli" but
  run a hook event.
