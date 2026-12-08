**CR-2: settings only by the person's chat command; a session is one chat; the worker cap is a setting** (8 Dec 2026)

State: done. Fed forward through chapters 2 to 6 with CR-1 as one change package; blessed by the person (8 Dec). Review: `gate-reviews/package-cr1-cr2-delta.md`; answers `gate-reviews/package-answers.md`.

## The idea
The person's words (8 Dec):
- On C3: "there is a cap on the number of parallel workers to keep the work understandable for ... the user. And I guess that's a configurable value ... the default ... would be 1 ... a project can increase it."
- On loosening settings: "the way we need to loosen settings is via slash commands because messages not always reach me as questions, especially in Copilot ... a slash config set key value."
- On who may change what: "We don't do user rights here ... it's done by a human, not by an agent."
- On the session: "A session is a chat ... Within one session, like one chat, I only want to have to change this once."
- On locked settings: "No ... the defaults are what the system thinks is the best. If we override them, that's on us."
- On timing: "catch the CRs up to where we are ... part of our change package."

## Decided
- Only the person changes a setting, by typing `/se-config set KEY VALUE` (this chat) or with `--project`. The agent cannot. No "ask" prompt: this replaces the CR-1 answer to finding #2.
- How "only the person" is made true: the prompt hook (Claude Code UserPromptExpansion, as wave 0 showed; Copilot userPromptSubmitted) sees the typed command before the agent and runs `se config`. In Claude Code the agent can start a custom slash command through its Skill tool unless the command sets `disable-model-invocation: true`, so the command sets it. Changed after the package review: the hook is UserPromptExpansion (fires only for a typed command), not UserPromptSubmit (it also fires on turns the harness starts itself), and the OS sandbox denies the settings area to every tool call (A15). Read 8 Dec 2026: https://code.claude.com/docs/en/slash-commands, https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference. Not confirmed: whether Copilot passes a typed slash command to userPromptSubmitted (A13).
- A session is one chat. A chat setting holds for the rest of that chat, also after a compaction, a resume or a restart of its machine (A14).
- No setting is locked.
- The worker cap is the setting `work.max_workers`, default 1. Each worker runs in its own git worktree under the integrator.
- SE guards against mistakes, not malice: the log and the retro see what the agent does on purpose.
- A release runs in its own new chat with the release agent, against the project settings.

## Changes
| Chapter | Item | Change |
|---|---|---|
| 2 | Story 3.1 (e984, e985) | "chat" in place of "session"; row 5: only your command changes a setting, never the agent |
| 2 | UC5 (e272) | typed command; the agent can only tell you the command |
| 2 | UC11 (e989) | variation: drop the idea, or keep it for later (CR-1 #17) |
| 3 | F11 | typed command; kept for the chat; the session-start list moved to F36 (CR-1 #16) |
| 3 | F12 | only on the person's command, never on an agent's request (CR-1 #4) |
| 3 | F35 | "chat" over project over default; the definition of a setting moved here from F11 (CR-1 #16) |
| 3 | F36 | at each session start and when asked |
| 3 | C3 | at most as many workers as a setting allows; default 1 |
| RAID | A4 changed; A13, A14 new (e321 rows r13, r46, r47; `ch4/ch3.json`) | |
| 4.1 | f27 reads `session` (the session-start list); f17, f22, f23, f24 read `config` (CR-1 #12) | |
| 5.5 | E5 now reads `config` (`measure.json`) | |
| 6.1 | C04 (E5 a user; agent writes refused; chat file rebuilt from the transcript), C33 (the person only; the prompt hook), C20 (the cap) | |
| 6.2 | E2, E5, E6 designs | |
| Evidence | `ch6/evidence/e6_guard.py` iteration 5: every `se config set` from a tool call refused (12/12); the prompt hook (4/4) | |

## Suspects (`ch6/evidence/e2_suspects.py F11 F12 F35 F36 C3 UC5 UC11`)
| Item | Kind | State |
|---|---|---|
| F11, F12, F35, F36, C3 | rework | done |
| F37, F8, Q9 | check | done: no change |
| f17, f27 | rework | done |
| criterion Delegation | check | done: no change; it names C3 but judges reply time and context, not the cap. Marks hold |
| K4.x, K5.x options, lines L0 to L4 | check | done: no change; no option depended on "one worker" or on "ask" |
| E2, E5 | rework | done |
| C04, C20, C33 | rework | done |
| C06 | check | done: no change |
| E2, E5, E6 designs | rework | done (E6 found by the author: the guard) |
| E9 design | check | done: no change |

## CR-1 open points closed by the person's decisions
- #4 who may change what: the person only, by the chat command; no locked settings.
- #5 the session scope: one chat, kept to its end (F11, A14).
- #12 flows (in part): no confirm flow is needed; session start feeds f27; f22 to f24 read `config`.
- #16 (requirement form, in part) and #17 (UC11 variation). Still open: the process words in story 3.2 (SE's users run chapters and gates; the words are SE's own).

## Not reached
Chapters 7 to 10. Chapter 7 tests A13 and A14 in both harnesses first.
