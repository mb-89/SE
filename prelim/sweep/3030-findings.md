# 3030: findings for the next text (unfinished)

**Unfinished.** No new text of #3030 is written. The work stopped on 27 December 2026 at the word of the integrator. The issue stands as the person
sent it back, and the claim was given back. `3030.md` beside this file is the text that the person sent back.

The words of the person (27 December, 16:07 UTC, on the issue):

- OP2: "No timeout. But tool calls should be quick"
- CH1: "What does this mean?"
- CH2: "What does this mean?"

## The two seconds are SE's own

Read in the code at `8430be4f`. `main` 088b2b987 has the same numbers.

| Where | What | Seconds |
| --- | --- | --- |
| `HookWait` in `se/internal/io/localdoor/forward.go` | SE writes it as `timeout` into the hook that it installs. Claude Code ends the hook then. | 2 |
| `PartWait` in `se/internal/hub/parts.go` | How long a call on the hub waits for the sentinel | 1.5 |
| `Wait` in the same `forward.go` | Other events have other times: an edit that was made 12, a start 30, the end of a session 1 | |
| `Wait` in `se/internal/agent/bridgehead/bridgehead.go` | How long the hook's client waits for its answer | 2 |

So "no timeout" means a change in each of these places. One alone changes nothing, for the shortest one wins.

## What Claude Code does

From <https://code.claude.com/docs/en/hooks.md>, read on 27 December 2026:

- It cannot wait for ever by itself. The default for a command, HTTP or MCP tool hook is 600 seconds. The field `timeout` sets another number. The page
  names no highest value.
- After that time the call goes on unchecked: "On `PreToolUse`, a timed-out `command`, `http`, or `mcp_tool` hook doesn't block the tool call".
- A hook can say the opposite: `"onFailure": "block"`. Then a timeout, a crash and a door that nobody opens block the call. It needs Claude Code
  2.1.295 or later. This machine has 2.1.358.
- While a hook runs, `statusMessage` can show a text of one's own.
- The page does not say in so many words that a call waits for all of its hooks.

## Slow, and not there at all

- **SE is slow:** today the call passes after two seconds, with "SE did not check this tool call". This is what the word on OP2 is about.
- **SE is not there** (the hub is down): the call passes at once. That is a decision of the person already: DEC-U84, "When the daemon does not answer,
  the hook does nothing and the call passes", so that an agent can repair a broken SE. Their new word does not name it. My reading: it stays.
- **The trap:** `"onFailure": "block"` does not tell the two apart. It would block each call while the hub is down, also the ones that repair it.

## A way that fits the word (a proposal, not built)

- The hook gets a long `timeout` in place of 2. The waits inside SE go, or become as long.
- The hub answers when the sentinel hangs, and not when it is only slow. The hub can tell: it ends and restarts a part that hangs.
- "Quick" becomes a number that a test holds, for a usual line and for the longest one. `TestUnderTheBudget` in
  `se/internal/agent/bridgehead/hook_test.go` holds 25 ms (half of 50) for the way of a call, but with a stand-in for the sentinel. No test that I
  found holds the time of the rules themselves.
- The trial branch does the opposite: `652dd11f1` refuses a call of 1024 bytes or more that gets no verdict in time. By the word on OP2 that goes.

## Not done

- **Nothing was measured.** How long the check of a usual and of the longest line takes, nobody knows yet.
- I did not look for what makes a line costly.
- `provisional/all-decided` (`e7477d1b4`) does not hold `8430be4f`. The conflicts that the integrator named are not checked by me.
- CH1 and CH2 are facts for the agent, and no choice of the person: which commit goes in, and that it goes in as one piece.
