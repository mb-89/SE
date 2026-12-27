# A part that is gone or stuck

Bottom line: today's hub no longer fails in silence. After a crash the parts answer again within about 0.4 s. A stuck
guard is replaced after 3 s, with no loss for the other session. A new version loses no hook and no value. A tool call that
the guard could not check still passes, as decided (PS3.7 S11), and now says so to the agent and the person.

One point is open for the person: whether a dangerous act may pass when the guard gives no answer.

## Before and after

One run per fault, thirty of the new version, with the integration branch at `4d01e90` merged in. One Linux container, 4 cores. The tool is the bench of
`spikes/one-process` on the branch `claude/overhaul-one-process`. "Before" is `cfbb386`. Three sessions ask all the time.

| Fault | Before | After |
|---|---|---|
| a. Documents panics in an ask | its host ends; 39 of 41 asks of session b lost, no recovery in 5 s | that ask is refused with the place of the panic; 0 of 55 lost |
| a. Documents panics in a goroutine | 49 of 52 lost, no recovery | host starts again; 1 of 58 lost, longest wait 189 ms |
| a. Documents hangs or spins | stays stuck for good, not told | host ended after 30 s and started again; critical finding |
| b. Guard hangs or spins, 36 s | 24 hooks of the session pass in silence, no recovery | 3 hooks pass and say "not checked"; checked again after 3.5 s; the other session lost 0 |
| c. Guard panics in an ask | both processes end; 13 hooks per session lost; values gone | that hook says "not checked"; 0 lost; values stay |
| c. Guard panics in a goroutine | 6 or 7 hooks per session lost; values gone | 4 to 6 per session lost; values back by themselves |
| c. Hub killed, only hooks open | never checked again (150 hooks) | checked again after 222 and 281 ms; values back by themselves |
| d. New version, 5 times before, 30 after | 4 to 7 hooks per session lost each time; values gone | no hook lost in 30 of 30; values stay |
| d. `se check --all` started while a new version takes over | 5 of 10 end with "connection closed" | 0 of 10 |

The same faults again after the join with the review's repairs and the lighter daemon, base `204a9c6`:

| Fault | Joined | With the last repair |
|---|---|---|
| a. Documents panics in a goroutine | 1 of 42 asks lost | 0 of 45 lost |
| b. Guard hangs, 36 s | 3 hooks say "not checked" | the same |
| c. Guard panics in a goroutine | 7 or 8 hooks per session lost | the same |
| c. Hub killed, only hooks open | checked again after 686 ms | after 381 and 1403 ms |
| d. New version, 30 times | no hook lost; one `se doc` lost in 3 of 30 | no hook and no `se doc` lost in 30 |
| d. Two new versions in a row, nobody at work | values stay in 16 of 16 | the real test has the case: 2 of 2 |
| d. `se check --all` started while a new version takes over | 0 of 10 broken | 0 of 10 broken |

The container was slower in these runs: a session made about 130 hooks where it made 640 before. The branch before the
join lost an `se doc` in 3 of 10 new versions, which this note did not tell. The cause: a client finds the hub before the
module host serves. Such an ask got "no responder" at once.

## What changed

- **Module host.** What a dead process served now ends with it. Before, the new process was refused as a second
  responder of each name. That was the whole cause of fault a.
- **Responders and watchers.** The hub's bus catches a panic of a responder and refuses that one ask. It measures how
  long each takes. A part is stuck only after the `wait` that its contract declares, and then 30 s more. The field
  `stuck` in `contracts.cue` replaces the 30 s: `guard/check` has a `wait` of 60 s and then 3 s. So a retro of 10 minutes is never stuck.
- **Stuck.** Go cannot end a goroutine, so the process ends. A part of the module host ends that host. A part of the
  daemon ends the daemon, which hands over to a new one.
  Work that takes longer than the limit looks stuck too, and a new process begins it from the start. So the same part ends
  the module host once an hour, and the daemon three times. Until the hour is over the finding stays critical, and the part
  may come to its end. Each part has its own count, so slow work of one does not cost the guard its new start.
- **Handover.** The old daemon leaves its values, its open sessions and its listening socket to the new one. A hook in
  the gap waits in the socket. The values go through a pipe and are never stored, so DEC-U73 holds. With the same
  defaults the values win, also when the contracts changed. When the defaults changed, the new defaults win.
