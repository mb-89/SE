---
id: TL1.2
title: Standalone and declared systems
group: TL1
serves: [F62.b, F62.d]
in: [TL1.1]
where: [se/internal/tools/systems.go]
estimate_min: 110
---
# TL1.2 Standalone and declared systems

Outcome: On a system a side tool does not support, `se tool` says at once which systems the tool runs on and why.
It does not try a build that fails. And a test now proves that a side tool runs with no session and no agent.

## For the person

- `se tool call-listener start` on Linux answers in one line: the call listener runs on Windows only, and why. It
  builds nothing and needs no Go for this answer. Exit code 2, as for every refusal.
- The systems of a tool are declared once, in the manifest that already holds the tool's commands (`shell.yaml`),
  in a new list `tools`. A tool with no entry runs on every system SE supports (Windows, Linux). Today only the call
  listener has an entry. Undo has none.
- The rules for the declaration and the decision "runs here or not" are a CUE schema, not Go code (your rule). Go
  only reads the answer. Rejected: a `tool.yaml` in each tool's folder (TL1.1 L1 removed it), and Go build tags
  in the tool's source (Go would fail with a build error and cannot say why).
- Not shown: no list of tools for `se tool` with no name (the preliminary D3). `se -h` lists the tool commands
  already (DEC-U62).
- Risk taken: a manifest with a broken `tools` entry is found when that tool is called and by a test of the
  built-in manifests, not when the registry reads the manifest. The registry stays without CUE.

## Interfaces

- **Person or agent, in a shell:** `se tool <name> [words]`, unchanged from TL1.1. New answer when the system is
  not declared for the tool: one line on stderr, exit 2:
  `se: refused: call-listener runs on windows only, and this system is linux: <why>; expected: a windows system;
  remedy: run se tool call-listener on a windows computer`. Nothing is built, cached or run, and Go is not called.
  There is no request message and no answer message (`not_commands`).
- **Manifest file (`manifest/1`), read by the registry:** a new optional list `tools`. Each entry has `name` (the
  word after `tool` in that manifest's commands), `systems` (a list of `windows`, `linux`) and `why` (one line, the
  reason for the limit). Draft for `se/internal/registry/manifests/shell.yaml`:

  ```yaml
  tools:
    - name: call-listener
      systems: [windows]
      why: it records the Windows audio devices (WASAPI); other systems have no such devices for it
  ```

  The registry reads it strictly as YAML (unknown fields refused, as now) and publishes it in
  `registry/manifests` under `fields.tools`. The value's contract leaves `fields` open, so `contracts.cue` does not
  change.
- **The app to the launcher:** `tools.Launcher` gets two new fields, set by the app: `OS sio.OS` (the OS door) and
  `Manifests []*registry.Manifest` (the manifests built into `se`). `Launch(name, args, stdin, stdout, stderr) (exit
  int, err error)` keeps its signature. The new refusal is a `*msg.Refusal` (cause, expectation, remedy).
- **The launcher to the OS door:** `Name() (name, version, err)`, only the name is used. A fake OS door names any
  system in tests.
