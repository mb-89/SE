## i5-checks (checks, the shell door's chat ID, test selection, trace)
- Built (E6): `se check` runs these rules too. tpl-001: a heading of the step's template (`template` in
  process/model.toml, `templates/<t>.md`) that an output of the step lacks. trc-001: an item whose traces name no
  item, or a code file or test with no `traces:` comment line. A story is exempt, and a code file in a module folder
  of modules.toml traces to its module. mod-001: an entry of another module's block list. tst-002: a contract use or
  error that no test names in `serves:`. tst-003: an I/O module file whose module changed since its last real pass
  (`E7.io_stale`). doc-001 is i1-push's `links.go`. `checks.Modules` reads modules.toml (modules/1). `se trace <id>`
  (C30): the chains, "serves only <id>: ...", a gap. The PostToolUse hook skips the tree rules (trc-001, tst-002:
  Q1) and adds what E7 says (`testsel.AfterChange`). Vale missing: remedy `RUNME setup install vale`.
- Built (door, C29 use 1, C39 door): `sio.Harness.Door` replaces `SetCaller`. An allowed agent shell call (pre-tool
  Bash with a chat, SE project) gets `updatedInput` with `export SE_CHAT=<chat>; ` in front. `se` reads SE_CHAT as
  the agent's chat. Copilot cannot rewrite: the call is refused with "run SE's commands through the tools of se mcp".
  The CLAUDE_ENV_FILE route is gone. The answer sets no permissionDecision: check with the real harness that Claude
  Code applies updatedInput without one.
- Built (E7): a test id is `<file>::<Test>`. `se test --all` runs each test with no pass kept for its inputs; a
  release suite reuses those passes. Work runs leave out suite-only files and run each test twice (`-count=2
  -run`), so a flaky test shows. A user of a module builds from the module suite's result; suites run first
  (`goReady`). Tests outside the I/O modules' suites run through `programs.Sealed`: PATH holds only go, every proxy
  variable leads nowhere, CGO off. Failed, flaky and pending tests are the error finding tst-001. With
  `tests.background` on, the hook starts `se test` through `programs.Detach`. One run at a time and "a new change
  stops the old run" are not built.
- Choices to confirm (no contract names them): rule ids mod-001, tst-001, tst-003; a module folder counts as a trace.
- Not green: F32.v. The real runner puts only git and go on a case's PATH (se/tests/real_test.go `tools`), so Vale
  never reaches it. Vale 3 installs with `go install github.com/vale-cli/vale/v3/cmd/vale@latest`.
