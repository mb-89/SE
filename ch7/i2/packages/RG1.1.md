---
id: RG1.1
title: Registry
group: RG1
serves: [C5, DEC-3a]
in: [MF1.2]
where: [se/internal/registry/]
---
# RG1.1 Registry

## What the package does

It registers every tool once from the element manifests (MF1.1, MF1.2). A tool is one command of a manifest, with
its element, its purpose (C5), its places, its request, its inputs, the hand steps it replaces and what it needs.
The registry gives each tool by its name, by its agent tool name and by place. It also lists every old tool of
iteration 1: each is ported (to a registered tool), kept outside the registry, or dropped, with its reason.

RG1.2 (commands) and RG1.3 (MCP tools) generate from this registry. PS3.4 (tools first) reads the hand steps each
tool replaces.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | A tool is a command of a manifest. The registry is built from the loaded manifests (`New`), or from the value `registry/manifests` (`FromItems`). Both give the same registry. | MF1.1 followed DEC-U21 over RG1 D1: one manifest per element. The shell and the agent read the value from the hub, not the files (`wiring.yaml`). | A second file per tool (`tool/2`, RG1 D1): it would hold the same data twice. |
| R2 | The agent tool name comes from the command name: `se_` and the words joined by `_` (`cfg set` gives `se_cfg_set`). A hyphen stays. | MF1.1 finding. A command word has no `_`, so the name maps back to one command. | A field `tool_name` in the manifest: one more field to keep in step. |
| R3 | `New` refuses a command in two manifests, a command without a purpose and an empty place list, each with Q5 parts. | The card: "registered once, with its purpose". `New` can get manifests that `Load` did not check. | Trust `Load` alone. |
| R4 | The old tools are in `se/internal/registry/old-tools.yaml` (template `old-tools/1`), read strictly and embedded. Each entry has `name`, `from` (`se1 registry` or `script`), `fate` (`ported`, `kept` or `dropped`), `as` (the registered tools, for `ported`) and `reason`. | The card: "each old tool not ported is listed as dropped". YAML for data people edit (C10). `kept` names what stays but is no tool (the MCP server, RUNME). | A Go table: a person cannot read it without Go. A list of dropped tools only: a ported tool would not show where it went. |
| R5 | The old tools are the 22 manifests of `se/internal/app/registry/` and the scripts that `HANDOVER.md` "Scripts: port or drop" names. | The task names both sources. | The 272 scripts of branch `main`: HANDOVER calls them prior art only. |
| R6 | The old TOML registry in `se/internal/app/` stays until RG1.2 and RG1.3 switch the command line and `se mcp` to this registry. A test ties each old manifest to its entry in `old-tools.yaml`. | The old commands (`checkpoint`, `trace`, ...) still run through it, and their tests must pass. Removing it means generating the commands, which is RG1.2. | Delete it now: `se --list`, `se mcp` and 20 old tests break, and RG1.2 would rebuild them. See Open 1. |
| R7 | `Replaced` gives each hand step a tool replaces, as its words, with the tool. | The old `replacedCall` (E4.replaced) did this for the guard; PS3.4 needs it. | Leave it to PS3.4: it would read the manifests again. |

## Ports and message types

None new. The registry reads the value `registry/manifests` (type `item`), which MF1.1 writes. The hub binding of the
value is not in this package (no hub carries values yet).

## Tests

In `se/internal/registry/registry_test.go`:

- R1 `TestStoryToolsAreRegisteredOnce` (card): each `se ...` and `/se:...` line of the stories resolves to exactly one
  registered tool, in the place of the line, with a purpose.
- R2 `TestEveryCommandIsOneTool`: each command of each manifest is one tool; `Get` and `Agent` give it back by its
  name and its agent tool name; `In` lists it in each place it declares and in no other.
- R3 `TestRegistryRefuses`: a command in two manifests, a command with no purpose, and a command with no place are
  refused with cause, expectation and remedy.
- R4 `TestItemsGiveTheSameRegistry`: `FromItems` of the built-in value equals `New` of the built-in manifests.
- R5 `TestOldToolsAreListed` (card): each old manifest of `se/internal/app/registry/` and each script that HANDOVER
  names is listed once in `old-tools.yaml`; a ported one names registered tools; a kept or dropped one has a
  reason and is no registered tool; no entry names an old tool that does not exist.
- R6 `TestOldToolsAreReadStrictly`: an unknown field, an unknown fate, a ported entry without `as` and an entry
  without a reason are refused.
- R7 `TestReplaced`: the hand steps of the built-in tools, as words with their tool (`git push by the agent` gives
  `push`).

## Red

The tests ran first against stubs: the types were in, and `New`, `FromItems`, `Default`, `ParseOldTools` and
`OldTools` gave the error "not built". Each test failed:

