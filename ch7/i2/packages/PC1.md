---
id: PC1
title: Private check
group: PC1
serves: [F54.d, Q8, DEC-10c]
in: [MSG1.2]
where: [se/internal/private/]
---
# PC1 Private check

## What the package does

It removes private data from a text before the text leaves a session: a field report, an issue text, a commit
message, a finding. It replaces each match by `<label>` and says where it removed something, never what. A raw note
never leaves: the check refuses it. The check knows two lists. The public list holds the patterns of private data
(user-profile paths, personal e-mail addresses, enterprise GitHub hosts, machine names in UNC paths). The person's
private list holds their own terms (names, an employer, machine names). It lives outside the repository. The
Learn element sends its field reports through a door that runs the check first.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | Port the public term list of old SE's public check (`components/public-check/terms.toml` on `main`): its four labels, generic names, service addresses and accept filters. The patterns are written again in RE2 (Go `regexp`); the lookbehinds become a check of the rune before the match. | Reuse the tested list. RE2 needs no new dependency. | `regexp2` (the old dependency): a second regex engine for four patterns. |
| P2 | The private list is a text file with one term per line, as the old `.public-check.local`: a regex (RE2, matched without case), `off:<label>` to switch a public label off, `#` for comments. Its path is the setting `private.list`, default `~/.se/private.local`, outside every repository. | The person keeps private data out of the repository (F54.b). One form the person already knows. | A setting with the terms as its value: settings go into `se.toml` or the session, which can be shared. |
| P3 | Remove, not refuse: `Scrub` gives the clean text and the hits (line, column, label). A hit never holds the matched text. | F54.d and DEC-10c: findings go public after a pattern scrub alone; Q8: no check by hand. The old check printed labels only. | Refuse and ask the person: Q8 says a check by hand is not wanted. |
| P4 | `Check(kind, text)`: the kinds `field-report`, `issue`, `commit-message` and `finding` are scrubbed. The kind `note` is refused with Q5: a raw note never leaves; the remedy names the field report. An unknown kind is refused. | The card's test. A raw note holds what the person said; only its mapped finding may leave (LN1). | Scrub a note and let it out: the note's words are private by kind, not only by pattern. |
| P5 | Learn's door (`Door`) sits on Learn's caller ports. `Put` (items/put) refuses an item of template `note` and scrubs the body and every text field before it sends. `Run` (programs/run) sends the ask unchanged and scrubs the answer's text and lines, because program output goes into findings. `Ask` (person/ask) passes the question and the answer unchanged: they stay in the session. A refusal of the responder reaches the caller unchanged (Q5). | The PC1 row lists these three caller ports of the instance `learn`. The private check is where Learn's data leaves. | A check in each Learn function: one missed call leaks. |
| P6 | `settings/effective` gives `private.list`. Default (not provided) and a set without the key: the default path. | The contract row; one place for the path. | An environment variable: SE reads its settings from the hub. |
| P7 | The commit gates of the old check (tracker references, attribution trailers, the project identity) are not ported. | They are rules of a public repository, not private data. The session's attribution lines name a service address, which the e-mail filter keeps. | Port the whole old check: most of it scans Git trees, which is the VC element's work. |

## Ports and message types

Instance `learn` of `wiring.yaml`: caller of `items/put` (ask `request`, answer `item`), `person/ask` (ask
`request`, answer `answer`) and `programs/run` (ask `request`, answer `answer`); reader of `settings/effective`
(type `settings`). The check itself takes text and gives text, hits and a `*msg.Refusal`.

## Tests

In `se/internal/private/private_test.go`. Every private value is made up (`Jane Roe`, `Kestrel Rotor Works`,
`krw-lab-07`, addresses under `.test`).

- T1 `TestSeededItemIsRemoved` (card): a seeded private term and a seeded address are removed from a field report,
  an issue text and a commit message.
- T2 `TestRawNoteIsRefused` (card): the kind `note` is refused with cause, expectation and remedy; nothing comes back.
- T3 `TestPublicPatterns`: user-profile paths (Windows and Unix), a personal address, a `ghe.com` host and a UNC
  machine name are removed with no private list.
- T4 `TestGenericNamesStay`: `/home/user/`, `C:\Users\Public`, `<name>@example.com`, `noreply@anthropic.com`,
  `git@github.com:` and a placeholder path stay.
- T5 `TestHitsHoldNoText`: the hits name line, column and label; no hit and no refusal holds the matched text.
- T6 `TestListForm`: comments, blank lines and `off:<label>` are read; a bad regex is refused with its line.
- T7 `TestUnknownKind`: an unknown kind is refused.
- T8 `TestDoorPutScrubs`: `Put` sends a field report with the seeded term removed from body and fields.
- T9 `TestDoorPutRefusesANote`: `Put` of an item of template `note` is refused and sends nothing.
- T10 `TestDoorRunScrubsTheOutput`: `Run` sends the ask unchanged and removes a profile path from the answer.

Contract tests (`ch6/i2/verification.md`, PC1: `items/put` 4, `person/ask` 2, `programs/run` 2,
`settings/effective` 3), in `contract_test.go`, as the instance `learn`:

- C1 `items/put` sends within assume; C2 takes the answer of "a field report without an issue"; C3 passes on the
  refusal of "a path the caller does not own" unchanged; C4 takes the answer of "an answer the template does not
  allow".
