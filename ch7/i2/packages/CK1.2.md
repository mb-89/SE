---
id: CK1.2
title: Push verdict
group: CK1
serves: [F26.a, F15.e]
in: [CK1.1, MSG1.2]
where: [se/internal/checks/verdict.go]
---
# CK1.2 Push verdict

For the person:

- SE answers "may this tree be pushed?": to dev, no if any error is open; to release, no also on a warning. Info never blocks.
- A refusal names the first three open findings and what to do: fix them, or ask you to lower a level.
- The first check behind it: a link to an item that does not exist is an error.
- The answer is reused while nothing changes, so a repeated push costs nothing.
- Risk: the 17 old checks are not in this answer until each is moved over; the old push gate stays for the old push until then.

## What the package does

It builds the Checks element's answer to `checks/verdict`. The ask names a tree and a target, `dev` or `release`.
The answer is a `verdict`: `dev` refuses on any open error or critical finding; `release` also on a warning; info
never blocks (CK1 D3). The Work queue's `se push` (DEC-U24) and the tracked pre-push hook (PS3.3) ask it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | `Verdict(ask)` in `se/internal/checks/verdict.go`, served as the instance `checks` on the port `verdict`. | The card. | |
| C2 | The findings come from the item rules of Checks, run at the ask over the items Checks holds from `items/changed` (its reader). No findings file (CK1 D2: derived on read). | The contract examples give only `items/changed` and script no call. | Ask `items/query` for the whole tree: a call the examples do not script. Read `findings/items`: Checks has no such port. |
| C3 | The first rule is the link rule: a `[[target]]` in an item's body or a link field whose target is no held item's id (front matter `id`, else the file name) is an error finding, built with `checks.New` (`links.missing@<path>:<line>`, cause "link [[<target>]] names no item", expectation "every link names an existing item", remedy "fix the link or add <target>", link `se help links.missing`: the texts of the `findings/checks` example). It ports `checks/links.go`'s matching. Later item rules join the same list. | The error example: the plan links F99, which no item has; the cause must name F99. | Wait for every old rule: the old rules read the disk through old IO, not items. |
| C4 | The level of each finding is `checks.Level` from `settings/effective` (`finding.<rule>`); with no key, the rule's own severity. | CK1.1 finding: levels are settings (F51.b). | |
| C5 | Refuse: `dev` on error or critical; `release` on warning, error or critical. A refusal: cause `<n> open <level> findings: <first ids>` (at most three ids, then "and <m> more"); expectation "no open <levels> in the tree for <target>"; remedy "fix the findings, or ask the person to lower a level: se cfg set finding.<rule> warning --why ...". `allow: true` has `reason` "<tree>: no blocking finding (<counts>)". | F26.a, F15.e, Q5. A cause with all ids would flood a push. | One text for both targets. |
| C6 | Reuse: the verdict is kept per tree, target and the hash of the held items' hashes. A new `items/changed` or settings value changes the key. | The contract's "a verdict for the same tree is reused". | Reuse by tree only: an edit in the working tree would reuse a stale verdict. |
| C7 | The tree id is not checked against the held items (no `vc-read` call). It is named in `reason` and in the key. | The examples script no call. The pre-push hook and `se push` ask for the tree Checks has seen. | Read the tree from Version control: a call the contract does not script; a later package can add it with its own example. |
| C8 | The 17 old rules are not in the verdict until each is ported to an item rule. The old push gate of old SE stays for old `se push` until the Work queue owns `se push` (DEC-U24). | The old rules need the old IO. | Shape and run them here: two worlds in one verdict. |
| C9 | Fixtures: `item/clean-tree.yaml` (a plan, F12 and F13, links resolve) and `item/plan-links-f99.yaml` (the same with `[[F99]]` in the plan). Recorded from the contract examples. | The contract names them; they do not exist yet. | |

## Ports and message types

- Answers `checks/verdict` (`request` → `verdict`) as the instance `checks`.
- Reads `items/changed` (`item`, a set by path) and `settings/effective` (`settings`).
- Types: `msg.Request`, `msg.Verdict`, `msg.Item`, `msg.Settings`, `msg.Finding`, `msg.Refusal`.

## Tests

Contract (`se/internal/checks/verdict_contract_test.go`, instance `checks`, fake hub):

- C-1 answers "the merged tree of WP-12": `allow: true`, no call.
- C-2 answers the error case "an open error finding": `allow: false`, the cause names F99.
- C-3 refuses a newer major version (through `fakehub.AskRaw`).

Element (`se/internal/checks/verdict_test.go`):

- V-1 `TestDevRefusesOnErrorPassesOnWarning` and V-2 `TestReleaseRefusesOnWarning` (the card).
- V-3 `TestInfoNeverBlocks`.
- V-4 `TestLevelFromSettings`: `finding.links.missing` set to `warning` lets `dev` pass and `release` refuse.
- V-5 `TestCauseListsAtMostThree`.
- V-6 `TestVerdictReused`: the same tree and items give the kept verdict; a changed item gives a new one.
- V-7 `TestLinkRule`: a link to a held id, to a file name, to a missing id, and in a link field.