- R1 `TestStoryToolsAreRegisteredOnce`: `the built-in registry does not build: not built`.
- R2 `TestEveryCommandIsOneTool`: `the built-in registry does not build: not built`.
- R3 `TestRegistryRefuses`: `twice: got not built, want a refusal` (and the cases `no purpose` and `no place`).
- R4 `TestItemsGiveTheSameRegistry`: `FromItems: not built`.
- R5 `TestOldToolsAreListed`: `the built-in registry does not build: not built`.
- R6 `TestOldToolsAreReadStrictly`: `a good list is refused: not built`.
- R7 `TestReplaced`: `the built-in registry does not build: not built`.

After the code was in, R5 failed for a reason in the test: `the old tool "ch8" is listed 0 times, want 1`. The
HANDOVER row "Board writers and exporters in `ch4` to `ch8`" names folders, not scripts. The test now takes a
backticked name only when it has a dot or is `RUNME`.

A mutation check after green: with the entry `trace` removed from `old-tools.yaml`, R5 fails (`the old tool "trace"
is listed 0 times, want 1`). With `state` ported as `state`, R5 fails (`ported as "state", and no such tool is
registered`).

## Design output

**Built.** In `se/internal/registry/`:

- `registry.go`: `Tool` (a manifest command with its element), `Tool.AgentName` (`se_cfg_set`), `Tool.In`,
  `Registry` with `New`, `FromItems`, `Default`, `Tools`, `Get`, `Agent`, `In` and `Replaced`.
- `oldtools.go` and `old-tools.yaml` (template `old-tools/1`, embedded): 22 old manifests and 28 HANDOVER scripts.
  Ported: 6 (`bench`, `config`, `new`, `push`, `retro`, `state`). Kept outside the registry: 4 (`mcp`, `RUNME`,
  `RUNME.ps1`, `ch6/evidence/*.py`). Dropped: 40, each with its reason.
- `registry_test.go`: R1 to R7.

The registry holds 17 tools from 9 manifests. MF1.2 counts 18 commands; its own table lists 17. `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old
tests included.

**Differences from the design input.**

- RG1 D1 (one `tool/2` file per tool) is not taken. MF1.1 followed DEC-U21: the tool entry is a command of the
  element's manifest. The registry adds no file per tool.
- RG1 D2 to D4 (generated parser, input correction, progress) are RG1.2, RG1.4 and RG1.5. This package gives them the
  tools and their inputs.
- RG1 "How" says `se/internal/registry/` replaces `app/registry.go`. The old TOML registry stays for now (R6, Open 1).

**Findings for later packages.**

- RG1.2: build the commands from `registry.Default()` (or `FromItems` of `registry/manifests`) and `Registry.In`
  (`shell` for `se <name>`, `session` for `/se:<name>`). Then delete `se/internal/app/registry.go`, its 22 TOML
  files and the old commands that `old-tools.yaml` drops. `TestOldToolsAreListed` reads the TOML folder; when it is
  deleted, keep the 22 names in the test, or the test reads no old manifest and fails.
- RG1.2: `se -h` and `se hub` are the command line's own, not registered tools. `se hub` is caught in `cmd/se`.
- RG1.3: the agent tool name is `Tool.AgentName()`; `Registry.Agent` maps it back. `Registry.In("tool")` lists the
  agent tools. `se mcp` is kept as the server, not as a tool.
- PS3.4: `Registry.Replaced()` gives each hand step as words with its tool, as the old `E4.replaced` call did.
  Today only `push` (`git push by the agent`) and `cfg set` (`edit se.yaml by hand`) declare one.
- The registry does not read reserved acts: the contracts keep them (MF1.1 finding).

## Open

1. **The old TOML registry stays.** Provisional decision: RG1.1 does not delete `se/internal/app/registry.go` and
   `app/registry/*.toml`. The old command line and `se mcp` still run the 21 built old commands through it, and old
   tests read it. Replacing it is generating the commands, which is RG1.2's card. `old-tools.yaml` says what becomes
   of each. Question for the person: is RG1.2 the right package to delete the old registry, or did you want RG1.1 to
   cut the old commands now?
2. **"Port" scripts listed as dropped.** HANDOVER says port the step tools of chapters 4, 5 and 7 (`pugh.py`,
   `step42.py`, `matrix.py`, ...). No story uses them and no package of iteration 2 ports them. Provisional
   decision: they are `dropped`, with a reason that says the package that ports one registers it (RG1 open point 2).
   Question for the person: should these be a fourth fate, `deferred`, so that they are not read as given up?
3. **Owner of the registry.** RG1 open point 1 (Process steps owns it) is not settled here. The value
   `registry/manifests` has the writer `process` in `contracts.md`, which agrees.
