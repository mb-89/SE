---
name: sessions-session-messages
description: 'sessions: Session messages.'
---

## Session messages

Every message steers, never queues: upward and downward alike, worker delivery or completion to
its integrator, integrator reports to SE, and orders sent to a running agent. A queued message
waits unseen behind the recipient's running turn (the person, 24 Nov: "Why don't you just always
send steer commands and never queues?").

Under Copilot, `send_message` takes `delivery: "steer"`; only where the host refuses steering
(`cannotSteer`) is the identical message resent with `queue`, and the sender says so in its turn.
Under Claude Code, `send_message` takes `priority: "next"`, which joins the recipient's running
turn without stopping it.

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
