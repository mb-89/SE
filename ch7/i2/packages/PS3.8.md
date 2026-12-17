---
id: PS3.8
title: Port the old guard to the sentinel and remove pre.sh
group: PS3
kind: port
serves: [F51.a, DEC-U52, DEC-U84, C13]
in: [PS3.7, PS3.4]
where: [se/internal/guard/, se/internal/process/guards/shell/, se/internal/registry/manifests/, se/internal/agent/bridgehead/, se/internal/agent/plugin/, se/tests/cases/]
estimate_min: 300
---
# PS3.8 Port the old guard to the sentinel and remove pre.sh

Outcome: one guard, the sentinel, decides every tool call of the agent. A tool call costs about 1 ms of SE time,
because the old shell hook no longer runs.

Bottom line: the old guard behind `hooks/pre.sh` has six duties that the sentinel lacks. Four become sentinel rules
in their owners' manifests, one moves to the bridgehead (the chat ID on `se` calls), and one is a behaviour that
PS3.7 lost (no guard in a foreign project). Then `pre.sh`, the old guard, its block lists and the old
`se hook PreToolUse` go. Three story cases move to the new path. The push rules on the dev and release branches
and the replaced tools are PS3.4's; this package waits for it.

## For the person

1. **What you get:** one place for every rule, one level setting per rule (`guard.<name>`), and the fast hook.
   `se cfg set guard.git.no-verify warn` then really lets the push through.
2. **Restored (a PS3.7 loss):** in a foreign project, or a folder with no Git repository, SE's guard does nothing,
   as the old guard did (C13, UC6, Q3). Since PS3.7 the sentinel also refuses a force push in a foreign repository.
   The bridgehead now asks the sentinel only in an SE project.
3. **Three story cases change (your bless).** F29.v, F29.vb and Q5.vb test the refusals through the old
   `se hook PreToolUse` and the old setting `step.test.manual`. They move to the hook route and the setting
   `guard.tests.direct`. Their claims stay; the remedy texts become the sentinel's.
