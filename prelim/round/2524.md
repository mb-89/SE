---
id: CK2.2
template: work-item
template_version: 2
group: CK2
in: []
kind: feature
element: Checks
serves: ["F31.a", "F31.b", "F31.c", "F31.e", "F57.a"]
blocked_by: []
where: ["se/internal/checks/nodes.go", "se/internal/checks/graphrules.go (new)", "se/internal/checks/owner.go", "se/internal/checks/suspect.go", "se/internal/checks/check.go", "se/internal/checks/rules.go", "se/internal/checks/module.yaml", "se/internal/checks/trace/ (deleted)", "se/internal/cli/line.go", "se/internal/work/state/holds.go", "se/process/chapters/holds.cue", "se/cmd/se/testdata/unreached.yaml", se/internal/checks/, se/internal/items/, se/internal/errid/, se/internal/msg/contracts.cue, se/internal/msg/kit/fixtures/, se/tests/cases/, ch7/i2/, prelim/design-input/]
refs: ["ch6/i2/packages.yaml", "#2526: it takes over the backlogged branch", "#2527: it takes over the change request in the trace", "#2442 and #2569: closed, their part on the trace of a project is here"]
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: "a new warning for a test that names no requirement; /se:status S lists each missing link; a step of a chapter accepts a backlogged item, and step 5.6 asks for each quality requirement"
estimate_min: 110
---

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-20 | Sweep |  | Moved into the work item template (RUN3). |
| v2 | 2026-12-21 | Design |  | Wrote the Design of CK2.2: per-language test readers, a per-requirement Branches view, the trace.test-not-requirement warning and a traced sample project for F31.b. |
| v3 | 2026-12-21 | Fix |  | O2 ties each check to its 6.5 verification sentence, or writes a new one. |
| v4 | 2026-12-21 | Design |  | The Design ties its test to F31.b, names both branches and the inspected file's form, and the card is now template version 2 so the O2 check applies. |
| v5 | 2026-12-22 | Design |  | One trace stays, the one in use; what is left is the warning for a test that names no requirement. |
| v6 | 2026-12-22 | Design | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Takes over from #2442 and #2569: the warning for a requirement that nothing serves, and the list of what each part serves. |
| v7 | 2026-12-22 | Fix | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Put right against the spike of work/CK2.2: the list `cross_cutting` of the plan, the field `kinds` of `items/ids`, and the dead links that the rule finds in SE's own pages. |
| v8 | 2026-12-24 | Design | session:session_01HPuFoJwz6Wc4THkgZTtyWc | Reworked from your notes: no warning for a requirement without a design, code or test, because the gates ask for that; the list stands in `/se:status S`; one finding has a part per test; CH2 and CH6 in plain words. |
| v9 | 2026-12-24 | Build | session:session_01HPuFoLEZmtoqki9KNAYMdt | Built on work/CK2.2 with main merged in: the parts of a finding, the list under S, the backlog at a gate and step 5.6. |
| v10 | 2026-12-27 | Rework | agent | Result shorter; steps of join named |

# CK2.2 Test branch

## Overview

Goal: you see each link that is missing between requirements, design, code and tests, in one list.

The trace is the chain from a story to a requirement, to the design, to the code and to the tests. Each part names the
part above it. A test does it with a comment line, such as `serves: R1`.

SE holds two programs for the trace today. One is in use. The other is older, and no command reaches it. This issue
deletes the older one, and adds what the one in use lacks.

**What you will see**

- **A test without a requirement** is a new warning, `trace.test-not-requirement`. It gives one finding per file, and
  each test is a part of it, as a requirement has its parts a, b, c.
- **A link to an ID that does not exist** is named also when the same line holds a good one. Today SE is silent then.
- **`/se:status S` lists the links that are missing.** S is the count of the specification issues in the status bar. Today
  the command gives the count and no list, and the count leaves out what serves nothing. The list looks like the one of
  `/se:status W`.
- **`se check --trace` also shows each design item with the requirements it serves.**

Example of the list:

```
S03  specification issues: trace errors, suspects, unneeded items; more: the findings below
     chk-100  tests/test_fee.py:6: 2 tests name no requirement; remedy: write above each test the comment line serves: <id>, with the ID of its requirement
       a. test_lost (serves D1)
       b. test_free
     chk-028  tools/clean.py: tools/clean.py has no serves line; remedy: ...
```

The numbers are those of the rules, as `/se:status W` shows them. `se help chk-100` tells more.

