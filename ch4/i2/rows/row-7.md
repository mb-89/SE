# Row 7: Settings and guards (C4 Keep settings, C7 Guard actions)

Step 4.3 option search, iteration 2. No scores and no recommendation: 5.1 judges.

**What the row must do.** C4 keeps the settings (F11, F13.b): two scopes (chat, project) over a default, each change
recorded, chat settings that survive a compaction, a resume and a restart, differences shown at each start. C7 guards
actions (F26.a, F26.d, F51, F64, Q3): a wall by default, the level of each guard as a setting, overrides only by a
person and each one logged with who, when, which guard and why, a push guard that runs as a Git hook for everyone,
nothing changed outside SE's bounds.

**Hub messages.** C4 takes `request`, `session`, `verdict` and puts `settings`, `item`. C7 takes `action`, `request`,
`finding`, `settings` and puts `verdict`, `log`. Doors involved: D1 (person), D2 (agent harness), D3 (Git).

**The hard part the search found.** Five reserved acts (F64) need SE to know that a person, not an agent, did the
act. The agent and the person share one machine, one OS user, one shell and one set of files. Most options below are
answers to "which channel proves a person". They are grouped by the sub-problem they solve, so one line of the box
takes one option from each group.

All web sources were checked on 2026-12-12.

## 1. Options

### A. Settings store and resolution (C4)

