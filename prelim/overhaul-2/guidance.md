# Every overhaul pays debt: the text for SE's guidance

**In one line:** a proposal, nothing of it is in force. Four texts change, so that each later overhaul reads the list of measures, counts
them and holds the contests, with half as the goal.

| Text | What changes | Who says yes |
|---|---|---|
| `requirements/F22.md`, part g | What an overhaul must do | The owner: it is a requirement |
| `se/internal/learn/agents/se-overhaul.md` (new) | How it does it: the list, the contests, the judge | The owner, with the card |
| `se/internal/learn/agents/se-retro.md` | One sentence that leads there | With the card |
| `se/internal/learn/module.yaml`, the help of `retro` | One sentence for the person | With the card |

The list of measures stands in one place, the new agent text. The requirement names no measure, so the list can change without it.

## 1. The requirement F22.g

Today:

> before a retro starts, SE checks whether an overhaul is due (every third* retro). If it is, the overhaul runs first, and the retro
> report includes it. Where the benchmark component is installed, the overhaul asks whether to run the benchmark (F55.a). It runs
> the sunset review of the rules that are due, and proposes guidance, tools or guardrails to switch off.

New, after the last sentence:

> It counts each measure of the project's debt, that is what each later change pays for, and shows its change since the last
> overhaul. For each measure it holds a contest between agents to halve it. Nothing that the person uses goes without being named, and
> the person decides on each such cut.

New way to check it: "Test: a sample project gives each measure and its change. Demonstration: the first overhaul with contests."

## 2. The new agent text `se-overhaul.md`

> You run the overhaul. Its goal is to strike down what the project owes. Debt is what each later change pays for. Be ambitious: the goal
> for each measure is half.
>
> 1. Name one commit, and let nothing join until the end. Ask the person once: what did they see in use, may the benchmark run,
>    and what may the contests cost?
> 2. Count each measure below. Show today's number, the number of the last overhaul, and half of today's.
> 3. Leave out a contest when its number is small already. Say so in one line, with the number.
> 4. Before the contests, list the features with their lines, their use, and who loses what. The person or you choose which go. One agent takes them out once,
>    each in a commit of its own. In a contest no feature goes.
> 5. Hold the contests in the order of the list, one after the other. Each starts at the winner of the one before.
> 6. Give the result to `se_retro` as findings. Each cut that the person would notice becomes a decision.
>
> | # | Measure | What the project owes |
> |---|---|---|
> | 1 | Unfinished: what the project's own lists name as begun, and cases that run nothing, where no open card holds it | It was begun, and nobody will finish it. What an open card holds is the plan, not debt |
> | 2 | Lines of code | Each line is read and kept right |
> | 3 | Reach: the share of the code that depends on what a commit touched, mean of 200 commits | What one change can break |
> | 4 | Functions outside the I/O modules that are not pure | They need the real world to be tested |
> | 5 | Lines of tests | Each test changes with its code |
> | 6 | Time of the check on the main branch, and of one full run | Each change waits for it |
> | 7 | Size of all files, and of the history | Each clone carries it |
>
> **A contest.** At least two agents try the same thing, each on a branch of its own, and none sees the others. One judge that took no
> part measures all of them with the same command.
>
> **An entry counts only when:** nothing that the person uses is lost without being named; every test that stays is green, and
> each fault that the tests found before is still found; no other measure is more than 3 % worse than before this contest, nor worse
> than before the overhaul; and it adds no start of a program and no read of a file to a prompt, a tool call, a commit or a session start.
>
> **The judge puts faults in** before the start: real ones, by taking old repairs back, and made ones up to 60. Each entry gets the same
> set and is not told. An entry that misses one that is found today cannot win. A kept answer is fair only with a check that it
> follows its inputs.
>
> **Each cut has a line:** what goes, how much, who loses what, and how it comes back.
>
> **Tricks do not count:** long lines, code moved into data or to another repository, a call by a text that hides an import, tests thrown
> away or moved out of the run, results of an earlier run, files packed into an archive. Write a new trick into this list.
>
> **Nobody cuts without the person:** their yes, their data, the stops that they rely on, their requirements, the history of Git.
>
> **One review.** The author repairs what the judge found and proves it. There is no second round.
>
> **At the end** look at the list itself. Did a measure fall while the work got no easier? Then it is the wrong one: propose
> another in its place. Never more than eight.

## 3. The agent text `se-retro.md`

Step 1, new last sentence: "In an overhaul, read `se-overhaul.md` first and follow it: its contests come before the report."

## 4. The help of `se retro`

Today: "Every third retro is an overhaul, which also measures central files, copies, old names and the design principles."

New sentence after it: "It counts what the project owes in seven numbers, and agents compete to halve each of them. You say before what
that may cost, and you decide on each cut that you would notice."

## Where the numbers are counted

Each number is counted once, and all others read it:

| Measure | Counted by | Shown |
|---|---|---|
| Lines of code, lines of tests, check time | The flow tool, `src/statistics.js` | Tab Statistics, and the overhaul |
| Reach | SE, `Reach` in `se/internal/learn/retro/hotspots.go`: it knows already which package depends on which. New: the share for each commit | The overhaul |
| Not pure | SE, the analyzer of issue #3011; until then `prelim/pure` | The overhaul |
| Unfinished, size | SE, new and small | The overhaul |

- The overhaul must get the first three from the flow tool: one new command there, `numbers`, prints what the tab shows. Without the flow
  tool the report says "not counted".
- `debt.py` is only for this first overhaul. It goes when the commands are there.
- Not pure is counted by the analyzer `gopure` (`prelim/pure`, issue #3011). SE's own check of the principle looks at the same thing in a
  simpler way. When the analyzer comes into SE, that check asks it, and counts nothing itself.
- The tab gets no new numbers from this. Its sign "Clean up" could later ask for an overhaul. That is a question for its own card.

## Decided here, open to a no

- **Every overhaul holds the contests**, by the owner's word of 23 December. Only the cost is asked each time. If no: only an overhaul
  that the owner names.
- **Every third retro stays.** The history gives no better sign: no number was proven to stand before trouble.
- **3 %** is what another measure may get worse. It is my guess. At 0 no structure could be repaired, for a clean cut often costs some lines.
- **Seven measures**, and never more than eight. With more, each one gets less than a day.
