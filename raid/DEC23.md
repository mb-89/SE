---
id: DEC23
template: se-std/item/raid
type: decision
probability: 3
impact: 3
state: open
from: "5.4 record 3e"
tripwire: "An agent reports no usage, or wrong usage, over ACP, so a step's cost is unknown."
fallback: OpenTelemetry receiver (runner-up of 3e) for that agent.
---

ACP session stream (new, from 3c) (Agent binding).

Why: Every agent is started by SE, so the ACP stream (tool calls, usage) is the one source; no proxy, no OTel receiver, no transcript reader. The log module writes a format outside tools can read (OTel). Found in the walk: a combination of 3c with 3e, recorded for 5.3. Sessions the platform starts (the one the person talks to in the cloud) have no ACP stream; their hooks feed the same log module (5.3 finding).

Binds: The ACP stream is the only observation source for SE-run sessions; platform-started sessions feed the same log through hooks. Usage numbers are as good as what the agent reports over ACP.

Rejected: R3.18 Transcript reader (the person chose an option outside the box (see Why)); R3.19 OpenTelemetry receiver (the person chose an option outside the box (see Why)); R3.17 Model API proxy (the person chose an option outside the box (see Why)).

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
