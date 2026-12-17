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

Bottom line: Reached in try 4. The person saw both lines of the band in the Claude app, and `[+]` opened the
dashboard. In the cloud, the environment's setup script copies the mod to user scope. A SessionStart hook writes the words.

For the person:

- **Answer to your note:** Try 3 showed nothing. A cloud session does not trust the project at start. So the project
  copy was skipped. The setup script now copies both plugins to `~/.claude/skills`, which needs no trust.
- **No double band.** With the plugin in both places, the engine loads only the user copy. It names the project copy
  as "shadowed". I checked this; no fix was necessary.

- **What you do: nothing.** Open a new cloud session on the branch. The band shows `SE7` and `??` in every other
  slot, because no `se` is built in the cloud.
- **Choice: one plugin folder, two ways to load it.** In the cloud: user scope, copied by the environment's setup
  script. Elsewhere: project scope, where the workspace is trusted. Rejected: a marketplace in `.claude/settings.json`,
  because it needs the same trust.
- **Why the first try showed nothing.** The try mod drew no band when `.se/status.json` was missing. The new band
  draws `??` in every slot without the file.
- **Risk.** The setup script copies the plugins when the container is made. A change pushed later shows only in a new
  container. The script is in the environment settings, not in the repository.

## Design output

Outcome reached. Try 3 showed nothing: the project plugins were skipped, because the workspace was not trusted. The
settings hook still ran. Try 4, with the setup script below, showed the band and its dashboard in the Claude app.

The cloud environment's setup script (set by the integrator, run as root before Claude starts, from the checkouts'
parent folder):

```sh
# SE status band: copy SE's plugins to user scope, so they load at session start without project trust.
for p in se-band se; do
  if [ -d "SE/.claude/skills/$p/.claude-plugin" ]; then
    mkdir -p "$HOME/.claude/skills" && rm -rf "$HOME/.claude/skills/$p" && cp -r "SE/.claude/skills/$p" "$HOME/.claude/skills/$p"
  fi
done
true
```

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
- With the plugins in both `~/.claude/skills` and `.claude/skills` (trusted scratch copy): `claude plugin list` shows
  the user copies as loaded and the project copies as "Not loaded — your ~/.claude/skills/se-band (same plugin name
  "se-band") shadowed the project's". A `claude -p` run logs `hooks module se-band@skills-dir loaded` once.
- No Go changed, so I did not run `go test`.

Findings for later packages:

- A project plugin needs workspace trust, and a cloud session has none at start. It skips the plugin with no line on
  screen. `claude plugin list` names it as "skipped because this workspace was not trusted". The project SessionStart
  hook still ran in try 3.
- A user copy and a project copy with the same name load once: the user copy wins.
- `se init` (AB5's S8) must write the mod to user scope, or to a place the cloud loads without trust.
- In a headless `claude -p` run, a hooks module of a non-built-in plugin waits for a rollout flag. It loaded in the
  same run, shortly after the start.
- The band shows `SE7`, not `SE13`. The sample file had `13.2.0`; the repository says `7.2.0`.
- `se status` starts a hub process (`se hub`) that keeps running. The SessionStart hook can leave it behind on a
  machine where `se` is built.

## Open

1. **Settled: a cloud session is not trusted at start.** Try 3 showed it; the setup script works around it.
2. **The setup script lives in one environment's settings.** Another environment, or another person's, needs it too.
3. **Which command explains I, W, E and C?** Still open from AB5.2.

## Decisions

- **D1 The load way.** In the cloud: user scope (`~/.claude/skills/<name>`), copied by the environment's setup
  script. User scope needs no trust (the integrator checked this). Elsewhere: project scope. A folder `.claude/skills/<name>` with
  `.claude-plugin/plugin.json` loads as `<name>@skills-dir` at session start in a trusted workspace. Source: the `plugin-authoring` skill,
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
| In | the cloud environment, when the container is made | its setup script | none | copies `SE/.claude/skills/se-band` and `SE/.claude/skills/se` to `~/.claude/skills/` |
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
