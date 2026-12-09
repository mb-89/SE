# i4-learn (retro, overhaul, operation log, step log)

- Built: the retro counts pushes to dev (`SE-Push-Dev:` trailers); retro n = pushes / `learn.retro_every`, or one
  more than the reports in docs/retros/; every third is an overhaul. The header names "most time" from the step log,
  each proposal is "proposal: <commands> (<n> times). Accept? [y/N]", and the report goes to
  `docs/retros/retro-<n>.md` (retro/1, written, not committed) with the accepted proposals, "rules switched off" (the
  project layer through `E2.setting`), "missed by the impact check" (`.se/releases/*.toml`), and at an overhaul
  "overhaul: switch off" (rules with no refusal in the op log and no open finding) and the agent bench. `se bench
  --agent` runs `claude -p <task> --agent se` and the plain agent, both timed. Session start: "retro due: run se
  retro". The step log (C11, `learn.StepLog`, `.se/step.log`, step-log/1) and its wiring for the event kind
  `agent-end`. A project tool's `replaces` (registry, new call `E4.replaced`) is a hand-started step in the guard,
  with `step.<tool>.manual`.
- Stuck (I/O modules, outside this item's paths): F21.vb, S7.r1, S7.r1b need the harness module to map Claude Code's
  `Stop` to the kind `agent-end` (C39; no recorded Stop event in tests/events/). F22.ve needs a branch list in
  `sio.Git` and a built `BranchDelete` (a stub in fake and real). F22.vd (real only) needs a way to run a RAID
  `check` command (C38 refuses `sh`); `--check` is not stored yet either.
- F15.vh (overhaul part): the retro is an overhaul also when the op log since the last retro has a line with the
  detail `suite-only=<ids>`. E8 must add it to the refusal of `se push release` for a failed suite-only test
  (`.Log("suite-only=" + ids)`, land/ is not in this item's paths).
- Next worker: the retro does not commit its report, so a later checkpoint may refuse the changed docs/retros/ file
  (no step owns it). `step.<tool>.manual` of a project tool is known to the guard only, not to `/se-config set`
  (the key schema is static). Rules switched off in a chat are not listed (a person's retro has no chat). The retro
  probes `copilot --version` only, so a case can count the harness's calls.
