---
id: CP1.7
title: One word for yes, Bless
estimate_min: 75
---
# CP1.7 One word for yes, Bless

Outcome: the person says yes with one word, Bless, to a design input and to a design output alike. From now on, no
page, help text, new label or helper of SE says "accept" for that yes.

## For the person

- **What you bless:** the cockpit says "Bless" and "Blessed" on both tabs. "Design outputs: accept the result"
  becomes "Design outputs: bless the result". The output button says Bless. The answer comment says
  "**Blessed** (design output)".
- **The label from now on:** a blessed output gets `se:output-blessed`. The stage stays in the name, as in
  `se:input-blessed`.
- **Old things stay as they are (your change at bless):** no label rename in GitHub, no edit of old records, old
  comments or closed issues. The cockpit and the helpers read `se:accepted` as `se:output-blessed`, for good.
- **The integrator's comment** from now on starts "Blessed by the integrator (DEC-U76): ". The old start still
  counts. A new record, DEC-U89, says this; DEC-U76 itself stays.
- **Rejected:** one rename of the label in GitHub (you did not want old things rewritten); relabel each issue.

## Changes at bless

The person blessed the design input with one change (mb-89/SE#2677, "Blessed with one change"): "It's sufficient
if it doesn't have to rewrite old stuff... just from now on, use bless." Applied:

- No rename of `se:accepted` in GitHub. Steps 2 to 4 of the old decision 2 and commit B go.
- The readers treat both names as one state for good, and both integrator prefixes as one record.
- Old records stay. DEC-U76 and DEC-U51 are not edited; a new record DEC-U89 states the word. The card's test
  "DEC-U76 reads 'blesses an output'" becomes "DEC-U89 says the integrator blesses an output (DEC-U76)".
- The board text goes to CP1.8 (mb-89/SE#2729). `board-export/work.md` stays.
- The texts that agents read today change: the brief, `HANDOVER.md`, the cockpit help.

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

- `ch5/i2/records.md`: DEC-U76 (title, "accepts", the record line); DEC-U51 "(bless, accept, send back)". Old
  records: they stay (change at bless).
- `HANDOVER.md` lines 353-354: "the agent accepts and merges", "blesses or accepts".
- `ch7/i2/night1/brief.md` lines 116 and 118: "blesses or accepts", "the integrator accepts it".
- `board-export/work.md` lines 482 and 910 say "accepts the output". It goes to CP1.8 (mb-89/SE#2729).
- Old package files in `ch7/i2/packages/` (CP1.md, CP1.3.md, CP1.4.md, CS1.md, IS1.1.md) and old reports stay.

## Decisions

1. **New label name `se:output-blessed`** for each output blessed from now on. The card asks for it. Rejected:
   `se:blessed` (the stage goes out of the name).
2. **One state with two names, for good.** Every reader maps `se:accepted` to `se:output-blessed` before any other
   check. An issue with both names has one state, not "two state labels". Every writer writes only the new name.
   Where: `SEChecks` in the cockpit (so `check.cjs` too), `state()` in Go, `STATES` in `cards.py`. Rejected: a
   rename in GitHub (the person's change at bless). This is no migration code in the sense of DEC-U66: the person
   chose to keep old issues as they are, so the old name stays a valid name.
3. **The integrator's comment:** "Blessed by the integrator (DEC-U76): " and one line why. The readers take both
   starts as the integrator's record, for good.
4. **Answer comments stay `act: bless`.** The JSON never said "accept". Only the human line changes:
   "**Blessed** (design output)", "**Blessed with changes** (design output)".
5. **The design output check sections** become "Deviations you bless" and "What Bless means", in Go, its test and
   `prelim/README.md`. Rejected: leave them; the person reads these headings.
6. **The `gh()` option `accept` becomes `media`.** Then a scan of `cockpit.html` finds "accept" only in the HTTP
   header name `'Accept'` and in the two old names that the readers know. This keeps the test strict.
7. **A new record DEC-U89 "One word for yes: Bless".** It says: the person blesses inputs and outputs; the
   integrator blesses an output that went to plan (DEC-U76); the label and the comment start. Old records stay.
8. **Live rule texts change in place:** the brief and `HANDOVER.md`. Agents read them today.
9. `PAGE_VERSION` is 1.7. `CACHE_VERSION` is `cp1-17`.
10. **Go `labelSet()`** makes sure of `se:output-blessed` and no longer of `se:accepted`. An existing `se:accepted`
    label stays in GitHub; SE never deletes a label.

## Interfaces

- **Person, through the browser:** Bless, Send back, Park and Comment on both tabs. Bless with text writes
  `bless-with-changes`. Nothing new.
- **Cockpit to GitHub (forge), on Bless of an output:** `POST /repos/{o}/{r}/issues/{n}/comments` with the answer
  comment `<!-- se:answer {"v":1,"tab":"output","act":"bless","body_sha256":"..."} -->` and the line
  "**Blessed** (design output)"; then the labels: remove `se:wait-output`, add `se:output-blessed`.
- **Agent, through `node tools/cockpit/check.cjs <issue.json|-> [<comments.json|->]`:** unchanged. Exit 0 for an
  issue with either label name and a fitting record.
- **Integrator, through a GitHub comment:** "Blessed by the integrator (DEC-U76): <why>", and the label
  `se:output-blessed`.
- **SE (Go), `se issues write` (IS1.1):** `labelSet()` makes sure of `se:output-blessed`, colour `0e8a16`,
  "Output blessed (SE)". `stateLabels()` holds it.
- **`tools/cards.py`:** a done package gets `se:output-blessed`.

## Tests

- **T64 (new), no "accept" in the cockpit's words.** Every view of the page with the fake (both tabs, Buffer, Plan,
  Problems, both help texts) and the answer comments it writes have no match of `/accept/i`, except the old label
  name `se:accepted` where the agent help says it means the same. A scan of `cockpit.html` finds `accept` only in
  the header name `'Accept'`, `se:accepted` and the old integrator start. `check.cjs` problem lines have none.
- **T65 (new), old and new label alike.** Issues with `se:accepted`, with `se:output-blessed` and with both, each
  with a person's answer or an integrator record (old and new start). All are done: not shown, not counted, no
  problem. `check.cjs` gives exit 0 for each, and its usage line names the new label.
- **T66 (new), the rules say bless.** DEC-U89 in `ch5/i2/records.md` says the integrator "blesses an output"
  and names DEC-U76. The agent help names `se:output-blessed` and "Blessed by the integrator (DEC-U76): ".
- **Changed:** the output Bless tests now find the button "Bless", the heading "Design outputs: bless the result",
  the comment "**Blessed** (design output)" and the label `se:output-blessed`. The word list of the agent help
  test names the new label and start.
- **Go:** `write_test.go` wants `se:output-blessed` in the label set; an issue with `se:accepted` has the state
  `se:output-blessed`. `designoutput_test.go` wants the new section names.
- **Python:** `test_cards.py` wants `se:output-blessed` on a done package.

Runs: `cd tools/cockpit && node test/run.cjs` prints "all passed"; `gofmt`, `go vet` and `go test ./...` in `se/`;
`python3 -m unittest tools/test_cards.py`.

## Findings and open points

- `board-export/work.md` says "accepts the output" (7.3 and the step table). → mb-89/SE#2729 (CP1.8).
- The retro act `retro/accept` (contracts of chapter 6, PG12, LN2.4) accepts a retro proposal, not a design stage.
  → no issue: other act, and chapter 6 contracts do not change here.
- The card's test named DEC-U76; old records stay, so DEC-U89 carries the words. → no issue: the person's change
  at bless.

## Red

- T4: `assert: output says Bless`. T5: `timeout waiting for output blessed`. T24: `timeout waiting for output bless
  written`. T28: `assert output: Bless, Send back, Park and Comment: got "[\"Accept\",...]"`. T29: `assert: output
  heading`. T54: `assert: says design output`. T22: `assert: names se:output-blessed`.
- T64: `assert no other "accept" in cockpit.html: got "[\"52: | ... the design output is accepted;\", ...]"`.
- T65: `assert #2 is done: not shown: got {"_type":"ElementHandle",...}, want null` (the new name was no state).
- T66: `assert: DEC-U89 is in the records`.
- Go `TestOutputBlessedTwoNames`: `1 writes, want 0: [update acme/app#1 body]` (new name) and `want the note "...after
  se:output-blessed...", got "...after se:accepted..."` (old name). `TestLabelsEnsured`: `label se:output-blessed:
  {Name: ...}` and `the old name se:accepted was made`. `designoutput_test.go`: `the design output has no section
  "Deviations you accept"`.
- Python `test_cards.py`: `'se:output-blessed' not found in ['se:package', 'se:iter-2', 'se:accepted']`.
- T17, T57 and T62 asserted the old words too. I missed them in the red run; they failed on the build as expected.

## Design output

### For the person

- **Bless:** the cockpit says Bless and Blessed on both tabs, in its help and in the comments it writes. A blessed
  design output gets `se:output-blessed`.
- **Outcome reached:** yes. No page text, new comment, `check.cjs` line or new label says "accept". The only
  "accept" left in `cockpit.html` is the HTTP header name and the two old names that the readers know.
- **Old things stay:** issues with `se:accepted` and old integrator comments show and check the same as the new
  ones. No label was renamed, and no old record was edited. DEC-U89 is the new record.
- **Differs from the input:** one point. The Go design output check is gone from the base (PS2.2), so only its text
  in `prelim/README.md` changed.

### What was built

- `tools/cockpit/cockpit.html` 1.7: `SEChecks.canon` maps `se:accepted` to `se:output-blessed` and removes a double.
  The page labels and `check.cjs` go through it. The integrator record reads both starts. All words say Bless. The
  `gh()` option `accept` is now `media`. `CACHE_VERSION` is `cp1-17`.
- `tools/cockpit/check.cjs`, `README.md`: the usage and the steps say the new label and Bless.
- `tools/cockpit/test/run.cjs`: T64, T65 and T66 are new; T4, T5, T17, T22, T24, T28, T29, T54, T57 and T62 use the
  new words.
- `se/internal/issues/write.go`: `state()` reads the old name as `se:output-blessed` (`newName()`); `labelSet()` makes
  `se:output-blessed` ("Design output blessed (SE)"). New test `TestOutputBlessedTwoNames`.
- `prelim/README.md`: the sections "Deviations you bless" and "What Bless means". The Go check
  `se/internal/checks/designoutput` was renamed the same way, then PS2.2 removed it in the base; the merge keeps
  the removal. The work item template (`se/process/templates/work-item/work-item.cue`) says "the person blesses".
- `tools/cards.py`: a done package gets `se:output-blessed`; `STATES` has both names.
- `ch5/i2/records.md`: DEC-U89. `HANDOVER.md` and the brief: "blesses".

### Findings

- `board-export/work.md` still says "accepts the output". → mb-89/SE#2729 (CP1.8).
- `retro/accept` (chapter 6 contracts) is the yes to a retro proposal, not to a design stage. → no issue: other act,
  and chapter 6 contracts do not change here.
- `ch7/i2/packages/DI1.2.md` names the old section names. It is an old package file. → no issue: old files stay
  (change at bless).
- `python3 ch6/i2/verify65.py` does not run here: it needs `cue` in `/root/go/bin`. I did not change chapter 6. → no
  issue: a tool of this container, not of SE.
- In GitHub, `se:accepted` keeps its description "Output accepted (SE)". → no issue: the person chose not to change
  old things; no new issue gets it.

### Time

- **Work:** 40 minutes.
- **Overhead:** 30 minutes (reading in, the design input, the change at bless, reports).
- **Lost:** 10 minutes (three old tests missed in the red run; a line break in DEC-U89; a merge conflict with
  PS2.2; a package-level map that `TestNoGlobalState` refused; a stale Go run during the merge).
