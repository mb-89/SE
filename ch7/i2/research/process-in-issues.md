# Every process step as an issue

Draft for the owner. It covers all but the gates; another session changes those.

**Bottom line.** One small form of issue carries nearly every step: an agent hands in, you bless or send back.
Settings, the retro, notes and quick questions stay as they are.
First hold the designs that build a second way: the buttons for gate, release, benchmark and backlog.

SE still asks GitHub nothing: the flow tool merges the blessed branch, and SE reads the result from Git.
One thing is missing: the merge message says "blessed by the person", but not who. It gets two lines that SE can read:
`SE-Issue: <owner/name>#<number>` and `SE-Blessed: <login> <time>`.

## 1. Steps and acts

| Step or act | Today, or as planned | As an issue | What falls away |
|---|---|---|---|
| Steps of chapters 1 to 6 (40), the kickoff of 7, the prose review | Files, ended with `se <step>`. SE finds the next step. | **In:** the step's output. **Bless:** its choices. **Back:** redo it with your words. | Little: `se <step>` still checks and commits the output, and SE still finds what is out of date. |
| Plan (6.7) | `plan/bless` in the contracts; no program answers it. | **In:** the packages and their order. **Bless:** the order; then the agent files them under a milestone. **Back:** cut or order again. | `plan/bless` |
| Packages (chapter 7) | Issues already. | No change. | `work/bless` and `work/send-back`: no program answers them. |
| Late idea | A file `docs/changes/CR-n.md`; you say "now" or "at the next gate" in the chat (#2528). | **In:** the changed chapter and what it makes suspect. **Bless:** the change. **Back:** change it, or drop it. "At the next gate" means that the gate's issue waits for it. | The line `when:` and `se change enter` (#2528); the field `decision` in #2714. |
| Remove what nothing needs | A list, and your yes in the chat (#2527). | Part of the issue that made it unneeded. **Bless:** the removal with it. **Back:** name what stays. | The question in the chat. The list stays. |
| Put a project item, such as F12, into the backlog, or take it out | You write the mark into its file; a button is planned (#2526, #2568). An issue has this act in the flow tool already. | **In:** the mark, your reason and all that leaves with it. **Bless:** exactly that. **Back:** it stays in the work. | `work/backlog`, `work/unbacklog` (built on the branch of #2526) and the button. |
| Release | `se release` asks y/N in a terminal; a page is planned (#2574). | **In:** the version, the notes, the check report. **Bless:** release this commit. **Back:** what to fix first. | The page (#2574) and its open question about cloud sessions. |
| Benchmark | A page asks you (#2573). SE cannot start a run yet. | **In:** the advice and the expected cost. **Bless:** the run. **Back:** not now, or other tasks. | The ask page (#2573). |
| A blessed decision of the retro | One issue for each (#2614). | As designed. | Nothing. |

## 2. What should not be an issue

- **A small question in the chat.** You are there, and the answer takes seconds. If it outlives the session, it
  becomes an open point of its issue.
- **Settings, guards and `se trust`.** You decided that guards are switched off only in the settings. They must also act at once.
- **The retro.** It stays a document with decisions that you bless there. It is private; only a blessed decision leaves it.
- **Notes.** They stay notes.
- **Acts that cannot wait.** Stop a session, take back a step, mark an issue urgent.
- **Checks and forms.** A tool judges a check. A form (#2560) only brings in answers.
- **A new project, or one without GitHub or a network.** There is no place for an issue. The steps stay files there.

## 3. The order

1. **Hold the second way.** Change the designs in section 4 before anyone builds or merges them.
2. **One small issue form.** The flow tool knows two kinds today: work item and milestone. The gates need a smaller
   one: one hand-in, one bless. It is called `step`, and it fits any step, not gates alone. A yes with changes is no merge:
   the agent makes them, and you bless the new hand-in. You can then bless a gate from your phone.
3. **Late ideas, removals and the backlog of items.** They only change files, so the merge does the whole act.
4. **One chapter as a trial.** `/se:next` gives the text of the next step's issue. The agent tells you, then files it.
   If the trial is good, the other chapters follow. Open point 1 of #2516 comes first: whether SE's process takes over
   chapters 5 to 7 at all.
5. **Release, then benchmark.** The flow tool only merges into one branch, here `main`. It needs a new ending: check
   again, push the release branch, tag.

## 4. Open designs that wait or change

The gate designs #2515 to #2519 belong to the other session.

**Built** means: the code is on the issue's branch and not in `main`.

| Issue | What to do |
|---|---|
| #2563 Confirm on a page | Built. Change: only for the settings and the retro. No gate, release or benchmark. |
| #2568 Process view | Wait: at most a page to read. Its buttons go. |
| #2573 Benchmark page, #2574 release page | Wait: close both if you agree. Points 2 and 3 of #2573, on starting a run, need a new home. |
| #2564 Cockpit frame | Change: its list of pages loses release and benchmark. |
| #2526 Backlog clip | Built, with both backlog requests. Change: keep the clip, drop the requests. An agent may write the mark on an issue's branch; it counts after your bless. |
| #2527 Suspects and pruning | Built. Change only the rule for the agent: the yes to a removal is the bless of the issue. |
| #2528 Late ideas | Change: the idea is an issue. The rule for the earliest chapter stays. |
| #2714 Change request template | Wait for #2528. It would keep your decision in a second place. |
| #2617 Scripts at the retro | Change: use the decisions of the retro, not a list of its own. |
| #2512 Reserved acts | Built. Merge it, and change later: the places that it names for a bless, the backlog and a release. |
| #2593 Input bless | Change: it plans to forward `work/bless` to the flow tool later. Drop that request. The freeze stays. |
| #2962 Requirements of the flow | Add F15.e, F37, F53.a, F55.a and F61.d. Record DEC-U82 says that only gates push; a step's issue must push its own branch. |

The retro page (#2572), its decisions (#2614) and the settings view (#2570) go on.

## 5. Questions for you

1. **Does every step wait for your bless?** The process has 60 steps. Four are the package work of chapter 7, so 56 would be issues.
   *Recommended:* no. You bless 21: the 7 kickoffs, the 7 gates, and 7 steps whose text gives you a choice (4.2, 4.4,
   5.1, 5.2, 5.5, 6.1, 6.7). The other 35 go in when their checks are green, and you see them at the gate.
   Chapters 1 to 3 do not say yet where you choose, so the number can grow.
2. **What does a project without GitHub do at a gate and at a release?** *Recommended:* you answer y in your own
   terminal, as `se release` asks today.
3. **Is your bless of a release issue the release itself?** *Recommended:* yes, for exactly the commit that you read.
   If a check fails, nothing goes out and the issue comes back.
