# Gate 6, iteration 2: dispositions

**Verdict (the person): passed.** The person blessed the rewritten IT23, IT28 and IT35 and the fixes of this gate
(GQ6-1).

The review is `report.md` (a fresh agent). Its proposed verdict: passed, once the listed fixes are made. Each
finding below has its disposition. The changes are recorded in DEC-U37 (`ch5/i2/records.md`).

## Findings

| ID | Disposition |
|---|---|
| G6-1 | Fixed. `plan67.py` also reads every usage block line (commands and expect lines) through `usage_words` in `streams.yaml`. Story 3.1 now turns green at round 68 (was 37), Story 1 at round 60 (was 51). |
| G6-2 | Fixed. AT1.3 takes AT1.4 as input. `red68.py` step 3 covers the contract tests: 386 are red at the red run; 277 are written red in the build of a package before it, with the contract kit. Every package with contract tests now waits on the kit (MSG1.2); 27 inputs added. |
| G6-3 | Fixed. The marks on TL2.1, VC2.2, PS1.3, PS1.4 and CK3.1 are removed (22 trivial). `person_facing` adds IF8, F4.c, F60 and F62. `cut64.py` refuses a trivial mark on a side tool that a story runs as `se tool`. |
| G6-4 | Fixed. PS1.3 and PS1.4 port the board's step models (`board-export/work.md`, "Step models"), not `model.toml`. |
| G6-5 | Fixed. F58 on the board: streams are planned in 6.7 and run in chapter 7. WQ7.5, IT19, `streams.yaml` and `stories/README.md` follow. |
| G6-6 | Fixed. AB3.3 drives a stand-in harness over ACP, as IT30 does. Story 13 stays backlogged, as the person decided (GQ6-2 needs no answer). |
| G6-7 | Fixed. The preparation lists GN5-1 to GN5-7 with their states. Spike SP12 (ACP on the person's machine) carries GN5-3; AB2.2 waits on it. The open GN5-4 questions are on the cards they touch (WQ1.1, CK3.1, BM1.1, AB2.3, field `open`). |
| G6-8 | The bless already covers AT1.1 to AT1.5 and SP11 (DEC-U36). The person blesses the rest after these fixes (GQ6-1). |
| G6-9 | Fixed. `usage61.py` and `plan67.py` skip a story only on `backlogged:` in its front matter. Story 12 was never backlogged; it is now checked: 77 rows, 76 usages. A seeded fault in Story 12 is caught. |
| G6-10 | Fixed. `cut64.py` refuses an empty list in a required field. A seeded `serves: []` is caught. |
| G6-11 | Fixed. `tools/raid.py check board-export/work.md` reads the Markdown export; a seeded bad state is caught. |
| G6-12 | Fixed. SP10 measures on the reference machine and, with SP11, on a managed machine; no slow disk. |
| G6-13 | Carried to chapter 7 (GN6-2). At 3 workers the plan is bound by the workers, not by the links. |

## Trivial findings

| ID | Disposition |
|---|---|
| T1 | Fixed on the board: the 6.1 step model names 6.2, 6.3, 6.6 and chapter 7. |
| T2 | Fixed on the board: the 6.7 step model names `ch6/i2/plan67.py`. |
| T3 | Fixed: `ports.yaml` and `wiring.yaml` say Undo and the call listener are side tools outside the hub (DEC-U32). |
| T4 | Fixed: the `guard/check` example pushes to `origin main`. The `dev` in `checks/verdict` is a verdict target, not a branch. |
| T5 | Fixed in `HANDOVER.md`. |
| T6 | Fixed in the preparation: 558 tests and 105 always-on checks per instance; 663 placed on packages. |
| T7 | Fixed: C62-11 is settled. `se tool` runs in the shell, outside a session, so a first-call build keeps DEC-U11. |
| T8 | Fixed: the stories and UC17 say "a video call". |

## Questions for the person

- **GQ6-1** Answered: the person blessed the rewritten IT23, IT28 and IT35 and this gate's fixes (237 packages, 79 rounds on 3 workers).
- **GQ6-2** Settled by the person's earlier backlog of Story 13; AB3.3 builds the stand-in (G6-6).

## Notes

GN6-1 to GN6-6 are carried as the report states.
