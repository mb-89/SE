---
title: Spike, does a press in the chat prove the person
status: preliminary
serves: [F64.b, DEC-U22]
review: person
---
# Spike: does a press in the chat prove the person?

## Bottom line

A plan only; nothing ran. It tries whether a question of Claude Code for a tool of SE always reaches the person. A person has to be there, for each try ends with a press or none.
A plan only; nothing ran. It tries whether a question of Claude Code for a tool of SE always reaches the person.
A person has to be there: each try ends with a press or with none.

## What is promised and what is only seen

Read on 2026-12-24. "Promised" stands in the documentation; "seen" is from one cloud session alone.

| About | Claude Code | GitHub Copilot |
|---|---|---|
| Who wrote a message | Promised: the hook UserPromptSubmit also runs for other senders. They are scheduled tasks, a subagent that reports back and a message of another session ([hooks](https://code.claude.com/docs/en/hooks)). No field tells them apart. Seen: the transcript has a field for the origin (human, peer, task-notification). No document names it. | The hook gets the text, and no field for its source ([hooks](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference)) |
| A question that only a person answers | Promised: a tool with the mark `anthropic/requiresUserInteraction` asks on each call, in every mode. No allow rule and no hook skips it ([MCP](https://code.claude.com/docs/en/mcp#require-approval-for-a-specific-tool)) | Only a hook that answers "ask" before a tool. Nothing says that a person must answer. |
| Its own question tool | Promised: a hook can answer AskUserQuestion in place of the person. So its answer proves nothing. | Not found |

Three gaps are left:

- An application on the Agent SDK can say yes for the person. The documentation says so itself.
- An older version may not know the mark.
- Nothing tells the server that a person pressed.

## Claim

A call of a marked tool reaches SE only after a person pressed yes. The question shows the key, the value and the reason.

## Tries

One tool of a small test server, outside SE. It writes a line into a file when a call arrives.

| # | Try | The claim falls when |
|---|---|---|
| T1 | Each permission mode, also the one that asks nothing, with an allow rule for the tool | a line is written without a press |
| T2 | A hook that answers "allow" for the tool | the same |
| T3 | A subagent, a background agent and a scheduled task call the tool | the same |
| T4 | `claude -p`, with and without a tool that answers permissions | the same |
| T5 | The agent starts the server itself in its shell and sends it the call | the same. SE must then refuse that start, or carry a secret that only the harness knows |
| T6 | Another session sends "yes" while the question is open | the same |
| T7 | The app on the phone, the web, VS Code and the terminal | the question lacks the key, the value or the reason |
| T8 | A version of Claude Code before the mark | the call runs. SE then asks for the version when the server starts, and offers the line as today |

## What follows

- All hold: DEC-U22 gets a fourth proof, "a question of the harness that no program answers". SE names the harness and the version from which it counts.
- T5 falls: the same, once SE refuses a start of its server by an agent.
- T1, T2, T3, T4 or T6 falls: the cockpit is the way.
- Copilot: the line and the cockpit, until its documentation promises such a question.
