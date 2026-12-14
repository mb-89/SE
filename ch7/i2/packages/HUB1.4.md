---
id: HUB1.4
title: Activation
group: HUB1
serves: [DEC-U41]
in: [HUB1.1, HUB1.2, LOG1.1, IT1.1, IT1.3, CL1, MF1.1]
where: [se/internal/host/, se/internal/hub/daemon.go, se/cmd/se/main.go]
---
# HUB1.4 Activation

The card is DEC-U41 in `ch5/i2/records.md`. `ch6/i2/packages.yaml` has no HUB1.4 card yet (see Open 4). This is the
second design input: the person sent the first back. Changes: no `se host` process, no waiting caller, no hub-off
work.

## For the person:

You bless these points. Each is what you will see on your machine.

1. **One SE process on the machine: the hub.** The first SE call of an agent starts `se hub` detached, as today.
   Every agent connects to it with its own project. The hub now also runs Log, Items, the clock, Help and version
   control for each project. There is no other SE background process.
2. **The hub grows with use.** It holds the Items index of each project that used it, in memory, and runs `git` in
   those project folders. Its memory grows with the number and size of the projects of the session.
3. **No call waits for seconds.** The first request to an element starts it. A short start (Log, the clock, Help,
   version control) is answered at once. A long start (Items building its index from nothing, some seconds on a
   large project) gives an immediate answer: "Items is starting, ask again in N s", with cause and remedy. The agent
   then asks again. Log lines are never refused for a start.
4. **It stops by itself.** The hub stops after 30 minutes with no agent connected, as today. Before it stops, it
   saves the last value of each value its elements wrote (for example the Items findings) to the state folder,
   outside the repository: `<state>/se/<project>/hub/values.json`. At the next start it loads them, so a reader sees
   the last findings again. Log files and the Items index are already files. A computer restart leaves nothing
   running.
5. **A new se binary takes effect at the next hub start.** A running hub keeps the element code of the binary that
   started it until it stops. Until a stop command exists (HUB1 `se hub stop`, not built), end the `se hub` process
   by hand to use the new code at once.
6. **One process carries every project.** A crash of an element is caught and refuses only that element's requests.
   A fault that kills the process stops SE for every open project until the next call starts the hub again.
7. **Not in this package.** Hub off (`SE_HUB_OFF=1`): with it, hosted elements do not answer; that is handled if the
   benchmark tries it. Programs (`programs/run`) are not run by the hub: a program needs the caller's terminal.

8. **The hub is one Go program.** The elements are compiled into it and installed with it; Go spreads their work
   over the cores. The one exception: a provisional component in another language (for example Python) runs as its
   own process, joins the hub over the bus, and serves its names. SE never starts such a component on first use.

## What the package does

