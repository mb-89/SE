---
id: IS1.1
title: Issues from the cut
group: IS1
kind: tool
serves: [IF6.b, DEC-9d]
in: [SP4]
where: [se/internal/issues/write.go]
estimate_min: 150
---
# IS1.1 Issues from the cut

Outcome: every package of a blessed plan shows in the cockpit, in plan order and with its blockers. The queue
follows each later change of the plan, and nobody makes an issue by hand.

## For the person

1. **Answer to your note:** you are right, there is no CLI command now. You never make these issues. An agent
   keeps them in step with the blessed plan, one issue per package. The integrator filled `mb-89/SE` once by a
   script: 203 issues. This package replaces that script. A form in the cockpit for one new item of your own is a
   good idea.
   It is a cockpit feature, not this package (finding F5).
2. **What you see:** after the run, the cockpit's Plan tab lists all packages of the iteration. Ready ones are in
   the Buffer, the others count as blocked until their blockers close.
3. **Where:** SE items go into the repository of the project (`mb-89/SE`), as DEC-U43 says. The sandbox gets test
   issues only. The 35 packages you keep in the sandbox (#5 to #40) are found there and never made again. SE writes
   nothing in the sandbox.
4. **Plan changes:** a run again writes only what changed. A package text goes into its issue only before you bless
   it; after your bless, SE never changes it and lists it instead. A dropped package that nobody started is closed
   as "not planned"; one that was started stays open and is listed for you.
5. **First run:** it takes over the 203 issues in `mb-89/SE`, finds the 35 in the sandbox and makes no new issue.
   It changes nothing you are reading now. About 250 writes, under GitHub's 500 an hour. A run with no change
   writes nothing.

## Bottom line

A Go package `se/internal/issues` turns the cut into issues in the cockpit's format. It works through a small port,
with a fake for every normal test. An agent starts it through one agent tool, `plan publish`, in the Work queue manifest;
it has no shell command. It finds each issue by a hidden marker with the package ID; the first run adopts the
script's issues by the ID in the title. So a repeat run changes nothing. It creates all issues first, in plan order, then the links.

What changed: the first run adopts the 203 issues of the one-off script, which the tool replaces (DEC-U52). It
finds packages in every listed repository, the sandbox included, so it never makes a second issue.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| In: publish the plan | an agent: the integrator today, the dispatcher (WQ2) later | MCP tool `plan publish` of `se mcp`, from the Work queue manifest (`places: tool` only); hub request `plan/publish` | `write` (bool, default false: a dry run), `iter` (text, default from the cut's folder `ch6/i<n>/`), `cut` (path, default `ch6/i<n>/packages.yaml`) | `msg.Answer`: `text` with the counts (created, updated, linked, unlinked, closed, writes left). Then the list "for the person" (changed after bless, dropped after start, two issues for one ID, duplicates); a refusal (`msg.Refusal`, cause, expectation, remedy) for a body above the limit, no token, or no GitHub remote |
| Out: GitHub issues | this package | REST door `se/internal/io/github/plan.go`, HTTPS to `api.github.com`, version `2022-11-28`, token from `GH_TOKEN` | list issues (`labels`, `state=all`, `If-None-Match`), create, update (title, body, labels, state, reason), comment, blocked-by links (list, add, remove), labels (list, create) | JSON of the GitHub REST API; `ETag`, `Retry-After`, `x-ratelimit-*` headers |
| In: the plan | this package | `sio.Files`: `ch6/i<n>/packages.yaml` and `ch7/i<n>/packages/<ID>.md` | | |
| In: the repository | this package | `sio.VersionControl`: the URL of the remote `origin` gives `owner/name` | | |
| In: time | this package | the clock door (fake in tests): pace, waits, the date of the first version row | | |
| Out: the cockpit | nobody calls it | the issues are the only shared state (DEC-U43) | | |

## What the package does

- Reads the cut and the package files. For each package it makes the body: the package file when it exists, else
  a short body made from the card.
- Checks all bodies before any write. A body above 65,536 characters (DEC-U43) refuses the whole run and names the
  package to split.
- Lists the issues of the iteration once and matches them to packages by the marker.
- Makes sure the `se:` labels exist and creates the missing issues in plan order. Then it updates where the rule
  allows, sets and removes blocked-by links, and closes the issues of dropped packages.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | No shell command. One agent tool `plan publish` (Work queue manifest, `places: tool`) calls `issues.Write`. | The person's note: no CLI command. The person never makes these issues; an agent does, after the plan bless. | `se issues write` (the first version). A cockpit form: the cockpit writes only the person's answers (DEC-U43), and 240 items by hand is not a form's job. |
| D2 | New issues go to the project's own GitHub remote (`origin`). To match package IDs, IS1.1 reads every repository of the setting `plan.repos` (a list of `owner/name`, default `origin`; today `mb-89/SE` and `mb-89/se-sandbox`). A package with an issue in any of them is matched and never made again. IS1.1 writes only to issues of `origin`. | DEC-U43: each item lives in the repository it is about. The person keeps 35 packages in the sandbox and does not want them moved. The cockpit's list lives in the browser, so SE needs its own copy of it. | A `--repo` flag. Reading the cockpit's list: SE cannot read the browser's storage. Moving the sandbox items: the person said no. |
| D3 | The logic is a plain Go package behind the port `issues.Host` (list, create, update, comment, links, labels). A fake runs every normal test. | Only what IS1.1 calls. Under DEC-U46 the package moves into the Work queue module with no change to its logic. | VC3.1's `host/issues`: its contract has only `read` and `write` of a body (finding F1). |
| D4 | The real door is `se/internal/io/github/plan.go`: `net/http`, no local HTTP cache, `If-None-Match` on lists, the body length read back after each write. Its test runs against `httptest` on loopback. | Only doors meet the world. SP4 findings 2, 4 and 6. | `gh api` through the programs door: one more program on the person's machine. |
| D5 | Each body starts, after its front matter, with one hidden line: `<!-- se:package {"v":1,"id":"IS1.1","iter":"2","cut":"<sha256>"} -->`. Then the versions list (DEC-U51) with row v1 "Initial version". Then the package text. `cut` is the SHA-256 of the package text as IS1.1 wrote it. | GitHub hides the comment. A title can change by hand. The hash tells IS1.1's own text from a text that a worker or the person wrote. | The title alone: a title can change by hand. The title is used only once, to adopt an issue without a marker (D6). |
| D6 | Adoption. An issue with `se:package`, the iteration label and the package ID in its title, but no marker, is adopted. If it is open with no state label or `se:design`, IS1.1 writes one body: the marker, the versions row, and its package text. Equal titles and labels get no write. With any other state, or closed, it writes nothing; the issue stays matched by its title. Two such issues for one ID: neither is touched, both are listed. | The integrator's one-off script made 203 issues with the card as body. DEC-U52: this tool replaces the script, so it takes over its issues. A body change while the person reads breaks the answer's hash. | Treat them as foreign: 203 duplicates. Write the marker into all of them: 7 wait for the person now, 50 are closed. |
| D7 | Labels at create: `se:package` and `se:iter-<n>`. IS1.1 never sets a state label. Missing `se:` labels are created with a colour and a description; an existing label is never changed. | The protocol: no state label means ready or blocked; agents and the cockpit own the states. CP1 finding 2. | Overwrite colours on every run. |
| D8 | Update rule: IS1.1 writes a new title or package text only under two conditions. The issue is open with no state label or `se:design`. Its package text still has the hash `cut`. Else it writes nothing and lists it. | The cockpit's rule: change the body only while the item is yours. After `se:wait-input` the person's answer refers to the text. | Never update: a card error would stay in the queue. |
| D9 | Order: check bodies, list, labels, all creates in plan order. Then list again until all new issues are visible (at most 10 tries, 2 s apart). Then updates, links, dropped issues. | A link needs both issue numbers. The issue number is the plan order. SP4: up to 7.7 s from a write to the list. | Links per issue as it is made: a later blocker has no number yet. |
| D10 | Links: the wanted blockers of an issue are its card's `in`, in any listed repository (the dependencies API takes the blocker's `issue_id`). IS1.1 reads the links of each `origin` issue with wanted or present blockers and adds what is missing. It removes only links to `se:package` issues of the same iteration. For an issue outside `origin`, it reads its links and lists the missing ones; it writes none. | `in` is the plan. A link set to another issue stays. Cross-repository links work through REST. The sandbox items are the person's. | Compare counts only. Write links on sandbox issues: a change to items the person keeps by hand. |
| D11 | Dropped package: open with no state label: unlink, label `se:dropped`, one comment, close as `not_planned`. Started or closed: no write, listed. | No silent change to work in progress. The label tells the cockpit "dropped" from "done" (finding F2). | Close all of them. Delete: REST cannot. |
| D12 | Duplicates (a lost reply, then a rerun): the lowest number stays. A higher copy that is untouched (no state, no comment, hash unchanged) is closed as `duplicate`. Any other is listed. | A rerun must not leave two issues for one package; only an untouched copy is safe to close. | Refuse the run until someone cleans up by hand. |
| D13 | At most one write a second (clock port). A 403 or 429 gives a wait time; up to 15 minutes, the run waits; above, it stops and gives the time to go on. A rerun goes on where it stopped (D5). | GitHub's documented limit: 80 content writes a minute, 500 an hour. A first run passes 500. | Parallel writes: GitHub blocks the token, also for the cockpit. |
| D14 | A dry run is the default; `write: true` writes. The dry run reads and gives the count of writes and pauses. | The agent shows the effect to the integrator before a run on the live queue. | Write by default. |
| D15 | IS1.1 checks only what it needs to write: unique IDs, each `in` names a package of the cut, body size. | Cycles and the other plan checks are PL1.1's. | A second plan checker. |

## Rate cost

Measured on `mb-89/SE` (read only; the sandbox count is the integrator's): 203 `se:package` issues, 146 open with no state, 7 in `se:wait-input`, 50
closed `se:accepted`, 211 blocked-by links, no marker. Numbers for the current cut: 238 packages, 370 `in` links between them, 226 packages with a link. 500 packages scale
by the same ratios. Points count against 5,000 an hour; writes also against the documented 500 content writes an hour.

| Run | 240 packages | 500 packages |
|---|---|---|
| First run from nothing | 3 list pages, 1 label list, 12 labels, 238 creates, 370 links: about 625 points and 620 writes. About 65 min: 500 writes, a wait to the end of the hour, then 120. | About 1,300 points and 1,292 writes. About 2 h 10 min. |
| First run now (`mb-89/SE` with the sandbox) | 4 list pages, 1 label list, about 220 link reads; 146 body writes (open, no state), 0 creates, about 105 links (316 wanted on `mb-89/SE` issues, 69 of them to sandbox blockers; 211 set): about 480 points and 250 writes, about 5 min. 54 links on sandbox issues: read and listed, not written. | Not measured. |
| Repeat run, no change | 3 list pages, 1 label list, about 226 link reads: about 230 points, 0 writes, about 1 min. | About 480 points, 0 writes, about 2 min. |
| One package changed | The repeat cost, plus 1 to 3 writes. | The same. |

## Ports and message types

- `issues.Host`, new, with the fake `issues.Fake`. The fake logs each write with its clock time, can delay new
  issues in the list, and can refuse a write with 403 and `Retry-After`.
- `sio.Files`, `sio.VersionControl` (the remote URL), the clock door, and the setting `plan.repos` (Work queue
  manifest parameter).
- `msg.Answer` and `msg.Refusal` for the tool's answer. The request name `plan/publish` is new (finding F1).

## Tests

Element tests (`se/internal/issues/write_test.go`, fake host, fake clock, a cut and package files from `testdata/`;
no test depends on files other packages add):

- T1 `TestCutRoundTrips` (the card): a cut of 8 packages, with files for some and cards for the others, is written
  and read back. One issue each: title, labels, marker, versions row, body and blocked-by links equal the cut.
- T2 `TestSecondRunWritesNothing`: a second run makes 0 writes.
- T3 `TestFoundByMarkerNotTitle`: a title changed by hand is found and set back; a hand-edited text is not touched.
- T4 `TestAdoptsScriptIssues`: a fake like `mb-89/SE` now (cards as bodies, no markers, open, `se:wait-input` and
  closed `se:accepted`). The open ones get one body write each; the others get none; no second issue is made. Two
  issues for one ID are both listed and not touched.
- T4b `TestMatchAcrossRepositories`: a package with an issue in a second listed repository is not made again; a
  link to it is set on the `origin` issue; nothing is written in the second repository; its missing links are listed.
- T5 `TestDroppedPackage`: unstarted: unlinked, `se:dropped`, one comment, closed `not_planned`. With `se:build`: 0
  writes, listed.
- T6 `TestBodyUpdateRule`: a changed file updates the text with no state and with `se:design`. With
  `se:wait-input`, `se:input-blessed` or closed, or with a worker's text: 0 writes, listed.
- T7 `TestCreatesBeforeLinks`: in the write log, every create comes before the first link.
- T8 `TestTooBigRefusesTheRun`: 65,537 characters refuse the run before any write; 65,536 pass; characters, not bytes.
- T9 `TestLinksFollowTheCut`: an added `in` gives a link; a removed one removes it; a link outside the plan stays.
- T10 `TestPaceAndLimit`: writes are 1 s apart on the fake clock; a short `Retry-After` waits; a long one stops, and
  a rerun finishes.
- T11 `TestDuplicateAfterLag`: an untouched copy is closed `duplicate`; a touched copy is listed.
- T12 `TestLabelsEnsured`: missing labels are made with a colour; an existing one is not changed.
- T13 `TestDryRunWritesNothing`: 0 writes, and the same counts as the real run.
- T14 `TestRateCost`: synthetic cuts of 240 and 500 packages stay within the table above.
- T15 `TestRepositoryFromRemote`: the SSH and HTTPS forms of `origin` give `owner/name`; no GitHub remote is a refusal.
- T16 `TestToolInManifest`: `plan publish` is in the Work queue manifest with `places: tool` only, so no shell
  command exists.

Door tests (`se/internal/io/github/plan_test.go`):

- R1 `httptest` on loopback: headers, paging by `Link`, weak and strong ETags, the length read back, 403 with
  `Retry-After`.
- R2 only with `SE_REAL=1` and `SE_SANDBOX_REPO`: a cut of 5 packages round-trips through the sandbox with iteration
  `test`. A guard refuses any other repository and any write to an issue without `se:iter-test`. At the end it
  closes only its own issues. DEC-U43: the sandbox holds tests.

## Open

- **F1, for VC3.1 and the contracts.** `host/issues` has no create, labels, links or close, and `plan/publish` is
  not in `contracts.cue`. I do not change `contracts.cue`; VC3.1 or the contract owner adds both.
- **F2, for CP1 and WQ2.** `se:dropped` is new. The cockpit should not count a closed issue with `se:dropped` or
  `not_planned` as done.
- **F3, for IS1.2.** The worker keeps the marker line unchanged when it writes the body.
- **F4, for PL1.3.** A body above half the limit at the cut leaves little room for the output; IS1.1 warns above
  32,768 characters.
- **F5, for the cockpit.** The person's idea: a form in the cockpit to make one new item by hand, in the same
  format. It needs its own package.
- **Into the Work queue module (DEC-U46).** `internal/issues` stays the logic; the module gets the `Host` door and
  the clock from the hub, and serves `plan/publish`. No logic changes.
