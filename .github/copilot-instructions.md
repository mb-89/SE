# Learnings

- When a gate gains a publication mode, update its process fake and its existing work-branch
  expectations too; otherwise focused tests still enforce the old landing-only contract.
- A landing can change versions and generated files: record its suite evidence on the prepared
  landing commit named in the refusal, not on the work branch's different tree.
- A historical Python recording keeps its bytes when a remedy intentionally changes: update the
  named replay step's expected remedy, while retaining every other comparison.
- Git refs use `/` even on Windows: `origin/main` is a ref, not a filesystem path.
- Focused evidence names its selectors and stays separate from whole-file and landing verdicts;
  never let a selected test mark its unrun siblings as passed.
- A direct major-release test must fake the repository name used by the upgrade guide before it
  checks the live gate; otherwise the guide refusal stops the test before the live check.
- On Windows, do not run suites in two worktrees of one clone at once: their shared tree-binary
  store can refuse replacement while another suite runs its executable.
- The Copilot SessionStart answer puts `additionalContext` at the top level, not under
  `hookSpecificOutput`; parse the host's actual output before judging its greeting.
- A long-lived launcher that starts a shell needs the existing host-parent wrapper: calling
  `process_door.start` on `bash` is refused by the shell door.
- A kern hook's `--unanswered` exit code also means a successful event returned no context; inspect
  its error output before calling the session's lease handoff a failure.
- A new script subcommand changes the generated API surface; run `api_surface.py write` before the
  suite instead of waiting for hygiene to find the stale surface.
- On Windows, pass a Bash script's path with forward slashes: a backslashed path leaves its `${BASH_SOURCE[0]%/*}` folder as `.` and fails to source its companion.
- Judge every command in an agent host's `toolCalls` batch before accepting an earlier allowed
  call's answer. Test the host's real wrapper, not only a single-call payload; an allowed first
  answer must never hide a later door refusal.
- Inspect the whole containing function after inserting a test: a matched closing brace can
  belong to an inner block, and a misplaced declaration makes gofmt and the build fail.
- A guard that a runner must open breaks every runner already installed: name the update in its
  remedy, and keep a nested run's outer door open (a path list), not just the innermost one.
- Keep each paragraph in docs/ and guidance/ to five lines at 80 characters: obs's lint fails the
  documentation build, and its first stderr line (`RUNME: installing se`) hides the real cause.

- Parse a command-line value from a sibling script through a lazy resolver, not while registering commands; eager import can re-enter a partially initialized module, especially when tests load scripts with `importlib`.
- Keep each GitHub plan step's action key aligned with the adapter map (`comment_issue`, `close_issue`); a custom step name without a matching action fails after the plan is built.
- Run `python -m py_compile` before invoking a command that imports changed Python modules; a syntax error otherwise prevents both the command and its tests from starting.
- In collection tests, set prior-issue comments on the fake door before calling `collect`; updating the fixture after collection does not exercise outcome-marker parsing.
- On Windows with `core.autocrlf=true`, inspect byte-comparison failures for CRLF-only differences before changing generated outputs; path-bearing expectations should use native path syntax instead of hard-coded `/`.
- If `gofmt` is unavailable on Windows, use `go fmt`; restore the checkout's CRLF line endings afterward so unrelated package files do not appear changed.
- If an open-ended template field can be answered `None.`, declare `none_ok` in its schema; a placeholder is still checked as an answer.
- Move local tickets through their lifecycle: `work_tickets.py move` rejects a direct `todo` to `done` transition; move a worked ticket to `held` first.
- When changing session titles, follow every consumer, including retro cost attribution, not just
  fleet discovery. New sessions use the new scheme; historical evidence still needs to attribute
  sessions recorded under earlier titles.
- On a Windows checkout, the plugin build tolerates CRLF, but its byte-for-byte tests require
  canonical generator output. Regenerate those bytes from `se_plugin.expected()` before those
  checks rather than changing the generator or weakening the tests to hide checkout conversion.
- Check the active checkout's root and branch before editing after a handoff; paths in summarized
  history can name a sibling checkout.
- For a worktree-scoped command, pass its required `--worktree` explicitly even when running from
  that checkout; check its help, and create its destination's parent directory when needed
  (`field-report --draft` does not create it).