**What is no warning any more**

The last design had a warning for a requirement that has no design, code or test yet. It is gone. Each level names only
the level above it, so a missing part below is no error while the work goes on.

It counts at a gate. The steps of the process do most of this today. For example, step 5.5 does not end while its text
leaves out a functional requirement. The gate of chapter 5 opens only when its steps are done. Two things are missing
there, and this issue adds them:

- A requirement in the backlog is still asked for today. It will count as answered.
- No step asks for the quality requirements, such as Q3. Step 5.6 will ask for each of them.

You can switch the new warning off or change its level, like each other rule. Two help entries go, because nothing
reports them: `trace.orphan` and `trace.unknown`.

Outcome: `/se:status S` lists each missing link upwards, and a gate opens only when each requirement due there is done or in the backlog.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| O1 | Is it one thing? | yes | | "Show each missing link between requirements, design, code and tests." |
| O2 | Which checks show it is done? | yes | | F31.b, "Inspection of a traced sample project": `TestASampleProjectShowsBothBranches` runs `se trace` for each requirement of the sample project and compares the text with a file that the person inspects. It shows the design branch and the test branch. `TestATestThatNamesNoRequirementWarns` has one case per line of the list in Design 2 (F31.b). `TestTheWarningGoesWithItsCause`: after the edit that adds the ID, the finding is closed (F31.b). `TestTraceListsWhatEachDesignItemServes`: the links of the sample project equal the expected ones (F31.a). `TestStatusListsTheSpecificationIssues`: an untraced file and an untraced test stand under S once each, and the count equals the number of things listed (F31.c). `TestEachUnknownIDIsNamed`: beside a known ID an unknown one is named, a backlogged one is not, and neither is an ID of a kind that the project does not hold (F31.e). `TestAStepAsksForWhatIsDue`: a step is not done while its output leaves out a requirement due there, and it is done once the requirement is named or in the backlog (F57.a). `TestARequirementAloneIsNoFinding`: a requirement with no design, code or test gives no finding (F57.a). |
| O3 | Do the run flags follow the criteria? | yes | | Design and Implementation run in an API session: nothing needs the person while they run. Neither is trivial: a new warning can stop a release, a step can ask for more, and a package goes. |

Bottom line: one trace stays, S lists each link that is missing upwards, and what is missing downwards is asked at the gate.

## Design

**What a rule name means.** `trace.nothing` (chk-028) is a warning SE has today: this file names nothing that it serves. Its old
name was `trc-001`, and the last design used that name. The new rule is its neighbour: this file has a link, but one of
its tests names no requirement.

**1. One trace.** The trace in use is `se/internal/checks/nodes.go` with `ripple.go`, `suspect.go` and `owner.go`. The
folder `se/internal/checks/trace/` is deleted whole, with its test data. With it go:

- its line `CK2.2 #2524` in `se/cmd/se/testdata/unreached.yaml`,
- the entries `trace.orphan` and `trace.unknown` in `se/internal/checks/module.yaml`, whose numbers go into the list
  `gone`, and what is generated from them. The entry `trace.clipped` stays for #2526.

The contract tests of the value `trace/current` stand in the deleted folder. They move to
`se/internal/checks/trace_contract_test.go` (new) and test the writer in use, `publishTrace` in `owner.go`. The example
"the trace after CR-4" is not met by the writer in use, because a change request is no node there. #2527 adds that.

**2. The rule.** `testsWithoutRequirement(g *graph) []Finding` in the new file `se/internal/checks/graphrules.go`. It
reads the graph alone, because only the graph knows the kind of an ID. One finding per test file, as a warning, at the
line of the first such test. What a test names, and whether that is a finding:

- a requirement, alone or with other IDs, or a part of it (R1.a) -> no.
- only items of a known other kind: a design item, a story, a use case -> yes.
- nothing, and its file has a `serves:` or `traces:` line -> yes.
- only an ID that the project does not know, or an item of no kind -> no: `trace.nothing` and `nameless` tell of it.
- a use of a contract (`contractUse` in `requirements.go`) -> no: `test.missing` asks for these.
- nothing, and the whole file has no such line -> no: `trace.nothing` tells of the file.

An ID that stands outside every test of a file counts for each test of it, as `testsIn` reads it today.

The texts, in the one shape of a finding:

