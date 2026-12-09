**CR-6: contract gaps found in wave 2** (9 Dec 2026)

State: decided by the integrator during the unattended build (8.4); open to the person's review. Input: [ch8/review-w2.md](../ch8/review-w2.md) (findings 6, 9, 18, 19, and the gaps the code had to guess at in finding 7) and the wave 2 part of [ch8/wave-notes.md](../ch8/wave-notes.md).

## Decisions
| # | Source | Contract | Decision |
|---|---|---|---|
| E1 | f6 | C05, C18 | A landing reads the open error findings on the files it changes and every open critical finding, wherever it sits. A critical finding means SE is down; C25 says only the landing and the release refuse then. |
| E2 | f9 | C04 | A commit that changes `se.toml` without the trailer `se config` writes gives a warning finding se-004 that names the commit. The value is used. SE cannot tell a hand edit from a pull, and it guards against mistakes, not malice. |
| E3 | f18 | C05 | SE's own rules: se-001 a check tool did not run (the severity of the strictest rule it serves, so a missing prose tool is a warning while prose rules are warnings); se-002 a stored file without its format line (error); se-003 the op log not written (critical); se-004 a settings layer changed outside `se config` (critical uncommitted, warning committed); se-005 a trailer names an unknown step (warning). Each has `on` and `level` settings like every rule. |
| E4 | f19 | E2 design | E2 owns `.gitignore`. |
| E5 | notes | C05 | `resolve_finding(rule, path)`: a checker closes its own finding when the cause is gone. |
| E6 | notes | C36, C37 | `files.in(dir)` and `git.new(dir)` for `se new`; `git.commit_empty` for `se step done`. |
| E7 | notes | C06 | The time of the first unwritten line is kept in the se-003 finding; the next written line closes it. |
| E8 | notes | C03 | `open` in `se state --json` is a list when more than one step is open. |
| E9 | f7 | C31, C39 | A retro reads every chat of the project since the last retro. `harness.transcripts(since)`; Claude Code finds them through the event's `transcript_path` or the harness project folder of the repository. |
| E10 | f15 | ch7 | Test defects: a case sets the chat through the product's own path (the SessionStart hook and `CLAUDE_ENV_FILE`), not `SE_CHAT_ID` directly; hook cases with absolute `file_path` as Claude Code sends it; a case with a transcript. |
| E11 | fix-D | C36, C39 | `files.update` (locked change, atomic writes), `files.rel`; `harness.set_caller` writes the chat id at session start; with no `CLAUDE_ENV_FILE` the session start warns. |

## Ripple
| Chapter | Change |
|---|---|
| 6.1 | C03, C04, C05, C06, C31, C36, C37, C39 |
| 6.2 | E2 owns `.gitignore` |
| 7 | 8 new cases (scaffold, then written); E10 |
| 8 | wave 3 fix items |

## The person's verdict (9 Dec, gate 8 review)
Accepted, except:
- E2: dropped, and se-004 with it. Settings are read as on disk (CR-11 K2), so a hand commit of `se.toml` is not a finding.
- E3: se-003 (the op log not written) is a warning, not critical (lenient by default, CR-11 K6).
- E10, E11: the `CLAUDE_ENV_FILE` route stays until the shell door of CR-11 K3 replaces it.
