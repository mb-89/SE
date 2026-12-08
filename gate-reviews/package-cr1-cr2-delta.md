**Change package CR-1 round 7 + CR-2, gates 2 to 6: delta review by an outside reviewer** (8 Dec 2026)

Scope: commits 1462c111 (answers to `cr1-delta.md`) and ae68830a (CR-2). Rounds 1 to 6 of the Methods page. The person's fixed decisions (only the person, by `/se-config`; no prompt; no locks; a session is one chat; cap default 1; CRs caught up now) are not argued. Findings are numbered as in the table at the end (#n).

## Tool reruns (copy `/tmp/review-pkg`)

| Tool | Result | Matches the committed files? |
|---|---|---|
| `ch6/contracts.py`, `ch6/designs.py` | 35 contracts; 9 designs, 5 full | Yes: `contracts.json`, `designs.json` byte for byte |
| `ch6/iface.py check ch6/contracts.json` | 35 contracts, 67/67, 0 errors | Yes |
| `ch6/check62.py ch6/designs.json` | 0 errors, 34 owned paths, 2 named gaps (F20, Q6) | Yes |
| `ch6/evidence/e6_guard.py` | 12/12, 4/4, prompt hook 4/4 | Yes, except the timing line (0.037 s against 0.035 s; noise) |
| `tools/trace.py ...` | 0 gaps; 64, 37, 139 | Yes: `ch4/trace.out.txt` byte for byte |
| `ch5/arch.py measure` (paths edited to the copy) | 37/37, shared 0 | Yes: `measure.json` unchanged (E5 depth 0.33) |
| `e2_suspects.py F11 F12 F35 F36 C3 UC5 UC11` | as in the CR-2 suspects table | Yes |
| `ch6/iface.py list` (extra) | | No: `iface-list.json` is stale (old `switch-q` type; E5 not a `config` reader) (#7) |

## CR-1 findings that the answers call fixed

| # | State after the package |
|---|---|
| 1 | Partly. Q9, C04 (`release=True`), C32, C18 trailer, E8 and the 5.6 test are done. But the release still reads findings graded under chat settings (#2) |
| 2 | Superseded by CR-2. The new path has holes (#1, #3) |
| 3 | Done for the shell, Write and Edit forms in the sketch. New misses: `mv` sources, git path writers; the hash check conflicts with git (#5) |
| 6 (stale items), 7, 9, 10, 14 (part), 15, 16 (part) | Done. Checked in `5.4-records.md`, `elements.json`, `walk.json`, `allocation.json`, `designs.py`, `contracts.py` |
| 4, 5, 12 (closed by CR-2) | #4: closed by decision; list-valued settings (merge or override) still open. #5: workers and subagents, foreign project and clean-up of old chat files are not stated (#4). #12: closed |

## Gate 2: story 3.1, UC5, UC11

**1 Form.** The board text is not in the repository. CR-2 gives a summary only, so the wording is not verified.
**2 Verify.** Each change in the CR-2 table names its item. UC11 gets the variation of CR-1 #17.
**3 Validate.** Matches the person's words: the typed command, "the agent can only tell you the command", one chat.
**4 Traces.** UC5 to F11, F12, F35, F36 resolve (trace: 0 gaps).
**5 Red team.** The person named Copilot as the reason for the command. In the Copilot cloud agent the prompt hook fires once per job (#3). The story promise "only your command" is not yet true (#1).
**6 Steelman.** Holds. The command is the simplest channel that the agent cannot answer for the person.

## Gate 3: F11, F12, F35, F36, C3, Q9, A4, A13, A14

**1 Form.** F11 no longer holds a definition (now in F35). F36 no longer repeats F11. Mixed terms: "chat" in F11 and F35, "session settings" in Q9, "session start" in F36 (#7).
**2 Verify.** The verification fields are on the board only; the F11 expiry test cannot be checked here.
**3 Validate.** F12 states the decision exactly. C3 states the cap with default 1. A4 links to the cap.
**4 Froms.** All from UC5 or A4; A13 and A14 from CR-2.
**5 Red team.** A13 says "the agent's own messages never pass" the prompt hook. The Claude Code docs say the opposite: UserPromptSubmit also fires for a background subagent's report, a message from another session and a scheduled task, and no field marks a typed prompt [1]. A13 is false as written for Claude Code (#1).
**6 Steelman.** Holds. A13 and A14 make the harness dependence visible.

## Gate 4: flows of f17, f22 to f24, f27

**1 Form.** The `config` flow type still says "session settings until the session ends" (#7).
**2 Verify.** f17 and f22 to f24 read `config`; f27 reads `session`. Trace: 0 gaps.
**3 Validate.** No flow carries the transcript to f27, but C04 rebuilds the chat file from it (#4). The prompt hook has no flow of its own; `switch-q` is enough at this level.
**5 Red team.** f17 can now run more than one worker. No flow or function covers what two workers share (#6).
**6 Steelman.** Holds.

## Gate 5: E5 reads `config`; K5.9 on E2; DEC3, DEC6

**1 Form.** Clean. **2 Verify.** 37/37, none shared; E5 crossing adds `config`.
**3 Validate.** DEC3 and DEC6 notes are adequate. DEC5 (workers) gets no note for the cap, although its fallback is "workers as separate sessions" (#6).
**4 Traces.** Delegation criterion: the note "no change, marks hold" is sound.
**5 Red team.** The 5.6 Q9 test lowers a level and releases in the same chat. It tests the read at release, not the findings stored by earlier landings (#2).
**6 Steelman.** Holds.

## Gate 6: C04, C18, C20, C32, C33; designs E2, E5, E6, E8; guard iteration 5

**1 Form.** E2's F35 cover says "session over project"; C18 uses `SE-Session-Setting:`; C32 says "session settings: ignored"; E8 says "session" (#7).
**2 Verify.** C33 lists only the person (CR-2 #4 done). C04 lists E5. C20 has the cap and its error. `iface.py`, `check62.py`: 0 errors.
**3 Validate, prior art (read 8 Dec 2026).**
- Claude Code [1]: a typed `/name` reaches UserPromptSubmit "as you typed it". A separate event, UserPromptExpansion, "runs when a user-typed command expands", gives `command_name` and `command_args`, and can block. `decision: "block"` shows the reason to the person, not to Claude. Skills [2]: commands merged into skills; Claude calls the Skill tool (CR-2 says "SlashCommand tool", #7); `disable-model-invocation: true` stops it.
- Copilot CLI [3]: userPromptSubmitted gets `prompt` and `sessionId`, no transcript path. For command hooks in config files "output is dropped": the hook cannot block or add context, so the prompt always goes on to the agent. In the cloud agent it "fires at most once, for the prompt supplied to the job". I found no official page on custom `/name` skills in Copilot CLI (the reference lists `/skills`) [4].
**5 Red team (probes on the guard sketch).**
- The guard matches only the literal `se config set`. `se --verbose config set rule.x off` and `se config reset rule.x`: allow. `env se config set ...`, `bash -c "se config set ..."`, `timeout`, `nohup`, `python -c` with subprocess: "unguarded", that is allowed and logged. The write goes through `se config`, so the hash check sees a logged hash (#1).
- `claude -p "/se-config set rule.x off --project"` or `copilot -p ...` from a tool call: unguarded. The new chat's prompt hook takes the agent's text as typed, and the project layer changes (#1).
- `se mcp` offers "the same tools". If `config set` is one, the agent calls it as an MCP tool that the guard does not check (#1).
- A rule switched off in a chat gives no finding at landing; the release reads open findings (C05, C32) and tags (#2).
- `mv se.toml x`, `mv .se x`, `git checkout HEAD~1 -- se.toml`, `git restore`, `git stash`, `git apply`: allow (#5).
- A `git pull` that brings a teammate's committed `se.toml` gives "another hash": a critical finding, and the project layer is skipped (#5).
- The prompt sketch passes the rest of the line as text: `/se-config set a b; rm -rf /` becomes `se config set a b; rm -rf /`. The hook must parse arguments, not run a shell line (#3).
**6 Steelman.** Move the check into the writer. `se config set` has no entry for tool calls (CLI or MCP). The hook entry applies a change only from a typed-command event (Claude Code UserPromptExpansion, `command_name` se-config; a new `prompt_id`). The writer then does not depend on what the guard can parse.

## Findings

| # | Finding (where) | Impact | Difficulty | Blocking |
|---|---|---|---|---|
| 1 | "Only the person" is not made true (F12, C04, C33, E2, E6, A13). The guard refuses only the literal `se config set`; flags before `config`, `reset`, wrappers (`env`, `bash -c`, `timeout`) and interpreters pass, and the hash check sees `se config` as the writer. A nested `claude -p` or `copilot -p` with `/se-config ... --project` passes through the new chat's prompt hook. Claude Code's UserPromptSubmit also fires for subagent reports, messages from other sessions and scheduled tasks [1]. `se mcp` may expose the command. Fix: the writer checks the caller (only a typed-command hook event; Claude Code UserPromptExpansion); no `set` or `reset` for tool calls on CLI or MCP; correct A13 | H | M | yes |
| 2 | The release still uses the effects of chat settings (C05, C32, E8, Q9, 5.6 Q9 test). Findings get their severity when reported. A rule off or a level lowered to info in a chat leaves no open warning, so the release tags. The `SE-Session-Setting:` trailers are read by nobody. Fix: at release, E6 runs the checks again on the release tree with `release=True`; or the release refuses while a landing since the last tag carries a chat-setting trailer. Extend the 5.6 test | H | L | yes |
| 3 | The prompt-hook path is not designed per harness (C33, E2, E6, A13). Copilot drops the hook output, so the prompt always reaches the agent; the cloud agent fires the hook once per job, so no change mid-job [3]. Not stated: block or pass in Claude Code; what the agent sees (the body of the `/se-config` file); argument parsing; the fallback if A13 fails; which element owns the prompt-hook adapter (C29 names only tool hooks) | M | M | no |
| 4 | Chat-file rebuild from the transcript (C04, A14, f27). No flow or contract gives E2 the transcript (only C31 to E9). Claude Code transcripts also hold tool results and automatic prompts; the rebuild needs the same filter as #1. The format is not a documented interface, and Copilot hooks give no transcript path. Not stated (CR-1 #5): workers and subagents, `/clear`, foreign project, clean-up of old chat files | M | M | no |
| 5 | Settings area guard and hash check (E2, E6, C04). The hash log is local, but `se.toml` is committed: a pull, merge or checkout that changes it raises a critical finding and drops the project layer; after a cloud restart the log is gone. The guard misses `mv` sources and git path writers. Fix: compare with the `se.toml` of HEAD; flag only an uncommitted change that `se config` did not log | M | L | no |
| 6 | Worker cap above 1 is not designed (C3, C20, E5, E2, E9, DEC5). The setting can be raised (no lock), but workers share one working tree: E2's open-step rule, checkpoint commits and op-log appends (the 5.6 walk names this) are not safe; C20 does not check that write sets are disjoint. Fix: name what a value above 1 needs, or E5 warns that it is not tested yet | M | M | no |
| 7 | Form. Mixed terms for one fact: "chat" (F11, F35, C04, E2) and "session" (Q9, C18 trailer, C32, E8, walk Q9, `config` flow, E2 F35 cover). "SlashCommand tool" is now the Skill tool [2]. `iface-list.json` stale. Board text and verification fields of the changed items are not in the repository. CR-2's suspect table has no check of the other `config` readers (E3, E7, E8), which CR-1 #6 says the rule misses; E8 shows the stale words. List-valued settings still open | L | L | no |

## Proposed verdict

| Gate | Verdict |
|---|---|
| 2 | Pass. Open: #7 (board text not verified here). |
| 3 | Pass. Open: A13 text (#1, #3), #7. The A13 correction is a trivial edit; do it with #1. |
| 4 | Pass. Open: #4 (transcript flow), #6. |
| 5 | Pass. Open: #6 (DEC5 note). |
| 6 | Pass once #1 and #2 are closed, with no second review. Open: #3, #4, #5, #6, #7. Chapter 7 wave 1 tests A13 and A14 in both harnesses, with the probes of round 5 as a blind set. |

## Sources (read 8 Dec 2026)
1. Claude Code, Hooks reference (UserPromptSubmit, UserPromptExpansion, block): https://code.claude.com/docs/en/hooks
2. Claude Code, Skills and slash commands (`disable-model-invocation`, Skill tool): https://code.claude.com/docs/en/slash-commands
3. GitHub Copilot CLI hooks reference (userPromptSubmitted; output dropped; cloud agent fires once): https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference
4. GitHub Copilot CLI command reference (`/skills`): https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