- C5 `person/ask` sends within assume; C6 takes the answer of "the retro asks before it builds a tool".
- C7 `programs/run` sends within assume; C8 takes the answer of "vale on the changed prose".
- C9 `settings/effective` reads the default; C10 reads example "a session setting"; C11 refuses a newer major
  version.

## Red

The package was a stub: `Check` gave the text back, the readers read nothing, the door sent nothing.

- T1 `TestSeededItemIsRemoved`: `field-report: [Jane Roe Kestrel Rotor Works KRW-LAB-07 jroe@kestrel-rotor.test
  C:\Users\jroe] left in "..."`, and the same for `issue` and `commit-message`.
- T2 `TestRawNoteIsRefused`: `Check of a note: <nil>; want a Q5 refusal`.
- T3 `TestPublicPatterns`: one line per pattern, for example `"mail jane.roe@mailbox.test today": ... []
  <nil>; want label email-address`.
- T5 `TestHitsHoldNoText`: `hits: []; want 2`.
- T6 `TestListForm`: `off and a term: ...`, `a bad regex: <nil>; want a refusal naming line 2`, `off of an unknown
  label is taken`.
- T7 `TestUnknownKind`: `Check of kind chat: <nil>; want a refusal`.
- `TestLoad`: `the loaded list: "Jane Roe"`.
- T8, C1, C5, C7: `calls: []; want one of items/put` (and `person/ask`, `programs/run`).
- T9 `TestDoorPutRefusesANote`: `Put of a note: <nil>; want a refusal`.
- T10, C2, C4, C6, C8: `fakehub: the scripted call 1, programs/run, did not happen` (and the others).
- C3: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`.
- C9, C10, `TestSettingsSetTheList`: `FromSettings on the default: {List:} <nil>; want the list ~/.se/private.local`.
- C11: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`.
- T4 `TestGenericNamesStay` passed on the stub: a stub that removes nothing keeps every generic name.

A mutation check after green: the door's fields not scrubbed, a note let through, the program output not scrubbed,
and example domains taken as personal each fail one test. The lookbehinds off failed none at first; T4 got a URL
case (`https://example.org/home/jroe/page`), which now fails when they are off.

## Design output

**Built.** `se/internal/private/`:

- `private.go`: `List` (`Public`, `ParseList`, `Scrub`, `Check`, `Terms`), `Hit`, the kinds, `Config`,
  `FromSettings` and `ReadSettingsRaw` (reader of `settings/effective`), `Load`.
- `public.go`: the public list, ported from `components/public-check/terms.toml` on `main`: `user-profile-path`
  (Windows and Unix), `email-address`, `enterprise-github-host`, `unc-machine-name`, with the old generic names,
  placeholders and service addresses.
- `door.go`: `Door` (`Put`, `Ask`, `Run`) on the caller ports of the instance `learn`.
- `private_test.go` (T1 to T10 and `TestLoad`), `contract_test.go` (C1 to C11 and `TestSettingsSetTheList`).
- Fixtures: `request/a-field-report-without-an-issue.yaml`, `request/the-retro-asks-before-it-builds-a-tool.yaml`
  (the asks of the two examples) and `settings/all-defaults-from-manifests.yaml` (the default of
  `settings/effective`, with one setting, needed by the fake hub).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. All private values in the tests
are made up.

**Differences from the design input.** None in the decisions. The UNC pattern keeps the raw form only (two
backslashes); the old list also took the JSON-escaped form (four backslashes), which needs a conditional group
that RE2 lacks.

**Findings for later packages.**

- LN1.3 (field report) and IS1.2 (worker skill): send the field report with `Door.Put`, or run `List.Check` with
  the kind before any other way out (`gh` issue text, a commit message). Build the list once per session with
  `FromSettings` and `Load`.
- A commit message: the check removes private data but does not refuse; the hook that writes the commit must use the
  clean text. The old gates (tracker references, attribution trailers, the commit identity) are not ported (P7).
- The settings package: register `private.list` (text, default `~/.se/private.local`) in the manifests. The
  fixture `settings/all-defaults-from-manifests.yaml` recorded here holds one setting only; the owner records the
  full set. The tests here do not depend on its content.
- The setup (or `se init`): create `~/.se/private.local` with a comment that explains the form, so the person
  knows where their terms go.
- The private list has no `allow:` form (the old one let a hit pass in one file). A false hit is a `<label>` in a
  public text; the person adds `off:<label>` only for a whole label.

## Open

1. **The private list's place (P2).** Provisional decision: `~/.se/private.local`, set by `private.list`. The old
   check used `.public-check.local` at the root of each repository (ignored by Git). Question for the person: one
   list per machine, or one per project?
2. **Terms are matched without case (P2).** The old local list was matched as written. Matching without case removes
   more; a term like `Rig` also removes `rig`. Question: is that wanted?
3. **`person/ask` and `programs/run` (P5).** The row lists them, but the check needs neither for itself. Provisional
   decision: the door passes a question to the person unchanged (it stays in the session) and scrubs program
   output (it goes into findings). Question: must a question to the person be scrubbed too, for example when the
   chat is shared?
4. **No check by hand (Q8).** The check removes and goes on; it never asks the person. If a pattern misses a private
   value, the value leaves. The only safety net is the person's private list.
5. **Fixture ownership.** `settings/all-defaults-from-manifests.yaml` belongs to the settings package. If it records
   other content under the same name, the merge keeps the owner's file; the tests here still pass.
