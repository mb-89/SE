---
title: SP6 Status bar under the prompt, spike note
---
# SP6 Status bar under the prompt (IF4.a, A25)

Package SP6 of iteration 2. Design input: [`ch7/i2/packages/SP6.md`](../../../../ch7/i2/packages/SP6.md).
Preliminary input: [`prelim/design-input/SP6.md`](../../../../prelim/design-input/SP6.md).
Probe: `plugin/se-statusbar-probe/` (route B, a mod) and `statusline.sh` (route A). Writer: `writer.sh`.
Cases: `run.sh` and `tui.py`. Person's check: `try.sh`. Results: `results/`.

## Claim

A mod that SE ships in its plugin pins one status row under the prompt. The row is refreshed from a file SE
writes, with no model tokens. It shows in the terminal and in a cloud session followed in the Claude app.

## Verdict

- **Terminal: held.** Both routes show the row and refresh it from the file. Route A is the project's
  `statusLine` setting. Route B is the mod's `$.ui.status` on a 1 s timer.
- **No model tokens: held.** Ten and more refreshes added no model turn and no token. The row text never entered
  the transcript.
- **Stream channel of the apps: held.** The mod's row arrives as `system`/`ui_status` events, with the plugin name
  and the text, one event per change. The cloud session sends this channel to the Claude app.
- **Claude app, desktop app, VS Code: not seen.** Only the person can see these screens. The documentation says
  that mods draw in the desktop app's Code tab and in VS Code (extension 2.1.299 or later). For a cloud session
  it says "not in every session".
- **Links: held in the terminal, with a limit.** The terminal gets OSC 8 links. A remote surface accepts only
  `https:` links, so a `/se:` command or a `localhost` cockpit address is plain text there.
- **Turn on from the project: held, by one route.** A mod in the project's `.claude/skills/<name>/` loads with no
  install. A cloud session clones the project, so it gets the mod. A marketplace in the project's settings does
  not reach a cloud session (documentation).

So the first refutation is not yet decided: it waits for the person's look at the Claude app. The second
refutation does not apply: the terminal has links.

## Versions

Claude Code 2.1.346 (`/opt/claude-code/bin/claude`). All runs are container runs on the cloud box, in a cloud
session started by another session. The terminal UI ran in a pseudo-terminal of 160 by 40 cells, `TERM`
`xterm-256color`, with a copy of the config folder.

## Cases

`run.sh` runs C1 to C7 and C11. With `SP6_RED=1` it runs the same checks with no probe.

| # | Case | Result | Evidence |
|---|---|---|---|
| C1 | `terminal-statusline`: route A shows the row in the terminal UI | Held | `results/c1-c4.screen.txt` |
| C2 | `terminal-refresh`: the next read shows the new counter | Held: 44 runs of the status line in 32 s, 20 counter values | `results/c1-c3.statusline.log` |
| C3 | `no-tokens`: refreshes add no token and no turn | Held: one prompt, one model turn (2 input, 4 output tokens); 20 refreshes after it added nothing | `results/c3.turns.jsonl` |
| C4 | `mod-loads`: route B loads and shows the row | Held. The terminal draws it as `⚠ se-statusbar-probe: <text>` under the prompt. | `results/c1-c4.screen.txt` |
| C5 | `project-turns-on`: only the project's files turn the row on | Held for `.claude/skills/se-statusbar-probe` (source `@skills-dir`) in print mode, and in the terminal UI after `/reload-plugins`. A directory marketplace in the project's settings also worked here, but the documentation says a cloud session ignores it. | `results/c5-c7.stream.jsonl` |
| C6 | `links-terminal`: links reach the terminal as OSC 8 | Held: route A and the mod's `Link` both emit OSC 8. The mod's band also prints the address after the label. | `results/c6.osc8.txt` |
| C7 | `stream-json`: the stream channel carries the row | Held: `{"type":"system","subtype":"ui_status","plugin":"se-statusbar-probe","text":…}` per change; one turn | `results/c5-c7.stream.jsonl` |
| C8 | Desktop app, Code tab | Not seen | Person |
| C9 | VS Code extension | Not seen | Person |
| C10 | Claude app, cloud session | Not seen | Person |
| C11 | `managed`: `disableAllHooks` and `allowManagedHooksOnly` | `disableAllHooks` in user settings stops both routes: run here. `allowManagedHooksOnly`: from documentation, not run. | `run.sh` C11 |

