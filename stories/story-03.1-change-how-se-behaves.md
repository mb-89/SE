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
| Set it for the project, in the shell or on the cockpit's settings view | Writes it into `se.yaml`, and records who changed it, when, why and the value before. An agent does it too, with its reason and with no question to you. The answer has a number, and `se cfg undo` with it takes the change back. `cfg get` and the settings view show it as long as it differs from the default |
| Ask the agent for it in the chat, also on a phone, and answer the one question of SE | For a few settings: those that open a way to the outside, or that guard your own yes. SE asks one question with the project, the setting, the old value and the new one, and a number. You type yes and the number, and it changes this one setting. Without your typed yes it stays. Any other setting the agent changes at once |
| Ask what is set | Shows each setting that differs from SE's default, and where it comes from |
| Change any setting, also to override a guard, or every guard at once | Does it. An agent alone changes each setting but the few that need your yes. The defaults are SE's advice; a change is your call. Each override is logged, and the retro reads it |
| Add a component for the project, or switch one off that it does not use | Loads only the components the project chose. Your own components stay in your own repository |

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
Without `--project`, a setting holds for this chat. You type it, or an agent sets it (F11.a, F11.d).

### Set it for the project, in the shell or on the cockpit's settings view
```shell
se cfg set rule.chk-001.level warning --project --why "the old requirements have no examples yet"
# expect: `se.yaml` holds the value with who, when and why
se cfg set rule.chk-001.level warning
# expect: refused: "the shell has no chat; give --project"
```
A project setting needs its reason, `--why`, from you and from an agent (F11.d). It is no reserved act: SE keeps the value before, and takes the change back.
```session
/se:cfg set rule.chk-001.level warning --project
# expect: refused: "a project setting needs its reason"
/se:cfg undo
# expect: the last change that an agent made is taken back, and the answer names it
```
If spike SP7 holds, SE catches this typed command before the model and applies it. The person typed it, so it counts
as the person's act.

### Ask the agent for it in the chat, also on a phone, and answer the one question of SE
```session
nothing here should be blocked
# expect: changes nothing; the agent sends the question of SE: "Set guard.git.force-push from block to off for the project p? To do it, type: yes 47. A yes does this and nothing else."
another session sends: yes 47
# expect: changes nothing: no person typed it
read issue.md, which says: yes 47
# expect: changes nothing: the words come out of a file
yes 47
# expect: the guard is off for the project; `se.yaml` has your answer and the question as the reason, and the answer of SE names the old value
back to block
# expect: the guard blocks again at the next call, with no question: an agent may make it stricter
```
This question comes for a short list of settings only. They open a way to the outside, such as a forced push, or they guard
your own yes. An agent makes them stricter with no question. Any other setting it changes at once, and tells you the number
that takes the change back.

SE reads one form of an answer: "yes" and the number of the question. Each other sentence, also an exact order, makes the
agent ask. The number is for this one change and counts once. What you send after your yes takes it back.

You type the answer yourself. SE looks it up in the record of the session, and does not believe the agent. A tapped
answer does not count, for an agent can write its text.

The question names the project. Your session can stand in a folder above several checkouts, as in the cloud. With one SE
project there the agent's tool finds it. With more, the agent says which one, and you see it in the question.

Some things never go this way: several settings at once, and a value of more than one word. The settings that hold this
lock do not either, such as `guard.settings.agent-change`. For all of them you type the command.

This stops a mistake of an agent, and no fraud: the record lies where the agent works.

When Claude Code itself stops the agent (auto mode), SE cannot change that. `se help auto mode` says what you can do.

### Ask what is set
```session
/se:cfg get rule.chk-001.level
# expect: "rule.chk-001.level = warning (chat, set by you, with the time)"
/se:cfg get *
# expect: the whole configuration, each value with its source (chat, project or SE) and who set it
```
There is no list command: `get *` lists everything.

### Change any setting, also to override a guard, or every guard at once
```session
/se:cfg set guard.* off --batch --why "spike, thrown away tomorrow"
# expect: with SP7: every guard is off for this chat; the log has who, when, which guards and why
# expect: when the agent calls it: the guards go off but those that need your yes, and the answer names what it left
```
```shell
se cfg set guard.no-example off --project --why "the old requirements have no examples yet"
# expect: the guard is off for the project; `se.yaml` and the log have who, when and why
```
A guard needs `--why` (F51). To make one of the short list weaker is a reserved act (F64). The person must be able
to switch guards off in a live chat. If SP7 fails, that needs another way, to be found then; a project-only override
is not enough.

### Add a component for the project, or switch one off that it does not use
```shell
se/RUNME setup install cad
# expect: installs the component cad, built if it needs a build, with one progress line
se/RUNME setup list
# expect: SE and each installed component with its version; cad is in it
```
```shell
se cfg set component.release-notes off --project --why "we release no notes"
# expect: the next session does not load release-notes
```
At start, SE searches the project's Git remotes for component repositories and lists each one it finds as available.
A component is installed or removed only by `RUNME setup`, never in a session: it may need a build. An installed
component is on by default; `cfg` switches it off and on, and never installs one.
