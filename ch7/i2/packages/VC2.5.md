---
id: VC2.5
title: Unique IDs
group: VC2
kind: feature
serves: [F8.d, F37.a, DEC-U85]
in: [VC2.4]
do: "Give out unique IDs for a known prefix, atomic and offline; records take their IDs from it."
out: id service
where: [se/internal/vc/ids.go]
test: "two takers at once never get the same ID; it works with no hub and no network; an unknown prefix is refused unless it comes with a description; records no longer claim numbers"
estimate_min: 120
---
# VC2.5 Unique IDs

Outcome: any element, agent or person gets one or several new IDs for a known kind of thing (a requirement, a
decision, a risk) in one call, on any machine and branch, with no hub and no network, and two of them never clash.

## For the person

1. **The ID form:** the prefix, a dash and five random letters and digits, for example `REQ-7K3MQ` or `D-X92HB`.
   Upper case, from an alphabet with no I, L, O or U, so it reads aloud and types without mistakes. Rejected:
   numbers that count up, which need a central service that is not always there (your note, DEC-U85).
2. **Length grows only for new IDs.** Five characters hold about 33 million values. When a prefix has more than
   about 33,000 IDs in the project, new IDs get six characters, and so on. An ID once given never changes.
3. **Unique, also offline:** each ID is random, and before SE gives it, SE checks it against every ID it knows in
   the project (the working tree and all local branches). Two machines or branches that never met can, very
   rarely, draw the same ID; the check that runs at a merge then shows a duplicate as an error and names the newer
   one to rename. With five characters and 100 new IDs on each of two branches, the chance is about 1 in 3,000.
4. **Prefixes live in the project:** SE ships a short list (requirement `REQ`, design input `DI`, design output
   `DO`, risk `RSK`, decision `D`, change `CR`, note `N`). A project adds one in `se.yaml` with a description,
   or by asking for an ID with a new prefix and a description; without a description, an unknown prefix is refused.
5. **Today's records:** the files `D-0001` and `CR-0001` keep their names; they are unique already. New records
   get hash IDs. No code reads old numbers to count on from them (DEC-U66); an agent renames old ones only when
   you ask. Record numbers stop being hub claims (DEC-U85).

## Prior art

