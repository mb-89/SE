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

## Interfaces

The verdict has one way in: the hub request `checks/verdict`. No command line command, no MCP tool and no file
asks it directly. Each actor reaches it through another element (DEC-U24, DEC-U2). This package adds no transport.

**Transport.** NATS request and reply on the machine's hub (DEC-U46), one account per workspace. The subject of a
standard name is `se.<workspace>.<name>` with `/` as a dot (MSG1 D5, `hub.Subject`). So the ask goes to
`se.<workspace>.checks.verdict`. The bodies are JSON messages of `se/internal/msg`; the reply is `#Reply`: either
`{"answer": <verdict>}` or `{"refused": <refusal>}`. A call waits 5 s. With the hub off, the static router of HUB1.3
carries the same messages in one process.

**Who asks, and through what.**

| Who | Through what exactly | Asks as | Status |
|---|---|---|---|
| The agent, to push its package | The MCP tool `se_push` (manifest `work.yaml`, command `push`, place `tool` only; no shell `se push`). The MCP server of RG1.3 sends `push/package` as the instance `agent` on `se.<workspace>.push.package`, with `args: {}` and the agent's session. The Work queue answers it: it merges onto main, then asks `checks/verdict` for the merged tree. | instance `work`, port `verdict` | `se_push` and the MCP server exist; the Work queue side is WQ4.2 |
| A `git push` by the person or the agent in a managed folder, and "by hand" | The tracked pre-push hook (DEC-7e, PS3.3, `se/internal/guard/prepush.go`). Git runs it with the remote name and URL as arguments and the refs on standard input. It asks `checks/verdict` for each pushed tree and prints the refusal. | instance `process`, port `checks` | PS3.3; its command name and flags are PS3.3's to set |
| The person, to see or change the answer | Not directly. The person reads the refusal in the terminal (the hook) or in the agent's session (`se_push`). The person lowers a level with the existing command `se cfg set finding.<rule> warning --why "<reason>"` (`cfg/set`); the next ask reads the new level. | - | `cfg set` exists |

The old `se push dev` and `se push release` of old SE (`land.Push`) do not ask this verdict (C8).

**What the verdict reads.** Two values, as the instance `checks`, through the hub: `items/changed` (subject
`se.<workspace>.items.changed`; a set of `item` by path, written by the Items element) and `settings/effective`
(subject `se.<workspace>.settings.effective`; a set of `settings`). It writes no value and makes no call.

**The ask: `request`.**

| Field | Value |
|---|---|
| `type`, `v` | `request`, 1 |
| `kind` | `checks/verdict` |
| `args.tree` | the commit id of the tree to judge, for example `4f2a1c` (text, required) |
| `args.target` | `dev` or `release` (text, required) |
| `actor` | who asks on whose behalf: `agent` or `person` (not used by the verdict) |
| `session` | the asking session, for example `w-12` (optional) |
| `proof` | not used: the verdict is no reserved act |

**The answer: `verdict`.**

| Field | Value |
|---|---|
| `type`, `v`, `at`, `source` | `verdict`, 1, the hub's time, `checks` |
| `allow` | `true`: the tree may go to the target; `false`: refused |
| `cause` | empty when allowed; else what blocks (C5) |
| `expectation` | empty when allowed; else what the target expects (C5) |
| `remedy` | empty when allowed; else what to do (C5) |
| `reason` | one line: the tree and the counts per level |
| `guard`, `override` | not set |

**A refused ask: `refused`** (`msg.Refusal`: `cause`, `expectation`, `remedy`, optional `link` and `detail`). It
comes when the ask is not a `request`, lacks `tree`, names another target, has another argument, or has a newer
major version.

## Changes at bless

- The person asked who asks, and through what. The section "Interfaces" answers it: the agent through the MCP tool
  `se_push` and the Work queue; a `git push` through the pre-push hook of PS3.3; the person only reads the answer and
  changes levels with `se cfg set`. The transport is the hub's NATS request `se.<workspace>.checks.verdict`; there is
  no MCP tool or command of its own.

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
- V-8 `TestHeldAcrossWrites` (added in build): a later write of `items/changed` with only the plan still sees F12
  and F13.
- V-9 `TestBadAskRefused` (added in build): no tree, another target, another argument, a number, another type.

## Red

`verdict.go` was a stub: `Ask` answered an empty verdict, `Judge` and `judge` gave an empty verdict, `LinkFindings`
gave none, `Level` kept the reported level.

