---
id: CK4.1
title: Prose rules through Vale
group: CK4
serves: [F32.b, F32.d, F32.g, DEC-8c]
in: [CK1.1, PR1]
where: [se/internal/process/vale/]
---
# CK4.1 Prose rules through Vale

**Bottom line: built and green.** SE checks prose with Vale and its own style of six rules, plus one Go check for
repeated sentences. Vale comes in through Go only: `go install`, no package manager, no download by hand.

For the person:

- SE checks prose with Vale and an SE style (DEC-8c). Six rules: sentences over 25 words, paragraphs over 6
  sentences, words of SE's word list, guess markers ("probably", "TBD"), references to later text ("see below"), and
  four or more items in one sentence.
- "Each fact once": a sentence of 12 or more words in two items is a finding. Go checks this, because Vale reads one
  file at a time.
- Each break is a warning. Each rule is a setting (`finding.prose.<rule>`), so you can lower it or switch it off.
- Code, front matter and block quotes are not prose. A table cell is a sentence, and `<br>` in a cell ends one.
- How Vale gets onto a machine, Linux and Windows alike: `go install github.com/vale-cli/vale/v3/cmd/vale@v3.31.0`.
  It needs no C compiler, and Go fetches the newer Go that Vale needs. Go's bin folder must be on the PATH.
- Rejected: SE's own prose linter in Go (DEC-8c); Vale as a Go library (its code is in `internal/` folders, so Go
  cannot import it); Vale from apt, winget or a release download (the bless note).

## Changes at bless

The person blessed the design input with a note: "We had issues installing it under Linux. If it goes via Go, that's
okay." The changes:

- V5 keeps "no Go library", with a stronger reason: Vale's packages are all in `internal/` folders. Go refuses to
  import them from another module.
- V7: Vale comes in through `go install` only. The pinned version is v3.31.0 at its new module path
  `github.com/vale-cli/vale/v3`. Older versions use `github.com/errata-ai/vale/v3`, and a mix of the two paths fails.
- V7: the remedy of a missing Vale is the `go install` line itself. `RUNME setup` does not install Vale yet: IN1.2
  plans apt and winget, which the person does not want for Vale (finding 1).

## Interfaces