4. **Dropped (decision P1):** the old guard logged every call it could not read ("unguarded: python, the guard
   cannot see what it writes"). The sentinel refuses a line it cannot parse (`shell.unparsed`), and a program that
   writes unknown files cannot be checked at all. My proposal: no log line for those. Rejected: port the lines; they
   flood the log and nothing reads them since the retro counts refusals and warnings.
5. **Contract change (decision P2):** the rule "a write outside the repository" needs the harness's own folders, and
   the rule on `se.yaml` needs the repository's top. The action message carries neither. I add `cwd` to `action`.

## The old guard, duty by duty

| # | Old duty (`checks/guard.go`, `install/release/checks/*.yaml`) | New place | Rule or code |
|---|---|---|---|
| G1 | A write to `se.yaml` at the repository's top, or into `.se/sessions/` (C04), by Write, Edit or a shell target | settings manifest | `settings.files`, block |
| G2 | A write outside the repository, the temp folder and the harness's folders (Q16, CR-7 G3); also `git -C`, `cd`, `env -C` into such a folder | process manifest, a code rule | `files.outside`, block |
| G3 | A link in the repository to a place outside it (E6) | process manifest, a code rule | `files.link-outside`, block |
| G4 | `se hook`, `se config set`, `se config reset` from the agent (C39: only the person changes settings) | settings manifest | `settings.agent-change`, block |
| G5 | The chat ID added to the agent's `se` calls (C29 use 1); a harness that cannot do it refuses the call | the bridgehead: `updatedInput` of an allowed `PreToolUse` | no rule: a door duty |
| G6 | No guard in a foreign project or outside Git (C13) | the bridgehead: asks `guard/check` only in an SE project | no rule |
| G7 | `{dev}` and `{release}` branch rules, `step.push-*.manual` | PS3.4 (mb-89/SE#2511) | `git.push-release`, `git.dev-branch` |
| G8 | Replaced tools (`E4.replaced`, `step.<id>.manual`) | PS3.4 (mb-89/SE#2511) | `tools.replaced` |
| G9 | `--no-verify`, `core.hooksPath`, test runners | the sentinel already (PS3.1, PS3.7) | remove the old entries |
| G10 | A list it cannot read gives `se-008` | gone: manifests are checked at load (registry) | - |
| G11 | "Unguarded" log lines | dropped (P1) | - |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | Port the old line reader (`reading`, `readIn`, `line`, `write`) into `se/internal/process/guards/shell` as `Targets(line, vars) (targets, folders, links)`. It reads redirects, `cd`, `curl -o`, `wget`, `tar -C`, `unzip -d`, `find -delete` and `ln`. Its 175 test cases move with it. | DEC-U52: port, then remove. The reader is the old guard's real value. | Write a new reader: the old one has years of review findings in its tests. |
| D2 | A sentinel rule gets an optional `writes:` list next to `match:`: path patterns with a cause. The sentinel checks the action's `paths` (Write and Edit) and the targets of `Targets` (shell) against them. A pattern is relative to the repository's top; `se.yaml` matches only there. | The rules stay data in their owners' manifests (PS3.1 R2). | Path rules as code: a new module could not bring one. |
| D3 | `files.outside` and `files.link-outside` are code rules beside the shell rules. They need the top, the temp folder and the harness folders, which no pattern can say (the old guard's own words: "no path of the list can say it"). | The rule is about "outside", not about a path. | A pattern list of allowed roots per machine. |
| D4 | `action` gets `cwd` (contract change, P2). The sentinel finds the top as the bridgehead does, and the harness folders from the harness door's `Folders`. | The sentinel runs in the daemon for many workspaces; it needs the call's folder. | Paths made absolute by the bridgehead: the shell targets are relative to the line's own `cd`s, which only the reader follows. |
| D5 | The bridgehead asks `guard/check` only when the workspace is an SE project (`se.yaml` at the top); else the call passes. | G6, C13. | A rule level per project kind. |
| D6 | The bridgehead adds the chat ID to an allowed agent call of `se` through `updatedInput`, with the harness door's existing `door()`. A harness that cannot rewrite gets the old refusal "this harness cannot give the chat ID to a shell call". | G5: a door duty, not a verdict. | A sentinel rule: a verdict cannot change the input. |
| D7 | Remove `hooks/pre.sh` (`install/release/hooks/`), its row in `plugin.Hooks`, `checks/guard.go`, `checks/blocklist.go`, `install/release/checks/*.yaml`, `stepDefaults`, the `step.test.manual` setting and the `PreToolUse` branch of the old `se hook`. | The card. DEC-U52. | Keep the old guard as a backup: two guards again. |
| D8 | The story runner's `hook` kind runs a `PreToolUse` event through `bridgehead.RunWith`, with a static hub that has the sentinel, as the daemon does. Other events keep `se hook`. F29.v and F29.vb set `guard.tests.direct: block`; Q5.vb expects the sentinel's remedy for `--no-verify`. | The stories pin the claim, not the path. | Keep `se hook PreToolUse` for the stories: the old path would stay alive for tests only. |

## Interfaces

| Way | Who calls | Through what | Messages |
|---|---|---|---|
| A tool call | Claude Code | HTTP hook to the local door (AB1.5); `pre.sh` is gone | as PS3.7 |
| The verdict | the bridgehead, in an SE project only | `guard/check` | `action` with the new field `cwd`; `verdict` as before |
| The chat ID | the bridgehead | `hookSpecificOutput.updatedInput` of an allowed call | the command with the chat ID |
| Path rules | a module brings | manifest `sentinel[].writes: [{path, cause}]` | - |
| Levels | the person | `se cfg set guard.<name> off\|warn\|block --why "<why>"` | `settings.files`, `settings.agent-change`, `files.outside`, `files.link-outside` join the list |

## Tests

- T1 `TestTargetsPorted` (`shell`): the 175 cases of the old `TestRead` give the same targets, folders and links.
- T2 `TestSettingsFilesRefused` (`guard`, card): Write of `se.yaml`, `echo x > se.yaml`, `cp a .se/sessions/c1.yaml`,
  `curl -o se.yaml` are refused by `settings.files`; `docs/se.yaml` is not.
- T3 `TestOutsideRefused` (card): `echo x > /etc/a`, `cd /etc && echo x > a`, `tar -xzf a.tgz -C /etc` are refused by
  `files.outside`; the temp folder and the harness folders pass.
- T4 `TestLinkOutsideRefused` (card): `ln -s /etc/passwd p2` is refused by `files.link-outside`.
- T5 `TestAgentSettingsChangeRefused` (card): `se config set a b`, `se hook prompt` are refused by
  `settings.agent-change`.
- T6 `TestForeignProjectPasses` (`bridgehead`): in a repository with no `se.yaml`, `git push -f` passes and no
  `guard/check` is asked.
- T7 `TestChatIDAdded` (`bridgehead`): an allowed `se status` gets `updatedInput` with the chat ID.
- T8 `TestNoPreSh` (card): no hook entry names `pre.sh`; the release has no `hooks/` and no `checks/` folder.
- T9 the story cases F29.v, F29.vb, Q5.vb on the new path.
- Real R1 (`SE_REAL=1`): PS3.7's live session test, with the plugin as installed (no `pre.sh`): `git push -f` is
  denied, and `echo x > se.yaml` is denied by `settings.files`.

## Open

- P1: no "unguarded" log lines. → mb-89/SE#2730
- P2: `cwd` in `action`, a contract change. → mb-89/SE#2730
- The push and replaced-tool rules (G7, G8) are PS3.4's; this package's removal step waits for it. → mb-89/SE#2511
- MOD1.6 later moves the sentinel rules of the process manifest that belong to the files door into that module. →
  MOD1.6 (from MOD1-cards.md)
