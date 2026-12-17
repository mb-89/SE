---
id: CP1.7
title: One word for yes, Bless
estimate_min: 90
---
# CP1.7 One word for yes, Bless

Outcome: the person says yes with one word, Bless, to a design input and to a design output alike. No page, help
text, label or helper of SE says "accept" for that yes.

## For the person

- **What you bless:** the cockpit says "Bless" and "Blessed" on both tabs. "Design outputs: accept the result"
  becomes "Design outputs: bless the result". The output button says Bless. The answer comment says
  "**Blessed** (design output)".
- **The label:** `se:accepted` becomes `se:output-blessed`. The stage stays in the name, as in `se:input-blessed`.
- **Your decision at bless: one rename in GitHub.** After the merge, the integrator renames the label once per
  repository: `PATCH /repos/<owner>/<repo>/labels/se:accepted` with `new_name: se:output-blessed`. In mb-89/SE,
  99 issues have the label (7 open). One rename moves all of them at the same moment.
- **No gap:** the cockpit and the helpers read both names as one state before the rename. So the cockpit never
  shows an item differently while the names change. A second, small commit then removes the old name.
- **Rejected:** relabel each issue (about 200 writes, both labels on an issue for minutes); rename first (the 1.6
  cockpit then does not know the new name); keep `se:accepted` (you asked for one word).
- **The integrator's comment** becomes "Blessed by the integrator (DEC-U76): ". DEC-U76 reads "blesses an output".

## Where "accept" is today

Only the yes to a design stage changes. "Accepted" as the reason of an old decision record, the HTTP header
`Accept`, "acceptance test" and the retro act `retro/accept` stay. They are other words (see Findings).

### The cockpit (`tools/cockpit/cockpit.html`)

- Labels: `STATES`, `ANSWERED`, `AFTER.output`, `classify`, the row state words, `tabOf`, the order rank, the
  ticket tab. Each tests for `se:accepted`.
- Integrator record: `INTEGRATOR = 'Accepted by the integrator (DEC-U76)'` and `isIntegratorAccept`.
- Words on the page: the part heading "Design outputs: accept the result"; the panel line "Design output: accept
  the result"; the button "Accept"; `HUMAN.output` ("Accepted", "Accepted with changes"), which goes into the answer
  comment.
- Help for the person: "Waiting for you", "Done work never shows" ("an accepted item"), "Bless (or Accept for a
  design output)", "Done work (accepted, ...)".
- Help for agents (the `text/markdown` block): the label table row of `se:accepted`, "the design output is
  accepted", the DEC-U76 paragraph, "Bless (Accept for a design output)", "How an agent reads the answer" step 1,
  the calibration line "one entry per accepted design output", and "What you accept" in the example summary.
- Code names a reader sees in the source: the option `accept` of `gh()`, the local `accept` in the issue reads,
  and comments that say "accept".
- `PAGE_VERSION` is `1.6`; `CACHE_VERSION` is `cp1-16`.

### Other cockpit files

- `tools/cockpit/check.cjs`: the usage comment names `se:accepted`. Its checks are the cockpit's `SEChecks`.
- `tools/cockpit/README.md`: "click Bless (or Accept)".
- `tools/cockpit/test/run.cjs`: fixtures and asserts on "Accept", "accepted", `se:accepted` and the
  integrator text (lines near 82, 161, 194, 514-517, 574-579, 689, 712-715, 1137-1157, 1213-1253, 1330-1331).

### Helpers

- `se/internal/issues/write.go`: `stateLabels()` and `labelSet()` (`se:accepted`, "Output accepted (SE)").
- `se/internal/issues/write_test.go`: lines 243 and 531.
- `se/internal/checks/designoutput/designoutput.go`: the sections "Deviations you accept" and "What Accept means".
  The shape is in `prelim/README.md` (lines 43 and 51) and in `ch7/i2/packages/DI1.2.md`.
- `tools/cards.py`: the docstring, `STATES`, the label of a done package, the `is_done` docstring.
  `tools/test_cards.py` line 109.

### Rules texts

- `ch5/i2/records.md`: DEC-U76 (title, "accepts", "accepted", the record line, "Accepted by the integrator");
  DEC-U51 "(bless, accept, send back)".
- `HANDOVER.md` lines 353-354: "the agent accepts and merges", "blesses or accepts".
- `ch7/i2/night1/brief.md` lines 116 and 118: "blesses or accepts", "the integrator accepts it". The commit
  80acb34 changed only step 4.
- `board-export/work.md` lines 482 and 910 say "accepts the output". This file is an export (see Findings).
- Old package files in `ch7/i2/packages/` (CP1.md, CP1.3.md, CP1.4.md, CS1.md, IS1.1.md) and old reports stay.
  They record what was true then.

## Decisions

1. **New label name `se:output-blessed`.** The card asks for it. Rejected: `se:blessed` (the stage goes out of the
   name, and the tab must then come from elsewhere).
2. **Read both names first, then one rename, then drop the old name.** The sequence:
   1. Commit A (this build, merged at output bless): every reader treats `se:accepted` and `se:output-blessed` as
      one state. Every writer writes `se:output-blessed`. All words say Bless.
   2. The person reloads the cockpit. The version check of the 1.6 cockpit offers 1.7.
   3. The integrator renames the label in each repository of the cockpit that has it, right after the merge. If
      `se:output-blessed` exists already (a write came first), the integrator moves the old label to the new one on
      each issue, then deletes `se:accepted`.
   4. Commit B (on this branch, merged after step 3): the readers drop the old name (DEC-U66). The test of the
      change then checks that the old name is no state.

   Why: a GitHub rename changes every issue in one write, and keeps the colour and history. Rejected: relabel
   each issue; rename before the merge; write the old name until the rename (a 1.7 write after the rename would
   then make a new `se:accepted` label).