| Way | Who | Through what | Messages |
|---|---|---|---|
| Run the check | the instance `checks` (CK1.3's monitors, when built) | Go call `vale.Check{Port, Files, Temp, Session}.Run(changed, all []string)` | gives `[]msg.Finding`, sorted by id; an error only when a file cannot be read or written |
| Run Vale | the check | hub call `programs/run` (wiring `checks.run`), answered by PR1 | ask `request`: `kind: programs/run`, `args: {program: vale, args: [--config=<temp>/se-vale-<hash>/.vale.ini, --output=JSON, <temp>/se-vale-<hash>/files/<path>...]}`, `actor: agent`, `session`; answer `answer` with `text` (Vale's JSON); a `refusal` becomes the finding `prose.vale` |
| Levels | the check | hub read `settings/effective` (wiring `checks.settings`) | `settings` messages: `key: finding.prose.<rule>`, `value: off \| info \| warn \| error \| critical` |
| Files | the check | `sio.Files` | reads each changed and each listed item; writes the style, `.vale.ini` and the prepared copies into the temp folder, and removes them after the run |
| Findings | the caller | `checks.Publish` to `findings/checks` (CK1.1) | `finding`: `id`, `rule`, `severity`, `path`, `line`, `cause`, `expectation`, `remedy`, `link` |
| Set a level | person | `se cfg set finding.prose.<rule> <level>` (ST1.1) | `settings` as above |
| Read why | person, agent | `se help prose.<rule>` (EX1); the finding's `link` names it | help entry of kind `rule` in the Checks manifest |
| Install Vale | person, later RUNME | `go install github.com/vale-cli/vale/v3/cmd/vale@v3.31.0` | none; `vale` must be on the PATH |

The rules are `prose.sentence`, `prose.paragraph`, `prose.words`, `prose.guess`, `prose.foreshadow`,
`prose.enumeration` (Vale), `prose.once` (Go) and `prose.vale` (Vale does not run). No person command runs the
prose check yet; that comes with CK1.3's monitors.

## What the package does

It holds SE's Vale style (`styles/SE/*.yml`, embedded in the binary). For each run, it writes the style, a
`.vale.ini` and prepared copies of the changed Markdown files into the temp folder. It runs Vale through
`programs/run` and maps Vale's JSON alerts to findings in CK1.1's shape. One Go check finds a long sentence that two
items share.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| V1 | Style `styles/SE/`, one YAML rule per check, embedded. A `.vale.ini` and the files are written per run into `<temp>/se-vale-<hash>/` through `sio.Files`, and removed after the run. | DEC-8c; prelim CK4 D1. A format the tool forces comes with the tool (C10). The temp folder has no owner, so no ownership table changes. | A committed `.vale.ini` in each project: a file the person did not ask for. A folder in `.se/`: a new owned, machine-local path in two tables. |
| V2 | Rules: `SE.Sentence` (over 25 words), `SE.Paragraph` (over 6 sentences), `SE.Words` (old `prose.go` list), `SE.Guess`, `SE.Foreshadow` (F32.g), `SE.Enumeration` (four or more comma-joined items with "and" or "or", F32.d). | The tool-decidable parts of F32 (prelim D2; card b, d, g). | Passive voice: Vale's check misfires on technical text, and no requirement names it. |
| V3 | F32.b in Go, `once.go` in this package: a sentence of 12 or more words (case and spaces do not count) in two items. The first item in path order keeps it; each other item gets the finding. | Vale reads one file at a time. In this package, so the new code does not import the old `checks` package (CK1.1 finding). | `checks/prose_once.go`: it pulls the old packages in. |
| V4 | Scopes: Vale skips code; `.vale.ini` skips block quotes; the prepared copy empties front matter and turns a `<br>` in a table row into a full stop and spaces. Lines and columns stay. | Probe P4: joined cells gave false alerts. Vale already splits cells, but not `<br>`. Front matter holds data fields. | Skip tables whole: table text is prose too. |
| V5 | Vale runs through `programs/run` (PR1), on the changed Markdown files only, with `--output=JSON`. An alert becomes `prose.<rule>@<path>:<line>`; two alerts of one rule on one line get `#<line>.<column>`. Cause names the match, expectation is the rule's line, remedy is Vale's message, link is `se help prose.<rule>`. | C38; CK1.1's id rule K2. | Vale as a Go library: Go cannot import its `internal/` packages. |
| V6 | Levels: `finding.prose.<rule>` in the Checks manifest, default `warn`; `prose.vale` defaults to `critical`. `off` drops the finding. | F51.b, Q10. CK1.1's `Level` is not in the code, so the package reads the keys itself (finding 2). | |
| V7 | Install: `go install github.com/vale-cli/vale/v3/cmd/vale@v3.31.0`. A Vale that does not run, or answers an error, is one critical finding with this line as remedy. The Go check still runs. | The bless note. It builds with `CGO_ENABLED=0`, so Windows needs no C compiler. | apt, winget, release binaries. |
| V8 | The old `checks/prose.go` (`doc-003`) stays for its old callers until they move. | Old tests stay green. | |

## Ports and message types

- Calls `programs/run` (`request` → `answer` or `refusal`). Reads `settings/effective` (`settings`). Reads files
  through `sio.Files`. Gives `msg.Finding` to its caller, who writes `findings/checks` through `checks.Publish`.
- No contract row for CK4.1.

## Tests

In memory, `se/internal/process/vale/vale_test.go` (fake hub as instance `checks`, fake files, recorded Vale JSON):

- P-2 `TestAlertsMapToFindings`: recorded JSON gives findings with all Q5 parts, ids and levels.
- `TestValeErrorIsCritical`: Vale's error object is one critical finding; output that is no JSON is an error.
- P-3 `TestRepeatedSentenceAcrossItems` and `TestShortRepeatIgnored`.
- P-4 `TestPrepareSplitsBrCells`: front matter emptied, `<br>` in a row only, lines kept.
- `TestCheckRunsValeThroughPrograms`: the ask of `programs/run`, the findings, and no file left in the temp folder.
- `TestStyleFiles`: `.vale.ini` and one style file per rule.
- P-5 `TestMissingValeIsCritical`.
- `TestManifestRegistersLevels` and `TestLevelsOf`.

Real suite, `se/internal/process/vale/real_test.go` (`SE_REAL=1`, `vale` on the PATH; it skips without Vale):

- P-1 `TestEachRuleFiresAndStaysQuiet` (the card): per rule, the sample gives one finding of the rule and no other,
  and the counter-sample none.
- P-4 `TestScopes`: code, front matter, a block quote and a `<br>` cell give no finding.
- `TestRecordedOutputHolds`: today's Vale gives the findings of the recorded JSON.

## Red

The tests ran first against stubs that gave nothing. Each in-memory test failed as below.

- `TestAlertsMapToFindings`: `findings []; want ["prose.guess@docs/plan.md:5 error" "prose.sentence@docs/plan.md:3 warning" ...]`.
- `TestValeErrorIsCritical`: `[] <nil>; want one critical prose.vale finding with Vale's text` and `output that is
  no JSON: want an error`.
- `TestRepeatedSentenceAcrossItems`: `findings []; want one`.
- `TestPrepareSplitsBrCells`: `Prepare: "A <br> in prose stays.\n| a<br>b | c<br/>d<br />e |\n"; want "... | a.   b | c.    d.     e |\n"`.
- `TestCheckRunsValeThroughPrograms`: `calls []; want one programs/run`.
- `TestStyleFiles`: `.vale.ini lacks "StylesPath = styles"` (and three more) and `-1 style files, 0 rules`.
- `TestMissingValeIsCritical`: `findings []; want one prose.vale and one prose.once` and `InstallLine ""`.
- `TestManifestRegistersLevels`: `no parameter finding.prose.once in checks.yaml` and `no help entry of kind rule
  for prose.once` (one line per rule).
- `TestLevelsOf`: `levels map[]; want prose.words off only`.
- `TestShortRepeatIgnored` passed in red: it asks for no finding, and the stub gave none. It fails when the length
  limit or the code skip breaks.
- The real suite passed in red with no subtest, because `Rules()` was empty; `TestStyleFiles` covered that.

After the first build, `TestScopes` failed: `ID:prose.guess@docs/scopes.md:2 ... want none`. Vale reads front
matter, so the prepared copy now empties it. Two mutation checks after green: without the `<br>` step,
`TestScopes` gives `prose.sentence@docs/scopes.md:16`; without `blockquote` in `.vale.ini`, it gives
`prose.guess@docs/scopes.md:12` and three `prose.words` findings.

## Output

**Built.**

- `se/internal/process/vale/vale.go`: `Rules`, `Style`, `Prepare`, `Map`, `LevelsOf`, `InstallArgs`,
  `InstallLine`, and the check `Check.Run`.
- `se/internal/process/vale/once.go`: `Repeats`, the F32.b check.
- `se/internal/process/vale/styles/SE/`: `Sentence.yml`, `Paragraph.yml`, `Words.yml`, `Guess.yml`,
  `Foreshadow.yml`, `Enumeration.yml`.
- `se/internal/process/vale/testdata/`: a sample and a counter-sample per rule, `scopes.md`, and `alerts.json`
  (recorded from Vale v3.31.0).
- `se/internal/registry/manifests/checks.yaml`: eight parameters `finding.prose.*` and eight help entries. The
  recorded defaults `item/manifests-built-into-se.yaml` and `settings/all-defaults-from-manifests.yaml` were
  updated with `-update`.

`gofmt -l .`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.
`SE_REAL=1 go test ./internal/process/vale/` passes on Linux with Vale v3.31.0 built by `go install`.
`GOOS=windows CGO_ENABLED=0 go install` of the same Vale builds `vale.exe`; it has not run on Windows.

**Differences from the design input.**

- The code is in `se/internal/process/vale/`, not `se/process/vale/`, as SH1.1 S1 did: Go code stays under
  `internal/`, and `go:embed` needs the style beside the code.
- The Go check is in this package (`once.go`), not in `checks/` (V3).
- The run folder is `<temp>/se-vale-<hash>/` with prepared copies, not a bare temp `.vale.ini`: front matter and
  `<br>` need a changed copy (V4).
- A missing Vale names the `go install` line, not `RUNME setup` (V7, the bless note).

**Findings for later packages.**

1. IN1.2 ("every dependency through winget or apt"): install Vale with `go install` of the pinned module, not apt or
   winget. Go must be installed first. Use `vale.InstallArgs()` with the program `go`. The binary reports "version
   master", because `go install` sets no version stamp.
2. CK1.1's Output names `checks.Level`, but the function is not in `finding.go`. This package reads
   `finding.prose.*` itself (`LevelsOf`). CK1.3 should add one reader for every rule.
3. CK1.3: call `vale.Check.Run(changed, all)` from the monitor, and publish its findings with the other monitors'
   findings in one `checks.Publish`. `Publish` replaces the whole value.
4. Vale v3.31.0 needs Go 1.27.3 or newer. Go fetches it when `GOTOOLCHAIN` is `auto`, the default. With
   `GOTOOLCHAIN=local` and an older Go, the install fails.
5. Two runs of one session on the same files at the same time share a run folder. The first to end removes the
   files of the other. The monitor of CK1.3 should run the prose check once at a time.
6. The old `doc-003` and the new rules check the same two things. When the old callers move, drop `doc-003`.

## Open

1. **Who installs Vale (V7).** Provisional decision: the finding names the `go install` line, and the person runs it
   once. Question for the person: should `RUNME setup` run it for you, once IN1.2 is built?
2. **Front matter (V4).** Provisional decision: front matter is data, not prose, so it is not checked. Question: is
   a `title` field prose that the rules should check?
