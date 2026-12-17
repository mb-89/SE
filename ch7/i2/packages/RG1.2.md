---
id: RG1.2
title: Command line
group: RG1
serves: [IF4.b, Q20]
in: [RG1.1]
where: [se/internal/cli/]
---
# RG1.2 Command line

## What the package does

It generates the `se` commands from the registry of RG1.1. Each tool that declares the place `shell` is the command
`se <name>`. Each command has `-h`: its usage line, its purpose, its help, what it does in the shell, and its inputs.
`se -h` lists every shell command with its purpose. A tool that declares no `shell` place is refused in the shell,
and the refusal names the places it declares. The parser is generated from the tool's inputs (RG1 D2).

A command sends its request (`cfg/get`, `next/get`, ...) on the hub as the instance `shell`, and prints the answer.
While the element that answers the request is not built, the command prints its help and then a Q5 refusal "not
built yet". `status` and `tool` send no request (contracts.json `not_commands`): the command line runs them itself.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | The command line reads `registry.Default()` and lists `In("shell")`. | RG1.1 finding. The hub does not carry `registry/manifests` yet. | Read the value from the hub now: no writer publishes it. |
| L2 | A command is the longest run of words that names a tool (`benchmark history status: released` is `benchmark history`). A word that starts a name of several tools (`cfg`, `tool`, `benchmark`) is a group: `se cfg -h` lists its commands. | The names have spaces (MF1.1). | A tree of subcommands per element: the manifest has none. |
| L3 | `-h` and `--help` anywhere after the name print the help, exit 0. They are built in, not inputs of a manifest. | The integrator's note; story 3 `se -h`. | An input `help` per command. |
| L4 | The generated parser: a flag `--<input>` takes the next word; a `bool` flag takes none; an `int` must be a number. The positional inputs take the words in order; the last `text` positional takes the rest, joined by spaces. A `-` in an input name is `_` in the request's args (`--no-ask` gives `no_ask`). A flag that names a value of an input with `values` sets that input (`--project` sets `scope: project`). A declared default goes into the args. | The contract examples (`no_ask`, `head: 3`, `filter`, `scope`). One rule for every command (RG1 D2). | A table of flags per command: hand-written parsing, against DEC-3a. |
| L5 | The settings manifest declares `scope` (`session` or `project`, default `session`) in place of the bool `project`. | `cfg/set` asks carry `scope`, and the stories type `--project`. L4 maps one to the other. | Keep `project` and map it by hand. |
| L6 | A request is sent with `actor: person`, `proof: typed command` and no session. | The shell has no chat. The contract examples of shell lines carry these. | Read the chat from `SE_CHAT`: the old door's way (C39); the session commands are the agent binding's. |
| L7 | A command whose request no element answers in this build prints its help on stdout, then `se: not implemented: <name>: <cause>; expected: ...; remedy: ...` on stderr, exit 3. The app gives the set of answered requests; today it is empty. | The card. Exit 3 is the old stand-in code (C43 use 6), so the old case runner counts it as "not built yet". | Call the hub and wait for "no responder": it starts the hub daemon for a command that cannot work. |
| L8 | `status` reads the value `work/state` and prints one line: `Q 2 N 2 S 4 I 0 W 1 E 0 C 0`. A default that no writer provides prints `?` and says so. `se tool ...` is not built (TL1.1 builds the side tools) and prints its help and the refusal. | MF1.2 finding; `not_commands`. | Refuse `status` until WQ writes `work/state`: the card says it runs. |
| L9 | The old TOML registry (`app/registry.go`, `app/registry/*.toml`) is deleted. The old commands of iteration 1 stay as a hidden table in `app/old.go`, until the packages that rebuild their elements remove them. They run only under a name the registry does not declare, and `se -h` does not list them. `se mcp` serves them until RG1.3. | The integrator's note: delete the TOML registry. 196 old acceptance cases and 40 old unit tests run the old commands. | Delete the old commands too: most old tests fail, and the elements that replace them are not built. |
| L10 | Exit codes and lines keep the old answer form: 0 done, 2 refused, 3 not built, `se: refused: <cause>; expected: <expectation>; remedy: <remedy>`. | One form for old and new commands (C43). Q5 adds the expectation. | A second form for the new commands. |

## Ports and message types

