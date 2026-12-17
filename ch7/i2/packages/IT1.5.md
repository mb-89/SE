---
id: IT1.5
title: Item findings
group: IT1
kind: feature
serves: [F31.e]
in: [IT1.4]
where: [se/internal/items/findings.go]
---
# IT1.5 Item findings

## What the package does

It makes the Items element report its own findings in the value `findings/items`. A wiki link that reaches no item
is an error finding (F31.e): for example a link to an item that was deleted. A file whose front matter cannot be read
is an error finding too (the contract's example "bad YAML in F12"). The findings are computed again after each
change of the index (IT1.2's bursts and IT1.3's puts), and once per change only.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | The finding type is `msg.Finding`, the hub's message (MSG1), built by one function of `findings.go`. | The value `findings/items` holds `finding` messages. CK1.1 (one finding shape) is not built yet; the brief says to use the type the code has today. | `checks.Finding` (`api.Finding`): the finding of the old file `.se/findings.json`, not a hub message. |
| F2 | Rules: `items.link-missing` (a link that reaches no item), `items.link-ambiguous` (a link by file name that two or more files have), `items.unreadable` (front matter that is not YAML). All have severity `error`. | The card says error. The contract names `items.unreadable` for bad YAML. IT1.4 Open 1 asks whether an ambiguous name is "missing": it has another cause and another remedy, so it gets its own rule. | One rule for both link cases: the remedy "add the item" is wrong for an ambiguous name. |
| F3 | The id is `<rule>@<path>` for `items.unreadable` (the contract's example), and `<rule>@<path>:[[<target>]]` for a link. Two links to the same target in one file give one finding. | The set is keyed by `id`. The example fixes the first form. One finding per broken target is what a person fixes. | The line in the id: the index keeps the body, not the line of a link in the front matter. |
| F4 | One writer function for the value: a `Reporter` holds the findings in parts (`put` of IT1.3, `index` of this package) and writes their union, sorted by id, when it changed. `Server` writes its put findings through it. | IT1.3's finding: `findings/items` has one writer, and the put findings and the link findings must be in the same write. | Two writes of the value from two places: each would delete the other's findings. |
| F5 | The index findings are computed with `Index.State` (IT1.2), so a second report with no change computes nothing. The watcher reports after each burst that changed the index; `Server` reports after each put. | Q21.e's rule for derived states. A broken link can come from a change in another file (a delete), so the whole index is checked again. | Check only the changed files: a delete breaks links in files that did not change. |
| F6 | Nothing is written before the first report. The hub then gives the default `#Unknown` ("?"). A report on a project with no findings writes the empty set. | The contract's default is `#Unknown`: no writer has spoken yet. | Write the empty set at once: it would say "no findings" before the check ran. |

## Ports and message types

- Writes `findings/items` (`finding`) on `sio.HubPort`.
- Reads the warm index (IT1.1, IT1.4: `Links`, `Broken`, `Entry.Problem`).
- Types: `msg.Finding`.

## Tests

`se/internal/items/findings_test.go`, the fake hub or the world of IT1.2:

- F1 contract `findings/items` "Writes example 'bad YAML in F12'": the value holds
  `items.unreadable@docs/requirements/F12.md`, severity error, with Q5's four parts; `kit.Sends` against a new
  fixture `finding/bad-yaml-in-f12.yaml`.
- F2 contract `findings/items` "Writes the default": before a report the reader gets `#Unknown`, not provided; after a
  report on a clean project, the empty set.
- F3 contract `findings/items` "Writes within the invariant": every message passes `Check` and `kit.Sends`; the ids
  are unique.
- F4 (the card, F31.e) a link to a deleted item gives an error finding: a file is deleted on disk; after the burst the
  value holds `items.link-missing` of each file that linked to it. The file comes back: the finding goes.
- F5 an ambiguous link gives `items.link-ambiguous`, which names the files.
- F6 put findings and index findings are in one value: a put whose finding clears keeps the link findings, and
  a burst keeps the put findings.
- F7 a second report with no change computes nothing and writes nothing.

## Red

The tests ran first against a stub `findings.go`: `Reporter` wrote nothing, `IndexFindings` gave nothing,
`Server.Report` did nothing.

The first run failed for a fault of the test: it read `findings/items` on the port of checks, which wiring.yaml does
not bind to that name (`refused: checks reads findings/items, but no port of checks is bound to it`). The test now
reads it as pages does. Then, against the stub:

- F1 `TestContractFindingsItemsBadYAML`: `findings/items: provided false, []; want
  items.unreadable@docs/requirements/F12.md`.
- F2 `TestContractFindingsItemsDefault`: `findings/items of a clean project: provided false, []; want the empty set`.
- F3 `TestContractFindingsItemsInvariant`: `findings/items: []; want 4 (two missing targets, one ambiguous, one
  unreadable)`.
- F4 `TestLinkToADeletedItem`: `findings/items before the delete: []` (the value was never written).
- F5 `TestAmbiguousLink`: `findings/items: []; want items.link-ambiguous@docs/a.md:[[c]]`.
- F6 `TestPutAndIndexFindingsTogether`: `after a put that the template does not allow: []; want
  [items.link-missing@docs/review/gate-6.md:[[F99]] items.template@docs/review/gate-6.md]`, and the same for the
  delete and the allowed answer.
- F7 `TestReportOncePerChange`: `IndexFindings: []`.

The first build passed every test. A mutation check after green, one at a time:

- No report after a burst: F4 fails, `findings/items after the delete: []; want [items.link-missing@docs/F12.md:[[F13]]
  ...]`.
- An ambiguous link taken as missing: F5 fails, `[items.link-missing@docs/a.md:[[c]]]; want
  items.link-ambiguous@docs/a.md:[[c]]`.
- A write of one part only, not the union: F6 fails, the put finding or the link findings are missing.
- No write check: F7 fails, `a second report with no change: 1 writes; want none`. No `Index.State`: F7 failed only
  after the test was made stronger: it now checks that the findings are kept for the generation of the index
  (`the index findings are not kept for this generation`).

## Design output

**Built.**

- `se/internal/items/findings.go`: the rules `items.link-missing`, `items.link-ambiguous` and `items.unreadable`.
  `IndexFindings(x)` gives the findings of the index, sorted by id. `Reporter` (`NewReporter`, `Set`, `Index`) is
  the one writer of `findings/items`: it holds the parts `put` and `index` and writes their union when it changed.
  `Server.Report(r)` makes a server write through a given reporter. `linkName` is the lookup name of a target, now
  shared with `resolve`.
- `se/internal/items/item.go`: `Server` writes its put findings through the reporter (made at `Serve`, or given with
  `Report`), and reports the index findings after each put. The text of a put finding did not change.
- `se/internal/items/watch.go`: `WatchOptions.Reporter`. The watcher reports at start and after each burst that
  changed the index.
- `se/internal/msg/kit/fixtures/finding/bad-yaml-in-f12.yaml`: the finding of the example "bad YAML in F12".
- Tests: `se/internal/items/findings_test.go` (F1 to F7).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, after a merge of the night branch with CL1 and VC1.3.
`go test -race -count=2 ./internal/items/` passes. No door changed in this package.

**Differences from the design input.** None.

**Findings for later packages.**

- **CK1.1 (one finding shape).** Take over `finding(rule, id, path, cause, expectation, remedy)` of `findings.go`
  and the put finding of `item.go` (`findOn`): both build `msg.Finding` by hand with severity, the four parts and
  `link: se help <rule>`. CK1.1 should give one constructor, and decide the id form: this package uses
  `<rule>@<path>` and `<rule>@<path>:[[<target>]]`; the contract's `findings/checks` example uses
  `links.missing@docs/plan.md:14` (with the line). The old `checks.Finding` (`api.Finding`, `.se/findings.json`) is a
  second shape that CK1.1 must join or retire.
- **CK2 or whoever builds the Checks monitor of links.** `findings/checks` has the example "a link that names no
  item" (`links.missing`, given `items/changed`). Items now reports the same fault in `findings/items`. One of the two
  must go, or the person sees each broken link twice. See Open 1.
- **CK1.3 (monitors) and the agent binding.** `findings/items` is written within a burst of IT1.2: about 0.4 s after a
  delete at 50,000 items, plus the time of `IndexFindings` (one pass over every link, not timed at 50,000).
- **The help element.** The rules need help entries: `se help items.link-missing`, `items.link-ambiguous`,
  `items.unreadable`, and `items.template` of IT1.3.

## Open

1. **Two reports of a broken link.** The card of IT1.5 asks Items to report a link to a missing item. The contract
   also gives Checks the rule `links.missing` in `findings/checks`, with the same cause text. Provisional decision:
   Items reports it, with its own rule `items.link-missing`. Question for the person: which element owns the broken
   link finding? Confidence: medium.
2. **An ambiguous name (IT1.4 Open 1).** Provisional decision: its own rule `items.link-ambiguous`, severity error,
   with both files in the cause and a remedy that names the folder form. Question: error or warning? Confidence:
   medium.
3. **No line in a link finding.** The index keeps the body and not the line numbers, and a link in the front matter
   has no body line. Provisional decision: no `line`. Question: should the index keep the line of each link, so that
   a finding can point to it? Confidence: high that it is not needed for F31.e.
4. **The severity of `items.unreadable`.** The contract's example says error. A file with bad YAML that is not an
   item (no template) also gives it. This ties to IT1.1 Open 1 (what is an item).
