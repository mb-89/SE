# Gate 4, iteration 2: answers to the review

Verdict of round 1, by the person: failed (F61.i). The step model the gate checks is the per-step tables in
`ch4/chapter4.md`, not the one-line step text on the board.

## Fixed

- **G4-1** Each criterion has a definition, a way of judging it in 5.1 (Efficiency by a named proxy until the
  benchmark runs) and its requirements; the value propositions are seeded, not rated (`ch4/i2/criteria-pairwise.md`).
  A template "decision criterion" is on the Methods page, so a criterion without them is a finding.
- **G4-2** The rows of 4.4 are now the modules found by clustering the function DSM once the bus is taken out: agent
  runtime, cockpit, quality gate, merge queue, and the small tools on the bus. The 47 sub-problems are their facets.
  The gaps (Q11.c, Q21) and the renames count (2 of 21) are written (`v2/scrutiny.md`). The clustering method is a
  Methods card, "Clustering a structure", with the worked example in `v2/clustering-study.md`.
- **G4-3** The hub has its fixed-block card: what it gives, where it runs (one per machine, listening locally until
  opened), a NATS account per project, leaf nodes to open up. The HTTP hook condition is met. A21 restated.
- **G4-6** A20 restated: a skipped push hook is found afterwards and logged as an override.
- **G4-7** One excluded pair of cells; six conditions on one cell; `box.py` runs the fit check.
- **G4-8** Card A names which parts are old SE as shipped and which stand in.
- **G4-9** Each requirement sits in one criterion; the Two fronts rating no longer cites A21.
- **T1 to T8** fixed (counts, IDs, A11 to A24, A22 for Claude Code, "at most 11", glossary terms, IF3 and IF9, finder
  wording).

## Open points for a later stage (non-blocking)

- **G4-4** Q21 and the person's row picks: the picks are preferences 5.1 scores; whether Q21 states what or how is
  taken up first in 5.1.
- **G4-5** How strong "only a person" must be (row 7, question 1): taken up in 5.1, before scoring, since it decides
  which lines can meet F64.
- **G4-10** A door for running programs (tests, review agents): 5.5, where the doors become interfaces.
- **GQ4-2** The hub reopens only in the graft check; its first graft to try is a line without a hub. The person's
  preference for a hub is recorded as a known bias.
- **GQ4-3** 5.1 scores line D with its feasibility doubt.
- **GN4-1 to GN4-5** carried as the report states.

## Round 2

Verdict, by the person: **passed**.

- **R2-1** Any local program could talk to the hub: each program logs in to a workspace (a NATS account per project)
  with its own user and may publish and read only its subjects; an unknown program reaches nothing (the hub's card).
  Where the person's own login is kept, so the agent's scripts cannot borrow it, joins G4-5 for 5.1.
- **R2-2 to R2-5** fixed: card A lists its stand-ins and takes old SE's own way back for answers; cards B and E name
  the mark a passed guard leaves on each commit; the coverage names the subject groups per module; the Two fronts
  rating names its sources.
- **T1 to T7** fixed.
- The option search now runs per search unit (the main functions, at most about 20), with two wider passes and
  challengers that may change the structure; options are not capped (`ch4/chapter4.md`, 4.1, 4.3, 4.4).
