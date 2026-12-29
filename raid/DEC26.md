---
id: DEC26
template: se-std/item/raid
type: decision
probability: 2
impact: 2
state: open
from: The person; 5.4 record 9a
tripwire: Workers often retry the merge because another worker merged first; SE closes an issue with no merged pull request; or escalations pile up in the SE agent's context.
fallback: The central merge train (L3) run by the SE program; a standing repo-scoped integrator for escalations.
---

L2 Serial on the merged result (Work queue).

Why: When a worker thinks its package is done, it opens a pull request into main that names the package's issue without a closing keyword. Its se binary fetches main, merges the package onto it, runs the checks on the merged result and pushes that tested commit to main. Git refuses the push when main has moved, and GitHub then marks the pull request merged. If main moved, it fetches, merges and retests (only affected tests, 8f; the bless holds, 9b). After the merge, SE closes the issue. Agents may close issues (the close command is not on the block list), and GitHub refuses a pull request with no commits. A merge made outside SE leaves the issue open; that is accepted. Merging works with no central SE running and needs no train process and no integrator. The tracked pre-push hook (7e) runs the same checks. Changed from the merge train in 5.4: its gain is parallel merges, which the worker caps hardly use. Changed by CR-18 from a direct push with a lease.

Binds: No merge train and no standing integrator: each worker merges its own package into main through a pull request, with its own se binary, on its own machine or box, never in CI (C13, DEC15). Two workers merging at once cost one of them a refetch and a retest. A fix a worker cannot make escalates to the SE agent (field report or message); where it needs one repository's whole context, SE starts a fresh session scoped to that repository.

Rejected: L3 Merge train (scored 12 against 9 for the choice; the person chose otherwise (see Why)); L4 Batch with bisection (scored 9 against 9 for the choice); L12 Land then test, auto undo (Guardrails -2: Untested combinations reach dev and are only reverted afterwards. That contradicts F26.a and F26.b (no push to dev while an affected test has not passed); the datum requires suite evidence for the exact tree first (row 9 L1, L11).); L1 Integrator verdict (old SE) (scored 0 against 9 for the choice).

Back-check: An optimistic push with a compare-and-swap on the branch is how most small teams merge without a queue; GitLab and Zuul added merge trains only when many changes arrived at once and serial retests became the bottleneck.

## Decided since 21 December

28 December, said in a chat; Git shows only this note: agents may close issues, and SE does not block it. The words before:

- the entry: "Agents cannot close issues (the close command is on the block list), and GitHub refuses a pull request with no commits."
- the tripwire: "an issue is closed with no merged pull request;"

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.

What SE does today and the text does not say. No person decided it, so it is no part of the entry above. Found on 29 December:

- the work goes into the main branch by a job on GitHub, which an agent, the integrator, starts. Nothing tests the joined result before a release. We hold for now: a session of the integrator joins, tests and pushes one package after the other, and no test runs on GitHub. This is planned and not built.
