**CR-8: contract gaps found in wave 4** (9 Dec 2026)

State: decided by the integrator during the unattended build (8.4); open to the person's review. Input: [ch8/review-w4.md](../ch8/review-w4.md) (findings 3, 6, 11, 15, 16) and the wave 4 part of [ch8/wave-notes.md](../ch8/wave-notes.md).

## Decisions
| # | Source | Contract | Decision |
|---|---|---|---|
| H1 | f3, notes | C42, C02 | A step target is "up to date" only when the step's latest checkpoint carries `SE-Inputs: <hash>` equal to the hash of its inputs now. A step with no checkpoint, or whose input steps are not done, is never up to date. The hash is committed, so it holds on every machine. |
| H2 | f6 | C41, E6 | E6 owns `.vale.ini` (Vale's own format, the prose styles of `styles/`). `se new` writes it; `se new` in an SE project writes only what is missing. |
| H3 | f11 | C25 | In a foreign project the session start says what SE does there: it refuses the agent's writes until `se new` (the E6 design; the person's question in CR-7 stays open). |
| H4 | f15 | C25 | At the first start of a chat the harness version may be "unknown"; the retro reads the versions from the transcripts. |
| H5 | f16 | C28 | A component manifest is TOML 1.0, read by the same TOML reader as `se.toml`. |

## For the gate (not decided here)
- E2, E3, E4 and E6 own folders with plain names in the person's project (`cli/`, `checks/`, `hooks/`, `rules/`, `skills/`, `templates/`). A project of the person may use the same names (review-w4 finding 4). Keep plain names, or put SE's files under one folder? A design choice for the person at gate 8.

## Ripple
| Chapter | Change |
|---|---|
| 6.1 | C02, C25, C28, C41, C42 |
| 6.2 | E6 owns `.vale.ini` |
| 7 | 5 new cases; E4.b2 and the release cases per the review's test defects |
| 8 | wave 4 fix items (fix-J, fix-K) |
