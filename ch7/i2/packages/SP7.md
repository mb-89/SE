---
id: SP7
title: Typed commands spike
kind: spike
element: Agent binding
serves: [F11.d, Q20]
in: []
where: ch5/i2/spikes/typed-commands/
---
# SP7 Typed commands caught before the model

Card: `ch6/i2/packages.yaml` SP7. Design input: [the first draft](https://github.com/mb-89/SE/blob/543b5fc2/prelim/design-input/SP7.md). Output: the spike note
[`ch5/i2/spikes/typed-commands/note.md`](../../../ch5/i2/spikes/typed-commands/note.md).

## What the package does

It tests the claim of A13: a `UserPromptExpansion` hook in SE's plugin catches `/se:cfg` when the person types it.
The hook runs the command and blocks the prompt, so no model turn runs. DEC-U22 is settled: a typed command
caught before the model is a proof of a person. So the spike finds out how SE catches it on each surface it can
test here, and which senders can pass as typed.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| 1 | A probe plugin `se` with one skill `cfg` and shell hooks, loaded with `--plugin-dir`. | It is the shape SE ships (the command name is `se:cfg`). | A project skill only: its command name has no `se:` prefix. It is used for the ACP case only, where no plugin flag exists. |
| 2 | "No model turn" means `num_turns` 0 and 0 tokens in the result. | The CLI and the ACP adapter both report it. | Timing: no clock is needed. |
| 3 | Test the senders the harness can start here: a background task, a local scheduled task, a peer message and a server scheduled task. | These are the senders of design input prediction 3. | A subagent's report: it arrives as a task notification, the same path as the background task. |
| 4 | Test a guard against the hole found (a `PreToolUse` hook that refuses a `/se:` line in a tool that sends a prompt). | Forgiveness, not permission: the fix is small and the spike is the place to test it. | Leave the hole for AB6. |
| 5 | Drive the terminal UI through a pseudo-terminal, with a copy of the config folder. | It types the line as a person would. The copy avoids changing this session's own config. | Leave the terminal to the person. |

## Tests

A spike writes no contract tests. Each case is a run of `run.sh` (or the command in the note), with its hook log
in `results/`. The suite of `se/` stays green and unchanged.

## Red

No red step: the spike has no tests of its own (brief: spikes are different).

## Design output

See the note. In short: the catch works on every surface tested here, with no model turn. The hook cannot tell a
typed line from a line that a local scheduled task or a nested `claude -p` sends. A `PreToolUse` guard closes the
scheduled-task route. The shell route stays open and needs the Bash guard of AB4.

## Open

- Question for the person: the hook input carries no sender. Is the proof "the line came in on the session's input
  channel" strong enough, when an agent with a shell can start `claude -p "/se:cfg ..."` itself? The note, finding 2,
  gives the options. No record answers it.
- These need the person's machine or the person's hands. They are the desktop app, VS Code, and a line the
  person types in the Claude app for a cloud session. The note, "Needs the person", lists the steps.