- Keep validation targeted: run focused tests first, report progress and durations, and stop a
  run only when an observer sees it stall, not because a clock ran out.
- For an authorized issue-free fix, use `field-report --draft --authorized-fix`, then the checked
  `work_tickets.py push` or `deliver` path; never invent an issue snapshot or bypass the hooks.
- Prefer `work_tickets.py guard` when checking a report's removed tests and prose, rather than
  composing long inline probes. If introspection is necessary, read the helper's actual name
  first: the test-removal helper is `deleted_test_places`, not `deleted_tests`.
- Check the field-report draft gate before starting issue-free work: without an intake snapshot it
  refuses. Report that refusal rather than inventing a snapshot or bypassing the gate.
- Run focused tests with `-n 0` when another session is running the complete suite, unless testing
  xdist itself; the default worker count can start many processes and contend with its setup.
- Match a Windows executable's case-insensitive extension before looking up a fake process handler;
  a full path to `sh.EXE`, `python.exe` or `gh.CMD` must reach the same handler as its bare name.
- Run obs and its adapter through their in-process entry points in tests, with their git door faked;
  starting their real commands defeats the spawn guard even when their output is correctly asserted.
- When a test's fixture parameter changes, the removal guard can flag its unchanged name as
  deleted; list the name and say its assertions remain in the field report, then run the guard again.
- On Windows, create the isolated profile's `AppData\Local` before running PowerShell: a missing
  special folder makes its module cache relative to the working directory even when `LOCALAPPDATA`
  is set. Keep the matching roaming and local environment paths in the child's own profile.
- An empty-HOME suite must still discover the machine's per-user Git: preserve its `LOCALAPPDATA`
  for the runner; changing it to an empty folder hides Git from the Windows hand-off test.
- On Windows, an empty USERPROFILE also moves Go's module cache. Preserve `GOMODCACHE` in an
  empty-home suite; otherwise Go re-downloads dependencies before the tests start.
- Delivery must not call a helper that can run the suite, even after checking its verdict: the
  verdict can disappear between reads. Give delivery a public-check-only path and fail closed.
- A byte-stable recording and any note hashed by bytes need LF in `.gitattributes`; Windows checkout
  conversion otherwise changes every recorded line or the note's bless version.
- Before a focused `uv run --no-sync` in a fresh worktree, check that its environment contains the
  test dependencies; an empty environment cannot run pytest without a normal sync first.
- PowerShell's `$HOME` is read-only: use a different local variable for a test profile path.
- Leave tracked files unchanged while a focused test snapshots the checkout, just as for the
  complete suite; even a documentation edit during its build makes the snapshot assertion fail.
- Batch authored-content reads when a field-report guard checks a whole tree; one `git show` per
  tracked path exceeded the delivery timebox. Wrong: start one Git process per file; right: list
  the matching blobs once and read them with `git cat-file --batch`.
- A default argument binds a module constant when the function is defined, so a test that
  monkeypatches the constant does not reach it; write `limit=None` and `limit or CONSTANT`
  in the body.
- A refusal names its cause and the one command that removes it (`retro.py file <n>`,
  `retro.py collect <n>`, the sync of a lagging mirror); a refusal that only says "no" costs
  a round trip to SE and was read as a gate to respect.
- Origin may be a mirror that lags another remote: an "is SE current" check that reads only
  origin's tags reports current while a newer release exists; read the other remotes too.
- When inserting a test above another with the edit tool, end `new_str` with the following
  test's `def` line intact; dropping it silently merges two tests.
- A fixing-command hint is not an end-to-end fix: test the person's next action through the gate,
  closure and read-back in one call. Keep approval separate from later finding outcomes.
- Freeze effective template fields, nested templates and rule settings, not just a version label.
  Reopening or an explicit version bump starts a new input phase; a routine check never does.
- Store a file's frozen-input metadata in front matter, not a long comment in its body: downstream
  document builders lint body paragraphs and must not render template guidance.
- A legacy document without saved inputs must not be stamped with today's schema under its older
  version: resolve that version first, or preserve the legacy record and its explicit diagnostic.
- Find existing test filenames before selecting a runner command; names inferred from the feature
  can miss the real suite. Run slow obs-backed files separately to respect a command's timebox.
