# Crashes and ends of SE, for the retro

Facts of 24 December 2026, with no advice. "Seen" means it happened by itself. "Provoked" means a test or a planted fault brought it.
"Read" means it was found in the code, and a unit test shows it. "Rust" says whether Rust would have prevented it.

## Seen

GitHub: 150 logs of failed jobs from 29 runs, 23 December 19:22 to 24 December 04:53 UTC. In them: 1 panic, 4 time limits, no data race, no
end for want of memory.

| What happened | How often | Kind | State | Rust |
| --- | --- | --- | --- | --- |
| The hub's library nats.go used a nil at the end of a service. | 1 job | nil, in a library | repaired: newer library | mostly: no nil there, but a panic in a task is still possible |
| SE ended its module host as stuck, while it did long work on Git's history. | 3 times in 8 minutes on one machine, repeating | own end by a wrong judgement | repaired | no: the limit was wrong |
| A slow tool command blocked the sessions of a test. | 1 job | time limit | repaired | no |
| Tests of the sentinel and of an unused module hung. | 3 jobs in 2 runs | time limit | cause not known | not known |
| After the third crash of the hub in a minute nothing started it again. | each time | own rule | repaired | no |
| With 16 projects calls passed unchecked for 2 to 4 s after a crash of the hub. | 1 failed test, then each try | order of the start | repaired: 0.6 to 1.4 s | no |
| The kernel ended a process of SE with 9.7 GB. | once, during the tests for this page | memory | very likely the test below in which Git prints without an end: open | no |
| SE kept no reason of an end of the hub. | each time | missing record | repaired | no |

## Provoked or read, and repaired

| What happened | How | Kind | Rust |
| --- | --- | --- | --- |
| `workspaces.json` with `null`: panic at each new project. | provoked | nil map | yes |
| `tool_input: null` above several projects: the call was refused as a panic. | provoked | nil map | yes |
| A RAID entry with an empty front matter: panic in the owner of the findings. | provoked | nil map, no recover | partly: another panic would still end it |
| A template of the other form in a page: panic. | provoked | nil | yes |
| The list of the editors changed while another post read it. | read, then shown by the race detector in a new test | data race | yes: it does not compile |
| A panic in the start, the stop or a watch of a part ended all parts, or the hub. | planted | no recover | partly: a task keeps a panic, a plain call does not |
| A panic in the scan of a transcript ended the door for calls. | planted | no recover | partly |
| Control characters in a commit message, or a cut answer of Git: index out of range. | provoked | index | partly: it panics too |
| A mark of the file watcher that came twice: each waiter waited for ever. | read | deadlock | no |
| A project kept a module that another project had given up. | read | order | no |
| `se mcp` ended before its last answer was written. | read | order | no |
| A line over 16 MB ended the MCP server. | provoked | unhandled error | partly |
| A full or read-only disk at a new start of the hub: no hub came back. | 5 of 5 | unhandled error | no |
| The runtime folder was removed: a second hub started. | provoked | own rule | no |
| A start time in the future held a hub back. | provoked | clock | no |
| Removed worktrees stayed in memory: 22 to 310 MB. | provoked | memory | no |
| A 5 MB text of an item took 93 s, a wrong field in a long item 20 s. | provoked | time | no: same algorithm |
| The machine slept with calls in hand: SE ended healthy parts. | 2 of 4 | own end by a wrong judgement | no |

## Still open

- A hub that crashes at each start is started three times a minute for as long as a session is open, with the same open folders.
- Git that takes 45 s, or hangs: SE ends the part that waits for it.
- A Markdown file of 200 MB takes 2.6 to 4.1 GB, and the part is ended at 30 s, again and again.
- Git output without an end filled 9.7 GB in a test.
- The retro reads each transcript since the last one into memory.
- Some background loops have no recover, such as the one that reads changed files. No panic was provoked there.

## Count by kind

Of the 26 rows above, Rust would have prevented 4 as a whole, 1 mostly, and 5 in part. For 15 it would not, and for 1 nobody knows.

## What a change to Rust would cost

| | Measured |
| --- | --- |
| Go code without tests and comments | 97,249 lines; the hub 6,628, the module host 878, the door 1,436, the sentinel 5,290 |
| Libraries with no Rust version | the NATS server inside the hub, and CUE with its contracts and templates; both exist only in Go |
| Build of the three programs from nothing | Go: 107 s of processor time |
| Build after one changed line in the hub | Go: 4.1 s |
| Size of the programs | Go: `se` 54.5 MB, `se-hub` 41.7 MB, `se-hook` 10.7 MB |
| A trial in Rust: 21 lines with an HTTP door and a request over NATS | 167 libraries, 176 s of processor time, 4.3 MB; 17 s after one changed line |

A mixed system: the hub stays in Go, for its server exists only there. The sentinel or `se-hook` could be a Rust program that speaks JSON over
NATS or HTTP. The rules of the sentinel read settings and contracts through CUE, so that part stays in Go or is written anew. There would
be two tool chains, and each contract would have two readers.

## What Go has for the same kinds

- The race detector runs in no check of GitHub today. It needs cgo and the real tests (`SE_REAL=1`). In one run over most packages it found two races, both in test code.
- A recover around each background task: one helper exists (`host.Caught`). The starts, stops and watches of the parts use it now, and some background loops do not.
- A test with bent input for each reader of bytes: written for this page, 3,000 to 60,000 inputs for each reader.
- Linters for a nil that is used and an error that is dropped. The second has a test of SE's own already.
- Go writes the reason of a fatal end into a file. SE keeps it now.