| Source | What it does | What I take |
|---|---|---|
| Beads (agent issue tracker, `bd-a1b2`; steveyegge.github.io/beads, "hash ids", "adaptive ids") | A prefix and a short hash; 4 characters at first, longer as the database grows, by birthday-paradox math; a collision found at import gets a disambiguator. | Prefix plus short hash; length from the count; a collision is found when histories meet. |
| Git short hashes (`core.abbrev=auto`, Git 2.11, "abbrev: auto size the default abbreviation") | A minimum of 7 hex digits that grows with the object count; uniqueness holds only at the moment it is computed. | Length grows with the count; a short form is unique only against what is known, so a merge check is needed. |
| ULID (github.com/ulid/spec) | 26 characters of Crockford base32: 48 bits of time and 80 random bits; sortable; no coordination. | Crockford base32 (no I, L, O, U; case-insensitive). Not the length: 26 characters is too long to say or type. Not the time part: order comes from Git. |
| Counting numbers (today's `D-0042`, Jira keys) | Need one counter that every writer reaches. | Rejected (DEC-U85: no central service to rely on). |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| U1 | Form `<PREFIX>-<body>`; body in Crockford base32 upper case, drawn from `crypto/rand`. Input is read case-insensitive, with `I`, `L` as `1` and `O` as `0` (Crockford). | Prior art: ULID's alphabet. Short and safe to type. | Hex: longer for the same space. Words (`brave-otter`): long, and language-bound. |
| U2 | Body length L = the smallest L ≥ 5 with (known IDs of the prefix) × 1,000 < 32^L. | Prior art: Beads and Git grow with the count. Keeps the chance that a new ID clashes with a known one below 1 in 1,000. | A fixed length: too long early or too short later. |
| U3 | Known IDs: the IDs found in the working tree and in the trees of all local branches (`vcs` `Files` and `Show` per branch, front matter `id` and file names), read once per take. With the hub and the items index (IT1.6) running, the index answers instead. | The local check is exact for all a machine has seen. Works with no hub (card). | Only the working tree: a branch not checked out is missed. |
| U4 | Atomic: within one process a mutex; across processes on one machine none is needed, because draws are random and the chance of two equal draws in one moment is about 1 in 33 million. Across machines and branches: the merge check (U5). | DEC-U85: atomic, also with no central service. A lock would need the hub. | A lock file: a second mechanism for a one-in-millions case. |
| U5 | A check `ids.duplicate` (error) runs with the other checks on a merge and a push: two items with one ID. Remedy: rename the newer one (by its first commit) with a new ID. | Prior art: Beads finds collisions when histories meet; Git's short hashes are unique only when computed. | Prevent it: impossible offline. |
| U6 | Prefix list: SE's defaults (For the person 4) in its templates; a project's own in `se.yaml` under `ids.prefixes` as `{prefix: description}`. A prefix is 1 to 4 upper-case letters. | Template before content (DEC-U65); a project setting is a file in Git (DEC-7a). | The list in the hub's process model: not on a colleague's clone. |
| U7 | `Take(prefix, n, description)`: an unknown prefix with a description is added to `se.yaml` in the working tree (not committed: the calling step commits, DEC-U82); with no description it is refused. A known prefix ignores the description. | Card test. The person: "create a new one if you give it a description". | Refuse every unknown prefix: the person wants it open. |
| U8 | `n` from 1 to 100; the IDs of one take are distinct and returned in one answer. | "a number of unique IDs" (the person). | |
| U9 | `vc/records.go` takes its ID from `Take("D"|"CR", 1, "")`; `highest`, the claim loop and `vc.Claims` are deleted. | Card: records no longer claim numbers (DEC-U85). | |
| U10 | Old numeric IDs (`D-0042`) are known IDs like any other; nothing reads them as numbers. | DEC-U66. | Continue the numbers: needs the central counter. |

## Interfaces

- **Element → ID service (Go call).** Who: `vc` records, items (new requirements, risks), intake (F37.a). Through:
  `vc.Take(w Workspace, prefix string, n int, description string) ([]string, error)` in `se/internal/vc/ids.go`.
  Refusal (Q5) for an unknown prefix with no description, a bad prefix form, or `n` out of range.
- **Agent or person → ID service (proposed).** A command `se id <prefix> [n] [--describe "<text>"]` and a hub
  request `ids/take`, request `{prefix, n, description}`, answer `{ids: [...]}`. Needs a contract change
  (`contracts.cue`); see Open 1. Until then, agents get IDs through the commands that write items and records.
- **Project file.** `se.yaml`, key `ids.prefixes`: map of prefix to description.
- **Check.** Rule `ids.duplicate` in `findings/checks`, severity error.

## Tests

In memory: fake files, fake Git with several branches, fake random source. No hub, no network.

- U-T1 `two takers at once never get the same ID` (card): 50 goroutines take 20 IDs each from one prefix; 1,000
  distinct IDs. And: a fake random source that returns a known ID first; the take draws again.
- U-T2 `it works with no hub and no network` (card): the workspace has no claims, no hub port, no forge; `Take`
  passes.
- U-T3 `an unknown prefix is refused unless it comes with a description` (card): `Take("XYZ", 1, "")` refuses;
  with a description it passes and `se.yaml` holds `XYZ`.
- U-T4 `records no longer claim numbers` (card): a decision record gets `D-<5 chars>` and no claim call is made.
- U-T5 `an ID on another local branch is known`: a fake random source that draws it; the take draws again.
- U-T6 `the length grows`: with 33,000 known IDs of a prefix, new IDs have 6 characters.
- U-T7 `a duplicate across branches is an error after merge`: two items with one ID give `ids.duplicate`.
- U-T8 `input is case-insensitive`: `d-x92hb` and `D-X92HB` name one ID; `O` reads as `0`.

## Open

1. **A hub request and command for IDs** (`ids/take`, `se id`) need a contract change. Finding for the integrator.
2. **Default prefixes** (For the person 4) are my guess from the person's examples; the person may change the list.

## Red

Each test ran against a stub `Take` that gave no IDs, before the code was there:

- U-T1 `TestTwoTakersNeverSameID`: `50 takers of 20 got 0 distinct IDs; want 1000`
- U-T2 `TestWorksWithNoHub`: `Take: [], <nil>; want 3 IDs`
- U-T3 `TestUnknownPrefixNeedsDescription`: `got <nil>; want a refusal with cause, expectation and remedy (Q5)`
- U-T4 `TestRecordsTakeIDs`: `Decide: {ID:D-1 Path:docs/decisions/D-1.md ...}, <nil>; want D-7K3MQ, committed`
- U-T5 `TestIDOnOtherBranchKnown`: `Take: [], <nil>; want RSK-CCCCC: the front matter and the file name on other are known`
- U-T6 `TestLengthGrows`: `bodyLength(33600) = 0; want 6`
- U-T7 `TestDuplicateAfterMerge`: `Duplicates: [], <nil>; want REQ-AAAAA, keep docs/a.md, rename docs/b.md`
- U-T8 `TestIDInputCaseInsensitive`: `NormalID("d-x92hb") = "d-x92hb"; want "D-X92HB"`
- U-T7 in checks, `TestDuplicateIDAfterMerge`: `the rule ids-001 has no expectation` (the rule was not yet complete).

## Design output

Outcome reached: an element gets 1 to 100 new IDs of a known prefix in one Go call, with no hub and no network.
Two takers in one process never get one ID. A clash between two machines shows as an error when their work meets.

### For the person

1. **IDs look like `D-7K3MQ`:** the prefix, a dash and five characters of Crockford base32, as blessed. New
   decisions and change requests get these IDs now. Counting numbers and their hub claims are gone.
2. **A clash between machines is the check `ids-001` (error), not `ids.duplicate`.** The checks name rules
   `<area>-<nnn>`, and a dot would break the setting keys `rule.<id>.level`. The finding is on the newer file.
3. **A new prefix is one line at the end of `se.yaml`:** `ids.prefixes.XYZ: <description>`, written as the caller,
   not committed. A caller that does not own `se.yaml` is refused with a remedy.
4. **Risk taken:** of another local branch, SE reads the front matter only of the Markdown files that the working
   tree does not have. A file that both have but with another ID on the branch is not seen before the merge. The
   merge check `ids-001` then finds any clash. Reading every file of every branch would start one Git process per
   file.

### What I built

- `se/internal/vc/ids.go`: `Take(w, prefix, n, description)`, `NormalID`, `KnownIDs`, `Duplicates`, SE's prefix
  list `Prefixes()`, and `IDs` (`NewIDs()`): a mutex and the set of IDs given. The process builds one `IDs` and
  hands it in `Workspace.IDs`, because SE has no package-level state (`TestNoGlobalState`).
- `se/internal/vc/records.go`: `record` takes its ID from `Take`. `Claims`, `Workspace.Project`, `Workspace.Claims`,
  `highest` and the claim loop are deleted. `Workspace.Rand` is the random source; nil is `crypto/rand`.
- `se/internal/checks/ids.go`: the rule `ids-001` (error, a tree rule on Markdown files), with its expectation.
- Tests: `se/internal/vc/ids_test.go` (U-T1 to U-T8), `se/internal/checks/ids_test.go` (U-T7 through `se check`).
  The records tests now get known IDs from a fake random source (`D-00001`). V-4 (next number) and V-8 (claimed
  number skipped) are deleted: numbers and claims are gone, and U-T4 replaces them.

### Differences from the design input

- **Rule name `ids-001`, not `ids.duplicate`** (For the person 2).
- **U6:** SE's default prefixes are a Go map in `vc`, not a template file. No template of prefixes exists yet; a
  template change is a later package.
- **U3:** the items index (IT1.6) does not answer yet; `Take` always reads the files and Git. Branch files: see
  For the person 4.
- **U4:** besides the mutex, `IDs` keeps the IDs given. Without it, two takes before either writes a file could
  draw one ID (about 1 in 66 for 1,000 IDs of one prefix). A caller that hands no `IDs` gets atomic takes only
  one by one; today no production code calls `Decide` or `Request`, so the wiring is for the caller that comes.
- **U-T6:** tests the length formula with counts. A take over 33,600 seeded files took 32 s on the fake file
  module, so I removed that part. `Take` counts the known IDs of the prefix from `KnownIDs`, which U-T5 covers.
- **Body length** is computed from the known IDs plus the IDs asked for, so a large take moves to six characters
  early.
- Wording: U6 says "process model" now, for the word the records retire (DEC-U87).
- The count `17` in `TestEveryOldRuleHasAnExpectation` (CK1.1) is now 18: `ids-001` is a new rule of `levels()`.

### Findings for later packages

1. **No way in for agents yet:** `se id <prefix>` and a hub request `ids/take` need a contract change (Open 1).
2. **Item writers** (requirements, risks, notes) do not exist in `vc`; when they come, they call `Take`.
3. **`ids-001` reads the whole tree for each file it checks**, as `trc-001` does. On a large project, a cache of
   the tree per check run would help both.
4. **Existing records** `D-0001` style are known IDs; nothing counts on from them (DEC-U66).

### Time

- **Work:** 60 minutes (ids.go, the records change, the check, tests, this text).
- **Overhead:** 20 minutes (reading the brief, the design input and the check code; merging the base; the suite).
- **Lost:** 15 minutes (I wrote code before the tests and had to stub it for an honest red; a 32 s test reworked;
  the rule count test of CK1.1; package-level state refused by `TestNoGlobalState`, moved into `IDs`).
