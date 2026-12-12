# Spike 1: SE drives the agent over ACP (facet 3c, R3.13)

Step 5.2. The optimal line O picks R3.13 in facet 3c: SE starts the harness and drives it over the Agent Client
Protocol (ACP). Its gain rests on three interactions (the whole-line scorer, `../scoring/marks-lines.json`): SE sets
the model proxy at launch (3e R3.17), routes the harness's permission requests to its page (7c C4), and opens each
step with only that step's guidance (6e R6.32). Facet runner-up: R3.14, SE drives the agent's SDK.

## Claim

SE, as an ACP client written in Go, can start Claude Code through the third-party adapter (`claude-agent-acp`,
built by Zed on the Claude Agent SDK) and run a step with it, locally and inside a cloud box, where the harness
the person talks to was started by the platform, not by SE.

## Prediction

1. A Go ACP client opens a session in a working directory, sends a prompt, streams the updates and gets the
   adapter's permission requests, which it answers.
2. The adapter's session loads the project's MCP servers (SE's) passed in `session/new`, and Claude Code's hooks
   from the project settings still fire.
3. In the cloud box, the adapter authenticates with what the box provides (the host-managed model endpoint),
   without a separate API key; or it needs one, and the spike says what it costs.
4. A child session started from the platform's own delegation still works beside it: SE drives the agents it
   starts; an agent the platform starts reaches SE the other way (MCP and hooks), so both paths stay.
5. Per prompt, the overhead of the adapter over a plain Claude Code turn is under 20% of wall time.

## What refutes it

- The adapter cannot run in the cloud box at all, or cannot authenticate there without a paid API key.
- Permission requests do not reach the client, or hooks do not fire under the adapter.
- A platform-started session cannot reach SE at all once SE drives its own agents.

## Copilot (desk research only, not tested)

Copilot CLI speaks ACP itself (`copilot --acp`, public preview since 28 Jan 2026, stdio or TCP; sessions, prompts,
streamed updates, permission requests, cancel). Answer from its documentation: what of predictions 1, 2 and 4 would
hold with Copilot CLI, what differs from the adapter path, and what Copilot in the VS Code chat and Copilot's cloud
agent leave out (both are started by their platform, so SE cannot drive them).

## Budget

One child session, about two hours; model use only for a handful of one-line prompts. The code is thrown away.

## Result

(written by the spike: survived, refuted, or no answer within the budget, with the evidence)
