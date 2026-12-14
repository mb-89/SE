# AB5 status bar: handover after the try (2026-12-14)

For the session that continues AB5 (concept research, next steps). The try results are also on issue #2556.

## Where things are

- AB5.3 (`ch7/i2/packages/AB5.3.md`) commits the band as `.claude/skills/se-band` and its words writer as a
  SessionStart hook. A cloud session shows it from the start, with no command. The try kit below is for other hosts.

- Branch `claude/happy-tesla-va0d5i-night-ab5-mockup`, on top of `claude/happy-tesla-va0d5i-night-ab5`. It changes
  only the try kit in this folder.
- `plugin/se-try/hooks/register.tsx`: the owner's two-line band, as a mock-up.
- `status-mock.json`: sample version and counts. Nothing produces them yet.
- `try-real.sh`: now also copies `status-mock.json` into `.se/`. Where the words writer cannot be built (a cloud
  session without Go), it writes the words file by hand, so the band still draws.
- `words/main.go`: follows VC2.2's new `Resume(vc, fetch)`. It fetches the checked-out branch on its first read
  only (DEC-U60).
- The branch `claude/happy-tesla-va0d5i-night-ab5-try` (the first cloud try, with the mod committed into
  `.claude/skills/`) is superseded.

## What the try showed

| Surface | Result |
|---|---|
| Terminal | The worker's own test, in AB5.md. |
| Desktop app | The band draws. |
| VS Code, Claude Code's chat | The band draws and `[+]` opens it. Hover reveals nothing. The `Svg` badge shows no tooltip. The host adds a "From the se-try plugin" label above the band, and an "se-try plugin" prefix to the row under the prompt. |
| Claude app, cloud session | The band draws (second try, with the mock-up). `try-real.sh` could not build the words writer there, so the words file was written by hand. |
| Copilot | Not a goal. It draws no plugin rows. |

`claude plugin validate`: the `ui.render` hook on `StatusLine` never runs, because this build has no component of
that name. Way D of the first kit is dead.

## The owner's design (decided)

1. One band above the prompt, always two lines. No row under the prompt (`$.ui.status`): the cloud showed both,
   and the owner keeps only the band. This overrides S2 (DEC-U4's row under the prompt); record it as a decision.
2. Line 1: `SE<major><*>`, the counts, free room for counts added later, and `[+]` at the far right:
   `SE13* Q03 N02 S04 I02 W01 E01 C00`.
   - The major version only. `*` (a plain asterisk) when a newer SE is available; its cell stays reserved without one.
   - Each count is its letter and two digits: 99 means 99 or more, `??` means not known. I stays.
   - Colours: a count at 0 or not known is grey. Q, N, S and I are plain text when not 0. W is yellow (theme key
     `warning`). E and C are red (theme key `error`).
3. Line 2: `STATE` and the state text. `STATE` and `SE13*` are both five cells, so both lines start their content
   in the same column.
4. Monospaced (`Box mono`), every slot reserved: nothing moves when a value changes.
5. Nothing opens on hover. `[+]` (a tap on the phone) is the only way to more.
6. `[+]` opens one separator line and a small dashboard: one line per item, saying what it is and which command
   gives more. The full version (`13.2.0, newest 24.0.0`) shows there.
7. No badge, no `Svg`, no update counter (`#n`).
8. Commands are always slash commands (`/se:…`), never shell commands: the person works through an agent.
9. Copilot is not a goal.

## Open, for this session

1. Done in AB5.2 (`ch7/i2/packages/AB5.2.md`): `/se:status [filter]` and `se status [filter]`. The filter is
   DEC-U5's language; one letter is short for `kind: <letter>`. The items behind a count wait for a contract change.
2. Which command explains each count, if not `/se:status <letter>`.
3. A modular status bar: a module attaches its own part (a count, a line) to the band, and an order decides where.
   The owner wants this later: today it runs, later it becomes modular.
4. Width: line 1 is about 37 cells plus `[+]`, and a phone is about 40.
5. The real writer: in a cloud session nothing may need building. AB5's S8 (the mod embedded in `se`, written at
   `se init`) and the hub's `work/state` cover that; the try kit does not.
6. The hosts' own additions: VS Code's label above the band, and the `[-]` the engine may draw to collapse the band.

## Try it

On this branch, run `sh ch5/i2/spikes/status-bar/try-real.sh` and then type `/reload-plugins`. `... cases` cycles
through the seven word cases, and `... off` removes everything.