- cause, first line: "2 tests name no requirement"
- cause, one line per test: "a. test_lost (serves D1)", "b. test_free". After 26 tests one line counts the rest.
- expectation: "each test names the requirement it verifies"
- remedy: "write above each test the comment line serves: <id>, with the ID of its requirement"

The parts are lines of the cause, so the shape of a finding does not change. A reader that shows one line shows the first
(`msg.First`).

**3. The nodes.** `nodesOf` drops a test with no link. It now keeps it when the file has a trace line. A file with no
such line still gives no node, so nothing grows for SE's own tests, more than 2,400. A file in a test folder that holds no
test, such as a helper, gives no node.

The plan `packages.yaml` becomes a node. It serves each requirement in its list `cross_cutting`, so `se trace C5` names
the plan.

**4. Where it runs.** At the two places that keep the looks today: `Owner.look` in `owner.go`, for a running hub, and
`checkRun.looked` in `check.go`, for a check without one. One function keeps and closes the findings of each rule of the
graph. `Owner.answer` adds them to `se check --all` as it adds the looks. #2526 adds its rule to the same list.

**5. The entries of the rule.** One entry in `se/internal/checks/module.yaml`, with the next free number, the name
`trace.test-not-requirement`, the level warning, the texts above and `expects`. The next free number is chk-100 today.
`se/internal/errid/ids_gen.go` is generated anew, and `levels()` takes the rule from there.

**6. What is due at a gate.** Nothing new runs. `Missing` in `se/internal/work/state/holds.go` reads what each step must
name (`names` in `se/process/chapters/holds.cue`). A step with a missing name is not green, and its gate is not ready.
What the process asks for today:

- Before gate 2: a story names each value (step 2.1), and a use case names each story (2.3).
- Before gate 3: a requirement names each use case and each value (3.2).
- Before gate 4: a function names each functional requirement (4.1).
- Before gate 5: a design element names each functional requirement (5.5, 5.6).
- Before gate 6: a work package names each functional requirement and each element (6.4).
- Before gate 7: each functional requirement has the result of its check (7.3).

Two changes:

- `Missing` leaves out an item in the backlog. That is an item whose file says `state: backlogged`, or whose text begins
  with `Backlogged:`. Both are the forms that SE's pages have today. #2526 lets only a person write the first one.
- Step 5.6 names each quality requirement of `ch3/quality-requirements/` too. Its text must walk each quality through the
  elements already; SE did not check it.

**7. The list under S.**

- `publishTrace` fills `orphans` of `trace/current`: each file with an open `trace.nothing`, and each test that
  `testsWithoutRequirement` names. Today it writes an empty list. `Counts` in `se/internal/work/state/writer.go` counts
  them as it is.
- `counts` in `se/internal/cli/line.go` prints under S the open findings of the rules whose name in the register begins with `trace.`,
  in the lines it uses for W and E. Below a finding with parts it prints each part. #2526 and #2527 get their lines there.
- `se check --trace` with no ID gets one more part, `parts(g *graph) []string` in `suspect.go`: "what each design item
  serves:" with one line per item, such as "D1 (docs/design/D1.md): R1, R2". It shows at most `shownReqs` lines and counts
  the rest. Its last line names `se status S` when S is not zero.

**8. Each unknown ID is named (F31.e).** `untraced` is silent today as soon as one ID of the line is known: `holds` in
`se/internal/checks/rules.go` asks only for one. So a link to a deleted item stays unseen beside a good one.
`trace.nothing` now also names each ID of the line that no item has. One finding per file:

- cause: "`docs/design/D4.md: traces to F12, and no item has the ID F12`"
- remedy: "write the ID of the item it serves; or drop the link"

It stays silent where the project holds no item of that kind, such as `DEC-`, because nothing can then tell a wrong ID.
A backlogged item is known: #2526 tells of a link into it. The check asks the item index once for all IDs of a file. The
answer of `items/ids` gets the field `kinds` for it: the kinds of items that the project holds.

Two readings of a page were wrong, and they would give false warnings. A page with a table that compares options defines no
items. A heading with an ID names no list.

The new rule finds dead links in SE's own pages. This issue repairs them: `ch7/i2/packages/CK3.1.md`,
`ch7/i2/research/half-design-input.md`, and `IT1.md`, `LN1.md` and `TF2.md` (new) in `prelim/design-input/`.

**9. The build that exists.** The build on `work/CK2.2` (commit `db2d0988f` and the five after it) fits this design only
in part. It is a start, and no hand-in.

