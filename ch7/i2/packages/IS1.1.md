---
id: IS1.1
title: Issues from the cut
group: IS1
kind: tool
serves: [IF6.b, DEC-9d]
in: [SP4]
where: [se/internal/issues/write.go]
---
# IS1.1 Issues from the cut

## For the person

You bless these points. Everything after this list is technical and mine to decide.

1. **What SE does:** `se issues write --repo <owner/name>` reads the cut (`ch6/i2/packages.yaml`) and makes one
   issue per package in the protocol of the cockpit (CP1). Without `--write`, it only prints what it would change.
2. **Where it writes:** you name the repository each time; there is no default. It never changes an issue it did
   not make. Your queue in `mb-89/se-sandbox` (issues #5 to #23) stays as it is. You decide which repository gets
   the iteration-2 queue: `mb-89/SE` (my proposal) or the sandbox.
3. **Repeat runs are safe:** a second run with no change in the plan writes nothing. A changed package text goes
   into its issue only before you bless the design input. After your bless, SE never changes it; the run lists it.
4. **A package that leaves the plan** (like SP9): if no work started, SE closes its issue as "not planned", with a
   comment and the label `se:dropped`. If work started, SE leaves it open and lists it for you.
5. **Cost:** a first run of the 238 packages makes about 620 writes. GitHub allows 500 content writes an hour, so
   the run takes a bit more than one hour and goes on by itself after the pause. 500 packages take about 2 hours. A
   repeat run with no change writes nothing and costs about 230 reads of 5,000 an hour.
6. **Token:** the command reads a GitHub token from `GH_TOKEN`, with issues read and write on that repository. The
   cockpit's token is enough. Risk: one door test writes to `mb-89/se-sandbox` with the label `se:iter-test`, which
   goes past DEC-U40 (no test on GitHub). The sandbox exception of SP4's bless covers spikes only.

## Bottom line

A Go package `se/internal/issues` turns the cut into issues through a small port with five calls. A fake port runs
every normal test in memory. A thin REST door in `se/internal/io/github/` is the only code that meets GitHub. The
package finds each issue by a hidden marker with the package ID. So a repeat run changes nothing, and the cut never
adopts an issue it did not make. It creates all issues first, in plan order, then the blocked-by links. Writes go at most one a
second, and a refused write stops the run with a time to go on.

## What the package does

- Reads the cut and the package files. For each package, it makes the body: the file `ch7/i2/packages/<ID>.md` when
  it exists, else a body made from the card.
- Checks the bodies before any write. A body above 65,536 characters (DEC-U43 size rule) refuses the whole run and
  names the package to split. Nothing is written.
- Lists the issues of the iteration once. Matches them to packages by the marker.
- Makes sure the `se:` labels exist. Creates missing issues in plan order. Updates titles and bodies where the rule
  allows. Then sets and removes blocked-by links. Then closes the issues of dropped packages.
- Prints a report: created, updated, linked, unlinked and closed issues. Then the items for the person: changed
  after bless, dropped after start, foreign issues with a package ID, duplicates.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | A Go package `se/internal/issues` (`write.go`, `body.go`, `port.go`, `fake.go`) behind the port `issues.Host`. The `se issues write` subcommand in `internal/app` calls it with the real door. No hub name, no hub message. | The door decision for elements is open (DEC-U44 reworked). A plain library behind a port moves into any module shape later without change to its logic. | A hub element now: it would fix an answer the person has not given. |
| D2 | `issues.Host` has five calls: `List(labels)` (all states, all pages), `Create(title, body, labels)`, `Update(number, title, body, labels, state, reason)`, `Links(number)` with `Link` and `Unlink`, and `EnsureLabel(name, colour, text)`. | Only what IS1.1 calls (brief: build a port only when your package calls it). | VC3.1's `host/issues` contract: its `assume` has only `read` and `write` of a body (finding F1). Waiting for VC3.1: it is not in this card's `in`. |
| D3 | The real door is `se/internal/io/github/plan.go`: `net/http` to `api.github.com`, REST version `2022-11-28`, token from `GH_TOKEN` (else `GITHUB_TOKEN`), no local HTTP cache, `If-None-Match` on list reads. It reads the body length back after each write. Its test runs against `httptest` on loopback. | Only doors meet the world. `httptest` tests the HTTP shape with no network. SP4 findings 2, 4 and 6. | `gh api` through the programs door: a second program to install on the person's machine, and the door test would need `gh`. |
| D4 | Each body starts with one hidden line: `<!-- se:package {"v":1,"id":"IS1.1","iter":"2","cut":"<sha256>"} -->`. `cut` is the SHA-256 of the body text after this line, as IS1.1 wrote it. The issue is found by `id` and `iter` in this marker, never by its title. | GitHub hides an HTML comment, as in CP1's answer line. A title can change by hand. The hash tells IS1.1's own text from a text that a worker or the person wrote. | The title prefix: a person's issue with the same prefix would be adopted. A local state file of issue numbers: lost with the clone, and not shared. |
| D5 | An issue with the iteration label and a package ID in its title, but without a marker, is foreign. IS1.1 never writes to it, and lists it. For its package, IS1.1 creates no second issue and the run ends with a non-zero code. | It protects the person's live queue (#5 to #23 in the sandbox). Two issues for one package would split the queue. | Adopt it: a silent change to an issue a person may be working in. |
| D6 | Labels at create: `se:package` and `se:iter-<n>`. IS1.1 never sets or removes a state label (CP1 protocol). `<n>` comes from the cut's folder (`ch6/i<n>/`); `--iter` overrides it (tests use `test`). | The worker, the dispatcher and the cockpit own the state. | IS1.1 sets the first state: the protocol says "no label" is "ready" or "blocked". |
| D7 | `EnsureLabel` creates a missing `se:` label with a colour and a description (CP1 finding 2). It never changes an existing label. The set: `se:package`, `se:iter-<n>`, `se:dropped` and the nine state labels of CP1. | The person may have changed a colour. Labels that the cockpit adds would get GitHub's default colour. | Overwrite colours on each run: a write per label per run, and a change the person did not ask for. |
| D8 | Body: the package file as it is, front matter included. Without a file, the body is made from the card: title, `do`, `out`, `in`, `serves`, `test`, `where`, `open`, as a short list. A card body has no "For the person" section. | The issue shows what the worker starts from. CP1 shows "No summary" only for items that wait for the person; a card waits for no one. | A branch line in the body (the hand-made writer did this): the branch is the dispatcher's choice (WQ3), not the cut's. |
| D9 | Body update rule. IS1.1 writes a new title or body only if both are true: the issue is open with no state label or with `se:design`, and the body after the marker still has the hash `cut`. Else it writes nothing and lists the issue: "changed after bless" or "body owned by the worker". | Before the bless, the text is IS1.1's. From `se:wait-input` on, the person reads it and CP1 binds the answer to the body's hash. A worker's own text must not be overwritten. | Update up to `se:wait-input`: the person may read the old text while it changes. Never update: a fixed card error would stay in the queue. |
| D10 | Order: check all bodies, list, ensure labels, create all missing issues in plan order, update, then links, then close dropped issues. Before the links, IS1.1 lists again until every created issue is visible, at most 10 tries, 2 s apart (clock port). | A link needs both issue numbers. The issue number is the plan order (CP1). SP4 measured up to 7.7 s from a write to a changed list. | Links per issue as it is created: a blocker later in the plan has no number yet. |
| D11 | Links: the wanted set of an issue is the card's `in`, mapped to issue numbers. IS1.1 reads `Links` for every issue it did not create in this run whose wanted set or `total_blocked_by` is not zero. It adds what is missing. It removes a link only if the blocker is an `se:package` issue of the same iteration. | `in` is the plan. A person's link to an issue outside the plan stays. SP4: the summary lags, the link read does not. | Compare counts only: a swapped `in` with the same count would stay wrong. Keep the links in the marker: the marker cannot change after the bless. |
| D12 | Dropped package (an issue with a marker of this iteration, whose ID is not in the cut). If it is open with no state label: unlink it, add `se:dropped`, write one comment ("left the plan"), close it as `not_planned`. If work started, or it is closed: do nothing and list it. | No silent change to work in progress. The label lets CP1 and WQ2 tell "dropped" from "merged" (finding F2). | Close all dropped issues: a worker may be in the middle of it. Delete: REST cannot delete issues, and the history goes. |
| D13 | Duplicates (two issues with one marker ID, from a lost reply or a lagging list): the lowest number stays. A higher one that is open, with no state label, no comment and an unchanged hash, is closed as `duplicate` with a comment. Any other is listed. | A rerun after a lost reply must not leave two issues for one package. Only a pristine copy is safe to close. | Refuse the run: the person must clean up by hand what SE made. |
| D14 | Pace: at most one write a second, from the clock port (fake in tests). A 403 or 429 gives a wait time (`Retry-After` or `x-ratelimit-reset`). Up to 15 minutes, the run waits and goes on. Above, it stops, prints the time to go on, and ends with a non-zero code. A rerun goes on where it stopped (D4). | GitHub's documented secondary limit: 80 content writes a minute and 500 an hour. A first cut passes 500. | Writes as fast as possible: GitHub blocks the token for a time, also for the cockpit. Parallel writes: the documented limit says no. |
| D15 | Dry run is the default. `--write` writes. The dry run reads (list, links) and prints each write it would make, with the count. | The person sees a run's effect on a live queue before it happens. | Write by default: an error in the cut goes straight to the person's queue. |
| D16 | The cut checks of IS1.1 are only those it needs to write: unique IDs, each `in` names a package of the cut, body size. A cycle and the other plan checks are PL1.1's. | No second plan checker. `cut64.py` already refuses a cycle. | Run all plan checks here: PL1.1 owns them and reads the issues IS1.1 writes. |

## Rate cost

Calls are REST points of the primary limit (5,000 an hour for a person's token). Writes also count against the
documented secondary limit of 500 content writes an hour. The numbers for 240 come from the cut: 238 packages, 370
`in` links between them, 226 packages with at least one link. The numbers for 500 scale by the same ratios.

| Run | 240 packages | 500 packages |
|---|---|---|
| First run: list (100 a page), labels, creates, links | 3 list pages, 1 label list, 12 label writes, 238 creates, 370 links: about 625 points, 620 writes. Pace: about 65 min (500 writes, a wait to the end of the hour, then 120). | 5 list pages, 1 label list, 12 label writes, 500 creates, about 780 links: about 1,300 points, 1,292 writes. Pace: about 2 h 10 min. |
| Repeat run, no change | 3 list pages, 1 label list, about 226 link reads: about 230 points, 0 writes, about 1 min. | About 480 points, 0 writes, about 2 min. |
| Repeat run, one package changed | The repeat cost, plus 1 to 3 writes. | The same. |

The run says the cost before it writes: the dry run prints the count of writes and the expected pauses.

## Ports and message types

- `issues.Host` (D2), new, with the fake `issues.Fake` in the same package. The fake keeps issues, labels and links. It
  logs each write with its clock time, can delay new issues in the list, and can refuse a write (403 with `Retry-After`).
- `sio.Files` reads the cut and the package files. The clock door (`se/internal/io/clock`) paces the writes.
- No hub name and no message type: the card has no `names`, and D1 keeps the hub out.

## Tests

Element tests (`se/internal/issues/write_test.go`, fake host, fake clock, cut and package files from `testdata/`, so
no test depends on files that other packages add):

- T1 `TestCutRoundTrips` (the card, in memory): a cut of 8 packages, with a file for some and a card for the others,
  is written and read back. Each package has one issue: title, labels, marker, body and blocked-by links equal the
  cut.
- T2 `TestSecondRunWritesNothing`: a second run on the same cut makes 0 writes.
- T3 `TestFoundByMarkerNotTitle`: a title changed by hand is found and set back (no state); a body hand-edited
  is not overwritten.
- T4 `TestForeignIssueIsNotTouched`: an issue `IS1.1 ...` with `se:iter-2` and no marker gets 0 writes. The run
  creates no issue for IS1.1, lists the foreign issue and ends non-zero.
- T5 `TestDroppedPackage`: dropped with no state: unlinked, labelled `se:dropped`, one comment, closed
  `not_planned`. Dropped with `se:build`: 0 writes, listed.
- T6 `TestBodyUpdateRule`: a changed file updates the body with no state and with `se:design`. With
  `se:wait-input`, `se:input-blessed` or closed: 0 writes, listed "changed after bless". With a worker's text: 0
  writes, listed.
- T7 `TestCreatesBeforeLinks`: in the write log, every create comes before the first link.
- T8 `TestTooBigRefusesTheRun`: a body of 65,537 characters refuses the run before any write and names the package.
  65,536 characters pass. Characters, not bytes (2-byte text).
- T9 `TestLinksFollowTheCut`: an `in` added gives a link; an `in` removed removes the link; a link to an issue
  outside the plan stays.
- T10 `TestPaceAndSecondaryLimit`: writes are at least 1 s apart on the fake clock. A 403 with a short `Retry-After`
  waits and goes on. A long one stops with the time to go on; a rerun finishes the cut.
- T11 `TestDuplicateAfterLag`: with a list lag, a rerun right after a lost reply finds two issues for one ID. The
  pristine copy is closed `duplicate`; a touched copy is listed.
- T12 `TestLabelsEnsured`: missing `se:` labels are created with a colour; an existing label is not changed.
- T13 `TestDryRunWritesNothing`: without `--write`, the fake log has 0 writes and the report counts the same writes
  as the real run.
- T14 `TestRateCost`: a synthetic cut of 240 and one of 500 packages, with the link ratio of the real cut. The call
  and write counts stay within the table above.
- T15 `TestRealCutFits` (invariants only): every package of the real cut has a body below the limit, or the run
  refuses and names it. It asserts no count of files.

Door tests (`se/internal/io/github/plan_test.go`):

- R1 `httptest` on loopback, no network: headers (version, token, no cache), paging by `Link`, weak and strong
  ETags, the length read back, a 403 with `Retry-After`.
- R2 only with `SE_REAL=1` and `SE_SANDBOX_REPO` set: a cut of 5 packages round-trips through the sandbox with
  `--iter test`. A guard refuses any repository but the one named, and any write to an issue without
  `se:iter-test`. At the end it closes only its own issues (marker with `iter` `test`).

## Open

- **Into a module.** When the person decides the door question (DEC-U44 rework, HUB1.4), `internal/issues` stays the
  logic. The module gets the `Host` port as a door from the hub and the hub's clock.
  The subcommand becomes a manifest command (MF1). The `httptest` door becomes VC3.1's adapter. No logic changes.
- **F1, for VC3.1.** The `host/issues` contract (`assume: op read|write, number, body`) has no create, labels,
  links or close. VC3.1 needs a contract change to carry IS1.1's port. I do not change `contracts.cue`.
- **F2, for CP1 and WQ2.** `se:dropped` is new in the protocol. The cockpit counts a closed issue as done; it should
  not count one with `se:dropped` or `state_reason` `not_planned`.
- **F3, for IS1.2.** The worker keeps the marker line unchanged when it writes the body. Without it, the next cut
  finds no issue and lists the package as foreign.
- **F4, for PL1.3.** A body above half the limit at the cut has little room for the output. IS1.1 warns above
  32,768 characters; PL1.3 may want the same warning on the card.
