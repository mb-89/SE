# i3-state (step states, checkpoints and settings layers)

- Built: E2 state per C42: each step is green (has a checkpoint, its output unchanged since, the hash of its inputs
  equals its SE-Inputs, every input step green), unknown (only an input is not green) or out of date. A step with no
  inputs needs no SE-Inputs. Repeatable steps count as green for their readers and are never listed unless green.
  `se state`: "no steps done; green: ..; out of date: ..; unknown: ..; open: ..; next: <earliest out-of-date step>",
  else "next: none, the work is done"; `--json` "done" is the green steps. `se <step>` (E4): "up to date" only when
  green; with the step's output written it runs `se checkpoint --step <id>` (F34). PreCompact writes and commits
  the handover (F5). Settings layers are read as they are on disk (C04 use 6): the op-log hash check and the critical
  se-004 are gone; a missing chat file is rebuilt from the person's `/se-config set|reset` in the chat's transcript
  (C04 error 4), and the next set writes it. The `se config set` refusal's remedy is the `/se-config` command.
- Stuck: F35.v needs the shell door to give the agent's `se` call its chat ID (C29/C39 `harness.door`: rewrite with
  `updatedInput`). `sio.Harness` has no door and the guard does not rewrite; that is the shell door (i5-checks) and
  an I/O module change. Until then an agent's `se config show` reads no chat layer.
- Kept on purpose: se-004 as a warning for a se.toml commit without `SE-Setting` (C05 no longer lists se-004, C04
  use 6 says no finding), because `internal/land` TestReleaseIgnoresTheChat expects it and is outside my paths.
  Drop both together. `learn.Confirms` (internal/learn) is now unused.
- Next worker: the chat layer reads the transcript at each read while the chat has no file (a chat with no settings
  never gets one). The transcript parser knows a plain "/se-config ..." user entry and the `<command-name>` /
  `<command-args>` tags; no recorded transcript of a typed command exists in se/tests/events/.
