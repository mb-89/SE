# Note, provisional: a contract with one fingerprint for each part

Bottom line: today no edit of a contract of SE opens a look, not of its shape and not of its prose. So fingerprints save nothing yet. They are what makes it possible to open looks for contracts at all, without a flood.

An agent wrote this. Nothing is built, nothing is filed. Read in the code of `provisional/all` at `0dc1df30a`; the numbers are counts by a script over the text, no run of SE.

## How it is today

- A contract stands in `se/internal/msg/contracts.cue`: 48 requests and 19 values. Its errors and examples stand in the `examples.cue` of the modules.
- **Its parts.** Shape: `args`, the message types, `invariant`, `default`. Promises: `assume`, `guarantee`, `wait`, `stuck`, `reserved`. Errors: the error cases of the module. Prose: `does`, `holds`, comments.
- **One hash for the whole file,** comments too (`se/internal/msg/contract/contract.go:75`). The hub seeds its values by it.
- **Old and new are compared** by `Keeps` (`se/tests/contracts/keeps.go:16`): old examples against the new promise. Prose does not count there. Only the command that writes the contract page calls it.
- **The ripple does not see contracts.** It works on pages in Markdown, on code and tests with a `serves:` line, and on `packages.yaml` (`se/internal/checks/nodes.go:117`). A `.cue` file is none of them.
- **For pages it sees prose.** "a day" to "one day" opens two looks (`TestOnlyTheWordsChanged`). Only case, punctuation and line breaks open none.

## What would change

1. Each entry of `contracts.cue` gives four fingerprints: shape, promises, errors, prose. They come from the value that CUE has read, so the order of fields and comments count for nothing.
2. The ripple gets the contracts as things, and their users from the ports in `module.yaml`: who calls a request, who reads a value.
3. A look opens only for the users of the part that changed: shape for each user; a promise for the callers when `guarantee` changed, and for the module that answers when `assume` changed; an error for the callers; prose for nobody.
4. The look names the part: "log/append: its errors changed".

## What it saves, by an example

| Case | Looks today | With the ripple, one hash for each contract | With four fingerprints |
| --- | --- | --- | --- |
| the prose of `log/append`, 11 modules call it | 0 | 11 | 0 |
| the shape of `log/append` | 0, and that is a gap | 11 | 11 |
| the prose of `settings/effective`, 9 readers | 0 | 9 | 0 |

- Real edits of this kind: `979cf1984` changed only `does` of `push/package`, `8e664e491` only comments.
- What such a flood costs shows a page: on 22 December the words of Story 1 changed, not its meaning. 14 times an agent had to say "still fits". The same idea would help there, but a page has no parts that a program can tell apart.
- **Tests gain too.** An edit of one `does` touches the one text that all contracts are in. At most 2234 of 2885 tests are in packages that build from it; how many run was not measured. With one text for each contract only its users would run. That is part 4 of #2863: each module gets its own `contract.cue`.

## Decisions, provisional

- Prose opens no look; instead of a look for the module that answers; why: no test reads it, and a promise that stands only in prose should stand in `guarantee`; if no: one look, for the module that owns the contract.
- The users come from `module.yaml`; instead of from `serves:` lines; why: SE checks these ports against the code already; if no: each contract needs links by hand.

**Order:** after #2863 part 4, or it is built twice. **Smallest trial:** the four fingerprints for all 67 entries over the visible history of `contracts.cue`, and a table: how many looks each edit would have opened, in one hash and in four.

**Issue:** the nearest is #2863. The repository names no open issue for it.