3. **One state with two names.** The readers map the old name to the new one before any other check. An issue
   with both names has one state, not "two state labels". Where: `SEChecks` in the cockpit (so `check.cjs` too),
   `stateLabels()` in Go, `STATES` in `cards.py`.
4. **The integrator's comment:** "Blessed by the integrator (DEC-U76): " and one line why. Commit A reads both
   prefixes; commit B reads only the new one. Before commit B, the integrator checks that no open issue holds the
   old label or an old-prefix record as its newest record.
5. **Answer comments stay `act: bless`.** The JSON never said "accept". Only the human line changes:
   "**Blessed** (design output)", "**Blessed with changes** (design output)".
6. **The design output check sections** become "Deviations you bless" and "What Bless means", in Go, the test and
   `prelim/README.md`. Rejected: leave them; the person reads these headings.
7. **The `gh()` option `accept` becomes `media`.** Then a scan of `cockpit.html` finds "accept" only in the HTTP
   header name `'Accept'`. This makes the test simple and strict.
8. **Rules texts change in place:** DEC-U76 (title "The integrator blesses an output that went to plan"), DEC-U51,
   `HANDOVER.md`, the brief. Each change notes "CP1.7". No new record: the person's note is a word change, not a
   new rule.
9. `PAGE_VERSION` is 1.7. `CACHE_VERSION` is `cp1-17`, so a saved 1.6 state with the old name is read again.

## Interfaces

- **Person, through the browser:** Bless, Send back, Park and Comment on both tabs. Bless with text writes
  `bless-with-changes`. Nothing new.
- **Cockpit to GitHub (forge), on Bless of an output:** `POST /repos/{o}/{r}/issues/{n}/comments` with the answer
  comment `<!-- se:answer {"v":1,"tab":"output","act":"bless","body_sha256":"..."} -->` and the line
  "**Blessed** (design output)"; then the labels: remove `se:wait-output`, add `se:output-blessed`.
- **Agent, through `node tools/cockpit/check.cjs <issue.json|-> [<comments.json|->]`:** unchanged. Exit 0 for an
  issue with either label name and a fitting record, until commit B.
- **Integrator, through a GitHub comment:** "Blessed by the integrator (DEC-U76): <why>", and the label
  `se:output-blessed`.
- **Integrator, once per repository at step 3:** `PATCH /repos/{o}/{r}/labels/se:accepted` with
  `{"new_name": "se:output-blessed", "description": "Output blessed (SE)"}`. Answer: the label, 200.
- **SE (Go), `se issues write` (IS1.1):** `labelSet()` makes sure of `se:output-blessed`, colour `0e8a16`,
  "Output blessed (SE)". `stateLabels()` holds it.
- **`tools/cards.py`:** a done package gets `se:output-blessed`.

## Tests

Commit A:

- **T64 (new), no "accept" in the cockpit's words.** Every view and state of the page with the fake (both tabs,
  Buffer, Plan, Problems, help, the answer comments it writes) has no match of `/accept/i` in its text. A scan of
  `cockpit.html` finds `accept` only in the header name `'Accept'`. `check.cjs` problem lines have none.
- **T65 (new), old and new label alike.** Two issues, one with `se:accepted`, one with `se:output-blessed`, each with
  a person's answer. Both are done: not shown, not counted, no problem. The same for an integrator record with each
  prefix. An issue with both names is one state, not a problem. `check.cjs` gives exit 0 for each.
- **T66 (new), the rules say bless.** DEC-U76 in `ch5/i2/records.md` reads "blesses an output" and has no "accept".
  The agent help names `se:output-blessed` and "Blessed by the integrator (DEC-U76): ".
- **Changed:** the output Bless test now finds the button "Bless", the heading "Design outputs: bless the result",
  the comment "**Blessed** (design output)" and the label `se:output-blessed`. The word list of the agent help
  test names the new label and prefix.
- **Go:** `write_test.go` wants `se:output-blessed` in the label set and the states; an issue with `se:accepted`
  counts as that state. `designoutput_test.go` wants the new section names.
- **Python:** `test_cards.py` wants `se:output-blessed` on a done package.

Commit B:

- **T65 changed:** `se:accepted` is no state any more; an issue with it and no other state label is not done.
- **Go:** an issue with `se:accepted` has no state.

Runs: `cd tools/cockpit && node test/run.cjs` prints "all passed"; `gofmt`, `go vet` and `go test ./...` in `se/`;
`python3 -m unittest tools/test_cards.py`.

## Findings and open points

- `board-export/work.md` says "accepts the output" (7.3 and the step table). It is an export of the board. → new
  card: Board says bless for a design output.
- The retro act `retro/accept` (contracts of chapter 6, PG12, LN2.4) accepts a retro proposal, not a design stage.
  → no issue: other act, and chapter 6 contracts do not change here.
- A 1.6 cockpit that stays open after the rename does not know `se:output-blessed`. Its open items with that label
  then show with no state. → no issue: step 2 reloads the cockpit first, and the version check offers 1.7.
- Other repositories in the cockpit list may hold `se:accepted` too. The integrator lists the labels of each
  before step 3. → no issue: part of step 3.
