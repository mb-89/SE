---
id: EX1.1
title: One help
group: EX1
serves: [F8.g, DEC-6f, DEC-U1]
in: [MF1.2, RG1.2]
where: [se/internal/help/]
---
# EX1.1 One help

## What the package does

It is the element Help. It answers `help/ask` from the help entries of the value `registry/manifests`: one entry
per command, parameter and guard, and each manifest's terms, topics and rules (MF1.1 F12). One match gives the
entry's text and its link `se help <topic>`. Several matches give a list, one line each. Where a command does what
is asked, the answer names the command and how to call it. Help runs nothing and changes nothing (DEC-U1).

The card was marked "port, person review". It was built without a person. See "What a person would have had to
decide" at the end.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | Take EX1 D1, D2 and D4 as proposed. Each element's manifest holds its help entries; the element reads them from `registry/manifests`. | MF1.1 F10 and F12 built this already. | A central help file (EX1 rejects it). |
| H2 | The search, in order: (1) the question, in lower case, is a topic: that entry. (2) Else the entry whose topic words are all words of the question, the one with the most words: that entry. (3) Else every entry with a word of the question in its topic or text: a list. (4) Else no entry. Short words (`what`, `how`, `does`, `a`, `we`, ...) are left out, and a final `s` is dropped. | It meets the six contract examples with one rule: `DSM` and `what is DSM?` find the term; `how does a step work?` finds the topic "how a step works", not the term "step"; `what do we do next?` finds the command `next`; `gate` finds no topic and lists "gate review". | A score over the text (tf-idf): harder to predict. An agent in the shell: EX1 D2 says no agent. |
| H3 | Two entries with one topic (the command `benchmark` and the term "benchmark") answer together, one paragraph each. | Both are exact. Choosing one would hide the other. | The command first, the term dropped. |
| H4 | The answer of one entry adds how to reach it: a command gives `se <name>` and `/se:<name>` for the places it declares (or "the agent's tool se_<name>"); a parameter and a guard give `se cfg get <key>` for the value and its source; `see` gives `se help <name>`. | EX1 D4 and the example "workers.cap" of EX1. | Running `cfg get` for the value (DEC-U1 rejects it). |
| H5 | No question gives the general help: one line per command with its purpose, the text says how to search. | Contract example "the general help"; story 3 `se help`. | The same as `se -h`: `se -h` lists shell commands only; help lists every command. |
| H6 | A question with no entry, asked in a session (the ask has a session), asks `items/query` for items of template `term` and answers from a term whose name is a word of the question. Without a session, or without such a term, the answer says "no help entry" and `needs_person` stays false. | The wiring gives Help the call `items/query`; EX1 open point 1 moves the glossary to items. The shell form stays fast and calls nothing. | Answer from the whole project (G3): that is the agent's work in the session, not the element's. |
| H7 | The manifest form gets a fourth entry kind `rule`: the help of a finding's rule, topic = the rule id. A finding's link `se help <rule>` then finds it. | Many rules link `se help <rule>` (Q5). A rule is not a term. | Kind `term` for rules: `se help` would call a rule a glossary term. |
| H8 | The registry value is read on each ask from the port. While no writer answers, the default (the manifests built into SE) is used; if the hub gives no messages for it, the element loads `registry.Builtin()` itself. | MF1.1 usage note. No writer publishes `registry/manifests` yet (RG1.2 L1). | Load the built-in manifests only: a component's entries would never show. |

## How a rule gets its help entry

The element that owns the rule adds an entry to its manifest: `topic: <rule id>`, `kind: rule`, the text (why the
rule exists and what fixes it). A guard needs no extra entry: its `guards` entry gives `guard.<name>` (MF1.1 F9).
A rule of an element without a manifest has no place yet (MF1.2 D3).

Tonight's rules:

- VC1.3 `boundary.git`: Checks has a manifest. Mechanical: added to `checks.yaml`.
- IT1.5 `items.link-missing`, `items.link-ambiguous`, `items.unreadable` (and IT1.3 `items.template`): Items has
  no manifest (MF1.2 D3), and a manifest without a command breaks the contract example "se -h". Not added. See Open 2.
- SH1.1 `guard.shell.<rule>` (eight rules): these are guards, each with a setting key. Declaring them is a decision
  on settings (owner, default), not a help text. Not added. See Open 3.

