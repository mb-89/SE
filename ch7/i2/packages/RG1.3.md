---
id: RG1.3
title: MCP tools
group: RG1
serves: [IF1.a]
in: [RG1.1]
where: [se/internal/mcp/]
---
# RG1.3 MCP tools

## What the package does

It generates the agent's MCP tools from the registry of RG1.1. Each tool that declares the place `tool` is the MCP
tool `Tool.AgentName()` (`se_cfg_set`). Its description is its purpose, its help and what it does for the agent. Its
input schema is generated from the tool's inputs (RG1 D2). `se mcp` is the server, not a tool (RG1.1 finding).

A call sends the tool's request on the hub as the instance `agent`, with `actor: agent` and the agent's session. The
answer goes back as the tool's text. While no element of the build answers the request, the call is a tool error
with RG1.2's refusal "not built yet". The server tolerates methods it does not know, such as `server/discover` (SP12).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | The server lists `Registry.In("tool")` of `registry.Default()`, by `AgentName`, and maps a call back with `Registry.Agent`. | RG1.1 finding; RG1.2 L1 reads the same registry. | Read `registry/manifests` from the hub: no writer publishes it yet. |
| M2 | One input schema property per input. Its name is the request's args key (`no_ask`); its type is `string`, `integer`, `number`, `boolean`, an array of strings (`list`) or open (`any`). `values` gives `enum`, `default` gives `default`, `required` gives `required`. No other property is allowed. | The agent then sends the request's args as they are, with no parser. One source for both doors (RG1 D2). | The old schema `{args: [string]}` (a command line in a list): the agent must guess the flags. The flag names with `-`: a second name for the same key. |
| M3 | The server checks the arguments against the inputs: an unknown name, a wrong type, a value not in `values` and a missing required input are a tool error with cause, expectation and remedy (Q5). A default fills an input not given, as in RG1.2 L4. | The harness does not always check the schema. The responder gets the same args from both doors. | Trust the harness to check. |
| M4 | A call sends `msg.Request{kind, args, actor: agent, session}` as the instance `agent`. The session comes from the harness's caller (`SE_CHAT`, C39); empty when the harness names none. No proof. | `wiring.yaml`: the instance `agent` calls each request of the tool commands. A tool call is the agent's act, never a person's proof (C28 use 4, CR-7 G1). | `actor: person`: the agent could then prove a person. |
| M5 | A request no element answers in this build is a tool result with `isError` and the text `se: not implemented: <name>: <cause>; expected: ...; remedy: ...`, as RG1.2 L7 prints it. A refusal of the responder, or a verdict that does not allow, is a tool error `se: refused: ...` (L10). | One answer form for both doors (C43). MCP: a failure of a tool is a result with `isError`, not a protocol error. | A JSON-RPC error: the agent would see a broken server. |
| M6 | An unknown method with an id gets the JSON-RPC error -32601, and the server goes on. Nothing waits for `initialize`. | SP12: Claude Code sends `server/discover` before `initialize`. -32601 is the JSON-RPC answer for a method the server does not have. See Open 1. | An empty result for every unknown method: it says the method worked. |
| M7 | The JSON-RPC reading of the old `app/mcp.go` (one message per line, errors -32700, -32600, -32602, notifications get no answer, version negotiation) moves to `se/internal/mcp/` as it is. | Port, do not reinvent (brief). The old tests of it pass. | A JSON-RPC library: one more dependency for 100 lines. |
| M8 | `se mcp` in `app` builds the server and serves stdin and stdout. The old `mcpTools` and `app/mcp.go` are deleted. `old.go` stays: the hidden old commands and `replacedCall` still need it. | RG1.2 finding: replace `mcpTools`, then delete `old.go` only when nothing needs it. | Delete `old.go`: 153 old cases run the old commands. |

## Ports and message types

