**Change package CR-1 round 7 + CR-2: answers** (8 Dec 2026)

Review: `package-cr1-cr2-delta.md` (goldfish reviewer, rounds 1 to 6; about 170k tokens, 32 tool calls, 6 min). Tools reproduce byte for byte. Proposed verdicts: gates 2 to 5 pass; gate 6 passes once #1 and #2 are closed, no second review.

I checked the reviewer's main source myself (Claude Code hooks reference, read 8 Dec 2026, https://code.claude.com/docs/en/hooks): UserPromptExpansion fires when a person types a command and gives `command_name` and `command_args`; UserPromptSubmit also fires on turns Claude Code starts itself. A13 was wrong as written.

## Fixed in this pass

**#1 (blocking), "only the person" was not true. Fixed, with two lines.**
- First line: the harness OS sandbox denies every tool-call process writes to `se.toml` and `.se/sessions/`: a shell, an interpreter, a nested `claude -p`, and `se` itself. The prompt hook runs outside the sandbox, so it alone can write (new A15; E1 writes the sandbox settings; E6 principle).
- The prompt-hook adapter (E2) applies a change only from a typed-command event: Claude Code UserPromptExpansion with command `se-config`; Copilot userPromptSubmitted with a prompt that starts `/se-config`. It parses the arguments and never runs them as shell (C33).
- Second line, where no sandbox exists: `se config` offers no `set` or `reset` to a tool call (CLI or MCP). The hook guard now also refuses flags before `config`, `reset`, and the prefixes env, timeout, nohup, nice. `bash -c`, interpreters and a nested harness stay unguarded there; this limit is stated in the design.
- A13 corrected (the typed-command hook in both harnesses). Evidence: `ch6/evidence/e6_guard.py` iteration 6: 7 of 7 on the reviewer's probes (seen, so a regression set), 5 of 5 prompt cases. A13 and A15 are chapter 7 wave 1 tests in both harnesses.

**#2 (blocking), the release used the effects of chat settings. Fixed.**
- At release, E8 asks E6 to run the checks again on the whole release tree with the project settings and defaults only (`se check --all --release`, C17). A rule switched off or lowered in a chat cannot hide a finding (C32, E8, Q9 cover).
- The release report lists the landings whose `SE-Chat-Setting:` trailers name chat settings.
- The 5.6 Q9 test now switches a rule off in a chat, lands a violation, and expects no tag.

**#5, part.** The hash check now compares with HEAD and the log: it flags only an uncommitted change that `se config` did not log. A pull or checkout of a committed `se.toml` is not flagged (C04, E2). The guard gaps (`mv` sources, git path writers) are covered by the sandbox line of #1.

**#6, part.** E5 gives a warning finding when `work.max_workers` is above 1: shared working trees are not designed yet (C20, E5 C3 cover, DEC5 note in `ch5/5.4-records.md`).

**#7, part.** One word for the scope: "chat" in Q9, the C18 trailer (`SE-Chat-Setting:`), C32, E8, the `config` flow and the E2 F35 cover. "SlashCommand tool" is now "Skill tool" in CR-2. `iface-list.json` regenerated.

Checks after the fixes: `iface.py check` 35 contracts, 67/67, 0 errors; `check62.py` 0 errors, 2 named gaps (F20, Q6); trace 0 gaps.

## Open points, with where they go

| # | Point | Impact | Goes to |
|---|---|---|---|
| 3 | Prompt-hook path per harness: Copilot drops hook output, so the prompt still reaches the agent; the cloud agent fires the hook once per job; the fallback if A13 fails | M | Chapter 7 wave 1: A13 in both harnesses decides the design |
| 4 | Chat-file rebuild from the transcript: no flow or contract; filter; no Copilot transcript path; workers, `/clear`, clean-up | M | Chapter 7 wave 1 with A14 |
| 6 | A worker cap above 1 (shared working tree) | M | A later change; until then a warning (above) |
| 7 | Board text and verification fields are not in the repository; list-valued settings | L | Board export at the next gate; list settings when the first one appears |

## Proposed verdicts (round 8 is the person's)
| Gate | Verdict |
|---|---|
| 2 | Pass |
| 3 | Pass (A13 corrected, A15 added) |
| 4 | Pass. Open: #4 |
| 5 | Pass. Open: #6 |
| 6 | Pass: #1 and #2 closed. Open: #3, #4, #6, #7 |

## The person's decisions on these answers (8 Dec)
- **No arming against malice.** SE guards against mistakes. What the agent can do on purpose is logged and audited, and the retro sees it. So the sandbox line of #1 is dropped, and A15 with it. What stays: the typed-command hook, no `set` for a tool call, the hook guard for the forms it can read, the log.
- **A release runs in its own new chat**, started with the release agent, against the project settings. No chat setting exists there. The recheck of #2 stays as the release suite run with those settings.
- **Parallel workers each run in their own git worktree** on their own branch under the integrator, which merges them. The warning of #6 is dropped; C20, E5 and the DEC5 note say this.
- **Verdict:** the person blesses the verdict for the change. Each gate a change request crosses counts as passed with it. CR-1 and CR-2 are blessed; gate 6 stays passed. Next: chapter 7.
