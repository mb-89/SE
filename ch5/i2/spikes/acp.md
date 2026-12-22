# Spike 1: SE drives the agent over ACP (facet 3c, R3.13)

Step 5.2. The optimal line O picks R3.13 in facet 3c: SE starts the harness and drives it over the Agent Client
Protocol (ACP). Its gain rests on three interactions. SE sets
the model proxy at launch (3e R3.17). It routes the harness's permission requests to its page (7c C4). And it opens
each step with only that step's guidance (6e R6.32). Facet runner-up: R3.14, SE drives the agent's SDK.

## Claim

SE, as an ACP client written in Go, can start Claude Code through the third-party adapter (`claude-agent-acp`,
built by Zed on the Claude Agent SDK). It can run a step with it, locally and inside a cloud box. In the cloud box,
the platform, not SE, started the harness the person talks to.

## Prediction

1. A Go ACP client opens a session in a working directory, sends a prompt and streams the updates. It gets the
   adapter's permission requests, which it answers.
2. The adapter's session loads the project's MCP servers (SE's) passed in `session/new`, and Claude Code's hooks
   from the project settings still fire.
3. In the cloud box, the adapter authenticates with what the box provides (the host-managed model endpoint),
   without a separate API key. Or it needs one, and the spike says what it costs.
4. A child session started from the platform's own delegation still works beside it. SE drives the agents it
   starts. An agent the platform starts reaches SE the other way (MCP and hooks), so both paths stay.
5. Per prompt, the overhead of the adapter over a plain Claude Code turn is under 20% of wall time.

## What refutes it

- The adapter cannot run in the cloud box at all, or cannot authenticate there without a paid API key.
- Permission requests do not reach the client, or hooks do not fire under the adapter.
- A platform-started session cannot reach SE at all once SE drives its own agents.

## Copilot (desk research only, not tested)

Copilot CLI speaks ACP itself (`copilot --acp`, public preview since 28 Jan 2026, stdio or TCP). It has sessions,
prompts, streamed updates, permission requests and cancel. Answer from its documentation. What of predictions 1, 2
and 4 would hold with Copilot CLI? What differs from the adapter path? What do Copilot in the VS Code chat and
Copilot's cloud agent leave out? Both are started by their platform, so SE cannot drive them.

## Budget

One child session, about two hours; model use only for a handful of one-line prompts. The code is thrown away.

## Result

**Run 2** on 2026-12-12, in a plain cloud session outside a project thread. Go 1.24 client (about 250 lines, plain
JSON-RPC over stdio, no SDK). The run 1 client was thrown away and written again. Adapter
`@agentclientprotocol/claude-agent-acp` 0.117.1 (Claude Agent SDK 0.3.341). Both paths ran the same Claude Code
2.1.346 (`CLAUDE_CODE_EXECUTABLE`), the default model Opus 5.5, and a project with a hook on seven events. No API key.

**Claim: survived in the cloud box, outside project threads, with two conditions.** SE must set the permission mode
itself, and each turn costs about 1 s more than a plain turn. Locally it is still untested.

Run 1 (same day, in a project thread) got no turn: the box did not pass the session's sign-in to nested runs there.
It set `CLAUDE_CODE_PROVIDER_MANAGED_BY_HOST` but not `CLAUDE_SESSION_INGRESS_TOKEN_FILE`; the run 2 box sets both.
That bug is open ([#114455](https://github.com/anthropics/claude-code/issues/114455), duplicate
[#116561](https://github.com/anthropics/claude-code/issues/116561)). Run 2 did not test project threads again.

| # | Prediction | Verdict | Evidence |
|---|---|---|---|
| 1 | Session, prompt, streamed updates, permission answers | Survived, with a condition | One turn ran Bash, ToolSearch and the stub's tool. The client got `tool_call`, `tool_call_update`, `agent_message_chunk` and `usage_update`. Bash asked with `allow_once` and `reject_once`; the MCP tool also offered `allow_always`. Allow: the file was made. Reject: no file, and the agent replied "refused". Condition: the adapter starts the session in the box's mode `auto`, which decides alone, so no request arrived. After `session/set_mode` to `default`, both requests arrived. |
| 2 | MCP servers from `session/new` load; project hooks fire | Survived | The stub got `initialize`, `tools/list` and `tools/call` (tool `mcp__se__se_ping`). The project hooks fired under the adapter: SessionStart, UserPromptSubmit, PreToolUse, PermissionRequest, PostToolUse and Stop. The PermissionRequest hook ran about 25 ms before the client got the request. |
| 3 | Authenticates with what the box provides | Survived outside project threads | `claude auth status` gives `loggedIn: true`, `oauth_token`, `firstParty`. Nested `claude -p` answers. The adapter reports "Claude subscription, OAuth token", offers no auth method, and runs turns. Turns count against the person's plan, which the adapter reports in `quota/status_update`. Open from run 1: Anthropic's terms ask Agent SDK products to use API keys. Also, the adapter's `--hide-claude-auth` mode refuses claude.ai Free, Pro, Max and Team logins. A local SE on the person's subscription is uncertain ground. |
| 4 | Platform child sessions still work beside SE-driven agents | Survived by design, not tested end to end | The two paths share nothing. Platform-started sessions reach SE over MCP and hooks. SE-driven agents are SE's own child processes. |
| 5 | Adapter overhead under 20% per prompt | Refuted for one-line prompts in the box; the adapter itself adds under 1% | Warm turns ("Reply with the single word: ok"): plain stream-json 1.1 to 1.3 s (8 turns), adapter 2.2 to 2.7 s (5 turns). The answer arrives equally fast (0.36 to 0.47 s). The CLI then sends a `post_turn_summary` before it ends the turn. That takes about 0.8 s plain, but 1.8 to 2.2 s when the SDK started the CLI. The cause is not isolated: CLI flags and the SDK's environment marker do not change it. The adapter relays the CLI's result within 10 ms. Cold start to end of turn: `claude -p` 1.2 s, adapter 3.0 to 3.6 s (4 runs each). `claude -p` ends without the summary; the adapter adds 0.6 s for `initialize` and `session/new`. |

**What the overhead means for SE.** The extra second is fixed per turn and does not grow with the turn. A step
turn of 30 s would pay about 3%. The summary has the fields of the platform's session list (`status_category:
review_ready`), so it is likely a cloud-box feature. A local run would show whether it exists there. The adapter also
asks the CLI for a session title on the first prompt, a small extra model call.

**What SE must do when it drives.** Call `session/set_mode` after `session/new`. Otherwise the agent inherits the
mode of the box or of the user's settings, and permission requests can bypass SE's page.

**Fit with the cloud workflow.** In a cloud box the platform starts the person's session and its child sessions, and
those reach SE over MCP and hooks. That path stays. Outside project threads, SE can already start and drive its own
agents inside the same box on the session's sign-in (run 2). In project threads this waits for the sign-in bug.
SE must keep both paths: drive where it starts the agent, be reached where the platform starts it.

**Side finding.** The adapter announces `mcpCapabilities.acp`. The client can serve MCP tools over the ACP connection
itself. So a driving SE would not need a separate MCP server process for the agents it starts.

**Copilot (from its documentation, not tested).** Copilot CLI speaks ACP natively (`copilot --acp --stdio` or
`--port`, NDJSON, still public preview), so no adapter is needed. Prediction 1 holds per the docs (sessions with a
working directory, prompts, streamed updates, permission requests, cancel). Prediction 2: `session/new` takes MCP
servers. Copilot CLI has its own hooks (`.github/hooks/*.json`, `preToolUse` can allow, deny or change a call). But
the docs do not say whether they fire under `--acp`. Prediction 3 differs in Copilot's favour. It authenticates with
the person's GitHub login and Copilot seat (or bring-your-own-key provider variables), so no extra key or billing.
Other differences: tool allow and deny lists and effort are fixed when the server starts, not per session. Also,
interactive slash commands do not run over ACP. Copilot in the VS Code chat and Copilot's cloud agent are started by
their platform, so SE cannot drive them. They reach SE only over MCP (prediction 4's second path). Where cloud agents
are disabled, a local Copilot CLI driven over ACP is the only path SE can drive.

**Adoption.** Likely to last as the editor-to-agent standard, not certain. For: the ACP registry (Zed and JetBrains,
since January 2026) lists about 40 agents. Among them are Claude (adapter), Codex (adapter), Gemini CLI and Copilot
CLI (native). Clients include Zed, JetBrains IDEs, Visual Studio, Neovim, Emacs, Android Studio (preview) and many
terminal tools. The Claude adapter moved to the protocol's own organisation and ships often. Against: Anthropic and
OpenAI do not speak it natively, and VS Code supports it only through community extensions. It also has no neutral
foundation behind it (MCP has one). For SE the risk is small: the client side is about 200 lines.

Sources: [Copilot CLI ACP server](https://docs.github.com/en/copilot/reference/copilot-cli-reference/acp-server),
[ACP in Copilot CLI, public preview](https://github.blog/changelog/2026-01-28-acp-support-in-copilot-cli-is-now-in-public-preview/),
[Copilot CLI hooks](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference),
[ACP clients](https://agentclientprotocol.com/overview/clients),
[ACP registry launch](https://groundy.com/articles/acp-registry-is-live-zed-and-jetbrains-just-did-for-ai-agents-what-lsp-did/),
[Claude Code legal and compliance](https://code.claude.com/docs/en/legal-and-compliance).

## Back to 5.1

- **Marks:** the facet 3c marks stay. Predictions 1 to 4 survived. Prediction 5 failed only for one-line prompts:
  the extra second per turn comes from the end-of-turn summary, not the adapter. It is small against a real step.
- **Vetoes:** none. No requirement is broken.
- **Decisions it shaped:** DEC-3c keeps both paths. SE drives the agents it starts. Platform sessions reach SE over
  MCP and hooks. And SE sets the permission mode itself.
