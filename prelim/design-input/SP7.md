---
id: SP7
title: Typed commands caught before the model
status: preliminary
element: Agent binding
serves: [DEC22, F11.d, F64, Q20]
in: []
review: SE agent
---
# SP7 Typed commands caught before the model

DEC22 keeps reserved acts out of the chat, because a chat message never proves that the person typed it. Its
fallback is a typed command caught before the model. If that catch proves the person typed the command, a project
setting can be made in the session too. A purely mechanical command caught this way also saves a model turn.

## Claim

A `UserPromptExpansion` hook in SE's plugin sees `/se:cfg set … --project` when the person types it. The hook runs it and
blocks the prompt with the result as the reason shown to the person. The model spends no turn on it. The hook does
not fire when the agent calls the same skill, so the agent cannot make the act.

## Prediction

1. Typed: the hook gets `command_name` `se:cfg` and the arguments; blocking with a `reason` shows the result to the
   person, and no model turn runs.
2. Agent: the agent's own `Skill` call goes through `PreToolUse`, not `UserPromptExpansion`; SE refuses the reserved
   act there.
3. Other senders: the spike records whether the hook fires, and as typed, for three senders. They are a message from another
   session, a scheduled task and a background subagent's report (each fires `UserPromptSubmit`). A sender that looks
   typed is a hole: then the reserved act stays out of the chat.
4. The agent learns of a chat setting the hook made, through context the hook adds or at its next tool call.
5. Surfaces: the terminal, the desktop app, VS Code, and a cloud session in the app.

## What refutes it

- Another session's message or a scheduled task can pass as typed. Then DEC22 stands, and a project setting stays in
  the shell and on the SE page. Switching guards off in a live chat must still be possible. The person and the
  integrator then choose another way. A project-only override is not enough.
- Blocking always costs a model turn: then the shortcut saves nothing, and only the proof remains.

## Budget

One child session, about one hour. Notes and the sample hook to `ch5/i2/spikes/typed-commands/`.

## Builds on

- Nothing in the earlier code; new work.

## Sources

- Claude Code hooks reference: https://code.claude.com/docs/en/hooks (UserPromptSubmit, UserPromptExpansion,
  "What a blocked prompt leaves behind").
- DEC22 and its rejected option C1 "Typed command caught before the model".