## Ports and message types

Instance `help` of `wiring.yaml`: answers `help/ask` (request → answer); reads `registry/manifests` (item); calls
`items/query` (request → item). `settings/effective` is EX1.2's. Message types: `request`, `answer`, `item`.

## Tests

In `se/internal/help/help_test.go`:

- E1 `TestEveryEntryIsFound` (card): each command, parameter, guard, term, topic and rule of the built-in manifests
  is found by its topic, and the answer has its text and the link `se help <topic>`.
- E2 `TestHelpChangesNothing` (card): every contract example asked through the hub makes no call and writes no
  value; the value `registry/manifests` is unchanged.
- E3 `TestSearchRule`: the four steps of H2 on a small manifest set; the short words; a final `s`.
- E4 `TestAnswerNamesTheCommand`: a command's answer names `se <name>` and `/se:<name>` from its places; a
  parameter names `se cfg get <key>`; a guard `se cfg get guard.<name>`.
- E5 `TestBadAskIsRefused`: an unknown argument and a question that is no text are refused with Q5.
- E6 `TestRuleEntryIsFound`: a manifest with an entry of kind `rule` loads, and `se help <rule>` finds it;
  `boundary.git` is found in the built-in manifests.

In `se/internal/help/contract_test.go` (`contracts.md`, help, 14 tests; EX1.1 takes 12 of them, EX1.2 the
`settings/effective` three):

- C1 to C6: `help/ask` answers each example ("the general help", "how does a step work", "what is DSM, in the chat",
  "what is DSM, in the shell", "gate has no exact entry", "what do we do next"); the answer meets guarantee and the
  example; no call.
- C7: `help/ask` refuses a newer major version.
- C8, C9: `items/query` sends within assume; takes the answer of example "the interface requirements".
- C10 to C12: `registry/manifests` reads the default, reads example "se -h", refuses a newer major version.

New fixture: `item/registry-help-entries.yaml` (the `given` of each `help/ask` example), with two manifests.

## Red

The tests ran first against stubs: `Entries`, `EntriesOf`, `ReadManifestsRaw` and `Ask` gave "not built", and
`Answer` gave an empty answer. The fixtures `item/registry-help-entries.yaml`, `answer/what-is-dsm.yaml` and
`answer/gate-has-no-exact-entry.yaml` were in.

- E1 `TestEveryEntryIsFound`, E3 `TestSearchRule`, E4 `TestAnswerNamesTheCommand`, E6 `TestRuleEntryIsFound`:
  `Entries: not built`.
- E5 `TestBadAskIsRefused`: `an unknown argument: not built; want a refusal with cause, expectation and remedy`.
- E2 `TestHelpChangesNothing`: `the general help: refused: help failed to answer help/ask: not built` (one line per
  example).
- C1 to C6 `TestContractAnswersTheExamples`: `Ask: [] refused: help failed to answer help/ask: not built` (six
  subtests).
- C8 `TestContractQuerySendsWithinAssume` and C9 `TestContractQueryTakesTheExample`: the same refusal.
- C10 `TestContractManifestsReadsTheDefault`: `EntriesOf the default: 0 entries, not built`.
- C11 `TestContractManifestsReadsTheExample`: `kit: the reader fails on message 1 of the fixture
  item/manifests-built-into-se.yaml: not built` (one line per manifest).
- C12 `TestContractManifestsRefusesNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got the
  plain error not built`.
- C7 `TestContractRefusesNewer` passed on the stub: the hub refuses a newer ask before the element sees it, as for
  every responder (`hub/route.go`). It stays as the contract test.

After the code was in, the sample tests failed once for a reason in the test: `Entries of the sample: 0 entries`
(the sample file sat in a subfolder of the test file system). `TestNoGlobalState` then refused the word list as a
package variable; it is a function now.

Mutation checks after green: with step 2 of H2 off, 7 failure lines (E3, E4, C1 to C6); with "the most words win"
off, 7 failure lines.

## Design output

**Built.**

- `se/internal/help/help.go`: `Entries` (the entries of the value `registry/manifests`, with each command's places
  and purpose), `EntriesOf` (a value as a reader gets it; the built-in manifests while no writer and no default),
  `ReadManifestsRaw`, `Answer` (the search of H2 to H5), `Ask` (one ask, with the term query of H6) and `Serve`.