The instance `shell` of `wiring.yaml`: caller of `benchmark/history`, `benchmark/run`, `cfg/get`, `cfg/set`,
`help/ask`, `next/get`, `notes/add`, `pages/open`, `project/new`, `release/start` (asks of type `request`); reader of
`work/state` (type `state`). `guard/check`, `release/confirm` (RG1.6), `registry/manifests` (L1), `release/status` and
`benchmark/advice` are not used here.

## Tests

In `se/internal/cli/line_test.go`:

- L1 `TestStoryCommandsRunWithHelp` (card): each `se ...` line of the stories runs, and `se <name> -h` prints the
  tool's usage and purpose, exit 0.
- L2 `TestCommandAppearsOnlyInItsPlaces` (card): `se -h` lists exactly the tools of `In("shell")`; each other tool is
  refused in the shell, and the refusal names its places.
- L3 `TestNotBuiltPrintsHelpAndRefuses`: a command whose request no element answers prints its help, then a refusal
  with cause, expectation and remedy, exit 3.
- L4 `TestParserIsGenerated`: the args of the shell lines of the contract examples equal the examples' args; an
  unknown flag, a missing input and a word that is no number are refused with Q5.
- L5 `TestShellTakesTheAnswer` (contracts.md, shell): for each example of a shell line, the fake hub of MSG1 answers,
  the command sends the example's ask and prints the answer, exit 0.
- L6 `TestStatusReadsWorkState` (contracts.md, `work/state`): the default prints `?`; the example "se status" prints
  its counts.
- L7 `TestGroupsAndUnknownWords`: `se cfg -h` lists `cfg get` and `cfg set`; `se cfg` alone is refused; an unknown
  word gives no command, so the app can try the old table.

In `se/internal/app/`: the old tests stay, ported where an old name is now a registered one (see Output).

## Red

The tests ran first against a stub: `Line.Run` took no word, `Find` found nothing, and `Parse` gave "not built".

- L1 `TestStoryCommandsRunWithHelp`: `se next: no registered command` (and each other story line).
- L2 `TestCommandAppearsOnlyInItsPlaces`: `se -h: 0 "" ""`.
- L3 `TestNotBuiltPrintsHelpAndRefuses`: `se next: 0 "" ""; want its help, then the refusal, exit 3`.
- L4 `TestParserIsGenerated`: `se cfg set finding.no-example warn --project --why "...": no command`.
- L5 `TestShellTakesTheAnswer`: `fakehub: the scripted call 1, cfg/set, did not happen`.
- L6 `TestStatusReadsWorkState`: `the default: 0 "" ""`.
- L7 `TestGroupsAndUnknownWords`: `se cfg -h: 0 "" ""`.

After the code was in, L4 and L5 failed for a reason in the manifest: `args {"key":...,"project":true,...}, the example
has {"key":...,"scope":"project",...}`. L5 of the decisions changed the settings manifest; MF1.2's S1 then failed
(`the command "cfg set" has no flag --project`) until it learned the rule of L4.

## Design output

**Built.**

- `se/internal/cli/line.go`: `Line` (the registry, the answered requests, the hub), `Line.Run`, `Find`, `Names`,
  `Usage` (`se -h`), `Help` (`se <name> -h`) and `Parse` (the generated parser). A command sends a `request` as the
  instance `shell` and prints an `answer` or a `settings` message. `status` reads `work/state`. Every refusal is one
  line: `se: refused: <cause>; expected: <expectation>; remedy: <remedy>`.
- `se/internal/cli/line_test.go`: L1 to L7 and `TestShellPassesOnTheRefusal`.
- `se/internal/msg/kit/fixtures/request/se-next.yaml`: the ask of example "se next", from the shell, with no session.
- `se/internal/registry/manifests/settings.yaml`: `cfg set` takes `scope` (`session`, `project`), default `session`.
  The default fixture of `registry/manifests` is written again.
- `se/internal/app/`: `Run` gives every command line to `Line` first. `registry.go` and the 22 TOML files are
  deleted. `old.go` holds the old commands' help lines, `oldTools`, and `replacedCall` (E4.replaced), which now
  reads `Registry.Replaced`. `se mcp` serves the built old commands through `old`, until RG1.3.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. The old case runner: 153 pass, 0 fail, 3 not built yet
(`se new`), 40 listed as todo.

**Old tests changed, and why.**

