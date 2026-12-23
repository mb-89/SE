# Five cases of Story 7 that wait for a build

One of the six cases runs now: the overhaul that is due (`S7.u6.e1`). Each of the others lacks a part of what its line promises.
Three belong to an open issue, and two need a new card.

## A step of the process has a time in the log (S7.u1)

**Issue:** The retro knows the time of each step and the guidance that nobody loads (#3014)

- **What.** The line says that SE logs each step with its time and its commands. The operation log `.se/op.log` has each `se` command
  with its time. No part of SE writes which step the agent works on. So every retro says "the time per step of the process: not checked,
  no step has a log". The reader is there already: `Measure` in `se/internal/learn/retro/measure.go`. Only its lines are missing.
- **For whom.** A person who reads the retro and wants to know which step of their project cost the most.
- **How big.** Small to medium. One part writes a line with the step when a session starts it and when it ends.
  A second line gives its tokens: `PerStep` and `LogLines` in `se/internal/agent/transcript.go` make it, and nobody calls them.
- **Look first at #2905.** The list of unreached parts gives these two functions to it. But its design builds only in se-flow, and it says that
  it does not change the retro of SE. So it does not close this gap.
- **Proposal.** Build it as a card of its own, and move the two functions to that card. If the shares by kind of work are enough
  for the owner, drop the promise in the story and delete `Measure`, `PerStep` and `LogLines`.

## The notes of a worker become its field report (S7.u3): #2517

**Issue:** PS5.3 Notes before a gate (#2517)

- **What.** The collector that wraps the notes of a worker is written and has its tests (`TestPackageCollectIsFieldReport` and
  `TestPrivateTermNeverLeaves` in `se/internal/learn/notes`). No program starts it, so nobody answers `notes/collect`. The notes of a
  session do stay private until a gate or a retro; that half holds.
- **For whom.** A person who lets workers build, and wants to read what each one learned.
- **How big.** Small, if it is still wanted: start the collector in `se/internal/learn/part.go`, and ask it when a worker hands in.
- **Proposal.** #2517 names the collector, but its own work is the gate. In a project with se-flow the worker writes the field report into
  its issue. So decide there: start the collector for projects without se-flow, or delete the part for a package.

## The retro reads the field reports (S7.u4.e2): #2834

**Issue:** BAT5 se retro starts the batch workflow (#2835)

- **What.** The report names the notes, the costliest steps and its own link. It does not read the field reports. It says so under
  "Not checked", as each one stands in an issue on GitHub.
- **For whom.** A person who reads one retro in place of every issue.
- **How big.** It is the work of #2834, which reads the issues on GitHub. #2835 starts it from `se retro`.
- **Proposal.** No new card. Let #2835 write this case, because it joins the two reports.

## A blessed decision becomes an issue and then a tool (S7.u5.e1): #2614

**Issue:** LN2.4 Bless and build (#2614)

- **What.** The first part holds: `TestTheAnswerIsThePersonsOnTheIssue` in `se/internal/app/retro_test.go` proves that SE reads the answer on the
  issue and keeps its words. SE then only tells the agent to write the issue. No test shows that this issue exists and waits for a bless.
  A tool file of the project cannot name the step that it replaces: `se/internal/toolfile/load.go` writes a fixed text there.
  Only a module with a manifest can name it.
- **For whom.** A person who blessed a tool, and expects that the agent then uses it.
- **How big.** Small for the tool file: one more field, which the guard reads as it reads that of a manifest. The way through the issue needs a run with
  a real agent and se-flow.
- **Proposal.** Give the field to #2614. Its brief tells the agent to name the step under `replaces:`, which works for a module only.

## The overhaul names guidance that nobody loads (S7.u6.e2)

**Issue:** The retro knows the time of each step and the guidance that nobody loads (#3014)

- **What.** The overhaul proposes commands that nobody ran and rules that never fired, each with its evidence. It never proposes guidance. SE keeps only
  the newest step of a session, so it cannot say which guidance nobody loads. The report says that under "Not checked".
- **For whom.** A person who pays for each page that an agent loads, and wants to drop what helps nobody.
- **How big.** Small. SE keeps a count for each page that a step loaded. The overhaul proposes those with none in 90 days, as it does for commands.
- **Proposal.** #2906 leaves this gap open on purpose, and no issue closes it. Write a card for it, beside #3010, which does the same for commands.
