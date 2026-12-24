# What still waits after the second sweep

**In one line:** 24 entries are owed by the count. 9 wait for decision 2 or 3 of the owner, and 4 for a yes of the owner to a test.
10 wait for a build, and one for a new measure. For 9 of these 10 an open issue holds the work, but does not name the line of the story.

Longer paragraphs stand in `unfinished-cases-03.md`, `-07.md`, `-10.md`, `-11.md`, `-12.md` and `-16.md`. This page says what is new, and where each
entry stands.

## What the owner can do at once

| Do | Entries that then leave the count |
|---|---|
| Answer decisions 2 and 3 of `unfinished.md` | 9 |
| Say whether a test may act as the person: press Bless and Send back, or type a setting for the project, on stand-ins only | 4 |
| Let the open issues below name their lines of the stories | 9 |

## Decisions 2 and 3: left alone

- Decision 2: S3.2.u5.e1, S3.2.u6.e1, C11, Q1.
- Decision 3: S11.u1.e1, S11.u1.e2, S11.u2.e1, S11.u4.e1, F58.

## May a test act as the person?

### Bless and send back (S10.u4.e1, S10.u7.e1, S10.u7.e2)

- **What:** the buttons are there, and no test of SE presses them. `unfinished.md` proposes a test on the stand-in for GitHub. The rules of this project keep
  `bless` and `send-back` from agents, so an agent cannot try such a test either. It was left out.
- **For whom:** the owner, for a fault here loses their answer.
- **How big:** about 60 lines. The merge also needs a Git repository beside the stand-in.
- **Proposal:** say yes to tests on the stand-in alone, and write them in se-flow, which has the page.

### The deadline (S12.u2.e1)

- **What:** the command, the streams and the map are built (#2445, #2567). A walk must type `se cfg set plan.deadline` in a terminal, as the
  person does. It runs only with `SE_REAL=1`, which this sweep may not use. So no case was written: nobody could have seen it red.
- **For whom:** the owner, who plans with a date.
- **How big:** about 90 lines. The stand-in for GitHub needs closed issues, the text of `se.yaml` and a clock that starts on a fixed day. Without that clock the
  case turns red in March 2027.
- **Proposal:** say yes to the typed command. A session that may use `SE_REAL=1` then writes the walk.

## An open issue holds the work

None of these issues names the line of the story, so the count calls the entries owed.

| Entry | Issue | What is missing |
|---|---|---|
| S3.1.u5.e1 | #2759, the installer outside the system | `setup install cad`: SE fetches no component of another repository |
| S7.u3 | #2517, the notes before a gate | No program starts the collector of the notes. The issue has it for a gate. The part for a worker needs one more line there |
| S7.u4.e2 | #2834 and #2835, the retro as a batch on GitHub | The retro does not read the field reports, which stand in the issues |
| S7.u5.e1 | #2614, bless and build after a retro | An answer of the retro becomes an issue, and later a tool that the step runs through |
| S11.u7.e1 | #2601, the green points | The check of the whole against the architecture |
| S12.u3.e1 | #2526, the backlog clip | The button "Backlog". The issue gives it to #2568, which does not have it |
| S12.u5.e1, S12.u5.e2 | #2567, the progress map | A row for a finished issue, and the colour of a green point from its own test. The design chose both otherwise |
| S16.u7.e1 | #2936, the tool files as modules | The issue says that the agent can write the lines into `se.yaml`. SE refuses that write |

## No open issue holds it

### Switch a component off for the next session (S3.1.u5.e3)

- **What:** `component.<name> off` acts only after the next `RUNME setup install`. The story says: at the next session. #2759 is the nearest issue, and does not
  speak of it.
- **For whom:** a person who does not want a part of SE in this project.
- **How big:** small. The hub asks the setting when it reads the components of a project. It was left out, for the hub is being rewritten now.
- **Proposal:** put it into #2759, or into the hub once its new form is in.

### Lean code (Q22)

- **What:** the requirement asks for a target of lines for each package. No target names a package now, and the issues that serve it (#2799 and its
  parts) are in the backlog.
- **For whom:** the owner, who asked for half the code.
- **How big:** one test and one list, about 60 lines, once the measure is chosen.
- **Proposal:** after the contests, take the lines of each package as its limit. The owner changes the sentence of the requirement to that.

## The group "maybe": who holds each integration test

| Entry | Holds it |
|---|---|
| IT1, IT2, IT13, IT14, IT15, IT16, IT18, IT19, IT25, IT26 | #2962, the requirements name what the flow tool does: decision 3 |
| IT3 | #2620, which names it |
| IT12 | #2517, the notes before a gate. #2662 has only what keeps the notes |
| IT17 | #2905, the times of a run |
| IT21 | #2914, a correction by the person |
| IT22 | #2564 and #2575, the pages |
| IT23 | #2995 for its words, and #2564 for the pages |
| IT27 | #2490 and #2475, GitHub and the refusal without it |
| IT30 | None, so it is owed. See below |
| IT37 | #2516, who gave the verdict of a gate, and when |

### Two agent programs pass the same cases (IT30)

- **What:** the test runs the cases through Claude Code and through a second agent program. SE has an adapter for one. #2521 and #2914 serve the same
  requirement, but they check only that the guidance names no program.
- **For whom:** a person who works with another agent program.
- **How big:** large: a second adapter. The stand-in of the tests plays Claude Code.
- **Proposal:** it belongs to the work on Copilot, which is in the backlog. Name IT30 there.
