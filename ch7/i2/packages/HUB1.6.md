---
id: HUB1.6
title: Modules as micro services
group: HUB1
kind: enabler
serves: [DEC-U57, Q17.b, DEC-U88]
in: [HUB1.5, MOD1.2]
where: [se/internal/hub/]
estimate_min: 80
---
# HUB1.6 Modules as micro services

Outcome: an agent or the hub can ask which module answers each request, with its version, how many requests it
answered and how long they took. No module start waits for a lookup per name.

Bottom line: this is the rework on top of MOD1. Micro stays. The `$SRV.INFO` lookup before each `Answer` (M4) and
its 50 ms gather go. One answerer per name comes from MOD1, not from a lookup or a claim: the resolver refuses two
answerers before anything starts (MOD1.2), and only the hub's user may subscribe to request names (MOD1 D15). So
HUB1.7's claim is not needed for this.

## For the person

1. **Answer to your note:** done as you asked. Micro stays, the lookup goes, and no module waits per name. Your
   question: is the claim still needed once MOD1's resolver refuses two answerers? **No.** The resolver checks the
   whole wiring before start, and a second process cannot subscribe to a request name at all (MOD1 D15). The claim
   would guard a case that cannot happen.
2. **What stays from the first build:** one micro service per element instance, one endpoint per request name, the
   contracts hash in the service metadata, `Bus.Services()` for the start handshake, `Bus.Stats()` for the counts
   and times per request, and a refusal counted as an error.
3. **What changes:** `Bus.Services()` no longer waits 50 ms of silence. It waits until every service of the
   resolver's plan has answered, with a cap of 200 ms when one does not. In one process, a second `Answer` of one
   name is still refused, from the service's own endpoint list, with no network call.
4. **Order:** this waits for MOD1.2 (the resolver). Before MOD1.2 and MOD1.9, `se` processes still answer requests
   as workspace clients, so D15's rule cannot be switched on yet.

## Changes at send-back

The person sent the built output (`claude/happy-tesla-va0d5i-night-hub1-6`, 6b5fc77) back in chat: "Keep micro and
drop the lookup." "I don't like the idea of a module waiting with half a second for 10 names." And: if MOD1's
resolver refuses two answerers before start, say whether HUB1.7's claim is still needed.

MOD1 is now blessed (d71b8d2). Its point 5 removes HUB1.6's gather per name, and its D15 gives the access rule.
This rework replaces M4 and M9 and adds M10 and M11.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | Kept: `Answer(name, fn)` adds an endpoint `<name>` to the micro service of the port's element instance. | DEC-U46, DEC-U57. | One service per name. |
| M2 | Kept: the subject stays `se.<workspace>.<name>`, queue group `se`; `Call` is unchanged. | Callers keep their subject. | Micro's default subject. |
| M3 | Kept: metadata `protocol` (SHA-256 of `contracts.json`) and `instance`; version is SE's build version. | The start handshake carries the contracts. | A protocol number kept by hand. |
| M4 | **Changed.** `Answer` asks nothing of the network. In one process, a second `Answer` of one name is refused from the service's own endpoint list. Across processes, one answerer comes from MOD1: the resolver (MOD1.2) and the account rule (M10). | The person: no wait per name. MOD1 point 5. | The `$SRV.INFO` lookup (first build): up to 50 ms per name. HUB1.7's claim: guards a case that M10 makes impossible. |
| M5 | Kept: `Bus.Services()` reads `$SRV.INFO`; another `protocol` gives the refusal "module built for other contracts". | The start handshake. | A hello request of SE's own. |
| M6 | Kept: `Bus.Stats()` reads `$SRV.STATS` per endpoint. | The server counts. | Own timers. |
| M7 | Kept: a refusal sets the micro error header besides the `#Reply` body. | Stats show refusals. | Body only. |
| M8 | Kept: `Conn.AddService` and `Conn.Services(kind)` on the real, fake and static transports. | One bus over three transports. | Micro in `route.go` only. |
| M9 | **Changed.** `Services()` and `Stats()` take the count of services the resolver's plan starts. They gather until that many answered, or 200 ms passed. They are never on the path of `Answer` or `Call`. | The plan knows the count, so no silence has to be guessed. The cap keeps a dead module from stalling the band. | 50 ms of silence (first build): a guess that every call pays. |
| M10 | **New.** The hub sets the account permissions of MOD1 D15: in a workspace account only the hub's user may subscribe to `se.<workspace>.>` request subjects. A module answers through its own account, as HUB1.4's supervisor forwards. | MOD1 D15. The card's test then holds by the server's rule. | A lock or claim per name: a second check of what the resolver already checked. |
| M11 | **New.** A subscription that the server refuses (a permissions violation) reaches `Answer` as a refusal. The bus waits for one flush: the server's answer to the subscribe. | The card's test needs the refusal in the caller, not only in the server's log. One flush is one round trip, not a gather. | Ignore the async error: the second answerer would think it answers. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Answer a request | an element | `sio.HubPort.Answer(name, fn)` | name, handler | stop, or a refusal: "`<instance>` answers `<name>` already" (one process), or "the hub does not let this connection answer `<name>`" (M11) |
| Call a request | an element | `sio.HubPort.Call(name, ask)` | unchanged | unchanged |
| The services | HUB1.4's supervisor, the status band, the benchmark | `Bus.Services() ([]Service, error)` | - | `Service{Name, Version, Protocol, Instance, Endpoints}`, or the refusal of other contracts |
| The counts | the same | `Bus.Stats() ([]EndpointStats, error)` | - | `EndpointStats{Service, Endpoint, Requests, Errors, Total, Average}` |
| The plan's count | the resolver (MOD1.2) | Go: the plan's list of started modules, handed to the bus | - | - |
| Access | the hub | NATS account permissions of each workspace account | subscribe `se.<workspace>.>`: hub user only | a permissions violation for any other user |

## Tests

On the fake machine and the static router always, on the real machine with `SE_REAL=1`. Fake clock.

- S1 `a second responder of one name in another process is refused` (card): a second connection in the workspace
  account subscribes to `items/get`; `Answer` gives the refusal of M11; the first answerer still answers. On the
  fake and static transports the permission rule is modelled the same way.
- S2 `a second responder in one process is refused`: from the service's endpoint list; the test asserts that no
  `$SRV.INFO` request was sent.
- S3 `a stopped responder frees the name`: unchanged.
- S4 `stats show each request` (card): unchanged.
- S5 `the handshake refuses other contracts`: unchanged.
- S6 `services list each endpoint`: unchanged.
- S7 `workspaces do not see each other's services`: unchanged.
- S8 `Services waits for the plan, not for silence` (new): with a plan of three services and three answers, it
  returns at once on the fake clock; with one service missing, it returns after 200 ms with the two that answered.
- S9 `Answer sends nothing` (new, MOD1 T8): on the real transport, `Answer` sends no `$SRV.INFO` request.
- Removed with M4's lookup: the first build's race test of two `Answer` calls at the same time.

## Open

- MOD1.9 moves the command line into a module program. Until then, `se` processes answer requests as workspace
  clients, and M10 would refuse them. This package therefore waits for MOD1.2 and MOD1.9, or switches M10 on per
  workspace once no client answers there. → new card: MOD1.9 Command line as a module (from MOD1-cards.md)
- The first build's code (6b5fc77) keeps M1 to M3 and M5 to M8; M4's lookup and M9's gather are removed in the
  rework build. → mb-89/SE#2651
