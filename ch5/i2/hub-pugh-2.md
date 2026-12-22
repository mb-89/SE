---
title: "Hub Pugh matrix 2: today, DEC-U46 finished, or one process"
obs: {bless: pending}
---

# Today, DEC-U46 finished, or one process

Bottom line: the person has to choose what isolation is worth. If the three gates of the first matrix stay, only
"DEC-U46 finished" passes. Without them, "one process" has the highest total: +10, against +2 and 0.

One process is built and measured on the branch `claude/overhaul-one-process`. It has the work of the overhaul branch
too, so both designs do the same work per ask. They then answer a hook in the same time and check the repository in
the same time. One process wins on `se status`, on memory and on a new version: a swap lost no request in five of
five. But a fatal Go error or a fast memory leak stops every part for up to 0.9 s, and the values are lost.

"Today" is the overhaul branch at `cfbb386`. The faults of today were planted in the older main (`4b24f4e`). This
note does not decide.

## Current situation

Today runs two processes per machine: `se hub`, with an embedded NATS server, and `se modules`. The guard, the steps,
version control, the band and the door run in the hub process. Checks, documents and work run in the module host. So
DEC-U46 (one process per module version, hot swap, crash isolation) is half built.

## The problem

Today pays for two processes and gets little isolation. A planted panic in the guard ended both processes, and the
values were lost. A panic in the documents part ended the module host. It started again, but its parts gave no answer
until the end of the run (12 s).

## What others do

The first matrix (`hub-pugh.md`) has the survey. It does not have the design of this note without NATS.

