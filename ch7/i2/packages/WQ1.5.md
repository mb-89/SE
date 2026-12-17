---
id: WQ1.5
title: Recover
group: WQ1
kind: feature
element: Items
serves: [F4.e]
in: [WQ1.1, VC2.1]
do: "Name what broke and go back on the person's yes."
out: recovery
where: [se/internal/work/recover.go]
test: "a seeded breaking change is undone; a conflicting state goes back to the last good one"
estimate_min: 130
---
# WQ1.5 Recover

Outcome: when the project's state breaks, the person sees what broke and the last good checkpoint, and with one
"yes" gets the project back to a working state, with nothing that was recorded lost.

## For the person

1. When the state is broken, `se next` names what broke and the last good checkpoint, and proposes `se recover`.
   Two kinds: a commit after which the state breaks (a breaking change), and an unresolved merge conflict in a
   step's output (a conflicting state).
2. `se recover` shows its plan and acts only on your "yes", typed by you (proof "typed command", DEC-U22). An agent
   cannot answer for you. On "no", nothing changes.
3. **Main choice: going back is a new commit, never a reset.** A breaking change is reverted with a forward commit;
   a conflicting state gets the step's owned files of the last good checkpoint back in one commit. Every earlier
   commit stays in the history (F4.e: lose nothing recorded). Rejected: `git reset` to the last good commit, which
   drops the commits after it.
4. Recover commits and never pushes (DEC-U82). It is no undo tool: an agent still takes back its own local step
   with plain Git (DEC-U83). Recover is for a state the agent did not make on purpose and cannot place.
5. Risk: a revert can itself conflict with later work. Then recover stops, leaves the tree as it was, and names the
   files; it does not try a second way.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Broken (from WQ1.2 N2) or conflicting triggers recovery. Conflicting: an unmerged path in the index, or a conflict marker line in a step's owned file. | IT7's two seeds. A marker can be committed by mistake; the index alone misses it. | Every out-of-date step: that is normal work, not breakage. |
| R2 | The last good state: the newest checkpoint commit on HEAD's history where `state.Read` at that commit gives no broken fault and no conflict. | F4.e "the last good state". Derived, never stored (F4.f). | A "good" tag written at each green checkpoint: a stored state. |
| R3 | The breaking change: the first commit after the last good state at which the state is broken. Found by reading the state at each commit, newest last; at most 50 commits back, else recover names the range and stops. | Small and exact for the usual case of one bad commit. The bound keeps the read short. | `git bisect`: it moves HEAD. |
| R4 | Going back from a breaking change: `Revert(commit)`, one forward commit with trailer `SE-Recover: <commit>`. | TRIZ point 13 of row 4: going back is a new forward commit. | Reset (For the person 3). |
| R5 | Going back from a conflicting state: abort a running merge (`MergeAbort`) if one runs; else write each conflicting owned file as it was at the last good state, then one commit with `SE-Recover: <last good>`. | Restores the step's output only; other steps' work stays. | Revert every commit since: loses good work of other steps. |
| R6 | `Recover(g, f, steps, yes func(Plan) bool) (Result, error)` in `se/internal/work/recover.go`. `yes` is the person's answer. With `yes` false, nothing is written. | The person's yes as an argument keeps the rule testable and the shell the only place that asks. | Ask inside the function: no test without a person. |
| R7 | The Git port gets `Revert(commit) (string, error)`, `Unmerged() ([]string, error)` and `MergeAbort() error`, with fakes and a door test on real Git. | No such call exists; the work module has no other way to Git. | Run `git` directly from `work`: DEC-U67, doors only. |
| R8 | `se recover` is a shell command. The plan text: what broke (`broken: …` lines of WQ1.2), the last good checkpoint (id, step, title), and what recover will do; then "Go back? (yes/no)". Over the hub it needs proof "typed command". | The person's yes must come from the person. | An MCP tool: an agent could call it. |
| R9 | `element: Items` from the card is kept; the code lives in `work/` as the card's `where` says. | The card. | |

## Interfaces

- **Person → Work (new).** Who: the person. Through: the command `se recover`, or `/se:recover` typed in the harness
  (proof "typed command"). Request: none. Answer: the plan text, then the question; after "yes" the result
  `recovered: <how>, commit <id>`; after "no" `nothing changed`.
- **Agent → Work (changed).** Through: `next/get` (WQ1.2). A broken or conflicting answer adds `remedy: the person
  runs se recover`.
- **Work → Git (new calls).** Through: `sio.VersionControl`: `Revert`, `Unmerged`, `MergeAbort`, plus `Log`,
  `Show`, `Commit`. Commits carry `SE-Recover: <commit>`; nothing is pushed.
- **Go call.** `work.Recover(g sio.VersionControl, f sio.Files, steps []state.Step, yes func(Plan) bool) (Result,
  error)`; `Plan{Kind, Cause []string, LastGood Commit, Breaking Commit, Files []string}`; `Result{Done bool, Commit
  string}`.

## Tests

In memory with the fake Git, and a door test on real Git for the three new calls.

- R-T1 `a seeded breaking change is undone` (card, IT7): green checkpoint, then a commit that makes the state broken;
  `Recover` with yes gives one revert commit; the state is no longer broken; the bad commit is still in the log.
- R-T2 `a conflicting state goes back to the last good one` (card, IT7): a conflict in a step output; with yes the
  file equals its last good content; every earlier commit is still in the log.
- R-T3 `no changes nothing` (IT7): with no, the fake's files, refs and log are unchanged, for both seeds.
- R-T4 `each answer names what broke and the last good state` (IT7): the plan holds both.
- R-T5 `recover never pushes`: no push call on the fake.
- R-T6 `a revert that conflicts stops`: the tree is as before and the files are named.
- R-T7 `nothing to recover`: a sound state gives "nothing is broken" and no question.
- Door: `Revert`, `Unmerged`, `MergeAbort` on real Git.

## Open

1. **IT7 also says "or the operation log".** No operation log exists after DEC-U83; everything stays in Git's
   history, so I check only the history.