| # | Option | What it does | Source (checked 2026-12-12) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| A1 | Old SE switches registry | One TOML file per group lists every switch: name, kind, reader, default, layers in order, help. Values come from env, `~/.se/local.toml`, `se.toml` and a wiring overlay. | `SE@origin/main:scripts/switches/*.toml`, `docs/settings.md` | request → settings | shipped (own use) | 1 Prior art |
| A2 | quack v5 layered config | Defaults in `spec/config/level0.json` (with a schema). Env beats defaults; `.se/.runtime/config.json` beats env. `RUNME config <key>` says which layer answers. | quackitect `v5`: `spec/config/level0.json`, `.claude/commands/se-config-*.md` | request → settings | shipped (own use) | 1 Prior art |
| A3 | Scoped YAML files, read at each resolve | Default in the binary, project in `.se/settings.yaml` in the repo, chat in `<install>/chats/<session-id>.yaml`. Each read takes chat, then project, then default, from disk, so a hand edit applies at the next read (F11.e). Each value carries its source. | Same pattern: git config scopes ([git-config](https://code.googlesource.com/git/+/next/Documentation/config.adoc), `--show-scope`); [Claude Code settings](https://code.claude.com/docs/en/settings); [Codex config layers](https://developers.openai.com/codex/config-basic.md) | request, session → settings, item | shipped elsewhere; idea for SE | 1 Prior art, 6 SCAMPER (adapt) |
| A4 | Hub KV bucket as the store | A JetStream KV bucket on the embedded hub. Keys per scope (`default.`, `project.`, `chat.<id>.`). History keeps every change; the value holds who and why. A watch pushes changes to readers. | [NATS KV](https://docs.nats.io/nats-concepts/jetstream/key-value-store); probe P2 below | request → settings (watch) | shown (probe) | 1 Prior art, 7 Probe |
| A5 | Files are the truth, KV is a projection | A3's files are the source. C4 reads them at each request and publishes `settings`; the KV only caches the last published state for watchers. | Combination of A3 and A4 | request, session → settings, item | idea | 6 SCAMPER (combine) |
| A6 | Settings template plus instances | One template (JSON Schema, per the agreed template model) holds each setting's type, default, allowed values and help. Settings files are instances, validated on every read. The template is also what "show differences from default" compares against (F11.f). | Old SE registry (A1) plus the template decision; [JSON Schema](https://json-schema.org/) | request → settings | idea (A1 shipped as a non-schema registry) | 6 SCAMPER (combine) |
| A7 | Event-sourced settings | The effective setting is a fold over the change log. The operation log the hub keeps anyway (H0) is the record (F11.c); the files are a snapshot. | [Event sourcing (Fowler)](https://martinfowler.com/eaaDev/EventSourcing.html) | request → settings, log | described (pattern); idea for SE | 3 Analogy, 6 SCAMPER (put to other use) |
| A8 | Settings as ordinary items (row 4 owns them) | A setting is an item with a "setting" template. D3 writes project settings to the repo like any item; C4 only resolves. | Trimming of C4's store | request → item; item → settings | idea | 4 Trimming |
| A9 | Project change as a commit with trailers | A project setting change is its own commit; trailers carry `SE-Changed-By` and `SE-Why` (F11.c record in the repo). | [git-interpret-trailers](https://git-scm.com/docs/git-interpret-trailers) | request → item | shipped (Git); idea for SE | 5 Heuristics (the repo is the record) |

### B. Chat settings that hold (F11.b)

| # | Option | What it does | Source (checked 2026-12-12) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| B1 | Key the chat file by session id | The session-start hook passes the session id and its source (startup, resume, compact). C4 reads `chats/<id>.yaml`. A new chat has a new id, so its settings are gone. | [Claude Code hooks](https://code.claude.com/docs/en/hooks) (SessionStart sources incl. `compact`, `session_id` in every hook); [Copilot CLI hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference) (sessionStart has `sessionId`, `source`) | session → settings | shipped (hooks); A14 still an assumption | 1 Prior art |
| B2 | Re-state at compaction | On a compact or resume start, SE re-injects the non-default settings into the agent's context, so the agent also knows them. Storage stays in B1. | Same hook docs (PreCompact / SessionStart `compact`; Copilot `preCompact`) | session → settings, answer | shipped (hooks) | 1 Prior art |
| B3 | Rebuild from the transcript | When the chat file is missing, scan the chat transcript for settings commands and replay them. | A14 in the RAID register | session → settings | idea (transcript format is per harness) | 6 SCAMPER (modify) |

### C. The person-only channel for reserved acts (F64, F11.d, F51.c)

| # | Option | What it does | Source (checked 2026-12-12) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| C1 | Person-typed command caught before the model | The person types `/se-set …` or `/se-override …`. A prompt hook sees it before the model and applies it. In Claude Code, `disable-model-invocation` stops the model from calling the command, and UserPromptExpansion can block it. Copilot's `userPromptSubmitted` sees the prompt but cannot block it from a config-file hook. Gap: in a child session the "user prompt" is written by the parent agent, so the hook must also know whether the session is a child. | quackitect `v5` `.claude/commands/se-config-*.md`; [Claude Code hooks](https://code.claude.com/docs/en/hooks); [disable-model-invocation](https://dev.classmethod.jp/en/articles/disable-model-invocation-claude-code/); [Copilot CLI hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference) | request → settings, verdict, log | shipped (own use, Claude); partial on Copilot | 1 Prior art |
| C2 | Keyword in the prompt | A fixed keyword (`KEYWORD:ANSWER_FIRST=OFF`) in the person's prompt. The prompt hook reads it. | quackitect `v4` `.claude/commands/se-ctrl-guards-*.md` | request → settings | shipped (own use) | 1 Prior art |
| C3 | Terminal command, refused from the agent's shell | The person runs `se set …` or `se override …` in their own terminal. The PreToolUse guard refuses the same command when the agent runs it. An agent marker in the environment is a hint only (probe P3). | Old SE "steps only the person takes" (`SE@origin/main:docs/fleet.md`); probe P3 | request → settings, verdict, log | shown (probe) | 1 Prior art, 7 Probe |
| C4 | Act on an SE-hosted page | The person sets, overrides or blesses on the SE page (D1, C14). The page's request carries a token that only the page holds. Matches the decision that the SE-hosted cockpit is the primary human interface. | SE cockpit decision; [break-glass audit fields](https://www.beyondtrust.com/blog/entry/provide-security-privileged-accounts-with-break-glass-process) | page → request → settings, verdict, log | described (cockpit); idea (token) | 3 Analogy, 6 SCAMPER (put to other use) |
| C5 | OS-user separation | The hub and the settings store run with rights the agent's process does not have. The person's act passes an OS check (sudo, UAC). | [Claude Code sandboxing](https://code.claude.com/docs/en/sandboxing) (denyWrite; macOS, Linux, WSL2 only, not native Windows) | request → settings | shipped (OS); idea for SE | 5 Heuristics (least privilege), 2 TRIZ |
| C6 | Signed act | The person's act carries a signature from a key that needs presence: a passphrase or a hardware key touch. Git commit signing is the shipped case. | [git commit -S / SSH signing](https://git-scm.com/docs/git-commit) | request → settings, verdict | shipped (Git); idea for SE acts | 5 Heuristics (separation of privilege) |
| C7 | Harness "ask" as the person's yes | The agent asks for an override; the guard answers `ask`, and the harness asks the person to confirm. The yes is the act. The "why" comes from the agent's request plus "confirmed by the person". | [Claude Code hooks](https://code.claude.com/docs/en/hooks) (PreToolUse, PermissionRequest); [Copilot CLI hooks reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference) (`ask`; treated as `deny` in the cloud agent) | action → verdict (ask) → log | shipped (harnesses) | 2 TRIZ (the other way round) |
| C8 | Confirm code | SE shows a short code on the person's channel (page or terminal). The act applies only when the code comes back with it. | Two-person and second-factor patterns | request → verdict, log | idea | 3 Analogy |

### D. Where the guard stands (C7 on agent actions, Q3)

| # | Option | What it does | Source (checked 2026-12-12) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| D1 | PreToolUse hook to the hub | D2 turns each tool call into `action`; C7 answers `verdict` (allow, or deny with cause, expectation, remedy). Both harnesses have the hook. | Old SE `components/hook/gate.go`, `triggers.toml`; [Claude Code hooks](https://code.claude.com/docs/en/hooks); [Copilot pre-tool-use](https://docs.github.com/en/copilot/how-tos/copilot-sdk/hooks/pre-tool-use) | action → verdict, log | shipped (own use) | 1 Prior art |
| D2 | OS sandbox as the Q3 wall | The harness sandbox stops writes outside the repo and the installation. | [Claude Code sandboxing](https://code.claude.com/docs/en/sandboxing); [Codex sandboxing](https://developers.openai.com/codex/concepts/sandboxing) (`workspace-write`) | (outside the hub) | shipped; not native Windows in Claude Code | 1 Prior art |
| D3 | MCP-only cage | Deny every native tool; the agent reaches the project only through SE's MCP server. | quackitect `v3` `deliverable/cage/`; iteration 1 prior art (29,300 tokens per turn, dropped in v4) | action → verdict | shown (measured, then dropped) | 1 Prior art |
| D4 | Guard rules as data with levels | Each guard is a rule in YAML with an expression (for example CEL) and a level: deny, warn, dry run. Same shape as Gatekeeper's `enforcementAction`. | [Gatekeeper violations](https://open-policy-agent.github.io/gatekeeper/website/docs/violations); [OPA decision logs](https://www.openpolicyagent.org/docs/management-decision-logs); [cel-go](https://pkg.go.dev/github.com/google/cel-go/cel) | action, settings → verdict, log | shipped elsewhere; idea for SE | 3 Analogy, 1 Prior art |
| D5 | Guards as Go plug-ins | One guard is one registered Go function; its level comes from `settings`. | Old SE `components/hook/gate.go`, `components/delivery/guard.go`, `components/queue/guard.go` | action, settings → verdict | shipped (own use) | 1 Prior art |
| D6 | Advisory mode is one level | Foreign project (F13.b) and "override every guard" (F51.c) both set every guard to warn. One switch, not two mechanisms. | Gatekeeper `warn`; [Policy Controller auditing](https://docs.cloud.google.com/kubernetes-engine/policy-controller/docs/how-to/auditing-constraints) | settings → verdict | idea | 2 TRIZ, 6 SCAMPER (combine) |

### E. Push guard for everyone (F26)

| # | Option | What it does | Source (checked 2026-12-12) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| E1 | Tracked pre-push hook via `core.hooksPath` | A pre-push hook in a tracked folder asks C7 whether an error or critical finding is open. The setup sets `core.hooksPath`. The D1 guard refuses an agent's `--no-verify` or hooksPath change. | Old SE `.githooks/pre-push`; [lefthook](https://github.com/evilmartians/lefthook/blob/v1.5.6/docs/usage.md); probe P1 | finding → verdict, log | shipped (own use); bypass shown (P1) | 1 Prior art, 7 Probe |
| E2 | Local gate remote | The person and the agent push to a local bare repo whose pre-receive hook checks; it forwards to the host. `--no-verify` does not skip it. A direct push to the host still does. | probe P1 | finding → verdict, package | shown (probe) | 7 Probe, 3 Analogy |
| E3 | Hook installed by RUNME for every clone | The RUNME setup installs the hook in each clone that has SE, so "everyone with SE installed" holds (F26.d). | [lefthook install](https://github.com/evilmartians/lefthook/blob/v1.5.6/docs/usage.md); old SE session start | (install) | shipped (pattern) | 1 Prior art |

### F. Override shape (F51.c, F51.d)

| # | Option | What it does | Source (checked 2026-12-12) | Messages in → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| F1 | Override as a tag | An override names one guard, who, when and why, and is removed only by a person. | [OSHA lockout/tagout release](https://www.osha.gov/etools/lockout-tagout/tutorial/release-from-lockout-tagout) | request → verdict, log | shipped (other field) | 3 Analogy |
| F2 | Time-boxed override | An override expires after a set time or at the chat's end; the expiry is a setting. | [IEC 61511 bypass management](https://automationforum.co/iec-61511-safety-bypass-override-sis-maintenance/); [FAA MEL repair categories](https://www.faa.gov/documentLibrary/media/Notice/N_8900.507.pdf); [break-glass](https://hipaa.yale.edu/security/break-glass-procedure-granting-emergency-access-critical-ephi-systems) | request, settings → verdict, log | shipped (other fields); idea for SE | 3 Analogy |
| F3 | Override scoped to one action | The override lets exactly one refused action through, then the wall stands again. | Codex approval per request ([config](https://developers.openai.com/codex/config-basic.md)); harness `ask` (C7) | request, action → verdict, log | shipped (harnesses) | 6 SCAMPER (modify) |
| F4 | Override is a lowered level | No separate override object: the person lowers the guard's level (F51.b) in a scope, and the change record is the log. | F51.b; Gatekeeper levels | request → settings, log | idea | 4 Trimming |
| F5 | Verdict names the person's remedy | A refusal tells the agent the exact act the person can take ("ask the person to run `/se-override push-guard`"), so the agent asks instead of working around. | Old SE escalation ladder "steps only the person approves" (`SE@origin/main:docs/fleet.md` links) | action → verdict | shipped (own use) | 1 Prior art |

## 2. Pruned options

| Option | Breaks |
|---|---|
| Harness permission rules (Claude Code allow/deny, Copilot policy files) as the guard | IF1 (harness-specific). Also: without a sandbox, Bash commands bypass Claude Code deny rules ([issue 46740](https://github.com/anthropics/claude-code/issues/46740)). Fine as an extra layer, not as C7. |
| Host-side branch protection, required status checks, server pre-receive hooks | Fixed block "no CI"; plain GitHub has no pre-receive hooks; one target environment has CI disabled. |
| Environment variables as a settings scope (old SE, quack v5) | F11.c (no record of who and why) and F11.f (not shown with a scope). An env var also leaks into every chat on the machine, so it is neither chat nor project. |
| Chat settings kept only in the agent's context | F11.b: lost at compaction. B2 keeps the re-statement but not as storage. |
| Drop the chat scope | F11.a, F11.b. |
| Agent-written suppressions (inline disables, waivers) | F51.c: only a person overrides. |
| Audit after the fact instead of a refusal | F51.a: a guard refuses by default. Kept only as the warn level (D6). |
| A hosted settings or policy service | Fixed block: the embedded hub; the cockpit runs local. |
| OS sandbox as the only Q3 wall | Q12 on native Windows for Claude Code's sandbox. D2 stays as an extra layer. |
| One slash-command file per setting value (quack v5 generated ~40 files) | Q17 spirit: adding a setting changes the command set. Kept in reduced form as one generic command (C1). |

## 3. Coverage

- 1 Prior art and benchmarks: 20 options (A1–A4, B1, B2, C1–C3, C5, D1–D5, E1, E3, F5, and sources for others). Old SE (`main`) and quackitect `v2`–`v5` read.
- 2 TRIZ: 3 options (C5, C7, D6). Contradiction: the guard must be a wall for the agent and no friction for the person, while both act through the same machine, user and shell. Resolution: separation upon condition (who acts) through an intermediary (principle 24: a person-only channel), plus "the other way round" (principle 13: the agent asks, the person approves). Second contradiction: a chat setting must persist (survive compaction) and must vanish (gone in a new chat): separation in space, storing it outside the context, keyed by the session id (B1).
- 3 Analogy: 7 options (A7, C4, C8, D4, E2, F1, F2). Lockout/tagout, bypass management in process safety, aircraft deferred defects, break-glass access, admission control, two-person rule.
- 4 Trimming: 2 options (A8, F4). Also tried and pruned: drop the chat scope; let harness permissions do the guards. Considered: let D2 host the guard (row 3); kept apart because `verdict` is read by C4 and C10 too.
- 5 Heuristics: 3 options (A9, C5, C6). Saltzer and Schroeder ([1975](https://www.cs.virginia.edu/~evans/cs551/saltzer/)): fail-safe defaults (wall by default, F51.a), complete mediation (every action and every push passes a guard: D1 and E1 together), least privilege (C5), separation of privilege (C6, C8), psychological acceptability (levels, D6). "The repository is the record" (A9).
- 6 SCAMPER: 8 options. Substitute: one generic command for quack v5's per-value files (C1). Combine: registry plus template (A6); files plus KV (A5); foreign mode plus override-all (D6). Adapt: git config scopes (A3). Modify: replay from the transcript (B3); per-action override (F3). Put to other use: the hub's operation log as the settings record (A7); the cockpit page as the person's channel (C4). Eliminate: the env layer (pruned). Reverse: the agent asks, the person grants (C7).
- 7 Probe: 3 run, 1 skipped.
  - P1 (E1, E2), Git 2.43: a pre-push hook refused a push while a finding was open. `git push --no-verify` and `git -c core.hooksPath=/dev/null push` both passed it. A local bare "gate" remote with a pre-receive hook refused the same push even with `--no-verify`.
  - P2 (A4), Go with embedded nats-server: a KV bucket with history 64 resolved `chat.S1` > `project` > `default` per session (S1 got the chat value, S2 the project value). `History()` returned each change with revision, time, who and why. A watch saw the change. It does not see a hand edit of a file, so F11.e needs A3 or A5.
  - P3 (C3): the agent's shell here carries agent markers (`CLAUDECODE`, `AI_AGENT`, a child-session marker) and its parent process is the harness. Any process can unset an env var, so a marker is a hint, not a proof.
  - Skipped: C1 in a live interactive chat (a typed `/se-set` blocked or applied by UserPromptExpansion). Reason: this research runs in a cloud thread with no person typing into a Claude Code terminal; it needs the person at a terminal, about five minutes.

## 4. Open questions for the person

1. How strong must "only a person" be? Against a careless agent, hook guards plus person-typed commands (C1, C3, D1) suffice. Against an agent that tries to get around them, it needs OS separation or a signed act (C5, C6), which costs setup on Windows.
2. A person who pushes by hand with `--no-verify`: is that an override (then it should be logged, which a client hook cannot do), or must SE stop it (then it needs the local gate remote, E2)?
3. Does a child session inherit its parent chat's settings, and may a child's prompts ever count as the person's?
