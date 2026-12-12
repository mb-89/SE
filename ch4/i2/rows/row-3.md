# Step 4.3, iteration 2: option search for row 3, Agent binding (D2)

Row 3 is function D2 "Bind the agent" (IF1, F1.b, F10.a). It is the door to the agent harness: hooks, MCP, child
sessions. On the hub it puts `session`, `action`, `request`, `package` and takes `verdict`, `finding`, `step`,
`package`, `answer`. IF1 names seven facets: tools through MCP (a), harness events (b), guidance per step (c), child
sessions (d), transcript (e), notes (f), registration (g). F1.b: the first message says "SE agent" and where its
documentation is. F10.a: a finding reaches the agent within 1 minute, without agent turns of its own.

Web sources were checked on 2026-12-12. Old systems: SE branch `main`, Quackitect branches `v1` to `v5`.

## 1. Options

| ID | Name | What it does | Source (checked) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| R3.1 | Old SE binding (baseline) | Two plugin manifests from one tree: `.claude-plugin/plugin.json` for Claude Code and VS Code, `.github/plugin/plugin.json` for Copilot CLI. Repo hook files (`.github/hooks/se.json`) and an MCP config (`.github/mcp.json`) for Copilot. Hooks: session start, prompt, before and after a tool, stop, compaction, session end. `se agent --host claude\|copilot` starts the harness with SE loaded. The start hook prints "SE <version> started". | `SE@main`: `docs/install.md`, `.github/hooks/se.json`, `.github/plugin/hooks.json`, `components/cmd/se/agent.go` | session, action, request → verdict, finding, step, answer | shipped (own use; Copilot cloud agent untested) | prior art |
| R3.2 | Claude Code plugin | One unit holds agents, skills, hooks and MCP servers; installs and uninstalls as one. | [plugins reference](https://code.claude.com/docs/en/plugins-reference) | all D2 types | shipped | prior art |
| R3.3 | Copilot plugin plus repo files | Copilot CLI installs plugins (`copilot plugin install`). It reads repo hooks from `.github/hooks/*.json` and also reads the hooks in `.claude/settings.json`. Events include preToolUse (deny), postToolUse (adds context), sessionStart (adds context), preCompact, sessionEnd, subagentStart/Stop. A crashing preToolUse hook denies; a timed-out one allows. | [Copilot CLI hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference) | session, action → verdict, finding | shipped | prior art |
| R3.4 | One manifest, a packager writes each harness's files (APM) | `apm.yml` plus `.apm/hooks/*.json` and skills; `apm install` writes `.claude/settings.json`, `.github/hooks/*.json`, `.mcp.json` and both skill folders. Has a lockfile and content hashes. | [microsoft/apm](https://github.com/microsoft/apm), [targets matrix](https://microsoft.github.io/apm/reference/targets-matrix/); probe P3 | registration (IF1.g); all D2 types pass through the files it writes | shipped (v0.40.1); probe found gaps, see P3 | prior art, probe |
| R3.5 | One source folder, a generator writes each harness's files (rulesync, Ruler) | Rules, MCP, commands, sub-agents, skills and hooks kept in one folder; `rulesync generate --targets "*"` writes the files of 20+ tools. Ruler does rules and MCP. | [rulesync](https://github.com/dyoshikawa/rulesync), [Ruler](https://github.com/intellectronica/ruler) | registration only | shipped (hooks coverage not checked) | prior art |
| R3.6 | Agent Skills installer (`npx skills add`) | Installs skill folders into 18+ agents, project or user scope, by symlink to one copy. | [Vercel changelog](https://vercel.com/changelog/introducing-skills-the-open-agent-skills-ecosystem) | step (guidance only, IF1.c) | shipped | prior art |
| R3.7 | Extension bundle with one manifest (Gemini CLI pattern) | `gemini-extension.json` bundles MCP servers, context files, commands, skills and hooks; `${extensionPath}` for paths. Pattern for one SE bundle per harness. | [Gemini CLI extensions](https://www.geminicli.com/docs/extensions/writing-extensions) | all D2 types | shipped (for that harness) | prior art |
| R3.8 | Project-adopted plugin folder, no marketplace (Quackitect v5) | The plugin lives under `.claude/skills/<name>/.claude-plugin/`; the harness loads it for that project with no marketplace and no trust dialog. Project `settings.json` carries the start and heartbeat hooks. Config switches ship as generated commands. | Quackitect `v5`: `.claude/settings.json` (`$level0`), `.claude/commands/se-agent-control-*.md` | session, request → answer | shipped (own use; Claude only) | prior art, SCAMPER (E) |
| R3.9 | Cage: deny native tools, only SE's MCP tools (Quackitect v3) | Claude: settings deny every native tool. Copilot: `--excluded-tools` and `--additional-mcp-config` on the command line. Every action passes SE. | Quackitect `v3`: `deliverable/cage/copilot-cage.json`, `claude-settings.json` | action → verdict (all actions) | shown (dropped in v4: about 29,300 tokens per turn) | prior art, heuristics (complete mediation) |
| R3.10 | HTTP hooks to the running SE | Both harnesses can POST a hook's event JSON to a URL and read the decision from the reply. No process starts per hook; the running SE answers. | Claude Code [hooks](https://code.claude.com/docs/en/hooks) (`type: http`); Copilot [hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference) (`http`) | session, action → verdict, finding | shipped (both harnesses) | prior art, SCAMPER (C) |
| R3.11 | Hook as a thin hub client | Each hook entry is one line, `se hook <event>`. A small client reads the event, sends one request to the running SE and prints the decision. All logic stays in Go; Postel: it reads both payload shapes (Claude PascalCase, Copilot camelCase). | Probe P1; old SE `components/cmd/se/hook.go` | session, action → verdict, finding | shown (P1: 7 to 10 ms per call) | SCAMPER (S), analogy (LSP), heuristics |
| R3.12 | Findings that wake the agent | Claude Code: an `asyncRewake` hook runs in the background and wakes the agent with its output. Copilot: postToolUse `additionalContext` is added after the tool output. A finding reaches the agent without an agent turn of its own (F10.a). | Claude Code [hooks](https://code.claude.com/docs/en/hooks); Copilot [hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference) | finding → (agent context) | shipped (both; different mechanisms) | prior art |
| R3.13 | SE drives the agent over ACP | SE is the client of the Agent Client Protocol. It opens sessions (`session/new`, with SE's MCP server passed in), receives tool calls and permission requests, and answers them. A child session is one more ACP session. | Copilot CLI [ACP server](https://docs.github.com/en/copilot/reference/copilot-cli-reference/acp-server) (`--acp`, public preview); Claude Code through [Zed's adapter](https://zed.dev/blog/claude-code-via-acp) | session, action, package → verdict, step, package | shipped (Copilot preview; Claude through a third-party adapter) | prior art, TRIZ (13), SCAMPER (R) |
| R3.14 | SE drives the agent through its SDK or headless mode | Claude: `claude -p --output-format stream-json` or the Agent SDK; hooks and MCP from the project still apply. Copilot: the Copilot SDK talks JSON-RPC to the CLI; sessions can be created, resumed, listed. Used for child sessions (IF1.d) with a brief in and DONE out. | Claude Code [headless](https://code.claude.com/docs/en/headless); Copilot SDK [compatibility](https://docs.github.com/en/copilot/how-tos/copilot-sdk/troubleshooting/compatibility) | package → package, session | shipped (Copilot SDK in preview) | prior art |
| R3.15 | SE as the parent process (launcher) | `se agent` starts the harness in the folder with the right arguments, environment and config files, then gets out of the way. Quackitect passed the Copilot cage on the command line this way. | Old SE `components/cmd/se/agent.go`; Quackitect `v3` `copilot-cage.json` | session → step | shipped (own use) | TRIZ (24), SCAMPER (R) |
| R3.16 | MCP gateway in front of the tools | A proxy between the agent and MCP servers checks every `tools/call` against rules and logs it. Sees only MCP calls, not the agent's own shell. | [OpenGate](https://github.com/ymstar/opengate), [AgentGate](https://github.com/iamdainwi/AgentGate) | action → verdict (MCP calls only) | shipped (third party) | prior art |
| R3.17 | Model API proxy | The harness's model base URL points at a local proxy; the proxy sees every tool call the model asks for, in any harness, and can refuse it. | [AgentGuard llmproxy](https://pkg.go.dev/github.com/Caua-ferraz/AgentGuard/pkg/llmproxy), [Archestra LLM proxy](https://archestra.ai/docs/platform-llm-proxy) | action → verdict | described (third party; Claude by `ANTHROPIC_BASE_URL`; for Copilot with GitHub's own models not found) | prior art, analogy (service mesh sidecar) |
| R3.18 | Transcript reader | Reads the harness's session log for times, commands and tokens (IF1.e). Claude: JSONL under `~/.claude/projects/`. Copilot: `~/.copilot/session-state/<id>/events.jsonl` (format undocumented, changed at 1.0). | [toolpath-copilot](https://docs.rs/toolpath-copilot), [kaizen copilot tail](https://docs.rs/kaizen-cli/0.1.35/kaizen/collect/tail/copilot_cli/); iteration 1 K8 (ccusage) | session → log | shipped (third-party parsers) | prior art |
| R3.19 | OpenTelemetry receiver | SE listens as a local OTel collector; both harnesses export tool and token events. An observation channel beside or instead of transcripts. | Iteration 1 K8 (`ch4/options-prior-art.md`: Claude Code OTel; Copilot OTel in DEC9) | session → log | shipped (both harnesses export) | analogy (instrumentation), prior art |
| R3.20 | Questions through MCP elicitation | SE asks the person through the agent's client as a form (MCP elicitation, form mode). | [MCP spec, elicitation](https://modelcontextprotocol.io/specification/latest/client/elicitation) | request ↔ answer | shipped (spec); client support uneven, not confirmed per harness | prior art |
| R3.21 | Capability table, one core | Each harness has a small YAML table: which IF1 facets it offers and through which channel. At session start SE reads it and uses the strongest channel per facet; where a channel is missing it falls back (guard hook → Git hook; wake → piggyback on the next MCP answer; block → warning, as DEP4 says) and says so as a finding. | TRIZ separation by condition; analogy: device drivers and a hardware abstraction layer | session → finding, settings | idea | TRIZ (15, 3), analogy |
| R3.22 | Generate every harness file from SE's one registry | SE writes both plugin manifests, the hook files, the MCP config and the skills from its own registry (IF1.a already wants MCP from it), as Quackitect v5 generated its commands. No outside packager. | Quackitect `v5` generated commands; DEC2 fallback in `board-export/work.md` | registration (IF1.g) | shown (own use) | SCAMPER (A), heuristics (rule of least power) |
| R3.23 | Four hooks only | Take a harness event only where SE owns the decision: session start, guard before an action, findings after it, session end. | Quackitect `v4` `spec/rationale/a-hook-is-taken-only-when-level-0-owns-the-decision.md` | session, action → verdict, finding | shipped (own use) | SCAMPER (M), heuristics |
| R3.24 | Guard fails closed | When the guard hook gets no answer from SE in time, it refuses. Copilot already denies on a crash but allows on a timeout, so the client must answer before the harness timeout. | Copilot [hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference); Saltzer and Schroeder 1975, fail-safe defaults | action → verdict | idea | heuristics |
| R3.25 | Registration done by the install script | RUNME writes or removes the harness files (IF1.g, F17.b); D2 keeps only `se hook` and `se mcp`. | Fixed block RUNME (DEC16); old SE RUNME | none on the hub | shown (old SE) | trimming |

## 2. Pruned options

| Option | Breaks |
|---|---|
| MCP only, no hooks (findings ride on tool answers) | IF1.b (harness events) and F8.b (refuse before it runs; DEP4). Kept as a fallback inside R3.21. |
| Command line only, no MCP (the agent calls `se` through its shell) | IF1.a (tools through MCP). The token argument for it ([pubnub](https://www.pubnub.com/blog/mcp-vs-cli-context-window-cost-blocks-ai), [descope](https://www.descope.com/blog/post/mcp-vs-cli)) stays a 5.1 question about tool count. Q20 keeps the command line as a second way in. |
| Cage always on (R3.9 as the only mode) | F13.b: in a foreign project nothing may be refused. Per step it remains R3.9. |
| Claude-only channels as the required path (`mcp_tool` hooks, `asyncRewake`, the v5 adopted plugin folder) | The harness rule and Q13: nothing specific to one harness may be required. Each may sit inside a Claude entry of R3.21. |
| First message "Act as the se agent defined in …" (old SE fallback) | IF1.g and F1.b: nothing is registered, and identity depends on the person typing it. |
| Old SE hook scripts in bash and Python (`bootstrap.sh`, `se_hook.sh`, uv) | DEC13 (logic in the Go binary) and C14 (shell only in RUNME). R3.11 replaces them. |
| Trim: no transcript reading, the retro uses only the hub log | IF1.e and F22.a: the hub does not see harness tokens. |
| Trim: SE starts no child sessions, the person does | IF1.d and C1.d. |
| Copilot cloud agent as the way to run sessions | Environment b switches cloud agents off; C13 (no CI). |

## 3. Coverage

| Finder | Count | Options |
|---|---|---|
| 1 Prior art and benchmarks | 18 | R3.1 to R3.10, R3.12 to R3.14, R3.16 to R3.20 |
| 2 TRIZ | 4 | R3.13, R3.15, R3.21 (two principles) |
| 3 Analogy | 5 | R3.11 (LSP), R3.17 (service mesh sidecar), R3.19 (instrumentation), R3.21 (driver layer); fly-by-wire envelope protection merged into R3.9 |
| 4 Trimming | 5 | R3.25, plus four pruned (no hooks, no MCP, no transcripts, no child sessions) |
| 5 Heuristics | 6 | R3.9 (complete mediation), R3.11 (ports and adapters, Postel), R3.22 (rule of least power), R3.23, R3.24 (fail-safe defaults) |
| 6 SCAMPER | 7 | S R3.11, C R3.10, A R3.22, M R3.23, P (start hook output as the identity message, F1.b; merged into R3.1), E R3.8, R R3.13 and R3.15 |
| 7 Probe | 3 run | P1, P2, P3 below |

**TRIZ.** Contradiction: the deeper SE binds into the harness (hooks, transcripts, child sessions, waking the agent),
the stronger its guards and guidance, and the less portable it is (IF1 against Q13). Physical contradiction: hooks
must exist (to refuse before an action) and must not (they differ per harness). Principles: 15 Dynamics and 3 Local
quality, resolved by separation by condition (R3.21); 24 Intermediary (R3.15, R3.17); 13 The other way round, SE calls
the agent instead of the agent calling SE (R3.13).

**Probes** (run in this session, Linux cloud box):
- P1 Hook as a hub client. A Go binary with embedded NATS answered a guard request; a second process of the same
  25 MB binary connected, sent one request and printed the deny. 1.3 to 1.8 ms for the request, 7 to 10 ms for the
  whole process, five runs. Shows R3.11 fits any hook budget. Caveat: the probe used a local TCP port; the fixed hub
  block has no TCP listener, so a separate hook process needs some local socket.
- P2 Plugin check. One Claude Code plugin with an `http` hook, an `mcp_tool` hook, an `asyncRewake` command hook, an
  MCP server and a skill passes `claude plugin validate` (Claude Code 2.1.346). Shown as accepted, not run in a
  session.
- P3 APM. `apm install` (v0.40.1) with one hook document, one skill and one MCP server, targets Claude and Copilot,
  wrote `.claude/settings.json`, `.github/hooks/<pkg>-se.json`, `.mcp.json`, `.claude/skills/` and `.agents/skills/`
  in 0.7 s. Three seams showed: `SessionEnd` was not renamed to Copilot's `sessionEnd`; the Copilot matcher stayed
  `Bash` (Copilot names the tool `bash` in camelCase events); and Copilot also reads `.claude/settings.json`, so each
  hook may fire twice there.

## 4. Open questions for the person

1. HTTP hooks (R3.10) need SE to listen on a local port while a session runs. The hub block says "no TCP listener".
   Is a local-only port for the harness door allowed, or must hooks reach SE another way (R3.11 over a local socket)?
2. May SE start the person's harness itself (R3.13 ACP, R3.14 SDK, R3.15 launcher), or does the person always start
   their agent as usual and SE only binds into it?
