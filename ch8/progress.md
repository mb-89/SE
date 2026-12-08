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