```pugh
title: "Today, DEC-U46 finished, or one process"
context: SE runs a hub process with NATS and one module host; the blessed design wants one process per module version, and one process without NATS now exists on a branch
concern: which process model SE finishes
criteria:
  - {key: g-swap, label: "Gate: hot swap of each element by itself (1 = yes)", weight: 0, better: higher, floor: 1}
  - {key: g-crash, label: "Gate: any fault stops one element only (1 = yes)", weight: 0, better: higher, floor: 1}
  - {key: g-versions, label: "Gate: element versions per workspace (1 = yes)", weight: 0, better: higher, floor: 1}
  - {key: crash, label: "Crash containment", weight: 3, better: higher, kind: judged}
  - {key: swap, label: "Swap quality", weight: 1, better: higher, kind: judged}
  - {key: separation, label: "Workspace separation", weight: 2, better: higher, kind: judged}
  - {key: procs, label: "Processes per machine", weight: 2, better: lower}
  - {key: code, label: "Fit with built code, undo cost", weight: 2, better: higher, kind: judged}
  - {key: simplicity, label: "Simplicity", weight: 2, better: higher, kind: judged}
  - {key: hook, label: "A hook answer, median (ms)", weight: 1, better: lower, tolerance: 0.2}
  - {key: status, label: "se status, median (ms)", weight: 1, better: lower, tolerance: 0.2}
  - {key: cold, label: "Cold start to the first answer, median (ms)", weight: 1, better: lower, tolerance: 0.2}
  - {key: memory, label: "Memory at rest, 2 workspaces (MB)", weight: 1, better: lower, floor: 100}
  - {key: size, label: "se binary, stripped (MB)", weight: 1, better: lower, tolerance: 0.2}
  - {key: lines, label: "Production lines of the hub, its SDK, the door and the wiring", weight: 1, better: lower, tolerance: 0.2}
  - {key: profiling, label: "Profiling per element", weight: 1, better: higher, kind: judged}
  - {key: languages, label: "Elements in other languages", weight: 1, better: higher, kind: judged}
  - {key: windows, label: "Windows risk", weight: 1, better: higher, kind: judged}
gates:
  - {criterion: g-swap, min: 1, why: "The gate of the first matrix (DEC-U44). The person may lift it: this note asks whether a swap of the whole program, with no request lost, is enough"}
  - {criterion: g-crash, min: 1, why: "The gate of the first matrix: a module crashes by itself. The person may lift it"}
  - {criterion: g-versions, min: 1, why: "DEC-U11: several clones on one machine run different builds"}
  - {criterion: hook, max: 50, why: "The hook budget of 50 ms"}
  - {criterion: procs, max: 50, why: "Old SE reached about 50 processes per machine (issue #2355)"}
datum: {prefer: [T]}
candidates:
  - key: T
    label: "Today: a hub with NATS and one module host"
    short: "Today"
    what: "Keep main as it is: the hub process runs NATS, the guard, the steps, version control, the band and the door; the module host runs checks, documents and work, and the hub forwards their asks."
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 2, hook: 1.3, status: 60.6, cold: 245, memory: 55, size: 31.9, lines: 6835}
    marks:
      crash: 0
      swap: 0
      separation: 0
      code: 0
      simplicity: 0
      profiling: 0
      languages: 0
      windows: 0
    wins: "It runs now. A memory leak in the module host never disturbed a hook."
    losses: "A panic in the guard ends both processes and the values. After a panic in documents, its parts gave no answer for the rest of the run. A guard that hangs stays silent: 24 hooks of that session passed with no check in 36 s. A new version loses 2 to 11 hooks per session and all values."
    success: "The person accepts a half built DEC-U46 for this release."
  - key: M
    label: "DEC-U46 finished: one process per module version"
    short: "DEC-U46 finished"
    what: "The blessed design: every part leaves the hub process and becomes a program of its own per version, with its state in the hub, a swap per workspace, and counted claims."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 9, hook: 1.5, status: 60.6, cold: 245, memory: 160, size: 31.9, lines: 7500}
    marks:
      crash: {mark: 2, because: "The OS isolates every fault, also a fatal Go error and out of memory. Measured in the first matrix with empty modules (bench2), not with SE's parts."}
      swap: {mark: 2, because: "bench2: one workspace moves in 5.8 to 7.2 ms, 0 failed requests, and the other workspace stays on its version."}
      separation: {mark: 1, because: "As in the first matrix: a module reaches only the inputs that the hub pushed; a NATS account keeps workspaces apart."}
      code: {mark: -1, because: "Not built: the move of five parts out of the hub, the state in the hub, the swap with a drain, and the return of parts after a crash."}
      simplicity: {mark: -1, because: "About nine lifecycles, nine programs and their versions to own."}
      profiling: {mark: 1, because: "Each module has its own processor time and memory in the OS."}
      languages: {mark: 1, because: "A module in another language is an equal client of NATS."}
      windows: {mark: -1, because: "More processes to start, replace and end. Not measured on Windows."}
    wins: "The only one that contains a fatal error and memory, swaps one module alone, and gives each workspace its own versions."
    losses: "The largest amount of work and of processes. Its hook, memory and lines are estimates here."
    success: "Each part runs as its own program, and every fault of the spike's bench costs only its own part."
  - key: O
    label: "One process: all parts on the router in memory, HTTP door only"
    short: "One process"
    what: "One resident per machine runs all eight parts; every client comes through the local HTTP door; a part that panics or hangs starts again by itself; a new build takes over the listening socket and the values."
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 1, hook: 1.2, status: 24.6, cold: 226, memory: 35.2, size: 22.2, lines: 4432}
    marks:
      crash: {mark: 1, because: "A panic in the guard cost that ask, and 3 to 19 hooks passed with no check while it started again. A panic in documents cost that ask only. A part that hangs starts again after 30 s; other asks go on, and up to 12 hooks passed with no check then. A slow leak (200 MB/s) led to a handover with 0 lost. A panic in a plain goroutine, or 5 GB at once, ended everything: 12 to 30 asks lost, 0.3 to 0.9 s, the values gone. Each fault was planted once or twice."}
      swap: {mark: 1, because: "5 of 5 swaps under load lost 0 of about 4,300 asks; the longest wait was 353 ms; the values stayed. The whole program swaps, never one part."}
      separation: {mark: -1, because: "The names keep workspaces apart, but one token opens the door to all of them. Today each workspace has a token and a NATS account."}
      code: {mark: 0, because: "Built, with the tests of the kept parts green. The parts did not change shape, so the way back is the old hub code from Git: about 2,400 lines."}
      simplicity: {mark: 2, because: "One lifecycle, no forwarding, no second connection, no NATS server."}
      profiling: {mark: -1, because: "One profile for all parts; the OS shows no part alone."}
      languages: {mark: -1, because: "Another program can read, write and call through the door, but it cannot answer or watch."}
      windows: {mark: 0, because: "It builds, and it needs no job object for modules. The handover of the socket has its own Windows code, which never ran."}
    wins: "se status in 25 ms, not 61. No request lost and no value lost at a new version. 10 MB and 2,300 lines fewer."
    losses: "No protection from a fatal Go error, from fast memory growth, or from a goroutine that never ends: that one keeps a core until the next restart."
    success: "In a month of use, no part takes the resident down by a fatal error or by memory."
checklist:
  - {item: "Class or case", answer: "Decides the process model of every part.", pass: true}
  - {item: "Is the problem real", answer: "Planted faults and swaps under load show the losses of today.", pass: true}
  - {item: "Keep what we have", answer: "The datum is main.", pass: true}
  - {item: "A named loser", answer: "Each option has its losses.", pass: true}
  - {item: "Fair criteria", answer: "The criteria and weights are those of the first matrix; the index, CUE, latency and door rows are out, as this choice does not change them, and hook, status, cold start and lines are new. DEC-U46 has estimates where the others have numbers.", pass: true}
  - {item: "Right before cheap", answer: "Effort counts in one row only.", pass: true}
  - {item: "What if", answer: "Tripwire for one process: two losses of the resident by a fatal error or memory. Then that part becomes a process again.", pass: true}
  - {item: "Undo cost", answer: "About 2,400 lines come back from Git; the parts keep their Host.", pass: true}
  - {item: "Consistency", answer: "One process replaces DEC-U46 and the claims of DEC-U85, and it meets DEC-U11 only with a runtime folder per version; the gates count that.", pass: true}
checklistWeight: 3
```