- **A command at work.** A hub that leaves answers what it took, for at most 1 s, and refuses each new ask. Then it ends
  its clients' connections and reads its values last, so no write is lost. A command goes on with the next hub. An ask
  that nobody answers yet waits for its responder up to 2 s, for the module host may still start. An ask
  that was cut is not asked again: its responder may have done it, and the refusal says so.
- **Crash of the hub.** The module host outlives it for a moment and starts it again, at most three times a minute.
  So Windows has no job object any more, which DEC-U46 asked for: a module ends when its connection closes, on each system.
  When a client started a hub first, the hub of the module host tells that one why, and what was open, and then ends.
- **The hook.** A tool call waits until its check is done (#3030: "No timeout"). A check that does not come back in a minute
  is refused, and the hub starts again. When something else in the daemon hangs, the call passes after 130 s at most, and its answer
  says that nobody checked it. The check of a usual line takes less than a millisecond, and a test holds that number.
- **Told.** The findings are `hub.part.panic`, `hub.part.stuck`, `hub.module.down` and `hub.again`. A critical one means
  that something does not serve now; it becomes a warning when the module host serves again.
- **The queue.** A request to GitHub now ends after 30 s. A hanging one kept `work/packages` old for good.

## The values after a crash

A fresh hub did not know which projects were open, so no writer started and no value came back. Now the hub tells the
module host what is open: the top folders and the sessions, no value. The module host gives it to the hub that it
starts. Nothing is stored. Measured with kill -9, no command and no new chat; before, none was back after 70 s.

| Value | Its writer derives it from | Back after |
|---|---|---|
| `settings/effective`, `findings/settings` | `se.yaml`, `.se/sessions/`, the manifests | 0.2 to 0.3 s |
| `steps/resolved` | the files of the process model | 0.2 to 0.3 s |
| `items/changed` | nothing changed yet: empty | 0.3 s |
| `clock/minute` | the clock | 0.2 s |
| `work/state` | the counted values, the steps, Git | 0.2 s; its counts follow their values |
| `findings/hub` | the hub: it says that it started again | 0.2 s |
| `work/packages`, `findings/work` | GitHub | 6.5 s with SE's plan of 439 cards |
| `findings/checks` | a check of the whole tree | at the next turn of the minute, then the time of the check |

- With changed files that are not committed, `findings/checks` waits for the quiet time (5 minutes) first. Until then
  it is unknown, and `se push` says so.
- Two values cannot be derived. `session/events` holds the last event of a chat; the next event writes it.
  `findings/se` holds faults that a command of SE reported; the next fault writes it.
- Nobody writes these today, before a crash or after it: `registry/manifests`, `steps/gates`, `trace/current`,
  `results/tests`, `release/status`, `plan/schedule`, `notes/open`, `benchmark/advice`, `install/record`,
  `findings/items`, `findings/install`. A reader gets the default.
- **GitHub.** A fresh hub reads the plan once: 5 requests for 439 cards. Three clones of one repository cost 15 before,
  and 5 now, for they share one door. The minutes after it cost nothing while the plan is the same.
- When the hub and the module host are killed together, nobody starts a hub until the next `se` command.

## Open for the person

1. May a dangerous act pass when the guard gives no answer? PS3.7 S11 says that every call passes, so that a broken SE
   can be repaired. DEC-7d says that the hook fails closed for the block list. The build follows S11, the later word. To
   refuse only a force push, `--no-verify` and the like would still leave the repair open.
2. With no hub at all, a hook gets no answer, so nothing can say "not checked". The band shows it after 15 s. The harness
   has an option to block on such a failure; it would block every call.

## Not done

- A session's own `se mcp` follows to the next hub at its next call, not before. Until then it answers no other caller.
- An ask that takes more than 1 s when the hub leaves is cut.
- A background check run (`se check`, started by the Checks part) that hangs stops all later ones, with no word.
- A part of the module host that hangs outside an ask or a watch is not seen.
- `se-hook --se` has no wait limit of its own: a stuck `se` holds the tool call until the harness gives up.
- The guard waits for `log/append` before it answers. No program answers that name today. A slow one would delay a
  refusal past the hook's time.
- A stale `se mcp` can take the requests of a shell. Another piece of work repairs it.
