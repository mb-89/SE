---
title: "Hub Pugh matrix 2: today, DEC-U46 finished, or one process"
obs: {bless: pending}
---

# Today, DEC-U46 finished, or one process

Bottom line: the person has to choose what isolation is worth. If the three gates of the first matrix stay, only
"DEC-U46 finished" passes. Without them, "one process" has the highest total: +10, against +2 and 0.

One process is built and measured on the branch `claude/overhaul-one-process`. A swap lost no request in five of
five. A panic in a part cost at most 4 asks. But a fatal Go error or a fast memory leak stops every part for up to
0.9 s, and the values are lost.

One finding stands apart from the choice: today SE leaks about 0.5 MB per hook, and one `se mcp` reached 7.2 GB in 38
minutes. The fix is one commit, `b8fd498`; it fits main as measured here. This note does not decide.

"Today" is main at `4b24f4e`. The overhaul branch has moved on since; see "Against the overhaul branch".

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
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 2, hook: 6.3, status: 64.4, cold: 207.8, memory: 52.8, size: 31.2, lines: 6320}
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
    losses: "A panic in the guard ends both processes and the values. After a panic in documents, its parts gave no answer for the rest of the run. A guard that hangs stays silent: 24 hooks of that session passed with no check in 36 s. A new version loses 6 or 7 hooks per session and all values."
    success: "The person accepts a half built DEC-U46 for this release."
  - key: M
    label: "DEC-U46 finished: one process per module version"
    short: "DEC-U46 finished"
    what: "The blessed design: every part leaves the hub process and becomes a program of its own per version, with its state in the hub, a swap per workspace, and counted claims."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 9, hook: 7, status: 64.4, cold: 207.8, memory: 160, size: 31.2, lines: 7000}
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
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 1, hook: 5.9, status: 25.7, cold: 185.5, memory: 35.7, size: 21.5, lines: 3956}
    marks:
      crash: {mark: 1, because: "A panic in an ask cost that ask and at most 3 more. A part that hangs starts again after 30 s; other asks go on, and up to 12 hooks passed with no check during the restart. A slow leak (200 MB/s) led to a handover with 0 lost. A panic in a plain goroutine, or 5 GB at once, ended everything: 12 to 30 asks lost, 0.3 to 0.9 s, the values gone. Each fault was planted once or twice."}
      swap: {mark: 1, because: "5 of 5 swaps under load lost 0 of about 2,100 asks; the longest wait was 325 ms; the values stayed. The whole program swaps, never one part."}
      separation: {mark: -1, because: "The names keep workspaces apart, but one token opens the door to all of them. Today each workspace has a token and a NATS account."}
      code: {mark: 0, because: "Built, with the tests of the kept parts green. The parts did not change shape, so the way back is the old hub code from Git: about 2,400 lines."}
      simplicity: {mark: 2, because: "One lifecycle, no forwarding, no second connection, no NATS server."}
      profiling: {mark: -1, because: "One profile for all parts; the OS shows no part alone."}
      languages: {mark: -1, because: "Another program can read, write and call through the door, but it cannot answer or watch."}
      windows: {mark: 0, because: "It builds, and it needs no job object for modules. The handover of the socket has its own Windows code, which never ran."}
    wins: "se status in 26 ms, not 64. No request lost and no value lost at a new version. 10 MB and 2,400 lines fewer."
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

Median and worst, from four runs per design on one machine. The check has three runs. The raw lines and the tool are
in `spikes/one-process/`.

| Measure | Today | One process |
|---|---|---|
| Cold start to the first answer | 208 / 240 ms | 186 / 244 ms |
| Hook answer | 6.3 / 51 ms | 5.9 / 48 ms |
| `se status` | 64 / 85 ms | 26 / 66 ms |
| Check of the repository | 34.6 / 35.0 s | 43.0 / 45.8 s |
| Memory at rest, 2 workspaces | 53 MB | 36 MB |
| Peak after 3,200 hooks | 1,744 MB; 117 MB with the fix | 60 MB with the fix |
| Production lines / test lines in `se/` | 58,395 / 62,091 | 56,135 / 60,555 |

The check is slower. The likely reason: the Work part reads the findings again at each write. Today every
open `se mcp` does that: with one open, the check of today took 35 and then 40 s.

## Against the overhaul branch

The overhaul branch at `30caa67` keeps two processes, but it does less work per hook. One run of the same bench:

| Measure | Overhaul branch | One process (from the older main) |
|---|---|---|
| Hook answer, median / 95 % | 1.1 / 2.0 ms | 6.1 / 11.9 ms |
| `se status`, median | 57 ms | 24 ms |
| Cold start, median | 222 ms | 176 ms |
| Peak after 3,200 hooks | 237 MB | 60 MB |
| Hooks lost per session at a new version | 3 to 6, values lost | 0, values kept |

So the hook time comes from the work per ask, not from the process model. One process needs that work too before
its hook time counts for or against it. The leak is about ten times smaller there: `se mcp` stays at 42 MB, and the resident processes still grow by about 47 KB per hook.

## Two versions on one machine

In one runtime folder, a second version joins the first one's process, today and in one process. With a folder of its
own, each version runs apart, at about 36 MB more. The hooks have one port per user, so they reach one version only.

## What is lost for good

- Isolation from a fatal error and from memory, a swap of one part, and versions per workspace.
- The NATS account and the token per workspace, the claims, and answers from other programs.
- The resident keeps the environment of the se call that started it, a GitHub token included.

A single part can leave again: it needs a process and a link for its Host, about 1,200 lines from Git.