Red run (`SP6_RED=1`, no probe): C1 to C7 failed, each with its own reason. C11 passed in the red run too,
because it checks an absence. It counts only in the green run.

Other observations:

- Route A (`statusLine`) does not run in print mode or on the stream channel. It is a terminal feature only.
- A mod added to `.claude/skills/` during a session is not loaded by the file watch. `/reload-plugins` loads it
  ("Reloaded: 1 plugin").
- The terminal prefixes a mod's status line with a warning sign and the plugin name. SE cannot remove the prefix
  with `$.ui.status`. A band row (`AbovePrompt`) has no prefix, but it sits above the prompt, not under it.
- The mod's band drew one row with two links and a collapse button `[-]`.

## Answers to the design input

1. **Row.** Held. `$.ui.status` shows one row under the prompt. A `$.clock.every` timer started at
   `session.start` refreshes it from `.se/status.txt`. A band above the prompt (`AbovePrompt`) also works, and
   it takes links.
2. **Surfaces.** Terminal held. Stream channel held. Desktop app, VS Code and the Claude app: not seen.
3. **Links.** Terminal: OSC 8, a click opens what the terminal opens. Remote surfaces: only `https:` links; a
   `/se:` command cannot be a link on any surface tested. So counts that run a command stay plain text. Counts
   that open a page work only with an `https:` address, which the local cockpit does not have.
4. **Turn on.** Installing the plugin turns the row on. In a cloud session, a project's settings alone cannot
   install a marketplace plugin (documentation). A mod in the project's `.claude/skills/<name>/` reaches the cloud
   session with the clone (C5, documentation for project skills).
5. **Managed machines.** `disableAllHooks` stops both routes (run). `allowManagedHooksOnly` stops both unless the
   organization force-enables SE's plugin in managed `enabledPlugins` and sets the `statusLine` in managed
   settings (documentation: settings reference, "What runs under allowManagedHooksOnly"; statusline page).
   `allowManagedModsOnly` blocks users' mods only (documentation). On such a machine the start report and
   `se check` stay.
6. **Terminal fallback.** Held. `statusLine` in the project's settings shows the same row (C1).

Copilot: not run and not documented here. Story 13 stays backlogged; the start report covers it.

## Findings

1. **AB5 should use the mod as the main route.** One writer (SE writes `.se/status.txt`) feeds both routes. The
   mod reaches the terminal, the desktop app, VS Code and the stream channel. The `statusLine` route reaches the
   terminal only, and it replaces the person's own status line. Keep `statusLine` as an opt-in.
2. **SE ships the mod twice.** In SE's plugin for local machines, and copied into the project's
   `.claude/skills/se-status/` by `se init` for cloud sessions. The second copy is a project file in Git. RG1
   (install) and the manifest enabler must own it. A record does not answer this yet: it is open for AB5.
3. **Links are a weak base.** A `/se:` command can never be a link. A count can open an `https:` page only.
   AB5 should make the counts plain text and add one `https:` link to the cockpit where one exists. `se check`
   stays for the details (second refutation, partly).
4. **The prefix.** The terminal shows `⚠ <plugin>:` before a mod's status line. Name the plugin so that the
   prefix reads well, for example `se`. Ask the person if the warning sign is acceptable, or use a band row.
5. **Reload.** A cloud session that gets the mod after start needs `/reload-plugins`. With the mod in the clone
   at start, nothing is needed.
6. **Version.** Mods need Claude Code 2.1.287 or later (terminal), 2.1.286 (desktop), 2.1.299 (VS Code). AB5
   needs a version check, like SP7's finding 5.

## Needs the person

One instruction per surface. Each takes about two minutes. Say per surface: does the row show, does the counter
move, and what does a click on a link do.

- **C8 Desktop app (Code tab).** Clone `mb-89/SE`, check out `claude/happy-tesla-va0d5i-night-sp6`, run
  `sh ch5/i2/spikes/status-bar/try.sh`. Open the folder in a local session of the Code tab.
- **C9 VS Code.** Same clone and `try.sh`. Open the folder in VS Code and start a Claude Code chat.
- **C10 Claude app, cloud session.** Start a cloud session on `mb-89/SE`, branch
  `claude/happy-tesla-va0d5i-night-sp6`. Ask it: "Run `sh ch5/i2/spikes/status-bar/try.sh`." Then type
  `/reload-plugins`. Look at the session in the Claude app on the phone and on the web.

Afterwards run `try.sh off`, or delete the clone. Nothing else is installed.
