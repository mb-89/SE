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

Run on 2026-12-12 in a cloud box: Go 1.24 client (about 200 lines, plain JSON-RPC over stdio, no SDK),
adapter `@agentclientprotocol/claude-agent-acp` 0.117.1 (Claude Agent SDK 0.3.341), Claude Code 2.1.346.

**Claim: refuted for the cloud box, open for a local machine.** The box gives model access only to the harness the
platform started. A process SE starts gets no credential: the adapter reports "Not logged in", offers no auth
method, and every prompt ends in `Authentication required`. Plain `claude -p` in the same box fails the same way.
Driving an agent from SE in the cloud therefore needs an API key (Anthropic Console or a cloud provider, billed per
token, separate from any subscription). No key was used.

| # | Prediction | Verdict | Evidence |
|---|---|---|---|
| 1 | Session, prompt, streamed updates, permission answers | Survived in part | `initialize` (0.5 s), `session/new` (0.2 s), `session/prompt` and `session/update` notifications work from Go. No turn ran, so no permission request arrived; the answer path is written but untested. |
| 2 | MCP servers from `session/new` load; project hooks fire | MCP survived, hooks no answer | The adapter started SE's stub MCP server and called `initialize` and `tools/list` during `session/new`. The adapter loads user, project and local settings (`settingSources` in its source), but no hook fired, because nothing runs before authentication (also true for plain `claude -p`). |
| 3 | Authenticates with what the box provides | Refuted | See above. The adapter also has a `--hide-claude-auth` mode that refuses claude.ai Free, Pro, Max and Team logins, and Anthropic's terms ask products built on the Agent SDK to use API keys, not subscription logins. A local SE driving the person's own subscription is therefore on uncertain ground; an API key or an Enterprise plan is the safe path. |
| 4 | Platform child sessions still work beside SE-driven agents | Survived by design, not tested end to end | The two paths share nothing: platform-started sessions reach SE over MCP and hooks as today, SE-driven agents are SE's own child processes. In the cloud box only the first path has model access. |
| 5 | Adapter overhead under 20% per prompt | No answer | Without a turn only start-up can be timed: process start to the auth refusal took 0.87 s plain and 1.34 s through the adapter (3 runs each), so about 0.5 s once per agent process, not per prompt. |

**Fit with the cloud workflow.** In a cloud box the platform starts every agent (the person's session and its child
sessions), and those reach SE the other way, over MCP and hooks. That stays the cloud path; nothing in it changes.
SE driving the agent over ACP is the path for a machine where SE can start the harness with a credential: a local
machine, or a cloud box given an API key as an environment secret. SE must keep both: drive where it can start the
agent, be reached where the platform starts it.

**Side finding.** The adapter announces `mcpCapabilities.acp`: the client can serve MCP tools over the ACP connection
itself, so a driving SE would not need a separate MCP server process for the agents it starts.

**Copilot (from its documentation, not tested).** Copilot CLI speaks ACP natively (`copilot --acp --stdio` or
`--port`, NDJSON, still public preview), so no adapter is needed. Prediction 1 holds per the docs (sessions with a
working directory, prompts, streamed updates, permission requests, cancel). Prediction 2: `session/new` takes MCP
servers; Copilot CLI has its own hooks (`.github/hooks/*.json`, `preToolUse` can allow, deny or change a call), but
the docs do not say whether they fire under `--acp`. Prediction 3 differs in Copilot's favour: it authenticates with
the person's GitHub login and Copilot seat (or bring-your-own-key provider variables), so no extra key or billing.
Other differences: tool allow and deny lists and effort are fixed when the server starts, not per session, and
interactive slash commands do not run over ACP. Copilot in the VS Code chat and Copilot's cloud agent are started by
their platform, so SE cannot drive them; they reach SE only over MCP (prediction 4's second path). Where cloud agents
are disabled, a local Copilot CLI driven over ACP is the only path SE can drive.

**Adoption.** Likely to last as the editor-to-agent standard, not certain. For: the ACP registry (Zed and JetBrains,
since January 2026) lists about 40 agents, among them Claude (adapter), Codex (adapter), Gemini CLI and Copilot CLI
(native); clients include Zed, JetBrains IDEs, Visual Studio, Neovim, Emacs, Android Studio (preview) and many
terminal tools; the Claude adapter moved to the protocol's own organisation and ships often. Against: Anthropic and
OpenAI do not speak it natively, VS Code supports it only through community extensions, and it has no neutral
foundation behind it (MCP has one). For SE the risk is small: the client side is about 200 lines.

Sources: [Copilot CLI ACP server](https://docs.github.com/en/copilot/reference/copilot-cli-reference/acp-server),
[ACP in Copilot CLI, public preview](https://github.blog/changelog/2026-01-28-acp-support-in-copilot-cli-is-now-in-public-preview/),
[Copilot CLI hooks](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference),
[ACP clients](https://agentclientprotocol.com/overview/clients),
[ACP registry launch](https://groundy.com/articles/acp-registry-is-live-zed-and-jetbrains-just-did-for-ai-agents-what-lsp-did/),
[Claude Code legal and compliance](https://code.claude.com/docs/en/legal-and-compliance).
