---
title: An order in the chat becomes one press
status: preliminary
serves: [F11.d, F64.a, F64.b, DEC-U22]
review: person
---
# An order in the chat becomes one press

## Bottom line

You say "switch that off" in the chat. The agent prepares the change with its reason, and you press yes once in the cockpit.
No line to paste, and no agent can press for you. You decide whether this is built, and whether a typed yes counts too.

## Example

You: "I keep hearing about files that serve no requirement. Switch it off in this project."
Agent: "It is prepared: one press on yes in the cockpit, and it is off for the whole project."

The cockpit shows, already filled in:

| What changes | From | To | Why |
|---|---|---|---|
| Warning on files that serve no requirement (`rule.chk-028.level`), this project | warning | off | "I don't want to hear that in this project" |

## Decisions

| # | Proposal | Because | Rejected |
|---|---|---|---|
| D1 | The agent hands in the change; SE reads the yes itself from the issue, and takes the key, the value and the reason from there | The retro works so today: the agent gives a number and no answer | The agent reports your yes |
| D2 | The yes holds for exactly this text. A text that changed after the yes needs a new one | The bless of a release and of a design works so today | A yes for "settings" in general |
| D3 | One issue takes several settings, each with its own yes | The played days needed two settings, one after the other | One issue for each setting |
| D4 | The line in the chat stays | It works with no network and no se-flow | Only the cockpit |

## What it needs

- **In SE:** a form for the change (key, old value, new value, reason). A way for `se cfg set` to take an issue number in place of your typed line.
  It checks that the owner answered, that the text did not change, and that the value is allowed. Then it writes `se.yaml` with the number as its source.
- **In se-flow:** a kind of card for it, whose yes is a press on a row, and which starts no worker. The page shows the row in your words, with the key behind it.
- **Not solved by it:** the changed `se.yaml` still has to reach the main branch. In the played days this cost a second issue. The same yes should cover it.

## How it keeps the proof of the person

The proof today is a page button, a prompt in the shell or a typed command (DEC-U22). This is the page button. An agent can write the issue, but the answer
counts only when the owner's account gave it on the page. What the tool or an agent writes there carries a mark, and SE skips it.
One limit, as with each bless today: an agent that holds the owner's own GitHub sign-in could write without the mark.

## What a yes in the chat could count for

Today it counts for nothing, and in three of four played days the owner complained. There are three steps:

| Step | A typed yes counts for | What speaks for it | What speaks against it |
|---|---|---|---|
| A | Nothing, as today | No agent and no message of another session can pass for you | You say everything twice |
| B | What you can take back: a setting of the project, sending a design back, a change to a design that waits | You see it at once and undo it with one line | SE must know that you typed it |
| C | Everything, also a bless and a release | One place for all | A wrong reading releases something |

Proposal: B, but only after a check. SE hears each message before the agent does. The agent would first show the prepared change, and only your next message, a plain yes, would count.
SE must then tell your words from a message of another session or a timer. In the session of the played days the harness marks each message with where it came from.
That mark is not checked in other places, and no document of the harness that we read promises it.

## Open points

1. **Does the mark of a message hold?** Without it, step B lets another session say yes for you. Proposal: a spike before anything of B is built.
2. **Does it change DEC-U22?** The press does not. Step B adds a fourth proof, so it needs your word.
3. **A project without se-flow** has no cockpit. There the line in the chat stays the only way, until B.

## Tests that would show it

- An agent that names an issue with no answer, with an answer of an agent, or with a text that changed after the yes, changes nothing.
- The owner's press changes exactly the rows that got a yes, and the source of the value names the issue.
- The played day: no pasted line, and the setting is reached in one turn.
