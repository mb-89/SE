---
id: BD1.2
title: RAID as items
group: BD1
kind: content
serves: [F22.c]
in: [IT1.3]
where: [raid/]
trivial: true
estimate_min: 75
---
# BD1.2 RAID as items

**Bottom line.** The 86 entries of the board's RAID register move into 86 Markdown items, one file per entry, in
`raid/` (for example `raid/R1.md`, `raid/DEC19.md`). Each item has the same ID, type, P, I, From and State as its
board row. A Go check runs the four rules of `tools/raid.py` on the items. From the merge on, `raid/` is the only
place where RAID entries change. The board's register is then a frozen copy until BD1.3 retires the board.

**For the person:**

1. From the merge on, you change RAID entries only in `raid/`, not on the board. A test fails when the board export
   and `raid/` differ, so an edit on the board shows up and is not lost.
2. The folder is `raid/` at the root, as the card says. Rejected: `docs/raid/`. Risk: the owner rule of
   `items/put` (IT1.3) gives no element the right to write `raid/`, so today only a person or a worker with Git
   changes an entry. A later package adds the owner row.
3. Of the 86 entries, 33 end with "Tripwire: ...; fallback: ...". I move that text into the fields `tripwire` and
   `fallback`, so the retro (LN2.2) can read them. The rest of the text is the body. Rejected: keep it all in the
   body (the retro would parse prose).
4. The heat map is not stored. It is a view of `probability`, `impact` and `state`, made when a page asks for it.
5. `tools/raid.py` stays as it is, for the retro to dispose of (F22.i). Its checks now live in Go as well.

## What the package does

It moves the RAID register of the board (`board-export/work.md`, section "RAID register") into items. It gives
SE one Go function that checks the RAID items by the rules of `tools/raid.py`. It does not add a command, a hub
request or a page.

## The item form

One file per entry. The file name is the ID: `raid/<ID>.md`. The form is the same as BD1.1's requirement items
(see "Dependence on BD1.1").

