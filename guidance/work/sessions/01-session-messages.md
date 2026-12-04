---
name: sessions-session-messages
description: 'sessions: Session messages.'
---

## Session messages

Every session started by another session reports to its starter unasked when its run ends: what
was done, where it is, and what the person must decide. Going idle is not a report. The starter's
prompt names its own chat link and says "report back here when done", in every repository SE starts
a session in, including projects whose own skills do not know SE.

Wrong: a review finishes, goes idle and waits until the owner asks about it. Right: it finishes,
messages its starter, then ends.

The receiving chat's status picks how a message is delivered, upward and downward alike: worker
delivery or completion to its integrator, integrator reports to SE, and orders sent to an agent.
Look at the receiver's status first (`get_session` or `list_sessions`), then:

- **Idle:** queue it (`delivery: "queue"` under Copilot): the host rejects a steer to an idle
  chat with `cannotSteer`.
- **Running:** steer it (`delivery: "steer"`): a queued message waits unseen behind the running
  turn, once over ten minutes.
- **Refused:** a steer answered `cannotSteer` (the turn ended meanwhile) is resent, identical,
  with `queue`, and the sender says so in its turn.

Under Claude Code, `send_message` takes `priority: "next"` for a running chat, which joins its
turn without stopping it, and no priority for an idle one. No role names a fixed mode: each cites
this rule.

After sending, verify once with `get_session_context` that the message is not pending.
Pending means delivery is unconfirmed: report that blocker, rather than claiming receipt or
polling repeatedly. A fallback resend remains the same logical notice, not an extra delivery.

Every message between sessions is an interface template filled, written with `work_tickets.py
message write <template>` and read with `message read <template>`
([docs/templates.md "Map"](../../../docs/templates.md#map)), so it is short, the same shape each
time and read by its fields:

- It is a report by default: what was done, where it is (an issue or pull request link) and what
  the sender needs; the full report lives on the issue or the pull request.
- It never asks another agent for a decision that belongs to the person: it names the decision as
  the person's, and SE brings it to them.
- A message that relays the person's instruction quotes them word for word with the date, and
  says the person asked for it.
- A message that changes process or review rules says how the person still reviews the change:
  the field report that names it, the retro that collects it.

The host's safety check between sessions refuses a message that asks another agent to decide what
belongs to the person, or that changes how work reaches the person, unless the person's own words
authorize it in the message, and lets reports through (the evidence of 27 to 29 Nov).
