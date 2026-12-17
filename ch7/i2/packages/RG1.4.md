---
id: RG1.4
title: Corrected input
group: RG1
serves: [F33]
in: [RG1.1]
where: [se/internal/registry/correct.go]
---
# RG1.4 Corrected input

## What the package does

It corrects an input that has one certain reading, and reports the correction with the answer (F33, C43 use 9). An
input with two or more readings is refused, and the refusal names each reading (Q5). One rule serves both doors: the
shell's generated parser (`cli.Parse`, RG1.2) and the agent's argument check (`mcp.Args`, RG1.3).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | `registry.Correct(input, word, choices)` gives the one choice that the word means. A choice is a reading of the word when it differs only in letter case, when it is at edit distance 1 (a swap of two neighbour letters is one edit), or when the word is a prefix of it with at least two letters. | RG1 D3 (distance 1 or a unique prefix). The letter-case rule is the old `caseFix` of `app`. | A prefix of one letter: `--s` is a guess, not a certain reading. A distance of a quarter of the letters (the old `cli.Near`): it suggests, it does not correct. |
| C2 | A reading in another letter case wins over the other readings. Else exactly one reading is a correction; two or more are a refusal that names each; none is the old refusal ("takes one of ..."). | `Error` and `error` would else be two readings of `ERROR`. | Take the nearest of two readings: that is a guess (F33 "without doubt"). |
| C3 | Correct reads only closed sets: the values of an input with `values`, the flags of a shell command (with the value flags of RG1.2 L4), and the argument names of an agent tool. A free text, a number and a command name are not corrected. | A free text has no set to read it against. The command name is the first word, which `app` corrects in letter case today (RG1.2 finding). | Correct the command name too: `se nxt` could mean an old command; see Open 2. |
| C4 | The edit distance moves from `cli/closest.go` to `registry.Distance`; `cli.Closest` calls it. | `registry` cannot import `cli` (cli imports registry). One distance for the whole of SE. | A second copy of the distance. |
| C5 | The report is one line per correction: `se: corrected: <input> <word> -> <choice>`. The shell writes it on stderr before the answer. The MCP tool's text starts with it. | The form of the old correction of a command name (`se: corrected: STATUS -> status`). The agent reads the tool's text only. | A field in the request: the responder does not need it. |
| C6 | `cli.Parse` keeps its form. `cli.ParseCorrected` gives the corrections too. `mcp.Args` gives the corrections as a second result. | RG1.2's tests call `Parse`; only the doors need the report. | Change `Parse`: every caller would drop a value. |

## Ports and message types

None. The correction happens before the request is sent; the request carries the corrected args.

## Tests

In `se/internal/registry/correct_test.go`:

- T1 `TestNearMissIsCorrected` (card): a swap, a missing letter, a letter case and a prefix each give one choice and a
  correction; an exact word gives no correction.
- T2 `TestTwoWayMissIsRefused` (card): `of` against `on` and `off` is refused, the refusal names both, with cause,
  expectation and remedy; a word with no reading is refused and lists the choices.
- T3 `TestLetterCaseWins`: `ERROR` against `error` and `errors` gives `error`.

In `se/internal/cli/correct_test.go`:

- T4 `TestShellCorrectsAndReports` (card): `se cfg set k v --scop project` and `--scope projet` run with
  `scope: project`, and stderr names each correction; a two-way flag value is refused, exit 2, with both readings.

In `se/internal/mcp/correct_test.go`:

- T5 `TestAgentArgsAreCorrected` (card): a near-miss argument name and value are corrected, and the tool's text
  starts with the corrections; a two-way value is a tool error that names both.

## Red

The tests ran first against stubs: `Correct` gave the word with no correction, `Distance` gave 0, and
`ParseCorrected` called the old `Parse`.

- T1 `TestNearMissIsCorrected`: `Correct("scpoe"): "scpoe" <nil> <nil>; want "scope" and a correction` (and the five
  other words).
- T2 `TestTwoWayMissIsRefused`: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal` (three
  times).
- T3 `TestLetterCaseWins`: `ERROR: "ERROR" <nil> <nil>, want error` and `Distance is not the optimal string alignment
  distance`.
- T4 `TestShellCorrectsAndReports`: `se cfg set k v --scop project: 2 "" "se: refused: se cfg set has no input
  --scop; ..."` and `--scope takes one of session, project, not "projet"`. Its two-way half passed on the stub: the
  old parser refuses `of` too, but without naming the readings. T2 covers the names.
- T5 `TestAgentArgsAreCorrected`: `the call is an error: ... se: refused: se_cfg_set has no input btach; ...`.

Mutation check after green: with no near readings (only the letter case), T1, T4 and T5 fail (12 failure lines).

## Design output

**Built.**

- `se/internal/registry/correct.go`: `Correction` (with `Line`), `Correct`, `Readings`, `Ambiguous` and `Distance`.
- `se/internal/cli/closest.go`: `distance` calls `registry.Distance` (C4).
- `se/internal/cli/line.go`: `ParseCorrected`; `Parse` calls it. It corrects flag names (`flags` lists them, with the
  value flags) and the values of an input with values. `Line.Run` writes each correction on stderr before the answer.
- `se/internal/mcp/server.go`: `Args` gives the corrections as a second result. It corrects argument names and the
  values of a text input with values. The tool's text starts with the correction lines.
- Tests: `registry/correct_test.go` (T1 to T3), `cli/correct_test.go` (T4), `mcp/correct_test.go` (T5).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. No old test changed.

**Differences from the design input.**

- RG1 D3 says "a unique prefix". A prefix needs two letters here (C1), so `--s` is no correction.
- The story of RG1 corrects `step 3.02` to `3.2`. No registered tool takes a step today, so no step is corrected.
  When a tool takes a step, its input needs `values` (or a new type that lists the steps) to be corrected.
- An agent's argument name in another letter case and with a near miss both count as readings. Two arguments that
  name one input (`scope` and `scpoe`) are refused.

**Findings for later packages.**

- A package that adds an input with a closed set of values: declare `values` in the manifest, and both doors
  correct it with no more code.
- A free text, a number and a list are never corrected. A step id, an item id or a setting key would need the set of
  ids at parse time, which only the hub has. Such a correction belongs in the responder; it can use
  `registry.Correct` and report the line in its answer.
- RG1.5, RG1.6, RG1.7 build on `ParseCorrected` (RG1.7 adds the file and stdin words there).

## Open

1. **Prefix of two letters.** Provisional decision: a prefix corrects only with two letters or more. RG1 D3 says a
   unique prefix. Question for the person: is a one-letter prefix (`--b` for `--batch`) a certain reading?
2. **The command name is not corrected.** Provisional decision: `se nxt` stays refused with a suggestion, as today;
   only the letter case of a command is corrected (`app.caseFix`). The first word also meets the old commands and
   the step targets, so a near miss there has more readings. Question for the person: should `se nxt` run `se next`?
3. **What a person would have had to decide.** The card was marked for review. The choices a person could have
   made are C1 (what counts as certain), C3 (which inputs are corrected) and Open 2. The rest follows from RG1 D3
   and the old code.
