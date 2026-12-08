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
