# The retro and the overhaul: the steps in order

**In one line:** 18 steps. The overhaul comes first, with a contest for each measure of debt and one for the look. Then come one report, one issue with your
decisions, and one issue for each finding. Nothing starts before the shared branch is quiet and you say so.

Two sources give the steps:

- **SE:** the requirement F22, the command `se retro --overhaul`, the agent `se-retro`, and `PRINCIPLES.md`.
- **The older guidance**, which obs still follows. It stands on the branch `v6` of this repository: the procedure of the retro,
  the template of the overhaul, 16 standing questions and 11 questions for an overhaul only. obs and obs-html hold no steps of
  their own. They name this one. Their part is the form: a vault with one bottom line for each chapter, made into one page.

"Wide" means a sweep: many small agents, each with one file, session or rule, and each answer checked. The sizes are guesses.

| # | Step | From | In | Out | Who | Size |
|---|---|---|---|---|---|---|
| 1 | Stand still: name one commit of each repository, and nothing joins until the end | owner's word | provisional/dev | two commits | one | minutes |
| 2 | Ask the owner two things in one message: what they saw in use, and whether the benchmark runs first or its last run counts | v6 step 1; F22.g, F55.a | - | their words, one yes or no | one | one message |
| 3 | Measure by command: `se retro --overhaul`, with its two live tests | SE | logs, Git, the live agent | the report as a vault | one | 15 min, two small paid runs |
| 4 | Measure the debt: the seven measures of `debt.md` with `debt.py`, the time of the tests, what a feature costs. Set half as the goal of each | owner's word; v6 "facts"; the files beside this one | the commits of step 1 | the baseline | one | 1 h; most of it stands here |
| 5 | Read each session since the last retro: the 16 standing questions, each answer with its place in the log | v6 field reports; F22.a | about 150 sessions | one short report for each | wide | 150 agents, small |
| 6 | Look at each rule: does it hold, where not, does it earn its cost | v6 verdict for each rule; F22.g sunset review | 28 standing rules, 6 principles, 127 records, the rules of the guard and of `se check` | a verdict and a proof for each | wide | 60 agents, small |
| 7 | Look at each package: the 11 questions on doors, copies, long files, slow and doubled tests | v6 overhaul questions; LN2.10 | 126 Go packages, 175 files of the flow tool | what to join, cut or move, with lines | wide | 60 agents, medium |
| 8 | Look at each requirement: is it true, and does somebody use it | F22; feature list | 74 requirements with 255 parts | true, used, or neither, with a proof | wide | 40 agents, small |
| 9 | Look outside: what do others do better, with a link for each claim | v6 "outside world"; `patterns.md` | 8 topics, 33 patterns | a list with a place in SE for each idea | wide | 8 agents, large |
| 10 | Check the answers: a second agent tries to refute each claim that costs more than a line | owner's rule: a finding is no fact until it is checked | steps 5 to 9 | the claims that stand | wide | a third of 5 to 9 |
| 11 | Judge: group by cause, one fix for each group. The first that works counts: check, refusal, prefilled field, command, sentence | v6 "classes and homes"; F22.d | the claims that stand | the findings | one | 2 h |
| 12 | **Contests 1 to 6**, one after the other: unfinished, code, reach, not pure, tests, check time. Each has half as its goal and starts at the winner of the one before | owner; `contests.md` | step 4, the list of features, step 7, the faults put in | branches with numbers | wide | up to 5 days |
| 13 | **Contest 7: size**, beside them | owner; `contests.md` | step 4 | a branch with numbers | one | half a day |
| 14 | **Contest 8: a new look**, beside them | owner; `contests.md` | real pages | entries side by side | wide | see there |
| 15 | Write one report: findings, results of the contests, what was not checked | F22.b; v6 step 3; obs for the form | steps 3 to 14 | one page, on this machine | one | 1 h |
| 16 | Bring the decisions: one issue, only real choices, "Anything else?" last; the looks of contest 8 in a session | F22.e, #2913, #2572; v6 deck | the report | the owner's answers | one | 20 min of the owner |
| 17 | File: one issue for each finding with one good way, and one for each answer | #2913; v6 step 8 | the answers | issues | one | 30 min |
| 18 | Close: the winners go in, the notes are closed, the numbers become the next baseline | F54.c; v6 step 7 | the answers | a shared branch with new numbers | one | 2 h |

Six contests wait for each other, for the reasons in `contests.md`. The size and the look run beside them.

## Where the two guidances differ

| Matter | SE today | The older guidance | Proposal |
|---|---|---|---|
| Where the overhaul stands | In the retro, first | A run of its own | SE's: one report |
| What an overhaul asks | It counts: central files, copies, principles, rules that never fired | It judges: 27 questions, a verdict for each rule, a look outside | Both: SE counts, a sweep judges. SE lacks the second half |
| The owner's words | Only the open notes | It asks first (its agent file), or never waits (its procedure) | One message at the start, and no waiting |
| Reports of the sessions | It reads the logs of this machine | It asks each live session for a report | Read the sessions of the cloud: they hold more than the machine |
| The report | On this machine, never in Git | A file in `docs/` | SE's: it follows a later word of the owner |
| Who decides | Only a choice with two good ways | First each finding, later only real choices | SE's |
| Where the answers go | One issue | A deck of pages | SE's: an issue. For contest 8 a session, for a look must be seen |
| New work while it runs | Nothing is said | No new issue until it closes | The older one, for the shared branch only |
| Time | Nothing is said | "it needs to be quicker": the report first, no polish | Report within one day; the contests may take longer |
| How the page is made | obs, where it is there; else the notes alone | obs | Install obs before step 3 |

## What must be there before step 1

- obs and obs-html on the machine that writes the report.
- The word of the owner on step 2, and a limit for the cost.
- The baseline of today counts no more once the shared branch moves. `count.py` makes it again in a minute; the time of the tests
  takes one full run.
