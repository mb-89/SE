## i5-checks (checks, test selection, trace)
- Built (E6): `se check` runs these rules too. doc-001: a relative Markdown link to no file. tpl-001: a heading of the
  step's template (`template` in process/model.toml, `templates/<t>.md`) that an output of the step lacks. trc-001:
  an item whose traces name no item, or a code file or test with no `traces:` comment line. A story is exempt, and
  a code file in a module folder of modules.toml traces to its module. mod-001: an entry of another module's block
  list. tst-002: a contract use or error that no test names in `serves:`. tst-003: an I/O module file whose module
  changed since its last real pass. `checks.Modules` reads modules.toml (modules/1). `se trace <id>` (C30): the
  chains, "serves only <id>: ...", and a gap. The PostToolUse hook skips the tree rules (trc-001, tst-002: Q1
  budgets) and adds E7's pending tests. Vale missing: remedy `RUNME setup install vale`.
- Built (E7): a test id is `<file>::<Test>`. `se test --all` runs each test that has no pass kept for its inputs
  (any `.se/results/*.json`). Work runs leave out suite-only files (`se: suite-only`) and run each test twice
  (`-count=2 -run`), so a flaky test shows. A user of a module (modules.toml) builds from the module suite's result,
  not its code, and suites run first (`goReady`). Failed, flaky and pending tests are the error finding tst-001
  (path: the test file, line: the test). A pass closes it. `testsel.Pending` gives the hook the affected tests with
  no pass. `E7.io_stale` reads `.se/io-suites.toml`.
- Choices to confirm (no contract names them): rule ids mod-001 (block list, error), tst-001 (test without a
  pass), tst-003 (stale I/O suite). Module folder = trace to the module, so that F38.vb ("0 findings") and S2.r3e
  hold together.
- Stuck (I/O module changes): F35.v (C39 harness.door: the chat-ID rewrite), C9.v (programs.Run with no git and no
  network), F30.v (background start). F32.v needs real Vale in the container.
- Next worker: land's TestReleaseTestsNotRun needs a `traces:` line in its src/lib.rs (trc-001 is a release
  warning). The bench entry "trace" has no Run yet.