```yaml
---
template: raid
type: risk          # risk | assumption | issue | dependency | decision | debt
probability: 4      # P, 1 to 5
impact: 5           # I, 1 to 5
from: "1.6 Top risks; benchmark lesson L2 (branch bench-results)"
state: open         # open | accepted | closed: <reason> | merged into <ID> | superseded by <ID or source>
tripwire: "..."     # only where the entry has one
fallback: "..."     # only where the entry has one
---
The process degenerates and costs too much effort (tokens, the person's corrections), as it did twice before
```

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | One item per entry, `raid/<ID>.md`. No `id` field: the Items index takes the file name as the ID (IT1.1). | One point of truth for the ID. `items/get raid/R1.md` and a link `[[R1]]` find it. | One file with a table (`docs/raid.md` of iteration 1): no item per entry, no link per entry. An `id` field: a second copy of the file name. |
| D2 | `template: raid`, without a version. | The `items/put` examples use a bare template name (`finding`, `retro-report`). PS2.2 owns templates and their versions. | `raid/1`: a version that no template defines yet. |
| D3 | The type is lower case: `risk`, `assumption`, `issue`, `dependency`, `decision`, `debt`. | Iteration 1's `se raid add risk` uses lower case. A filter (`type: risk`) needs no capital. | The board's `Risk`: two spellings of one value. |
| D4 | `probability` and `impact` are integers. | `raid.py` checks that a live entry has both as numbers. | Strings: the check and the heat map parse them each time. |
| D5 | `state` stays one string with the grammar of `raid.py`. | The grammar exists and is checked. "merged into DEC18" keeps its link target. | A status field and a reason field: two fields for one fact, and a change to the check. |
| D6 | "Tripwire: X; fallback: Y" at the end of an entry becomes the fields `tripwire` and `fallback`. The body keeps the text before it. | The retro lists the entries that came true (F22.c); a field is readable without parsing prose. All 33 entries match one pattern. | Keep the text in the body: the retro would parse it. Split also "Rejected: ..." of the decision entries: not needed by any reader. |
| D7 | A `<br>` in a board cell becomes a line break in the body. | Markdown has line breaks; `<br>` is board markup. 12 entries have it. | Keep `<br>`: HTML in a Markdown body. |
| D8 | The heat map is not an item. | It is derived from the entries; a stored copy would be a second point of truth (DEC-U31 rule). | A `raid/heat.md` item. |
| D9 | The check is Go: `learn.CheckRaid(entries)` in `se/internal/learn/raiditems.go`. It has the four rules of `raid.py check`. Learn owns the RAID (iteration 1's `raid.go` is there). | The card's test is "raid.py's checks pass on them". The brief says Go only, and an Items check runs in SE, not in Python. | Teach `raid.py` to read `raid/`: Python, and an ad hoc script grows. A CUE template check: PS2.2's work. |
| D10 | The move is done once, by a converter inside the test file, run with a flag: `go test ./internal/learn -run TestRaidItemsMove -args -write`. Without the flag the test compares. | A one-time move needs no production code. The same parse writes and checks, so they cannot differ. | A command or a script in `tools/`: code that lives on after its one use. |
| D11 | The test compares `raid/` with the register in `board-export/work.md`. It stays after the move. | Until BD1.3 retires the board, an edit on the board must fail a test, not get lost. | A frozen copy of the register in `testdata/`: a second copy of all 86 entries. |
| D12 | `items` exports `Parse(path, data) Entry`, a wrapper of its `parse`. | The check reads the items in the form the index gives, with no second YAML reader. | Start a whole index over a files fake in the test: more code for the same result. |
| D13 | `tools/raid.py` and the pointers in `ch5/i2/records.md` ("In the RAID register") stay as they are. | The IDs do not change, so the pointers hold. The retro decides about ad hoc scripts (F22.i, LN2.7). | Delete `raid.py` now: the board export still holds its tables until BD1.3. |

## Interfaces

This package adds no hub request, command or page. Its ways in and out:

- **The files `raid/<ID>.md`.** Written once by the converter. Read by the Items index (IT1.1) like any Markdown
  file, so `items/get` (IT1.3) and `items/query` (IT3) give them. A person or a worker changes them with an editor
  and Git. Message type of a read: `msg.Item` (`path`, `template: "raid"`, `hash`, `fields`, `body`).
- **`learn.CheckRaid(entries []items.Entry) []string`.** Called by the test today. Later callers: the retro report
  (LN2.2) and a checks rule. Request: the entries whose `Template` is `raid`. Answer: one line per breach, as
  `raid.py` prints it (for example `R7: a live entry needs P and I`); none when the items pass.
- **`items.Parse(path string, data []byte) items.Entry`.** Called by the check's test and the converter. The same
  parse the index uses.
- **The test flag `-write`.** Called by the builder once, through `go test ... -args -write`. It reads
  `board-export/work.md` and writes `raid/`.
- **`items/put` of `raid/`.** Not answered today: the owner rule of IT1.3 has no writer for `raid/` (see "Open").

## Dependence on BD1.1

BD1.1 "Requirements as items" is designed at the same time. Both packages use the same form, and I assume BD1.1
does too:

- one item per row, `<folder>/<ID>.md`, the ID only in the file name;
- `template: <name>` without a version (`requirement`, `raid`);
- lower-case values for kinds, integers for numbers;
- board markup (`<br>`) turned into Markdown;
- a converter in the test, run once with `-write`, and a test that compares the items with the board export.

If BD1.1 takes another form, I take its form before I build, so that one form holds. Neither package calls the
other.

## Ports and message types

None at run time. The test reads files of the repository (`raid/`, `board-export/work.md`) through `os`, as the
IT1 tests read the project files. Type: `items.Entry`.

## Tests

`se/internal/learn/raiditems_test.go`:

- T1 (the card) every entry of the board export is one item in `raid/`, and every item in `raid/` is one entry:
  same ID, type, P, I, From, State; the body plus "Tripwire: ...; fallback: ..." gives the entry text back.
- T2 (the card) `CheckRaid` on the items of `raid/` gives no breach.
- T3 `CheckRaid` finds each rule's breach on small items made in the test: a doubled ID, an unknown state, "merged
  into" an ID that does not exist, a live entry without P or I. The lines equal `raid.py`'s lines.
- T4 the heat map of the items (live entries per P and I) equals the board's heat map. This proves D8 loses
  nothing.
- T5 each item of `raid/` reads with no `Problem` and with `Template` "raid".

`se/internal/items/index_test.go`: T6 `Parse` gives the same entry as the index for one file.

## Open

1. **A writer for `raid/`.** The owner rule of `items/put` (IT1.3) has no element for `raid/`. Iteration 1's
   `se raid add` wrote `docs/raid.md` as process. Question: does process own `raid/`? I do not change IT1.3's
   table in this package.
2. **`check` field.** The integration test IT4 says "R2's tripwire fired". Iteration 1 ran a `check` command per
   entry. No board entry has one. LN2.2 decides whether the field comes back.