| Test | Change | Why |
|---|---|---|
| `app` `TestRegistry`, `TestRegistryReadsTOML`, `TestRegistryReadsAnyTOML` | deleted | They test `component/1` and the TOML registry, which RG1.2 deleted. `manifest/1` has its own tests (MF1.1, RG1.1). |
| `app` `TestHelp` | rewritten | `se --list` went; `se -h` gives the generated list; `se help` is the manifests' help command. The old usage of an old command and of a step stays. |
| `app` `TestNewWritesProjectFiles`, `TestAgentNewInAForeignProject`, `TestForeignWritersNameSeNew` | call `runOld` | `new` and `push` are names of the manifests now. The old element code they test stays. |
| `app` `TestNewerFormatsRefused` | `--list` removed from the list | `se -h` reads no process model. |
| `app` `TestRunClosesTheHub` | `-h` for `--list`, and `cfg get x` added | The same check on the new command line. |
| `registry` `TestOldToolsAreListed` | the 22 names in the test | The TOML folder is gone (RG1.1 finding). |
| `registry` `TestStoryCommandsAreInOneManifest` (S1) | a flag may be a value of an input | L4: `--project` sets `scope`. |
| 40 cases in `tests/cases/` | `todo` with the reason | They run `se push dev`, `se push release`, `se retro`, `se --list` or a project's `registry/*.toml`. Iteration 2 moved these on purpose. The runner lists each todo. |

**Differences from the design input.** None from the decisions above. RG1 D2 asked for the flags from a CUE input
schema; MF1.1 lists the inputs in the manifest, and the parser reads those.

**Findings for later packages.**

- Each element package that answers a request: add the request to the set that `app.commandLine` gives as
  `Answered`. Then its commands run, and the "not built yet" refusal goes.
- RG1.3: `se mcp` still serves the old commands (`mcpTools`, `old`). Serve `Registry.In("tool")` and send the
  same requests as `Line` does, with `actor: agent`. Then delete `old.go` and `commands()` where no old command is
  left.
- WQ, CK, LN, PS, IN: the 40 todo cases name the package that ports them. Port them when you build the element.
- RG1.4: input correction belongs in `Parse` (L4). The old letter-case fix stays in `app.old` and also reaches the
  shell commands (`se STATUS` gives `status`).
- RG1.6: `release/confirm` and `guard/check` need the shell's y/N prompt; `Line` does not call them yet.
- RG1.7: a text input from a file or stdin fits in `Parse`: a word `@file` or `-`.
- The old command line logs one op-log line per command (C06). The new commands log nothing yet; LOG1 owns the log.

## Open

1. **40 old cases are todo.** Provisional decision: the cases that run `se push`, `se retro` or `se --list` from the
   shell, or a project's `registry/*.toml`, are `todo` with the reason and the package that ports them. The places
   of the manifests win over the old cases (the card's test). Question for the person: is `todo` the right mark, or
   do you want a separate mark for cases that iteration 2 replaced?
2. **The old commands stay, hidden.** Provisional decision: `change`, `check`, `checkpoint`, `config`, `state`,
   `trace` and the other old commands still run under their old names, not listed by `se -h`. 153 old cases and the
   old unit tests need them. Question for the person: keep them until each element is rebuilt, or cut them now and
   accept the lost cases?
3. **`--project` as a value flag.** Provisional decision: the settings manifest declares `scope` with the values
   `session` and `project`; the parser takes `--project` for `--scope project` (L4, L5). Question for the person:
   is the generic rule right, or should a manifest name its flag aliases?
4. **Contract tests left out.** The shell's caller tests run for the examples of shell lines only. The examples of
   session lines (`/se:...`) carry a session, which the shell never sends; they belong to the agent binding. The
   error cases of `cfg/set` are covered by one test of the refusal form. The readers of `registry/manifests`,
   `release/status` and `benchmark/advice` and the callers of `guard/check` and `release/confirm` are not built
   (L1, RG1.6). Question for the person: should contracts.md list caller tests per place, so that a session line is
   not a test of the shell?
5. **Example "brake-test-rig" of `project/new`.** Its line is `se new brake-test-rig`, a shell line, but its ask has
   `actor: agent` and a session. The shell sends `actor: person`. The test compares the args only. Question for the
   person: is the example the agent's call, with a wrong line?
