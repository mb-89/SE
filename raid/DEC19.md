---
id: DEC19
template: se-std/item/raid
type: decision
probability: 2
impact: 5
state: open
from: 5.4 record 3c
tripwire: An agent we need drops ACP, the adapter breaks on an update, or the terms forbid driving a subscription (R19)
fallback: 'The person starts the agent, and the agent calls SE through its MCP tools and hooks (the path of DEC-3e). Where SE must start the agent, SE does so through the agent''s headless command line by the start port. Neither drives a subscription through the SDK (R19).'
---

R3.13 SE drives the agent (ACP) (Agent binding).
Why: Accepted after spike 1; SE sets the session mode; R19 terms risk.
Binds: SE starts every agent session it runs and speaks ACP to it; a harness without ACP needs an adapter. The person's own chat sessions stay outside and report through hooks. It is also the largest enabler: SE sees and steers every session it runs.
Rejected: Agent calls SE (MCP, hooks) (scored 0 against 10 for the choice). Also rejected: R3.14 SE drives the SDK (Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.). Also rejected: R3.15 SE launches the harness (Version moves -1: SE must track each harness's command-line arguments across harness versions.).
Back-check: Zed and the ACP adapters drive Claude Code and Copilot CLI this way. They learned that the session mode must be set and permissions answered, which spike 1 confirmed.
Watch: Cost and timing with ACP are measured in each of the first iterations (benchmark replay, 10g) and compared with the agent run alone. The spike measured the adapter at under 1% and about 1 s per turn from the cloud's post-turn summary.
