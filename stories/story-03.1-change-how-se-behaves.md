---
kind: story
id: Story 3.1
title: "change how SE behaves"
traces: [Modularity]
---

# Story 3.1: change how SE behaves

**Want**

As a user, I want to change how SE behaves while I work, for this chat or for the project. The goal is that a half-finished or wrong part never blocks me.

| You do | SE does |
|---|---|
| Type a settings command in the chat for this chat: the level of a monitor's finding, a rule, or a value | Changes it at once, logs it, and keeps it until this chat ends |
| Set it for the project, in the shell or on the cockpit's settings view | Writes it into `se.yaml`, and records who changed it, when and why. `cfg get` and the settings view show it as long as it differs from the default |
| Ask what is set | Shows each setting that differs from SE's default, and where it comes from |
| Change any setting, also to override a rule of the sentinel, or every rule that stops a command at once | Does it. Only your command changes a setting, never the agent. The defaults are SE's advice; a change is your call. Each override is logged, and the retro reads it |
| Add a component for the project, or switch one off that it does not use | Runs your tool file in the shell and in a session, and loads only the components the project chose. Your own tools stay in your own repository |

## Usage

All settings go through one command, `cfg`: `/se:cfg` in a session, `se cfg` in the shell. A key can be a query in
the filter language. SE's defaults are not set through `cfg`: they change in SE's source code.

### Type a settings command in the chat for this chat: the level of a monitor's finding, a rule, or a value
```session
/se:cfg set rule.chk-001.level warning
# expect: says "for this chat: rule.chk-001.level is warning (was error)"
# expect: the findings move from E to W in the status bar; the operation log has the change
/se:cfg set rule.*.level warning
# expect: a warning that the key matches 12 settings and that a batch write needs `--batch`; nothing changes
/se:cfg set rule.*.level warning --batch
# expect: sets the 12 settings for this chat and lists them
```
Without `--project`, a setting holds for this chat. A chat setting is not a reserved act: the person types it, or
asks the agent in plain words (F11.a, F11.d).

### Set it for the project, in the shell or on the cockpit's settings view
```shell
se cfg set rule.chk-001.level warning --project --why "the old requirements have no examples yet"
# expect: `se.yaml` holds the value with who, when and why
se cfg set rule.chk-001.level warning
# expect: refused: "the shell has no chat; give --project"
```
A project setting is a reserved act: the shell or the cockpit's settings view, never the chat (F11.d, F64, DEC22).
```session
/se:cfg set rule.chk-001.level warning --project
# expect: refused: "a project setting is set in the shell or on the cockpit's settings view"
```
If spike SP7 holds, SE catches this typed command before the model and applies it. The person typed it, so it counts
as the person's act.

### Ask what is set
```session
/se:cfg get rule.chk-001.level
# expect: "rule.chk-001.level = warning (chat, set by you, with the time)"
/se:cfg get *
# expect: the whole configuration, each value with its source (chat, project or SE) and who set it
```
There is no list command: `get *` lists everything.

### Change any setting, also to override a rule of the sentinel, or every rule that stops a command at once
```session
/se:cfg set sentinel.* off --batch --why "spike, thrown away tomorrow"
# expect: with SP7: every rule that stops a command is off for this chat; the log has who, when, which rules and why
# expect: when the agent calls it: refused, and the person is told
```
```shell
se cfg set sentinel.no-example off --project --why "the old requirements have no examples yet"
# expect: the rule is off for the project; `se.yaml` and the log have who, when and why
```
The level of a rule is a protected setting: changing it is a reserved act (F51, F64), and it needs `--why`. The person
must be able to switch rules off in a live chat. If SP7 fails, that needs another way, to be found then; a project-only override
is not enough.

### Add a component for the project, or switch one off that it does not use
Your own tool is a tool file: one HTML file in your repository, with an entry under `components` in `se.yaml`. Then
`se tool <name>` runs it in the shell, `/se:<name>` in a session, and the agent has its commands as tools.
The help entry **tool file** holds a whole one to start from. To take it away, take its entry out.

A component in a folder, as `cad` below, is for a program that lives in the hub: it runs beside SE and answers requests.
```shell
se/RUNME.cmd setup install cad
# expect: installs the component cad, built if it needs a build, with one progress line
se/RUNME.cmd setup list
# expect: SE and each installed component with its version; cad is in it
```
```shell
se cfg set component.release-notes off --project --why "we release no notes"
# expect: the next session does not load release-notes
```
At start, SE searches the project's Git remotes for component repositories and lists each one it finds as available.
A component is installed or removed only by `RUNME setup`, never in a session: it may need a build. An installed
component is on by default; `cfg` switches it off and on, and never installs one.
