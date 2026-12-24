# The sweep of what is unfinished

**A cut needs a reason why nothing is lost, not only green tests.** They may only show that a test is missing.

Read first: the part "The sweep" in `play.md`. It is no contest, and it finishes work: one worker for each line, and each entry gets its answer.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/dev` when you begin. The entries below are those of a515e3637.
- **Branch:** `provisional/ovh-unfinished-<name of your line>`.
- **Measured with** `python3 prelim/overhaul-2/debt.py <your checkout> --flow <checkout of mb-89/se-flow> --issues <file>`, the part `unfinished: owed`. Today: 67. Goal: none is left without one of the three answers.
- **Nobody may touch** the words of a user story, a requirement, or the lines of others in the lists.
- **The judge proves it** so: the count again; each entry that went, with its answer; for a case that works now, the fault that turns it red; a green `se test --all`.
- **Read first** `unfinished.md` in this folder's parent: it has a proposed answer for each entry, read and not tried. Three decisions there wait for the owner: leave their entries.
- A few cases belong to an open card. Look for the line of the story in the open issues first, and leave those.

## door (waits for: the owner's word on the door to GitHub)

- none: the owner decides what happens to the door to GitHub: `internal/io/forge.Real.AddLabels`, `internal/io/forge.Real.Blockers`, `internal/io/forge.Real.Comment`, `internal/io/forge.Real.Create`, `internal/io/forge.Real.Labels`, `internal/io/forge.Real.Link`, `internal/io/forge.Real.NewLabel`, `internal/io/forge.Real.Unlink`, `internal/io/forge.Real.Update`, the name host/issues of the hub, which nobody answers

## names

Names of the hub that nobody answers, and two parts of its wiring.

- AB2.1 #2547: the name session/start of the hub, which nobody answers
- AB3.2 #2551: the name person/ask of the hub, which nobody answers
- PG6 #2566: the name plan/bless of the hub, which nobody answers
- WQ5.4 #2595: the name work/send-back of the hub, which nobody answers
- none yet: `internal/msg.Wiring.NamesOf`, `internal/msg.Wiring.Port`

## sedoc (waits for: `ST1.7` joined)

- none yet: `internal/sedoc.Registry.Code`, `internal/sedoc.SetTrust`, `internal/sedoc.Template.Accepts`

## cases-07

- `se/tests/cases/i2/story-07-se-learns-from-its-own-work.yaml`: 5 cases that run nothing

## cases-09

- `se/tests/cases/i2/story-09-develop-and-release-se.yaml`: 9 cases that run nothing

## cases-10

- `se/tests/cases/i2/story-10-bless-a-work-item.yaml`: 7 cases that run nothing

## cases-11

- `se/tests/cases/i2/story-11-build-your-product-on-two-fronts.yaml`: 7 cases that run nothing

## cases-12

- `se/tests/cases/i2/story-12-run-the-build-in-streams.yaml`: 9 cases that run nothing

## cases-16

- `se/tests/cases/i2/story-16-use-a-tool-with-or-without-se.yaml`: 3 cases that run nothing

## cases-03

- `se/tests/cases/i2/story-03.1-change-how-se-behaves.yaml`: 7 cases that run nothing
- `se/tests/cases/i2/story-05-deliver.yaml`: 1 cases that run nothing

## cases-03b

- `se/tests/cases/RF.yaml`: 2 cases that run nothing
- `se/tests/cases/i2/story-03-continue-a-project.yaml`: 1 cases that run nothing
- `se/tests/cases/i2/story-03.2-feed-forward-a-late-idea.yaml`: 8 cases that run nothing

## cases-15

- `se/tests/cases/i2/story-15-share-for-review-and-discuss-in-a-call.yaml`: 11 cases that run nothing

## cases-int (waits for: `2962` joined)

- `se/tests/cases/i2/integration.yaml`: 32 cases that run nothing

## lists

`se/tests/contracts/known.txt`, and `noTestYet` in `se/internal/checks/own_test.go`.