It makes the hub process run the elements that the night built as libraries. The hub's routing code (`hub`
package: server, token book, idle stop) gets no element logic. A new package `host` runs in the same process. It
knows every hosted element at the start, from the manifests and the wiring. For each workspace that registers, it
answers all requests and value reads of the hosted elements. It starts an element for a workspace only at its first
request. A slow start never blocks: the request gets an immediate "starting" refusal. When the hub stops idle, the
host saves the values of each workspace to the state folder; at the next start it loads them.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | A manifest gets one optional field: `host: on-first-use`. New manifests for `log`, `items`, `clock` and `vc` hold only `element` and `host`; `help.yaml` gets the field. The host's table of start functions (Go) must match the manifests; a test checks both ways. | DEC-U41: "the manifests make every element known at once". The wiring gives each element's names; the manifest says that the hub runs it. | A list in the `hub` package: logic in the router. A list only in Go: Help and the registry cannot see it. |
| A2 | `hub.Serve` gets a hook, `Options.OnWorkspace(workspace, top string, conn Conn)`, called once per registered workspace with an in-process connection in that workspace's account. `main`'s `serveHub` sets it to the host. `hub` does not import `host`. | The routing code stays free of element logic; the elements stay separate packages in one process. | The daemon imports each element: the router would know Items. |
| A3 | The registration ask `hub.register` carries the project's top folder beside the workspace. The token book keeps it, so a hub that restarts knows each workspace's folder. | Items and version control need the repository. The workspace name is a hash; it does not give the folder back. | The folder in each request: a contract change and a repeat in every ask. |
| A4 | Per workspace the host opens one bus (HUB1.2 `NewBus` on the hook's connection) and one port per hosted element. It subscribes at once to every request and every value read of every hosted element. The element's own `Serve` gets a port that keeps its `Answer` handlers in the host's table, so there is one subscription per name. | "Known at start, started on first use" (DEC-U41). After the hub starts, no caller sees "no responders" for a hosted name. | Start all elements at registration: Items' build for every project the agent touches. |
| A5 | A first request starts the element in a goroutine and waits up to 200 ms. When the element is ready, the host answers the request. Else the request gets a Q5 refusal at once: cause "`<element>` is starting", expectation "the element answers when its start ends", remedy "ask again in N s". The next requests get the same until the start ends. | "No waiting caller; the hub is always responsive" (the person). 200 ms lets the fast starts answer the first call, so no Log line is lost to a start. | Block until the start ends: seconds for Items. Refuse every first call: every first log line would be lost. |
| A6 | N is the element's last start time for that workspace (saved with the values) minus the time it has run, at least 1 s. With no saved time, N is 5 s for Items and 1 s for the others. | The agent needs a number to wait for, not a guess. The last start is the best estimate there is. | A fixed N: wrong for small and large projects alike. |
| A7 | A value read of an element that is starting gives the saved value from `values.json` when there is one, else the default, not provided. It does not refuse. | HUB1.2 R2: a read never fails for a missing writer. A read starts the element too (the clock starts at the first read of `clock/minute`). | Refuse a read: the readers have no retry path for values. |
| A8 | Each start, request and read handler of the host recovers a panic. The element is then marked broken: its requests get a Q5 refusal with the panic's cause and the remedy "the hub restarts the element at the next request after 1 minute". The panic goes to `log/append`. | One element must not stop the hub for every project (For the person, 6). | No recovery: a Go panic kills the process. |
| A9 | The idle stop counts only outside clients. The host's in-process connections do not count. Clock writes do not count. The idle time stays 30 minutes (HUB1.1 H10). | The host's own connections would keep the hub alive for ever. | A second idle time per element: the person asked for one stop, of the hub. |
| A10 | Before the hub stops (idle or a signal), the host stops each started element and writes `values.json` per workspace: per value name the last messages with their stamps, each element's last start time, and a format version. It is written whole (temp file, rename) through `statedir` (IT1.1 I8) in `<state>/se/<workspace>/hub/`. | DEC-U41: "saves its values to the state folder on idle exit". Restored values keep their old stamp, so a reader sees their age. | A save after each write: more disk writes for no gain while the hub runs. JetStream key-value (HUB1.1 H7). |
| A11 | At an element's start the host first writes the saved values on that element's port; then the element starts and may overwrite them. A broken or older `values.json` is ignored and the fact goes to `log/append`. | A reader sees the last findings, not an empty default (DEC-U41). | Load all values at registration: values of an element that is not running would have no writer to answer reads. |
| A12 | The hosted set is `log` (`log/append`, `log/read`, `notes/local`), `items` (`items/get`, `items/put`; writes `findings/items`), `clock` (writes `clock/minute`), `help` (`help/ask`) and `vc` (`vc/read`, `vc/write`, with a port adapter around `vc.Serve`). | Those are the elements the night built with a responder or a writer. Items needs `vc/read` at its start (IT1.1 finding). | Host `programs`: a program needs the caller's terminal (For the person, 7). |
| A13 | The host's asks go as actor `agent`, session `se` (IT1.1 I10). Each element start goes to `log/append` (kind `operation`, text `hub: started <element> in <ms> ms`). | The person sees in the log why a first call got "starting". | No log. |
| A14 | No change for the hub off. With `SE_HUB_OFF=1` a call to a hosted name gets "no responder", as today. | The person: hub off is not a design target. | A host on the static router (the first design input, A10). |
| A15 | Activation on first use applies only to elements compiled into the hub: a manifest with `host: on-first-use` and a Go start function (H1). The host subscribes only to the names of those elements. Every other name is left free: an outside component (for example a provisional Python one) joins with the workspace token and answers its names over the bus as any client does. While it is not attached, its names give "no responder", as today; the host starts nothing for them. | The person: one Go program, elements compiled in; an outside component is its own process. A host subscription on its names would be a second responder and split its requests (HUB1.2 R4). | Spawn outside components on first use: the hub would start foreign processes and need their install. |
| A16 | The host gives each request and each value read to a goroutine from a bounded pool per element and workspace (size `GOMAXPROCS`). A full pool queues the request; it does not refuse it. Elements that keep state already hold their own lock (Log LOG1.1 A5, Items' index); the host checks them under `-race`. | nats.go delivers the messages of one subscription one at a time on one goroutine. An inline handler would answer serially; the hub must use all cores, across elements and projects. | One goroutine per request with no bound: a burst of asks would start unbounded `git` processes. |
| A17 | Items' index build reads its files through a pool of `GOMAXPROCS` workers that call `vc/read show` in parallel, then derives the index once. A change in `se/internal/items/index.go` (IT1.1 code). | The build is most of Items' start time; the reads are independent. | Serial reads: the long start of For the person, 3 would take longer than it must. |

## Ports and message types

- Uses the `Conn` and `Serve` of HUB1.1 (new: `Options.OnWorkspace`, the top folder in `hub.register`), the bus and
  port of HUB1.2, `statedir` (IT1.1), the manifests (MF1.1), `sio.Clock` for the 200 ms wait and N.
- Answers the names of A12 through the elements' own `Serve` functions.
- Message types: those of the hosted elements; `msg.Refusal` for "starting" and "broken". No new message type and
  no change of `contracts.cue`.
- Not built, as no package calls them: `programs/run`, `host/issues`, `items/query`, `items/changed`.

## Tests

All in memory: the fake machine of HUB1.1, a fake `Conn` per workspace, the fake clock and `statedir.Fake`, unless
marked door.

- H1 `TestManifestsMatchHost`: each manifest with `host: on-first-use` has a start function, and each start function
  has such a manifest. A wrong value of `host` is refused by the manifest loader.
- H2 `TestRouterHasNoElements`: the `hub` package imports no element package (a parse of its imports).
- H3 `TestKnownAtStart`: after a workspace registers, each hosted name finds a responder; no element has started.
- H4 `TestStartOnFirstUse`: the first `items/get` starts Items (and `vc` through its `vc/read`); Log stays not
  started until its first call. Each start is logged.
- H5 `TestFastStartAnswers`: the first `log/append` is answered, not refused.
- H6 `TestSlowStartRefusesAtOnce`: while Items' start hangs, `items/get` gets the "starting" refusal within 200 ms
  of fake time, with N from the saved start time, or 5 s with none. After the start ends, the same ask is answered.
- H7 `TestReadDuringStart`: a read of `findings/items` during the start gives the saved value, or the default.
- H8 `TestWorkspacesApart`: two workspaces get two Items, each on its own folder; a start in one does not answer
  the other.
- H9 `TestPanicRefusesOneElement`: a panic in the Items start refuses `items/get` with its cause; `log/append` of
  the same workspace and every other workspace still answer.
- H10 `TestIdleCountsOutsideClients`: the hub with only host connections stops after 30 fake minutes; one outside
  client keeps it running.
- H11 `TestStopSavesValues`: an idle stop and a signal stop both write `values.json` per workspace with each value
  and start time.
- H12 `TestRestartLoadsValues`: after a restart, `findings/items` reads the saved value with its old stamp before
  Items writes again. A broken `values.json` is ignored and logged.
- H13 `TestRegisterKeepsTop`: `hub.register` with a folder stores it in the book; a restarted hub calls
  `OnWorkspace` with the same folder.
- H15 `TestOutsideComponentServes`: a name with no compiled-in element (a test name in a wiring of the test) is not
  subscribed by the host; a client in the workspace's account answers it over the bus, and a call reaches that
  client. With no such client, the call gets "no responder" and nothing starts.
- H16 `TestRequestsRunInParallel`: two requests to the same element, whose handler blocks until both have entered,
  both enter before either ends, and two requests to two workspaces too. No wall time: the test counts the handlers
  inside at once (DEC-U38). A pool of one makes it fail.
- H17 `TestIndexBuildParallel`: the Items build on the fake hub has up to the pool size of `vc/read show` calls open
  at once, and gives the same index as the serial build.
- H14 (door, `SE_REAL=1`) `TestRealHubHostsLog`: the real `se` binary and a real hub; the first `log/append` of a
  temporary project is answered and writes the log line in the state folder; `se hub` is the only SE process.

The element suites on the fake hub stay as they are: they start their element themselves and need no host.

## Open

Decided by the integrator after the rework (not the person's points):

1. **The 200 ms grace (A5)** stays.
2. **The agent's retry.** The MCP tools (RG1) retry once after N. Not built here.
3. **The guard (DEC-U41 "after the guard chain").** `guard/check` is not hosted until PS3.1 is built. The guard
   hook treats "starting" as no verdict and blocks (DEC-7d).
4. **The HUB1.4 card and the new text of DEC-U41** are on `claude/happy-tesla-va0d5i`. I merge it into my base
   before the build.
