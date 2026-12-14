---
id: TL1.1
title: se tool from any folder
group: TL1
serves: [F62.a, F62.c]
in: [RG1.2]
where: [se/internal/tools/]
---
# TL1.1 se tool from any folder

For the person:

- `se tool <name> [args]` runs one of SE's side tools from any folder, with or without a project.
- Side tools ship as source only, one folder each (`tools/<name>/` with a small `tool.yaml`: name, one-line
  purpose, systems). The first call builds the tool; later calls start it at once. A changed source builds once
  more.
- A first build that takes longer than a second shows a progress line.
- `se tool` alone lists the tools with their purpose and systems.
- Today's Python board scripts in `tools/` have no `tool.yaml`, so `se tool` ignores them until they are ported or
  dropped.
- Rejected: shipping built programs (the repository holds no binaries); one shared module for all tools (a tool's
  dependencies would reach SE).

## What the package does

It adds the launcher `se tool` to the `se` binary: it finds a tool's folder in SE's installation, builds it with Go
into a cache keyed by the hash of the folder, and runs it with the given arguments. It needs no hub, no project and
no session.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | Prelim TL1 D1, D2 and D4 as proposed: `tools/<name>/` with its own Go module and `tool.yaml` (`name`, `purpose`, `systems`, `main`); the first call runs `go build -trimpath` into the installation's tool cache, keyed by a SHA-256 of the folder's files; `se tool` is a thin launcher with no hub. | F62.a, F62.c, F62.b; Go is installed by RUNME. | See the summary. |
| T2 | Package `se/internal/tools`: `Find(install, name)`, `Build(tool) (path, built bool, err)`, `Run(path, args)`. The build and the run go through the programs module (PR1); the tool's exit code and output pass through unchanged. | C38: one place starts programs. | `os/exec` here. |
| T3 | The tools are found in SE's installation folder (the install record of the running binary names it), not in the current folder. | "From any folder": the person's folder is not SE's. | Search upward from the working folder: a project has no SE tools. |
| T4 | `tool.yaml` is read strictly (an unknown key or a missing `purpose` is refused with Q5). A folder without `tool.yaml` is no tool and is not listed. | Prelim open point 1: the board scripts stay until ported. | List every folder. |
| T5 | The cache key is the hash of the tool's tracked files (paths and bytes, sorted) plus the Go version. A build for a key that exists is skipped. | "The second call does not build"; a new Go rebuilds. | Modification times: a checkout changes them. |
| T6 | A build over one second writes one progress line (`building <name>…`); time comes from the clock port. | Prelim open point 2, Q15. | |
| T7 | `se tool` registers in the manifest of Installation as a command for the shell only; the agent calls side tools through the shell too. Running a tool on a system it does not declare is TL1.2's. | DEC-U32: `se tool` is not a hub request (F62.b). | An MCP tool per side tool: none is asked for. |

## Ports and message types

No hub message. Uses the programs module (`go build`, the tool's run) and the clock port. No contract row.

## Tests

`se/internal/tools/tools_test.go` (programs fake, `fstest.MapFS` tool folder):

- T-1 `TestFirstCallBuildsSecondDoesNot` (the card).
- T-2 `TestChangedSourceBuildsOnce`.
- T-3 `TestRunsFromAnyFolder`: the working folder holds no tools; the tool is found in the installation.
- T-4 `TestListShowsPurposeAndSystems`; `TestFolderWithoutToolYamlIgnored`.
- T-5 `TestBadToolYamlRefused`.
- T-6 `TestSlowBuildShowsProgress` (fake clock).
- Real suite (`SE_REAL=1`): a sample tool builds with Go and runs; the second call starts without a build.
