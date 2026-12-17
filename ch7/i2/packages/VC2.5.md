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
| U2 | Body length L = the smallest L ≥ 5 with (known IDs of the prefix) × 1,000 < 32^L. | Prior art: Beads and Git grow with the count. Keeps the chance of a clash between unseen branches below about 1 in 1,000 per pair of new IDs sets of normal size. | A fixed length: too long early or too short later. |
| U3 | Known IDs: the IDs found in the working tree and in the trees of all local branches (`vcs` `Files` and `Show` per branch, front matter `id` and file names), read once per take. With the hub and the items index (IT1.6) running, the index answers instead. | The local check is exact for all a machine has seen. Works with no hub (card). | Only the working tree: a branch not checked out is missed. |
| U4 | Atomic: within one process a mutex; across processes on one machine none is needed, because draws are random and the chance of two equal draws in one moment is about 1 in 33 million. Across machines and branches: the merge check (U5). | DEC-U85: atomic, also with no central service. A lock would need the hub. | A lock file: a second mechanism for a one-in-millions case. |
| U5 | A check `ids.duplicate` (error) runs with the other checks on a merge and a push: two items with one ID. Remedy: rename the newer one (by its first commit) with a new ID. | Prior art: Beads finds collisions when histories meet; Git's short hashes are unique only when computed. | Prevent it: impossible offline. |
| U6 | Prefix list: SE's defaults (For the person 4) in its templates; a project's own in `se.yaml` under `ids.prefixes` as `{prefix: description}`. A prefix is 1 to 4 upper-case letters. | Template before content (DEC-U65); a project setting is a file in Git (DEC-7a). | The list in the hub's KV: not on a colleague's clone. |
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
