# i4-learn (retro, overhaul, operation log, step log)

- Built: the retro counts pushes to dev (`SE-Push-Dev:` trailers); retro n = pushes / `learn.retro_every`, or one
  more than the reports in docs/retros/; every third is an overhaul. The header names "most time" from the step log,
  each proposal is "proposal: <commands> (<n> times). Accept? [y/N]", and the report goes to
  `docs/retros/retro-<n>.md` (retro/1, written, not committed) with the accepted proposals, "rules switched off" (the
  project layer through `E2.setting`), "missed by the impact check" (`.se/releases/*.toml`), and at an overhaul
  "overhaul: switch off" (rules with no refusal in the op log and no open finding) and the agent bench. `se bench
  --agent` runs `claude -p <task> --agent se` and the plain agent, both timed. Session start: "retro due: run se
  retro". The step log (C11, `learn.StepLog`, `.se/step.log`, step-log/1) and its wiring for the event kind
  `agent-end`. The retro removes each branch whose work the default branch holds (`Unpushed` empty), never the
default or the checked-out branch: "removed: branch <name>". A project tool's `replaces` (registry, new call `E4.replaced`) is a hand-started step in the guard,
  with `step.<tool>.manual`.
- RAID checks: `se raid add ... --check "<command>"` keeps the command in a ninth column `check` (C09; a row of an
  older register is read with an empty check); the retro runs each open entry's check as `sh -c` through the
  programs module and names "RAID came true: <id>" for exit 0. F22.vd still fails in real mode: the runner's PATH
  holds only git and go (`tools` in se/tests/real_test.go), so the spawned se finds no `sh`. Worktree cleanup: no
  worktree list in sio.Git.
- Not done: committing the retro report. F22.ve wants `refs/heads/main` unchanged after `se retro`, so a commit
  there breaks it; the report stays written, not committed.
- No transcripts: the harness module's "no session log" is now a warning and the retro goes on (UC9 f1); F15.vh
  runs `se retro` with no transcript.
- F15.vh (overhaul part): the retro is an overhaul also when the op log since the last retro has a line with the
  detail `suite-only=<ids>`. E8 must add it to the refusal of `se push release` for a failed suite-only test
  (`.Log("suite-only=" + ids)`, land/ is not in this item's paths).
- Next worker: the retro does not commit its report, so a later checkpoint may refuse the changed docs/retros/ file
  (no step owns it). `step.<tool>.manual` of a project tool is known to the guard only, not to `/se-config set`
  (the key schema is static). Rules switched off in a chat are not listed (a person's retro has no chat). The retro
  probes `copilot --version` only, so a case can count the harness's calls.