- Fits: parts 1 to 4, but for the parts of a finding, and part 8.
- Must go: the warning `trace.unserved`, and the list "serves nothing" in `se check --trace`.
- Missing: the parts a, b, c of a finding, part 5 in the new register of rules, part 6, and the list under S.
- It conflicts with `main` in 13 files, because the rules got new names there. The build merges `main` first.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| D1 | Are all interfaces named? | yes | | Reads the graph of `se/internal/checks/nodes.go`. Writes findings of the shape `msg.Finding` through `keepAll`, as `trace.look` does. New: `testsWithoutRequirement` in `se/internal/checks/graphrules.go`, `parts` in `suspect.go`. Changed: `publishTrace`, `counts` in `se/internal/cli/line.go`, `Missing` in `se/internal/work/state/holds.go`. No new command and no new setting key by hand: `rule.<id>.on` and `rule.<id>.level` come with the rule. |
| D2 | Does it change a contract? | yes | | The answer of `items/ids` gets the field `kinds` (`se/internal/msg/contracts.cue`). `trace/current` keeps its type; its field `orphans` is filled. `work/state` keeps its type; S counts more. |
| D3 | Which traps could sink the implementation? | yes | | 1. A flood in SE itself: of its 491 test files only `ch6/i2/test_verify65.py` has a trace line, and its ID counts for all its tests. So the test rule stays silent. The pull request shows the number of findings of `se check --all` on SE; it is 0 on `main` today. 2. A small project keeps R1 in `docs/need.md`: an unknown ID is silent there. 3. A helper file in `tests/` looks like one test: the empty name tells it. 4. A test with no link is a node with nothing above it: `se trace`, the looks and `alone` must not change; their tests stay as they are. 5. A finding must close when its file goes: per rule, what is no longer there is closed. 6. The rule is off: then its open findings close, and S does not count them. 7. A part of a requirement (R1.a) counts as known when the project knows the part or, for an item without parts, the item. 8. The owner writes the trace only when a node changed; a file with a new `trace.nothing` can have no node. So a changed set of these findings writes it too. 9. A project with no item gets one folded finding for all its code. It is advice, stays under W, and does not count in S. 10. The count and the list must agree: one test compares them. 11. A project that ended step 5.6 without naming its quality requirements finds the step open again, with the missing IDs named. 12. The exit code of `se check --trace` (`tests.exit`) does not read the new part. |
| D4 | Will the implementation be trivial? | no | | A new rule, one that sees more, a list under S, a change of what a step asks for, and a deleted package whose contract tests move. |
| D5 | Can the implementation run in an API session? | yes | | Go and test data of the repository. Nothing from the person. |
| D7 | Does the module state only things about itself? | yes | | The rule, its help entry and its level stand in the Checks element; `se help` and `se cfg` collect them. What a step must name stands in the process model, and the Work queue reads it. |

### Choices

| ID | Choice | Instead of | Why |
|---|---|---|---|
| CH1 | Keep `nodes.go`, delete the package `checks/trace` | Port the live code into the package | Two programs for one trace break SPOT. Every command uses `nodes.go`; nothing uses the package. |
| CH2 | A test file with no link at all gets one warning, the one SE has today. The new warning is only for a file that has a link, but not for each test. Example: `test_fee.py` has `serves: R1` above `test_max` and nothing above `test_free`. The new warning names `test_free`. A file `test_other.py` with no `serves:` line gets only the warning of today, `trace.nothing`: "test_other.py has no serves line". | Both warnings for a file with no link | One missing thing, one warning. About your question: `trc-001` is the old name of `trace.nothing`. It does not fail everywhere: `se check --all` on SE gives 0 findings today. My old text meant that the new warning would hit nearly each test file of SE, because 490 of the 491 have no `serves:` line. SE accepts these files because they stand in the folder of a module, and the module is their link. |
| CH3 | One finding per file, and each test is a part of it: a, b, c | One finding per test | You asked for the parts. A file is repaired in one edit, and no test is hidden behind "and 3 more". |
| CH4 | Keep the agreed name `trace.test-not-requirement` | A name like `trc-003` | The name was in the design you saw. |
| CH5 | A test that names a use case or a story warns | Let it count | F31.b says "the requirement it verifies". A test may name both. |
| CH6 | There is one sample project, not two. It is a tiny invented program that works out the price for parking a car, and it stands only in SE's own tests. R1 there is "a day costs at most 15 euros", D1 is the design of the fee, `fee.py` is the code, and `test_max` tests R1. This issue uses it again and adds one Go test to it. You inspect one text file, with the trace of each requirement. For R1 it says: UC1 above it; D1, `fee.py` and `test_max` below it. | Invent a second sample project for this issue | F31.b asks for the inspection of a traced sample project. This one has every level of the trace already, so a second one would only repeat it. |
| CH7 | CH7: no warning for a requirement that nothing serves yet. The steps before each gate ask for what is due there: done, or in the backlog. | The warning `trace.unserved`, once one requirement is served | Your rule: each level names only the level above it. Between two gates a missing part below is no error. |
| CH8 | The missing links stand in the list of S, `/se:status S`, in the lines of `/se:status W`. `se check --trace` keeps the verdict per requirement and shows what each design item serves. | A list "serves nothing" in `se check --trace` | S is the count for specification issues in the bar, and `/se:status S` is its command. One list in one place. |
| CH9 | A requirement that every package meets stands in the list `cross_cutting` of the plan, and counts as served. | A `serves:` line in each package. | One line says it for all of them. |
| CH10 | A missing link counts in S and in W | Take it out of W | It is a specification issue and also an open warning. The suspects count in S and in E today in the same way. |
| CH11 | Step 5.6 asks for each quality requirement | Leave the quality requirements unchecked | Your rule says all traces due at a gate. Today only the functional requirements are checked. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
|---|---|---|---|---|---|---|

