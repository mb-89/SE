---
id: AB5.3
title: The status band at cloud session start
group: AB5
serves: [IF4.a]
in: [AB5, AB5.2]
where: [.claude/skills/se-band/, .claude/se-status.sh, .claude/settings.json, .claude/skills/se/, ch5/i2/spikes/status-bar/]
estimate_min: 60
---
# AB5.3 The status band at cloud session start

Outcome: The person opens a cloud session on SE in the Claude app, and SE's two-line band shows above the prompt
from the start, with no command typed.

Bottom line: Built and checked here, except on the Claude app's screen, which I cannot see. The mod is committed in
`.claude/skills/se-band`. A SessionStart hook writes the words. Nothing needs a build or `/reload-plugins`.

For the person:

- **What you do: nothing.** Open a new cloud session on the branch. The band shows `SE7` and `??` in every other
  slot, because no `se` is built in the cloud.
- **Choice: a project skills-folder plugin.** Rejected: a marketplace in `.claude/settings.json`. Both need the same
  workspace trust, and the marketplace adds an install step and an absolute path.
- **Why the first try showed nothing.** The try mod drew no band when `.se/status.json` was missing. The new band
  draws `??` in every slot without the file.
- **Risk.** A project plugin and a project hook load only in a trusted workspace. The evidence says a cloud session is
  trusted, but I could not start a fresh one to see it.

## Output

Outcome reached, as far as I can check without the Claude app's screen. Each part works in a test here.

What I built:

- `.claude/skills/se-band/`: the band mod. It is the try's two-line band (DEC-U61), with three changes. With no
  words file it draws `??` in every slot. It reads only `.se/status.json`, not the sample file. It yields to a survey.
- `.claude/se-status.sh`: the words writer, POSIX shell, nothing to build. It reads the version from
  `se/internal/io/releases/releases.go`. Where `se` is on the PATH, it adds the counts and the state text of
  `se status`. A value it cannot know stays absent, so the band shows `??`. It never fails the session.
- `.claude/settings.json`: one SessionStart hook that runs `se-status.sh`.
- `.claude/skills/se/`: the plugin `se` with `/se:status`, moved from the try kit. The band's dashboard names it, so
  it must load too.
- `.gitignore`: `/.se/`, the words file.
- `try-real.sh`: it no longer copies or removes `.claude/skills/se`, because that folder is committed now.

Differences from the brief: none.

Commands and results:

- `claude plugin validate .claude/skills/se-band`: passed. The warnings are about the licence and the icon.
- `claude plugin test .claude/skills/se-band`: 6 pass.
- `sh .claude/se-status-test.sh`: ok.
- In a scratch copy with a trusted workspace, `claude plugin list` gives `se-band@skills-dir` and `se@skills-dir`
  as loaded.
- In the same copy, `claude -p` with `--debug-file`: `hooks module se-band@skills-dir loaded`, then
  `SessionStart:startup [command hook] finished with status 0`, then `se-band@skills-dir session.start settled`.
  The words file holds `"version": "7.2.0"`.
- No Go changed, so I did not run `go test`.

Findings for later packages:

- A project plugin and a project hook both need workspace trust. An untrusted workspace skips them with no line on
  screen. `claude plugin list` names them as "skipped because this workspace was not trusted".
- In a headless `claude -p` run, a hooks module of a non-built-in plugin waits for a rollout flag. It loaded in the
  same run, shortly after the start.
- The band shows `SE7`, not `SE13`. The sample file had `13.2.0`; the repository says `7.2.0`.
- `se status` starts a hub process (`se hub`) that keeps running. The SessionStart hook can leave it behind on a
  machine where `se` is built.

## Open

1. **Is a fresh cloud session trusted at start?** Evidence for yes: the second try loaded the project mod with
   `/reload-plugins`, which needs trust. This session reads `.claude/settings.json` live and logs no untrusted state.
   The integrator's session on this branch settles it.
2. **Which command explains I, W, E and C?** Still open from AB5.2.

## Decisions

- **D1 The load way: a project skills-folder plugin.** A folder `.claude/skills/<name>` with
  `.claude-plugin/plugin.json` loads as `<name>@skills-dir` at session start. Source: the `plugin-authoring` skill,
  `reference.md`, "Developing one": "a plugin auto-loaded from a skills folder (`~/.claude/skills/<name>`, the
  project's `.claude/skills/<name>`)". Checked with `claude plugin list` and a `claude -p` run, as above.
  Rejected: `extraKnownMarketplaces` and `enabledPlugins` in `.claude/settings.json` (`plugin-install.md`, CC-SET).
  It needs the same trust and a marketplace file. Rejected: `CLAUDE_CODE_PLUGIN_DIRS`. Only the process environment
  or the user's settings can set it, never the repository.
- **D2 The words: a SessionStart command hook.** Project hooks run in a cloud session (the `session-start-hook`
  skill exists for this). Rejected: the mod runs `se status` with `$.process.run`. That is a second way to fail, and
  the file is the contract `se` writes later (AB5's S8).
- **D3 Two safety nets.** The band draws with no file, and it reads the file again every 2 s. So the order of the
  mod's start and the hook does not matter.
- **D4 Only in SE's repository.** The files are in SE's own `.claude/`. Other projects get nothing until `se init`
  writes the mod (AB5's S8).
- **D5 The version line names no command.** `/se:update` does not exist, so the dashboard does not show it
  (DEC-U62).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| In | Claude Code, at session start | `.claude/settings.json`, hook `SessionStart`, command `sh "$CLAUDE_PROJECT_DIR/.claude/se-status.sh"` | none | writes `.se/status.json`; exit 0 always |
| In | `se-status.sh` | `se status`, when `se` is on the PATH | none | stdout: `[where: ]Q n N n S n I n W n E n C n`, `?` for not known |
| Out | `se-status.sh` | the file `.se/status.json` | none | JSON: `version?` (text), `step?` (text), `counts` (letter to number; a letter not known is absent) |
| In | the mod `se-band` | `$.fs.read('.se/status.json')`, at start and every 2 s | none | the JSON above; no file or bad JSON gives `??` everywhere |
| Out | the mod `se-band` | `ui.render` on `AbovePrompt` | the band's props | the two-line band, and the dashboard after `[+]` |
| In | Person | `/se:status [filter]` (plugin `se`, skill `status`) | the filter | the output of `se status`, as in AB5.2 |

## Tests

- B1 `with no words file, the band shows ?? in every slot, on every surface`: terminal, desktop, VS Code, mobile.
- B2 `the words the SessionStart hook wrote without se`: `SE7   Q?? N?? S?? I?? W?? E?? C??`.
- B3 `counts from se status`: `Q03`, `W01`, `C99` for 120, `N??`, and the state text.
- B4 `a words file that is not JSON gives ?? and no error`.
- B5 `a survey holds the band: the band yields`.
- B6 `[+] opens the dashboard with the slash command for each count`.
- W1 `se-status-test.sh`: no `se`; a `se` that knows nothing; a `se` with counts and state text; a `se` that fails.

## Red

Against the try's rule (no words file, no band):

- B1: `Expected: "SE??  Q?? N?? S?? I?? W?? E?? C??"`, received nothing.
- B4: `AssertionError: expect(received).toBeDefined()`.
