---
title: An order in the chat becomes one press
status: preliminary
serves: [F11.d, F64.a, F64.b, DEC-U22]
review: person
---
# An order in the chat becomes one press

## Bottom line

You say "switch that off" in the chat. The agent prepares the change with its reason, and you press yes once.
That press is right in the chat, or in the cockpit where the chat cannot ask. No line to paste, and no agent presses for you. You decide whether this is built.
The press in the chat rests on a mark that Claude Code documents for this purpose. It needs a check first: [one-press-spike.md](one-press-spike.md).

## Example

You: "I keep hearing about files that serve no requirement. Switch it off in this project."
The chat then asks you, with everything filled in:

| What changes | From | To | Why |
|---|---|---|---|
| Warning on files that serve no requirement (`rule.chk-028.level`), this project | warning | off | "I don't want to hear that in this project" |

## Decisions

| # | Proposal | Because | Rejected |
|---|---|---|---|
| D1 | The agent hands in the change; SE reads the yes itself from the issue, and takes the key, the value and the reason from there | The retro works so today: the agent gives a number and no answer | The agent reports your yes |
| D2 | The yes holds for exactly this text. A text that changed after the yes needs a new one | The bless of a release and of a design works so today | A yes for "settings" in general |
| D3 | One issue takes several settings, each with its own yes | The played days needed two settings, one after the other | One issue for each setting |
| D4 | The line in the chat stays | It works with no network and no se-flow | No line any more |

## Where you press

| Place | How | Why it is safe | Where it does not work |
|---|---|---|---|
| In the chat (first choice) | The agent calls the tool of SE for the change. Claude Code shows its question on each call. | The tool carries a mark. With it, no permission mode, no saved rule and no hook can say yes for you. | Another agent program, or an old Claude Code that ignores the mark |
| In the cockpit | The agent files the change as an issue, and you press yes on its row | SE reads the answer from the issue itself, as the retro does | A project without se-flow |
| A line in the chat, as today | You type it | SE hears it before the agent | Another agent program |

The decisions D1 to D3 are about the cockpit. In the chat the question holds exactly one change, and your press is its yes.

## What the cockpit needs

- **In SE:** a form for the change (key, old value, new value, reason). A way for `se cfg set` to take an issue number in place of your typed line.
  It checks that the owner answered, that the text did not change, and that the value is allowed. Then it writes `se.yaml` with the number as its source.
- **In se-flow:** a kind of card for it, whose yes is a press on a row, and which starts no worker. The page shows the row in your words, with the key behind it.
- **Not solved by it:** the changed `se.yaml` still has to reach the main branch. In the played days this cost a second issue. The same yes should cover it.

## How it keeps the proof of the person

The proof today is a page button, a prompt in the shell or a typed command (DEC-U22). The press in the cockpit is the page button. The press in the chat
is a new one, close to the prompt in the shell. For the cockpit: an agent can write the issue, but the answer
counts only when the owner's account gave it on the page. What the tool or an agent writes there carries a mark, and SE skips it.
One limit, as with each bless today: an agent that holds the owner's own GitHub sign-in could write without the mark.

## What a yes in the chat could count for

Today it counts for nothing, and in three of four played days the owner complained. There are three steps:

| Step | A typed yes counts for | What speaks for it | What speaks against it |
|---|---|---|---|
| A | Nothing, as today | No agent and no message of another session can pass for you | You say everything twice |
| B | What you can take back: a setting of the project, sending a design back, a change to a design that waits | You see it at once and undo it with one line | SE must know that you typed it |
| C | Everything, also a bless and a release | One place for all | A wrong reading releases something |

Proposal: A stays, for the press in the chat makes a typed yes needless. B would have to tell your words from a message of another session or of a timer.
The documentation of Claude Code says that its hook runs for those too, and it names no field that tells them apart.

## Open points

1. **Does the question in the chat hold?** Everything about the first choice rests on it. Proposal: the spike, before anything is built.
2. **It changes DEC-U22:** the press in the chat becomes a fourth proof. That needs your word.
3. **A project without se-flow** has no cockpit. The press in the chat works there too.

## Tests that would show it

- An agent names an issue with no answer, or with an answer of an agent: nothing changes.
- The text changed after the yes: nothing changes.
- The owner's press changes exactly the rows that got a yes, and the source of the value names the issue.
- An agent that calls the tool, also in the mode that asks nothing, changes nothing without your press.
- The played day: no pasted line, and the setting is reached in one turn.