- C-1, C-2: `Ask: [] refused: the verdict message breaks its type: field "cause" is empty or missing` (the hub
  refuses the stub's empty refusal; the type check of MSG1.1 holds on the answer).
- C-3 passed on the stub: the hub refuses a newer ask before the element sees it.
- V-1: `dev with a warning: &{... Allow:false Cause: ...}; want allowed`.
- V-2: `release with a warning: ...; want refused with Q5` and `release with no finding: ...; want allowed`.
- V-3: `dev with info: ...; want allowed, the reason counting 2 info`.
- V-4: `finding.links.missing "warn", dev: allow false; want true` (and for `warning` and `off`).
- V-5: `the cause "" names 0 of 5 findings; want 3, the count 5 and "and 2 more"`.
- V-6: `the same tree ran 0 times; want 1 and the kept verdict`.
- V-7: `no finding links.missing@docs/b.md#X9; got []`.
- V-8 and V-9 were written after the first green run. A mutation check: with the held tree replaced by the last
  write alone, V-8 fails (`3 open findings block dev: ...F12, ...F13, ...F99; want refused for F99 alone`).

## Output

Done: the Checks element answers `checks/verdict`; all tests in `se/` pass.

For the person:

- Your question "who asks?" is answered under "Interfaces". No MCP tool and no command asks the verdict directly.
  The agent pushes with the MCP tool `se_push`; the Work queue then asks the verdict over the hub (NATS subject
  `se.<workspace>.checks.verdict`). A `git push` by you or the agent asks it through the pre-push hook (PS3.3).
- You see the answer as a refused push: the cause, what is expected and what to do. One blocking finding is shown
  in full; more are counted and the first three named.
- dev is refused on an open error or critical finding; release also on a warning; info never blocks. You change a
  level with `se cfg set finding.links.missing warning --why "..."`.
- The one check behind the verdict today: a link to an item that does not exist.
- Risk: Checks knows only the items that changed since it started. Until the module's start loads the whole tree,
  a link to an untouched item can be reported as missing and block a push (Open 1).

### Built

- `se/internal/checks/verdict.go`: `Verdicts` (the element: `Serve`, `Ask`, `Hold`), `Judge` (C5), `Leveled` and
  `Level` (C4), `LinkFindings` (C3, with `bracketed` and `linkName` ported from the items index).
- Tests: `verdict_contract_test.go` (C-1 to C-3, V-8, V-9, as the instance `checks` on the fake hub) and
  `verdict_test.go` (V-1 to V-7).
- Fixtures: `item/clean-tree.yaml`, `item/plan-links-f99.yaml`, `request/the-merged-tree-of-wp-12.yaml`,
  `verdict/no-open-error.yaml`, `verdict/an-open-error.yaml`.
- Manifest `checks.yaml`: the parameter `finding.links.missing` (default `error`), so that the remedy's
  `se cfg set` works, and the help entry `links.missing`, so that the finding's link `se help links.missing`
  resolves. The recorded fixtures `item/manifests-built-into-se.yaml` and `settings/all-defaults-from-manifests.yaml`
  were written again with `-update`.

`gofmt -l .`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included; `SE_HUB_OFF=1` passes for
`checks`. No door was touched.

### Differences from the design input

- C3: the id is `links.missing@<path>#<target>`, not `:<line>`. An item message carries the body without the front
  matter, so the file line is not known. The part form is CK1.1 K2's "a link target"; IT1.5 uses it too.
- C5: a refusal with one blocking finding carries that finding's cause, expectation and remedy, with "or ask the
  person to lower the level: se cfg set ..." added to the remedy. This is the form the `push/package` example
  scripts for the verdict ("link [[F99]] names no item"). Two or more give the counted form of C5. The `reason`
  names the tree, the target and the counts per level.
- C2: the element holds every item of every write of `items/changed`, by path. The value holds only the items of
  one burst (`items/watch.go`), so the last write alone is not the tree.
- C4: `checks.Level` of CK1.1 was removed by a cleanup (no caller then). It is back, in `verdict.go`.
- A file name that two items share counts as found. IT1.5 reports that case as `items.link-ambiguous`.
- Nothing starts the element in production yet: no module process exists (DEC-U46). `Serve` is ready for it.

### Findings for later packages

- The package that starts the Checks module (HUB, DEC-U46): seed `Verdicts.Hold` with the whole tree at start, for
  example one `items/query` (Checks has the port `query`), with its own contract example. Until then see Open 1.
- A deleted item stays held: `items/changed` names no removal. A link to it passes. The same seed fixes it on the
  next start; a removal in `items/changed` would fix it at once (IT1).
- Two link rules now exist: `items.link-missing` on `findings/items` (IT1.5) and `links.missing` in the verdict.
  One should go; Checks has no reader of `findings/items`.
- WQ5 (`work/bless`, "the output of WP-12") scripts `checks/verdict` with `args: {target: dev}` and no tree. The
  verdict refuses an ask without a tree; WQ5 must send it.
- WQ4.2 and PS3.3: do not match on the `reason` text; the examples' "no open error" is a script, not this answer.
- DEC-U46 says a module keeps no state. The held items and kept verdicts are private state: they belong in the
  module's sidecar. The verdict is keyed by content, so a restart gives the same answer once the tree is seeded.
- The 17 old rules are not in the verdict (C8).

## Open

1. **The held tree at start.** Checks sees only the items that changed since it started. A link to an item that
   did not change reads as missing, so a push can be refused wrongly. Provisional: the element offers `Hold`; the
   starter of the module must seed it. Question for the person: should Items write the whole tree to
   `items/changed` once at start (no new call), or should Checks ask `items/query` once at start (a new contract
   example)?
