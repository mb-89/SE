---
id: SP6
title: Status bar spike
kind: spike
element: Agent binding
serves: [IF4.a]
in: []
where: ch5/i2/spikes/status-bar/
---
# SP6 Status bar spike

For the person:

- The spike turns on a test status row in one Claude Code session that it names. It changes only that session's
  view; nothing is installed on your machines.
- To close the spike, you look at that session on the surfaces you use (the Claude app, the desktop app, VS Code,
  a terminal). For each, you say whether the row shows and what a click on a part of it does. Each surface you skip
  stays "not seen", and the bar is built only for the surfaces seen.

## What it does

It tests the claim of the preliminary design input (`prelim/design-input/SP6.md`): a mod that SE ships pins one
status row under the prompt, refreshed from a file SE writes, with no model tokens, in the terminal and in a cloud
session followed in the Claude app. The note `ch5/i2/spikes/status-bar/README.md` marks each prediction held,
failed or not seen, with versions. AB5 (the status bar) builds on it, or the start report and `se check` stay
(DEC-U4's refutation).

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | Take the claim, the six predictions and the refutation of the preliminary input as they are. | Clear and testable. | |
| D2 | The mod is made with the plugin-authoring skill of this harness: a status row, refreshed by a timer from a file in SE's state folder. The file holds the row's text, written by a small throw-away writer. | The skill is the documented way to make a mod. A file keeps the refresh free of model tokens (the claim). | A hook that prints the row: hooks run on events, not on a timer. |
| D3 | The terminal fallback (prediction 6) is Claude Code's `statusLine` command in the project's settings, reading the same file. It is tested in this container, in a headless terminal run. | The container has Claude Code's CLI; the row can be read back from its output. | |
| D4 | The agent checks what it can alone: the mod loads, the row's text changes when the file changes, the timer adds no model turn (the session's token count stays the same), and the `statusLine` output. The surfaces are the person's (listed above). | No human tests; the device views are what A26-like claims need. Only a person sees a surface. | Mark a surface held from the mod's own report. |
| D5 | Links (prediction 3): the row's parts carry links to SE's pages and `/se:` commands. The note records per surface what a click does, from the person's report. | The refutation case needs it. | |
| D6 | Managed machines (prediction 5): answered from the Claude Code settings documentation, with links and dates, marked "from documentation, not run". | No managed machine is available. | |
| D7 | Harness-neutral: the note names what a Copilot equivalent would need (Story 13, backlogged) from its documentation. | Standing rule. | |
| D8 | Throw-away code beside the note. No code in `se/`. | A spike's code may be thrown away (brief). | |

## Ports and messages

None in SE. The spike informs AB5 (the status bar) and DEC-U4.

## Checks

Per prediction and per surface: held, failed, not seen, or from documentation; with the Claude Code version, the
refresh delay measured, and the token count before and after ten refreshes.
