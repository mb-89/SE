---
id: AB5.2
title: Status details with a filter
group: AB5
serves: [IF4.a]
in: [AB5]
where: [se/internal/cli/, se/internal/filter/, se/internal/registry/manifests/work.yaml, ch5/i2/spikes/status-bar/]
estimate_min: 90
---
# AB5.2 Status details with a filter

Outcome: The person types `/se:status` for every count, or `/se:status S` for one kind, and sees the list behind
that count.

Bottom line: Built, with one gap. `/se:status [filter]` and `se status [filter]` work. The items behind a count are
not in `work/state`, so each count says "the items are not known yet". That part needs your yes to a contract change.

For the person:

- **Your yes is needed for a contract change.** `work/state` holds only the seven counts. I propose one optional
  field `items` in it, filled by the work element. Details under "Open".
- **What you see now.** `/se:status S` gives one line per selected count: its cell (`S04`), what it counts, and
  where to look. A count above 0 adds "the items are not known yet".
- **Choice: one filter language.** The filter is DEC-U5's language, ported from quackitect. `S` is short for
  `kind: S`. So `/se:status W or E` and `/se:status kind: S` also work. Rejected: a second, letter-only syntax.
- **Choice: the slash command is a skill.** The agent runs `se status` and shows its output as it is. It is in the
  try kit's plugin `se`, because SE does not write slash commands yet (AB5's S8).
- **Risk.** In the try, the band shows sample counts (`status-mock.json`), but `/se:status` shows the real
  `work/state`: `??` today. The two differ until a writer of `work/state` exists.

## Design output

Outcome reached, in part. The person types `/se:status` or `/se:status S` and sees the counts with what they mean and
where to look. The list of items behind a count is not there: no value holds the items yet.

What I built:

- `se/internal/filter/`: quackitect's filter (`src/tui/draw/filter.go`), ported. One change: `ParseShort` takes
  short forms, a bare word that stands for a clause.
- `se/internal/cli/line.go`: `se status <filter>`. No filter keeps today's line. A filter lists the selected counts.
  A bad filter is a refusal (exit 2) that names DEC-U5.
- `se/internal/registry/manifests/work.yaml`: `status` takes the optional positional input `filter` and declares the
  place `session`. The help term now says "above the prompt" (DEC-U61).
- `ch5/i2/spikes/status-bar/plugin/se/`: the plugin `se` with the skill `status`. `try-real.sh` copies it to
  `.claude/skills/se/` and builds `se` into `.se/bin/se` where Go is there.
- `register.tsx`: no change to the words a person sees. They already match. A comment now ties them to `kinds()`.

Differences from the brief: none, except the item list (see "Open").

Commands and results:

- `cd se && test -z "$(gofmt -l .)" && go vet ./... && go test ./...`: all pass.
- `claude -p "/se:status S" --plugin-dir ch5/i2/spikes/status-bar/plugin/se`, with `se` on the PATH: the output of
  `se status S`, in a code block. `/se:status kind: W or E` and `/se:status` work the same way.
- `claude plugin validate ch5/i2/spikes/status-bar/plugin/se`: passed, with the usual warnings about README and licence.

Findings for later packages:

- SE writes no slash commands today. `se init` writes the agents, the hooks and the settings only. A writer that
  makes one skill per manifest command with the place `session` fits AB5's S8 or RG1.
- The skill costs one model turn. SP7 showed that a `UserPromptExpansion` hook can run the command with no model
  turn. The Go hook path (`state.Typed`) knows only `/se-config` today.
- The SP7 probe plugin is also named `se`. Do not install both at the same time.
- A text input takes `@<file>`, so `/se:status @x` reads the file `x` as the filter. This is harmless, but odd.

## Open

1. **Contract change, for your yes.** Add one optional field to `work/state`: `items?: {[Q|N|S|I|W|E|C]: [...{id:
   #Text, what: #Text, where: #Text}]}`. The work element fills it from the values it reads already (`trace/current`,
   `findings/*`, `notes/open`). `se status S` then prints one line per item. Rejected: wire the shell to those four
   values. That adds four wires, and the shell must then know each value's form.
2. **Where to look for findings (I W E C).** No command shows open findings today (DEC-U4 removed `se check`). The
   lines say "more: not known yet". Which command should they name?

## Decisions

- **D1 One filter language (DEC-U5).** The input is a DEC-U5 filter. A bare letter of the seven, in either case, is
  short for `kind: <letter>`. A quoted `"S"` stays a word search. Why: reuse, and one language to learn.
- **D2 Port, not new code.** The filter is quackitect's, with its tests rewritten for SE. It needs only the standard
  library.
- **D3 The rows of the filter.** Each count is a row with the fields `kind` and `count`. Its text is the letter and
  its words. So `/se:status notes` selects N.
- **D4 The cell.** Each line starts with the band's cell (`S04`, `??` when not known), so the person finds the count
  they saw. Above 99, the list shows the true number.
- **D5 Where to look.** Q and S name `/se:cockpit`, N names `/se:retro`. Every place is a slash command (DEC-U61).
- **D6 No contract change without a yes.** The code reads only the fields `work/state` has today.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| In | Person, in a session | `/se:status [filter]` (skill `status` of the plugin `se`) | the filter text, as `$ARGUMENTS` | the output of `se status`, in a code block |
| In | Person or agent, in a shell | `se status [<filter>]` | the positional text input `filter` | stdout: the line of seven counts, or one line per selected count; stderr: the warning when no element writes `work/state`; a bad filter is a refusal, exit 2 |
| Out | The shell instance | hub read of `work/state` (wire `shell.status`) | none | `msg.State`, kind `status`, values Q N S I W E C, `project`, `iteration`, `step` |
| In | Person | the band's `[+]` dashboard | none | names `/se:status` and `/se:status <letter>` |

## Tests

- F1 `TestLanguage`: words, `name: value`, and, or, not, brackets, wildcards and patterns.
- F2 `TestShortForms`: a short form stands for its clause; a quoted word is no short form.
- F3 `TestBadFilters`: an incomplete filter gives `ErrIncomplete`; a bad pattern gives its own error.
- L6.1 `TestStatusFilter`: `S`, `s`, `kind: S`, `W or E`, a word, a pattern, no match, a bad filter, the default.
- L6.2 `TestStatusIsASlashCommand`: `status` declares the session and the shell, and its help names the filter.
- L6 `TestStatusReadsWorkState`, unchanged: `se status` with no filter keeps its line.

## Red

The filter tests (F1 to F3) are a port. They passed on the first run against the ported code.

- L6.1: `se status [S]: 2 "" "se: refused: se status does not take S; expected: the inputs of se status: se status; ..."`
- L6.1: `a filter that is not complete: 2 "" "se: refused: se status does not take (kind: S; ..."`
- L6.2: `status declares the session and the shell: map[shell:prints the status summary as one line]`