Bottom line: delete the unused trace; the one in use warns of each link missing upwards and lists it under S, and the steps before a gate ask for what is due there, done or in the backlog.

## Implementation

**What it is.** One list of links missing upwards: a test that names no requirement, a file that does not say what it serves, a link that leads nowhere.

**What changes for you.**

- `/se:status S` shows this list; before, it gave only a number. Its warnings can hold up a release. You can switch each kind off.
- A gate now asks for each quality requirement too, so a finished step can open again. It skips what is in the backlog.
- A risk for now: an agent can put something into the backlog, and the gate lets it pass. A separate issue stops that.

**What you decide.** Your yes puts it in and closes this issue. Nothing else to decide.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | yes | | [JOIN: run it again on the joined branch and write its result here. This is the one of `6312ebb54`, before the join.] The `se` built from the branch, in a new project: `se check --all` gave chk-028 twice and [JOIN: chk-100] once; `se status S` printed the list below, S04 for 2 files and 2 tests; `se check --trace` ended with "D1 (docs/design/D1.md): R1" and "4 links are missing upwards: se status S lists them". On SE itself, `se check --all` said "checked [JOIN: 1122] files: 0 findings, 2 rules not checked". `se test`: [JOIN: 1826 of 2427 tests selected, 1724 passed, 102 did not run (not built yet, or they need a real module), none failed]. The JavaScript tests did not run, because jest is not installed. |

### For the builder

**This text goes on the issue only with the new hand-in.** The opening is written for that moment. Before it, the branch is not joined, and nothing here is in `main`. The agent that joins does this first, then takes this paragraph, the list under it and each mark `[JOIN: ...]` out:

1. Merge `main` into `work/CK2.2` (`6312ebb54`). A dry join with `main` 35419b6d7, and with `provisional/all-decided` bcfff442f, stops in one file: `se/cmd/se/testdata/unreached.yaml`. Is #3030 in `main` by then (tried with 7f34bfc6a)? Then it stops in five more: `owner.go`, `rules.go` and `run.go` of `se/internal/checks/`, `trace/design.go` there, which stays deleted, and `se/internal/items/requirements.go`.
2. Solve `unreached.yaml`. Keep the two new lines of the comment from `main`, and `most: 423`. Take the entry "CK2.2 #2524" off. This issue deletes 14 functions that nothing called (423 became 409). `main` now writes such a change as an entry of its own, such as `{card: "CK6.1 #2542", more: -1}`. So write `{card: "CK2.2 #2524", more: -14}`; `TestEveryPartIsReached` says whether the number holds.
3. The number of the rule. chk-100 is the next free one on `main` 35419b6d7, and nobody has it there. #2916 (`test.link`, `work/CK3.6`) and #2903 (`retro.tracked`, `provisional/2903-now` and many of the provisional branches) have it too. The first that goes in keeps it. Is it taken at the join? Then take the next free one in `se/internal/checks/module.yaml`. It also stands in `se/internal/cli/line_test.go`. Generate `se/internal/errid/ids_gen.go`, `se/internal/msg/kit/fixtures/settings/all-defaults-from-manifests.yaml` and `se/internal/settings/testdata/same-values.json` again. With #2916 in first, these three and `module.yaml` stop the join, and for nothing but the number.
4. Run `se test` and M1 again, push the branch, and hand in.