- A rule book entry states its rule in one sentence; put its mechanism and examples under
  Implementations rather than adding sentences to the rule itself.
- Separate pytest invocations that use the same obs setup lock are not independent; run them
  serially instead of turning setup contention into repeated three-minute timeouts.
- Compare a frozen template's effective fields and version in round-trip tests, not its source
  path or worked examples: those are deliberately not portable acceptance inputs.
- Privacy regression fixtures construct generic forbidden paths from components; a literal full
  profile path in tracked test source is itself rejected by the public check.
- Read a maintenance generator's entry point before passing `--help`: a script without an argument
  parser may regenerate unconditionally rather than display usage.
- Upward delivery notices obey the same recipient-status rule as orders: steer a running chat,
  queue otherwise, retry `cannotSteer` with the identical queued message, and verify once.
- When a requested guidance change replaces a protected sentence, update its existing assertion
  to enforce the new rule and retained safeguards, rather than leaving the old rule in the test.
- Deliver local decks as standalone HTML through an absolute-path Markdown link, never a
  background server; accept chat verdicts and do not assume a local Send saves answers.
- Use roles, never personal names, in decision notes and tracked or public output; private
  names belong only in the ignored local scan list, never a committed example or term list.
- A timeboxed full-tree report guard is incomplete, not passed; targeted introspection can
  inventory replaced text but cannot stand in for the acceptance check.
- Key a cache on the code that decides its answer, not on the binary that runs it: keyed on the
  se binary's identity, the public check's clean store went cold on every Go rebuild; keyed on its
  own embedded sources, it survives every rebuild that does not touch the check.
- On Windows each process start costs a third of a second, so measure a hook by its process count
  before its checks: `dirname`, `uname` and `$(...)` subshells in a hook cost more than its check.
- Before running a hook's checks side by side, read the hook tests: they pin the order of the
  checks' calls (tests/test_public_check.py), so keep the dependent pair in a row and run only
  the independent one beside it.
- Register a new `work_tickets.py` command in its component's command tuple in `work_tickets.py`,
  then run `work_tickets.py docs`; the `component.toml` files are generated, so editing them by hand
  is refused, and `docs` names the unregistered command as `missing`.
- For an end-to-end check that needs an origin, seed a repository, clone it `--bare` as the
  origin and clone that, rather than running a raw `git push` to populate it: raw pushes are refused even in a scratch repository.
- Start a new test file with its template marker (`# se:template se/python-test 1.0.0`) as a new
  script carries `se/python-module`; deliver's claimed-files check refuses an unmarked one at push.
- Insert a new test above another's decorators, never between them and its `def`: a `spawns` mark
  that moves to the new test silently fakes the old test's real process and fails it elsewhere.
- Windows PowerShell's `Set-Content -Encoding utf8` writes a BOM that breaks TOML and Python reads;
  rewrite files through Python or `[IO.File]::WriteAllText`, never `Set-Content`.
- Time a built `se` from the tree store (`go_door.tree_binary()`), never from `%TEMP%`: a scanner
  checks an executable there on every start, 5 to 14 s a run against 0.2 s for the same binary.
- Before optimizing a slow script call, profile it once with `SE_KERN=off` beside it: 10 of 11 s were
  a routed kern call waiting for a component instance that never attached, not the script's work.
- A door test that reaches git takes `fake_git_door` in its fixture; while the battery is bypassed
  only a focused run through the real conftest finds one that reaches real git.
- Log a run's progress on its own clock, never on the `clock` that measures it: tests feed that
  clock a fixed list of readings, and every extra read ends the list (StopIteration) in a far test.
- Keep a file a suite writes where git ignores it or in the git directory: the fake git honors only
  the root `.gitignore` and `info/exclude`, so a nested `.gitignore` of `*` still shows as a change.
- Search `def <name>` in work_tickets.py before naming a helper: a second definition silently
  shadows the first, and only hygiene's dead-code finding named it.
- Never close a file handle while another thread waits in `LockFileEx` on it: on Windows the close
  blocks until the lock is granted; hand the handle to the waiting thread instead.
- A per-test `timeout` mark outranks `--timeout`; a bounded sample run needs `time_bound.mark`'s cap,
  which conftest takes from the command line.