The instance `agent` of `wiring.yaml`: caller of `benchmark/history`, `benchmark/run`, `cfg/get`, `cfg/set`,
`help/ask`, `next/get`, `notes/add`, `pages/open`, `project/new`, `push/package`, `release/start` and `retro/run`
(asks of type `request`; answers of type `answer`, `settings` or `verdict`). Nothing new.

## Tests

In `se/internal/mcp/server_test.go`:

- M1 `TestEachToolIsReachableWithItsSchema` (card): `tools/list` gives exactly the tools of `In("tool")`, by agent
  name, each with a description and the generated schema; a call of each, with its sample arguments, reaches the
  fake hub with the tool's request and gives the answer.
- M2 `TestSchemaIsGenerated`: the schema of `cfg set` and `benchmark history` property by property.
- M3 `TestArgumentsAreChecked`: an unknown argument, a wrong type, a value out of `values` and a missing required
  input are tool errors with Q5 parts; a default fills.
- M4 `TestAgentCallsTheContractExamples` (contracts.md, the agent's callers): for each example whose ask is the
  agent's and whose request a tool sends, the server sends that ask and shows the answer.
- M5 `TestNotBuiltAndRefused`: a call whose request is not answered gives the not-built text; a responder's refusal
  and a verdict that refuses give `se: refused: ...`; each with `isError`.
- M6 `TestUnknownMethodsAreTolerated` (SP12): `server/discover` before `initialize` gets -32601; `initialize`,
  `tools/list` and a call after it work.
- M7 `TestProtocol`: the old protocol cases of `app` `TestMCP` (errors, notifications, negotiation).
- M8 `TestToolRequestsAreTheAgents`: each tool's request has the instance `agent` among its callers in the wiring.

In `se/internal/app/`: `TestMCP` serves the registered tools through `se mcp`, not the old commands.

## Red

The tests ran first against a stub: `Server.Serve` gave the error "not built", and `Schema` gave nothing.

- M1 `TestEachToolIsReachableWithItsSchema`: `Serve: not built`.
- M2 `TestSchemaIsGenerated`: `cfg set: got null`, `benchmark history: --head is no integer: map[]`, `benchmark run:
  the input no-ask is not the property no_ask: map[]`.
- M3 `TestArgumentsAreChecked`: `Serve: not built` (each case).
- M4 `TestAgentCallsTheContractExamples`: `Serve: not built` (`push/package`, `project/new`, `benchmark/run`).
- M5 `TestNotBuiltAndRefused`: `Serve: not built`.
- M6 `TestUnknownMethodsAreTolerated`: `Serve: not built`.
- M7 `TestProtocol`: `Serve: not built`.
- M8 `TestToolRequestsAreTheAgents` did not fail. It checks the manifests against the wiring, which agreed before
  this package. It stays as a guard for later manifests.

Two failures came from the test, not the code. The first answer fixture of the kit (`answer/a-log-line-appended`,
LOG1.1) has no text, so the test took the next one with a text. The kit refused the agent's ask against
`request/se-next.yaml`, which has a proof; a new fixture `request/the-agent-pushes-wp-12.yaml` records an ask with
no proof. `TestProtocol` counted 13 answers where 12 come.

Mutation checks after green: with `actor: person` in the call, M1 and M4 fail (17 failure lines with the subtests). With no `enum`
in the schema, M2 fails.

## Design output

**Built.**

- `se/internal/mcp/server.go`: `Server` (registry, answered requests, hub, session, version) with `Serve`;
  `Schema`, `Description` and `Args` (the check of M3). `Instance` is `agent`.
- `se/internal/mcp/rpc.go`: the JSON-RPC reading of the old `app/mcp.go`, unchanged.
- `se/internal/mcp/server_test.go`: M1 to M8.
- `se/internal/cli/line.go`: `NotBuiltLine`, `RefusedLine` and `Show` are exported, so that both doors give the same
  text. The shell's output is unchanged.
- `se/internal/msg/kit/fixtures/request/the-agent-pushes-wp-12.yaml`: the agent's ask, from the contract example.
- `se/internal/app/mcp.go`: now only `serveMCP`, which builds the server from `commandLine` and serves stdin and
  stdout. The old server, `mcpTools`, `agentHarness` and `toolResult` are deleted.

The 12 agent tools: `se_benchmark_history`, `se_benchmark_run`, `se_cfg_get`, `se_cfg_set`, `se_cockpit`,
`se_help`, `se_new`, `se_next`, `se_note`, `se_push`, `se_release`, `se_retro`. No element answers a request in this
build, so each call gives the not-built refusal. `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass.

**Old tests changed, and why.**

| Test | Change | Why |
|---|---|---|
| `app` `TestMCP` | rewritten | It called the old commands `raid` over MCP with `{args: [...]}`. `se mcp` now serves the agent tools; the test checks the list, a not-built call, `server/discover` and that `raid` is no tool. The protocol cases moved to `mcp` `TestProtocol`. |
| `app` `TestMCPCallIsTheAgents` | deleted | It checked that the old `config set` over MCP ran as the agent. Now every call is a request with `actor: agent` (M1, M4); the refusal of a project setting is the settings element's. |
| `app` `TestAgentNewInAForeignProject` | the MCP half removed | It ran the old `new` over MCP. `se_new` sends `project/new`, which no element answers yet. The shell half stays. |
| `cli` `sample` (RG1.2 test helper) | skips an answer with no text | It failed on the base branch: LOG1.1 added `answer/a-log-line-appended`, which shows nothing. The integrator's fix of the base branch is taken in the merge. |

**Differences from the design input.** RG1 D2 asked for the MCP input schema from a CUE schema; MF1.1 lists the
inputs in the manifest, and `Schema` reads those, as RG1.2's parser does. `old.go` is not deleted (decision M8).

**Findings for later packages.**

- Each element package that answers a request: add it to `Answered` of `app.commandLine`. The shell and the MCP
  tools then both run it.
- AB1.1: register `se mcp` as the MCP server of the plugin. The tool names are `Tool.AgentName()`; Claude Code
  shows them as `mcp__<server>__se_next`. The demonstration in a real session (verification of IF1.a) belongs there.
- AB1.1 or the hook client: the session of a call comes from `SE_CHAT` in the environment of `se mcp`. The harness
  must set it, or every call has no session.
- RG1.4: input correction for a call fits in `mcp.Args`, beside `cli.Parse`.
- RG1.5: progress over MCP needs `notifications/progress` with the caller's `progressToken`; the server ignores it now.
- `old.go` can go when the last old command goes: `replacedCall` then moves next to the guard.
- Contract tests: the tool-place examples of contracts.json are few (`push/package`, `project/new`, `benchmark/run`).
  The other agent calls are tested with sample arguments only.

## Open

1. **The answer to `server/discover`.** Provisional decision: -32601 (method not found), and the server goes on.
   SP12's stub answered with an empty result, and the session went on; nobody tried -32601 with Claude Code. -32601 is
   the JSON-RPC rule, and a client that probes a new method must take it. Question for the person: accept -32601,
   or answer `server/discover` with an empty result as SP12 did? AB1.1's real session will show it.
2. **The old commands are no MCP tools now.** Provisional decision: `se mcp` serves only the 12 agent tools. The
   agent loses the old tools over MCP (`checkpoint`, `raid`, `trace`, `state`, ...) until their elements are rebuilt;
   it can still run them in its shell. Question for the person: is this loss right for iteration 2, or must `se mcp`
   serve the old commands too until each element is rebuilt?
3. **Three old tests retired** (table above): `TestMCP` rewritten, `TestMCPCallIsTheAgents` deleted, the MCP half of
   `TestAgentNewInAForeignProject` removed. Question for the person: check that their reasons hold.
4. **The agent's request has no proof.** The ask carries `actor: agent` and the session, and no `proof`. Question
   for the person: should contracts.md say that an agent's tool call never carries a proof?