What the list looks like, on a small project with one design, one test file and one tool ([JOIN: chk-100] is the new warning):

```
S04  specification issues: trace errors, suspects, unneeded items; more: the findings below
     chk-028  docs/design/D1.md: docs/design/D1.md: traces to R9, and no item has the ID R9; remedy: ...
     chk-028  tools/clean.py: tools/clean.py has no serves line; remedy: ...
     [JOIN: chk-100]  tests/test_fee.py:1: 2 tests name no requirement; remedy: ...
       a. test_lost (serves D1)
       b. test_free
```

- Sent back on 27 December: "What is out of date: You blessed the design. The built result no longer joins main, and its new error number chk-100 is also used by #2916." "To do: Join main, solve unreached.yaml, take the next free number after chk-100 if #2916 goes in first, generate the ID files again and hand in again." An agent wrote both. [JOIN: take the rest of this point out.] The four steps above do it. New here: #2903 has the same number, and the join is larger once #3030 is in.
- What was built: the warning `trace.test-not-requirement`, the names of unknown links, the list under S, `se check --trace` with what each design item serves, and the two changes at a gate. The older trace is deleted.
- CH12: the two later fixes of the earlier build on `provisional/dev-next` stay out (`2c56a9d0`: a test with no line in a module is silent; `d896926b`: an item with its own file wins), instead of bringing them over: they answer a flood that needs work which is not on `main`. Here SE gives 0 findings without them, and the first one changes what was blessed.
- CH13: `se check --trace` shows "no requirement" for a design item that reaches none, instead of a separate line that lists those items: the Design asks for one line per item.
- CH14: `se check` shows the first line of a finding, and the parts show under S, instead of all parts on the line of `se check`: the Design says that a reader that shows one line shows the first.
- For #2526 (the backlog): the help entry `trace.clipped` stays for it. `Requirement` has the field `Later` here, for a text that begins with "Backlogged:"; #2526 keeps that name. It also brings what the third point of the opening lacks: until then nothing refuses an agent that writes such a mark.
- For #2527 (what nothing needs any more): this build writes what lacks a link into `orphans` of `trace/current`. #2527 moves that into a list of its own, `bare`; #2516 does it if it comes first. A change request is no node of the trace before #2527. The branch also holds `cae40e3ba`, which #2527 asks about: it reads a row that begins with "Backlogged:" as out of the work.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | Four files outside `where` change: `se/internal/msg/line.go`, `se/internal/cli/line_test.go`, `se/internal/work/state/holds_test.go` and `se/internal/settings/testdata/same-values.json`. | The first gets one name that two parts share. The next two test what the Design changes. The last one is generated from the rules. |

Bottom line: each link that is missing upwards is listed under S, and a gate asks for what is due, done or in the backlog.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Half went into the merge of main and the missing parts, half into waiting for `se test`. Lost: one run that my own time limit stopped, and a broken script edit of `ripple.go` that I restored from Git. [JOIN: add the join.] |
| F2 | What did you decide without a person, and how sure are you? |  | CH12: medium. CH13: high. CH14: medium. They stand under "For the builder" now. |
| F3 | Was the autonomy right for this package? |  | Yes: the design was blessed with every choice, and nothing needed the person. |
| F4 | What went badly, each with its moment in the log? |  | The merge of main: 13 files in conflict, because the rules got numbers. First `go test` call: refused by the guard tests.direct. First full `se test`: stopped by my time limit. `TestSettingsRefusalShowsItsID` failed once on a progress line: now card #3031. |
| F5 | What took the longest, and why? |  | The test runs: the merge touched about 600 files, so `se test` selected nearly each test. |
| F6 | Which tool did you wish for, and where does it belong? |  | A run of `se test` that takes the failed tests alone, in `se test`. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | The stop hook asked for a commit while the tests still ran, so one commit on the branch is work in progress. A hook that waits for running background work would stop that. |
| F8 | Start, stop, keep, more, less. |  | Keep: the named tests in row O2. Less: long-lived branches across a change of the rule numbers. |
| F9 | Anything else? |  | none |

Bottom line: the build fits the blessed design, and most of the time went into the merge and the test runs.
