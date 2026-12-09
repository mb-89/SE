# i9-suite (the release suite: agent runs and judged tests)

- Built: SE installs for real. `releases.Real` offers the release this build carries (`releases.This`, also
  `state.Version`) and a pinned table of minimum package versions (git 2.43, vale 3.9, lefthook 1.11);
  `Program()` reads the `se` next to the running program (CR-13 #812, #813). `osdoor.Real.Packages` runs each
  program's version line (`git --version`, `vale --version`, `lefthook version`). The installer writes
  `{install}/bin/se` as part of the se component (in the lockfile, repaired, removed), and sets mode 0755 on
  `bin/se` and `hooks/*`. Without that mode the shell door never ran. The SE agent file `agents/se.md` now says how
  to work: identity and docs first, `se <command>` in the shell, ask for missing facts and unclear house rules,
  settings only by `/se-config`, corrections in `.se/corrections.toml`, long work to an own agent.
- Runner: every real run has the case's scratch HOME, its install included. Before, a real-mode work run wrote SE
  into the host's `~/.claude`. A run with an agent step gets the host's `claude` on PATH (a folder outside the work tree). An agent run picks
  `--agent se` when SE is installed in the scratch home (C21). The run ends at the result event (the harness and
  its background jobs are stopped), and `within` times it. `os` steps with options (manager, takes, installed) are
  memory only.
- Fake change: `osdoor.Fake.Mode` ignores a path that is not on disk (a file of the files fake).
- Second landing (after fix-r1's #815): the harness link moved out of the work tree (`.fakebin/claude` made
  `se checkpoint` refuse in S3.r4b); `SE_TRANSCRIPTS=<folder>` keeps each agent run's transcript; agents/se.md
  sharpened (act on "now", take the reading a change record supports, workers through the Agent tool, the rule
  keys `rule.<id>.on` and `.level`).
- Release suite (real, SE_SUITE=1, last full run): 20 of 25 pass. Fail: S3.r3c (flaky: passed the run before;
  with no project described it asked for the goals and started no worker), F32.vb (4 of 7: needs the
  `se-prose-review` agent of E5, not built), Q11.v and Q4.vb (no `release` branch on the remote), Q15.v (135 s for
  a 65 s test, want 120; no "se: progress:" line from `se test`).
- Seen in transcripts: after `se kickoff`, `se explain` still answers "no step open"; `se s2` with no output
  refuses "step s2 has no output; nothing committed" (a step tool that commits, not one that opens the step).
- Real-mode work tests that only pass on the reference machine (a clean Ubuntu with apt): F3.ve, Q17.vc, Q17.vd,
  Q17.ve. They reinstall vale or lefthook through apt; here those come from a scratch GOBIN and apt is not on the
  case PATH.
- Gaps: corrections have no reader (C08 "no reader"): the agent file points at the file. F32.vb needs the
  `se-prose-review` agent (E5), not built. Q11.v and Q4.vb need a `release` branch on the remote. Q15.v: 130 s,
  and no "se: progress:" line from `se test`.
- To run: `GOBIN=<scratch>/gobin go install -ldflags "-X main.version=3.30.0" github.com/vale-cli/vale/v3/cmd/vale@v3.30.0`
  (without the version flag vale says "master" and counts as missing), `go install
  github.com/evilmartians/lefthook@latest`, put that folder on PATH.