- `se/internal/help/help_test.go` (E1, E3 to E6) and `contract_test.go` (C1 to C12, E2).
- `se/internal/registry/manifest.go`: the entry kind `rule` (H7).
- `se/internal/registry/manifests/checks.yaml`: the rule entry `boundary.git`. The default fixture
  `item/manifests-built-into-se.yaml` is written again with `-update`.
- Kit fixtures: `item/registry-help-entries.yaml`, `answer/what-is-dsm.yaml`, `answer/gate-has-no-exact-entry.yaml`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. No old test changed.

**Differences from the design input.**

- EX1 D3 (`/se:help` in a session; the agent answers from the project when no entry exists) is the agent binding's
  part. The element gives the entry, the list, or "no help entry"; in a session it also looks for a term item (H6).
- EX1 D2 says `se help` alone equals `se -h`. Here it lists every command, not only the shell's (H5).
- The story line `/se:help why was my push refused` finds the command `push` by the word "push", not the guard
  `guard.git.force-push`. The search reads topics, not causes. The agent in a session can do better; the shell
  form cannot without a refusal's link. The refusal of a guard carries the link `se help guard.<name>`, which finds it.

**Findings for later packages.**

- RG1, the host of responders (HUB1.3 Open 2): `se help` in the shell still prints "not implemented", because no
  process answers `help/ask`. Help needs no state, so the shell process can serve it itself: start
  `help.Serve` on the bus of the call and add `help/ask` to `Answered` in `app.commandLine`.
- RG1.3: the agent's tool `se_help` gets the same answer. The session form (`/se:help`) should show `text`, then
  `lines`, then `link`.
- Every element with a rule: add `{topic: <rule>, kind: rule, text: ...}` to its manifest, then run
  `go test ./internal/registry -update`. `TestEveryEntryIsFound` then checks it.
- EX1.2: `settings/effective` is not read here. The answer of a parameter or a guard names `se cfg get <key>`; EX1.2
  can add the value and its source.
- The fixture `item/registry-help-entries.yaml` is a hand-written subset. It does not follow the built-in manifests.
- PG15: every help link of the pages can be checked with `help.Answer(entries, topic).Link != ""`.

## Connected

The process of the call answers `help/ask` (`se/internal/app/help.go`): `se help`, and the agent's `se_help`, which
`/se:help` uses. Each rule that a finding links to has its entry in the manifest of its element. Two tests of
`se/internal/app/remedies_test.go` keep it so: each link `se help <rule>` leads to an entry of its own, and each command
that a remedy names runs.

## Open

1. **The term items (H6).** Provisional decision: in a session, a question with no entry asks `items/query` for
   template `term`, and a term item answers by its `fields.term` or its file name. No template `term` exists yet
   (EX1 open point 1). Question for the person: is the glossary's home items of template `term`, and is this the
   use of the wiring's `help.query`?
2. **Rules of an element without a manifest.** `items.link-missing`, `items.link-ambiguous`, `items.unreadable` and
   `items.template` have no entry. Items has no manifest (MF1.2 D3), and a manifest without a command breaks the
   contract example "se -h". Question for the person: does Items get a manifest (then "se -h" should read "some
   manifest has a command", a change of `contracts.cue`), or do the item rules go into the Checks manifest?
3. **The shell guards of SH1.1.** `guard.shell.<rule>` (eight rules) are guards with setting keys. Their entries
   come for free once the process manifest declares them as guards (`guards: [{name: shell.nested, ...}]`), but that
   also declares eight settings with a default. Question for the person: declare them in the process manifest, with
   default `on`?
4. **The entry kind `rule` (H7).** Provisional decision: a fourth kind in `manifest/1`. Question for the person: is
   a rule's help a manifest entry, or should each rule have an item (a page of the book) that the link names?

## What a person would have had to decide

The mark "person review" fits two points: H6 (where the glossary lives, and what `items/query` is for) and Open 2
(Items without a manifest). The search rule H2 and the answer form H4 follow from the contract examples and EX1's
decisions; a person would only tune them. The rest is mechanical from MF1.1 and RG1.2.