## Measurements

Median and 95 %, from two runs per design on one machine, taken in turn. The check has six runs. The raw lines and
the tool are in `spikes/one-process/`; the files of this table are `results/merged-*.txt`.

| Measure | Today | One process |
|---|---|---|
| Hook answer | 1.3 / 2.3 ms | 1.2 / 3.5 ms |
| `se status` | 61 / 69 ms | 25 / 28 ms |
| Cold start to the first answer | 245 / 268 ms | 226 / 264 ms |
| Check of the repository, median and worst | 28.1 / 28.8 s | 28.2 / 28.9 s |
| Memory at rest, 2 workspaces | 55 MB | 35 MB |
| Peak after 3,200 hooks | 120 MB | 67 MB |
| Production lines / test lines in `se/` | 61,635 / 62,941 | 59,292 / 61,393 |

An earlier version of this note had 6 ms for a hook. That came from the older main: the work per ask made the time,
not the process model. The merge of the overhaul branch into one process took less than an hour.

## Two versions on one machine

In one runtime folder, a second version joins the first one's process, today and in one process. With a folder of its
own, each version runs apart, at about 36 MB more. The hooks have one port per user, so they reach one version only.

## What is lost for good

- Isolation from a fatal error and from memory, a swap of one part, and versions per workspace.
- The NATS account and the token per workspace, the claims, and answers from other programs.
- The resident keeps the environment of the se call that started it, a GitHub token included.

A single part can leave again: it needs a process and a link for its Host, about 1,200 lines from Git.