- A process fake that stands for a Go program (the se binary, the engine's host) answers UTF-8 bytes
  (`fake_processes.go_answer`): a text answer is encoded in the locale as a Python child's console
  output is, so a non-ASCII character decoded as UTF-8 fails only on Windows.
- When the Go engine changes the git commands it asks (`ls-tree -r -l -z`, `show --no-textconv <blob>...`),
  teach the fake git and every test stand-in of those commands in the same change; a bypassed battery hides it.
- Never clear a process-wide `functools.cache` in a test: the next test on that worker refills it
  under its own fakes (the go door's `shared_path` then built a binary under the fake). Patch a fresh
  cached copy with `monkeypatch.setattr(module, name, functools.cache(f.__wrapped__))` instead.
- The suite hands its checkout lock to every pytest worker, so it serializes nothing among them: a
  build the workers must do once (obs) takes a lock of its own, then a stamp tells the next it is done.
- An answer that never changes for a commit (does its tree hold a file) is asked of git once per clone
  and kept in the git directory: one git process per commit cost 0.1 s on Windows, two minutes a run.
- `--timeout` on the command line only lowers the per-test bounds; time a slow test with
  `-p no:timeout`, which leaves its marks inert.
- A test that links folders uses `work_tickets.share_folder` (a junction where Windows makes no
  symbolic link), never `symlink_to` with a skip; Go's EvalSymlinks does not follow a junction, so
  hand a Go command a linked path already resolved where its output is compared with Python's.
- A stub program on Windows is named as PATH finds it there (`gh.cmd`, not `gh`): an extensionless
  stub is passed over and the machine's signed-in gh answers instead.
- A routed Go command in a test home finds no installed se and builds one per call, 30 s on Windows;
  put the tree's se (the `se_binary` fixture's folder) on the child's PATH. Find gofmt in
  `go env GOROOT`'s bin: a go shim puts only `go` on PATH.
- Never run `git stash` in a worktree: every worktree of a clone shares one stash stack, so a
  concurrent `stash pop` elsewhere takes your entry and yours takes theirs; compare a base with a
  commit or a patch file instead.
- A Windows-only test setup needs no privilege: link a folder with `_winapi.CreateJunction` and a
  file with `os.link`, not `symlink_to`, which needs the symbolic link privilege (WinError 1314).
- The fake git starts a hook by the forward-slash path real git gives it; a backslashed `$0` breaks
  every hook that finds its folder as `${0%/*}`.
- A gate test that stops early leaves the process-wide visibility cache cold, so the next test's
  REST stub fails on a read it never expected (10 s, the gate's bound): fix the first failure of a
  run before reading the ones after it.
- A door's new `[[refused]]` entry needs no hook change: the session hook runs the command layer
  for every call. Wrong: a trigger list that names the entries again; right: declare the entry.
- Run an ad hoc Python file as `uv run --no-project python <file>`, never bare `python -`: a fresh
  Windows machine has only the Store alias on PATH (exit 9009).
- A core serving a project runs in the project, and kern keeps its `--home` from SE's components:
  take SE's folder from `template.SEFor` (SE_ROOT, the SE checkout, the served home), never from
  the served root or `.`; a project keeps no `templates/` or pull request template.
- Write a patch file with `git diff --output=<file>`, never PowerShell's `>`: Windows PowerShell
  writes UTF-16, and `git apply` then finds no valid patch.
- Anchor an edit that appends a test on the enclosing function's last line, read first: anchoring on
  an assert in its middle moves the function's remaining lines into the new test.
- In PowerShell, `[IO.File]` calls resolve a relative path against the process's directory, not
  `Set-Location`'s: pass absolute paths, or a replacement silently edits nothing.
- Compare a branch's failing tests with main's by the verbose `tests/...::name FAILED` lines, never
  the short summary's: the log cuts those at the console width, so 13 old failures looked new.
- A landing test records evidence on the actual merged tree before calling `integrate`; faking a
  suite it no longer runs leaves the lifecycle test red before its assertion.
- A component candidate must survive every setup sync in its consumer, scoped to that checkout,
  and its HEAD must be checked during and after the suite; otherwise a passing run can test the pin.
- SE's untracked `.se/` runtime files are not local work, but tracked changes there are: align
  Python's clean-tree gate with the queue before a relay or CI probe writes its own state.
