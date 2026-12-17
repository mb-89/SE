---
id: CP1.4
estimate_min: 45
---
# CP1.4 Quiet cockpit lists

## For the person

- The cockpit shows no done work. Accepted items and closed issues never show; the "Accepted by the integrator" list goes.
- "Blocked" and "Problems" become two lists of their own, each with its count in the heading.
- Both lists are folded at each start. You open one with a click; the page stores nothing about it.
- Your words: "I don't want to see anything that's done ... Just make blocked and problems their own list, but make them collapsed by default."

## Decisions

1. An `se:accepted` item is done, by the integrator or by the person. It does not show in a queue or in the Plan, and it is not counted.
2. The page no longer reads the repository's recent comments to find integrator accepts. That read had no other use.
3. Send back on an integrator accept goes with the list. To send one back, the person uses GitHub.
4. Blocked and Problems are two `<details>` lists below the queues. The heading shows the count, also when it is 0.
5. The draw never opens or folds the lists. A poll keeps an open list open; a new start folds both.
6. The footer line keeps only "Not read yet: n".
7. The help text and the agent guide in the file say the same. PAGE_VERSION is 1.4.

## Tests

- T50 (replaced): an accept by the integrator or by the person, and a closed issue, never show. No comments read. No done row in the Plan. No "Done" on the screen.
- T56 (new): Blocked and Problems are folds with a count. Both start folded. A click opens each. A poll keeps them open. Nothing is in local storage. A reload folds them again.
- T17: the queues chapter names Blocked, Problems, folded and "never shows".
- `cd tools/cockpit/test && node run.cjs` prints "all passed". `python3 ch6/i2/verify65.py` has errors 0.

## Design output

### For the person

- **Accept:** the cockpit shows only open work. Done items never show, and Blocked and Problems are two folded lists with a count.
- **Outcome reached:** yes. Both lists start folded at each start; a click opens one; the page stores nothing about it.
- **Differs from the input:** no. The tests T50 and T56 are as planned; the new test is T56, because T52 was already in use.
- **Open point:** you can no longer send back an integrator accept from the cockpit. Use GitHub for that, or tell us if you want it back.

### What was built

- `tools/cockpit/cockpit.html` (version 1.4): the "Accepted by the integrator" part, its comment scan and its "seen" storage key are removed. `se:accepted` is done in the queues and in the Plan. Two new `<details>` lists, `#blocked-list` and `#problems-list`, show below the queues with a count in the summary. The footer keeps only "Not read yet". Help chapters 4 and 5 and the agent guide are updated.
- `tools/cockpit/test/run.cjs`: T50 replaced, T56 added, T17 updated. Red first: T50 failed with `no "Accepted by the integrator" list: got ElementHandle, want null`; T56 failed with `timeout waiting for blocked count 2: Failed to find element matching selector "#blocked-list"`; T17 failed with `queues names Problems`.
- Checks: `node run.cjs` prints "all passed". `python3 ch6/i2/verify65.py` prints errors 0.

### Findings for later packages

- The comment format `Accepted by the integrator (DEC-U76): ` stays valid for `check.cjs`. The cockpit no longer reads it. A later package can decide if DEC-U76 still needs it.
- A saved state from version 1.3 holds an `accepts` entry. Version 1.4 ignores it; no migration is necessary.
- The old local storage key `se-cockpit.seen` stays in browsers that ran 1.3. It does no harm.

### Time

- Work: 5 min (read the code, red tests, build, help text).
- Overhead: 4 min (issue, this file, merge, push).
- Lost: 1 min (the test name T52 was in use; a "Done" check read the help text and had to look at the screen only).