- **The launcher to CUE (in process):** `se/internal/tools/systems.cue`, embedded. Go fills `#Ask` with
  `system` (from the OS door), `commands` (the tool names of the manifest's `tool …` commands) and `tools` (the
  manifest's entries). CUE gives `runs: bool` and `declared: {systems, why}` for the asked tool, or the rule that
  failed.
- **Hub, NATS, MCP, session, agent:** none. The launcher opens no hub port and reads no session or harness data.

## What the package does

It adds the systems check to TL1.1's launcher, before the source check and the build. The check asks the OS door
for the system's name. It finds the tool's entry in the manifests. CUE decides whether the tool runs here. If not,
the launcher refuses with the systems and the reason, and stops. It also proves F62.b: a test runs a tool with
every session, agent and hub port failing on use, and a second test checks that the `tools` package imports no
session, agent or hub code.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The systems are declared in the manifest, in a list `tools` with `name`, `systems` and `why`, once per tool. | One fact once: the manifest already holds the tool's commands, purpose and help (TL1.1 L1, MF1.2 D2). One entry covers `start` and `stop`. The manifests are built into `se`, so no hub is needed to read them. | A field on each command: `start` and `stop` would repeat it. `tool.yaml` per tool folder: TL1.1 L1 removed it. Go build tags in the tool: Go fails with a build error, needs Go first, and cannot say why. |
| S2 | No entry means "runs on every system SE supports". An entry must limit: it names fewer systems than SE supports, and `why` is required. | Undo and most tools need no line. An entry with every system says nothing (DEC-U62). | A required entry for every tool: a line of noise per tool. |
| S3 | The rules and the decision are CUE, in `se/internal/tools/systems.cue`: the closed `#Tool`, the systems `windows` and `linux`, at least one system, no system twice, fewer than all, `why` not empty, the name of a tool command of the same manifest, no tool twice, and `runs` from `list.Contains`. `systems.go` only fills the ask and reads `runs`, `declared` or the error. | The person's rule: where CUE gives the logic, use CUE. CUE is already a dependency (DEC-6a, `se/internal/process`, `se/internal/templates`). | The same rules in Go: a second copy of logic that CUE has. |
| S4 | The check runs first in `Launch`, before the source check, `go env` and the build. | On a wrong system the answer must not depend on Go or on the source. TL2.1 can test "on Linux it says Windows only" with no tool built. TL1.1's finding put the check before the build. | After the source check: before TL2.1 a call on Linux would say "not built yet" instead of the real reason. |
| S5 | The system's name comes from the OS door (`Name`), not from `go env` or `runtime.GOOS`. | Only a door touches the outside world (DEC-U63). A fake OS door gives the "faked system" of F62.d. | `go env GOOS`: needs Go before the answer. `runtime.GOOS`: cannot be faked. |
| S6 | A wrong system is a refusal: `*msg.Refusal`, exit 2, one line in Q5's form. The cause names the tool, its systems, this system and the why. | Q5: the person knows what to do next. The form of every other refusal of `se tool`. | A new exit code: nothing counts it. |
| S7 | The registry reads `tools` as plain YAML and does not run the CUE rules. The launcher runs them for the called tool; a test runs them on every built-in manifest. | The registry has no CUE today; making it load CUE for one list is out of this package's scope. The built-in manifests are fixed at build time, and the test guards them. | The registry checks the rules at read: a dependency on `tools` or a second schema loader in the registry. |
| S8 | F62.b is shown twice: an app test with failing session, agent and hub ports, and an import test of `se/internal/tools`. | The first shows the behaviour; the second keeps it true when a later change adds an import. | Only the behaviour test: a new import may slip in on a path the test does not take. |
| S9 | This package adds the call listener's entry to `shell.yaml` (Windows only, with the why of the story). | The commands are already there; the declaration belongs to the same facts. TL2.1 then only adds the tool. | Leave it to TL2.1: TL2.1 moves code and should not change the manifest format. |

## Ports and message types

- No hub name and no message type: `se tool` runs outside the hub (`not_commands`).
- Uses the OS door (`Name`), and TL1.1's Programs and files doors, unchanged.
- Changes the manifest format `manifest/1` by one optional list `tools` (MF1.1). `testdata/example.yaml` shows it.
  The fixture `item/manifests-built-into-se.yaml` is written again with `-update`.

## Tests

In memory, with the fake OS, Programs and files doors. Each can fail:

- S-1 `TestRunsWithNoSessionNoAgent` (card, F62.b), in `se/internal/app`: no session variables in the
  environment, a harness, an agent and a hub port that fail the test on any use. `se tool undo` reaches its built
  program with its arguments, and its exit code passes through.
- S-2 `TestToolsImportNoSession` (F62.b): the transitive imports of `se/internal/tools` hold no package of the hub,
  the agent, the harness door, MCP or the session state. Read with `go/build`, no network.
- S-3 `TestFakedSystemNamesWhy` (card, F62.d): the fake OS door says `linux`; `call-listener` is declared
  `windows`. The refusal names `windows only`, `linux` and the why. No call to Go, no build, no write to the cache.
- S-4 `TestDeclaredSystemRuns`: the fake OS door says `windows`; the same tool builds and runs.
- S-5 `TestUndeclaredToolRunsEverywhere`: `undo` has no entry and runs with the fake OS door on `windows` and on
  `linux`.
- S-6 `TestDeclarationRules` (the CUE schema): a table with one bad entry each: an unknown system `macos`, no system,
  a system twice, every system, no `why`, a name with no `tool <name>` command, a tool twice, an unknown field. Each
  gives a refusal that names the field. A good entry passes.
- S-7 `TestBuiltInDeclarations`: the rules pass on every manifest built into `se`, and `call-listener` is declared
  Windows only with a why.
- S-8 `TestWrongSystemAtCommandLine`, in `se/internal/app`: `se tool call-listener start` with the fake OS door on
  `linux` gives one refusal line and exit 2, with no help and no "not built yet".
- TL1.1's T1 to T11 and MF1.1's and MF1.2's manifest tests keep passing; T11's budget holds.
