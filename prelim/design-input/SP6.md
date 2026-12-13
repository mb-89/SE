---
id: SP6
title: SE's status bar under the prompt
status: preliminary
element: Agent binding
serves: [IF4.a, F8.h]
in: []
review: SE agent
---
# SP6 SE's status bar under the prompt

Story 3 wants a status bar under the prompt while SE runs. It replaces the start report and `se check` in a
session, and it shows that SE is loaded. The bar is only built if this spike holds; else the start report and
`se check` stay.

## Claim

A mod that SE ships in its plugin pins one status row under the prompt, refreshed from a file SE writes, with no
model tokens. It shows in the terminal and in a cloud session followed in the Claude app.

## Prediction

1. Row: `$.ui.status` (or a band above the prompt) shows one row; a timer hook refreshes it from a file SE writes.
2. Surfaces: the row shows in the terminal, the desktop app, VS Code, and a cloud session in the app.
3. Links: `*`, `Q`, the four counts and `?` can be links; the spike records what a click does on each surface.
4. Turn on: installing SE's plugin turns the row on; the spike records whether a project's settings can turn it on
   in a cloud session.
5. Managed machines: the spike records whether `allowManagedHooksOnly` or `disableAllHooks` block it.
6. Fallback for the terminal: Claude Code's `statusLine` setting in the project's settings shows the same row.

## What refutes it

- The row does not show in a cloud session in the app: then the bar is a terminal extra, and the start report and
  `se check` stay for the app.
- No part of the row can be a link on any surface: then the counts are plain text, and `se check` stays.

## Budget

One child session, about one hour. Notes and the sample mod to `ch5/i2/spikes/status-bar/`.

## Builds on

- Nothing in the earlier code; new work.

## Sources

- The plugin-authoring skill (mods: `$.ui.status`, bands above the prompt, timer hooks), as a researcher reported.
- Claude Code status line: https://code.claude.com/docs/en/statusline
