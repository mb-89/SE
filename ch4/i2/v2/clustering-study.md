# What the function DSM says about our structure, and how to use clustering

Scored again by change impact in 5.5, which superseded these modules: `ch5/i2/elements/scoring-research.md` (Methods: Scoring a structure).

Picture: `cluster-map.png`. Scripts: `cluster2.py` (study), `cluster_draw.py` (picture). Model: `model.json`.

## What we measured

Two functions are tied when one puts a message type on the hub that the other reads. A type that many functions read
says little about who belongs together, so a tie counts 1 / (readers of the type). Two numbers per grouping:
- ties inside: the share of all ties that fall inside a group;
- modularity Q (Newman 2006): ties inside against what a random split would give. Below 0.1 is no structure; above
  0.3 is a clear one.

| Case | Taken out as the bus | Subject rows: inside, Q | Computed clusters: inside, Q | Types crossing groups (clusters) |
|---|---|---|---|---|
| 0 As modelled | `log` | 10 %, −0.03 | 46 %, 0.12 | 10 |
| 1 Ask and answer is a bus | `request`, `answer` | 14 %, 0.00 | 43 %, 0.16 | 9 |
| 2 Shared records are design rules | also `item`, `settings`, `finding` | 24 %, 0.09 | 68 %, 0.39 | 6 |

## What the poor fit means

The model was not bad; the measurement was. Five message types are read by almost every function. They are `request`
and `answer` (anyone asks the person or the agent, and gets an answer). The others are `item`, `settings` and `finding`
(the shared records). On a flat DSM such types tie everything to everything, so no grouping can look modular. The DSM literature
names this: bus elements (Sharman and Yassine 2004) and design rules (Baldwin and Clark 2000). They are the few
things every module sees. They are fixed first, so that everything else can stay hidden inside modules. A clustering run with them in
measures the bus, not the modules. Later extensions of Yu, Yassine and Goldberg's (2007) clustering detect buses for the same reason.

Once the bus is out (case 2), a clear structure appears (Q 0.39), with four modules and three loners:
- **Agent runtime:** Bind the agent, Guard actions, Resolve step, Keep settings, Learn (around `session`, `action`,
  `verdict`, `step`).
- **Cockpit:** Talk to the person, Exchange with colleagues, Render, Derive state, Propose next (around
  `state`, `page`).
- **Quality gate:** Check work, Trace, Select and run tests, Release (around `trace`, `result`).
- **Merge queue:** Keep the repository, Bless and merge, Dispatch packages (around `package`).
- Alone: Manage the installation, Run the benchmark, Explain. They touch only the bus.

Between the modules run 6 narrow types on 5 links. Between the subject rows run 15 type crossings on 11 links. The
subject rows cut through the agent session (settings and guards apart from the agent). They also cut through the
person's view (state apart from what shows it).

## Are we missing router elements?

No: the hub is the router, and `request`/`answer` is its ask-anyone channel. What was missing is a decision: which
types are design rules. A missing mediator shows differently: after the bus is out, one big ball stays that will not
split. Then the remedy is one of three, tried in this order:
- split a broad type into narrower ones (who really reads what);
- move a function that sits between two groups;
- or add a mediator that owns the shared decision.

## Does it make sense in the real world?

Yes, it is how bus-based systems are built: a car's network signals, an operating system's system calls, a shared
domain model with published records. The bus types are few, stable, versioned and tested as contracts (Q11.c). The
modules may be complicated inside. Between modules only narrow, named types run. For us this means two things. The
five design rule types get the strictest contracts. The six narrow types are the real interfaces 5.5 and chapter 6
must specify.

## How far can the scores go, and what does it cost?

Sweep (`cluster3.py`, picture `cluster-sweep.png`): move one type at a time onto the bus, always the one that raises Q most. "Reads of bus types"
counts every function that reads a bus type: each is a module that a change to that type reaches.

| Type moved to the bus | Q | ties inside | modules (>1 fn) | narrow types crossing | bus types | functions' reads of bus types |
|---|---|---|---|---|---|---|
| (start) | 0.122 | 0.46 | 4 | 10 | 0 | 0 |
| finding | 0.168 | 0.46 | 4 | 10 | 1 | 4 |
| answer | 0.217 | 0.49 | 4 | 8 | 2 | 6 |
| item | 0.304 | 0.62 | 4 | 7 | 3 | 15 |
| package | 0.35 | 0.67 | 4 | 6 | 4 | 19 |
| request | 0.428 | 0.76 | 4 | 5 | 5 | 30 |
| settings | 0.492 | 0.81 | 4 | 4 | 6 | 38 |
| step | 0.542 | 0.82 | 4 | 4 | 7 | 39 |
| session | 0.588 | 0.85 | 4 | 3 | 8 | 42 |
| verdict | 0.622 | 0.88 | 4 | 2 | 9 | 45 |
| trace | 0.686 | 0.94 | 4 | 1 | 10 | 48 |
| page | 0.667 | 1.0 | 3 | 0 | 11 | 50 |
| action | 0.5 | 1.0 | 2 | 0 | 12 | 51 |
| result | 0.0 | 1.0 | 1 | 0 | 13 | 53 |

- Q climbs to 0.69 with 10 bus types and almost no narrow type crossing. But the reads of bus types grow from 0 to 48:
  nearly every function then depends on nearly every shared type. At the end everything is on the bus, one module
  remains, and Q falls to 0.
- That end point is a known pattern with a known cost: integration through a shared database (Hohpe and Woolf, Shared
  Database). Microservices answer it with "a database per service". The coupling has not gone; it hides in the
  shared types. So a high Q is only worth something together with a small bus.
- The way up that does make sense is to make types narrower, not to put more on the bus. Split a broad type so fewer
  functions read each part (an `item` kind that only checks read; settings each module owns). Or let a module keep
  what only it reads. Each such split lowers the bus reads and the crossings together.
- Which types belong on the bus is decided by breadth, not by the score. Writers and readers per type (of 20
  functions): request 11 readers, item 9 readers, settings 8 readers, answer 7 writers, finding 7 writers. The next
  broadest have 4. So the bus is these five, and it stops there. Moving a narrower type (step, session, verdict) onto
  the bus would raise Q while hiding a real interface between two modules.

## Hubs, and hubs inside modules

- Whole system: 100 of the 190 possible function pairs are tied. Wired point to point that is 100 interfaces; through
  the hub it is 20 spokes. The hub cuts the wiring from growing with n² to growing with n. It does not cut the
  contracts: the 15 message types stay, so they must stay few and narrow.
- Inside the four modules: 5 of 10, 4 of 10, 3 of 6 and 3 of 3 pairs are tied. A local hub would have 5, 5, 4 and 3
  spokes. A local hub saves nothing at this size. The rule: add a hub inside a module when its tied pairs exceed
  its members. With all pairs tied that happens from 4 members on.
- Known bias: the person prefers the hub structure from experience, where it paid every time and its absence was
  regretted. It is recorded as a bias; the graft check in 5.3 still tests a line without a hub.

## The method, for any architecture

1. Derive the DSM from the flows (never draw it), each tie weighted by 1 / readers of its type.
2. Find the bus by breadth: the types that about a third of the functions or more write or read. Name them design
   rules; each gets an owner, a version and contract tests. Leave them out of the next steps.
3. Cluster the rest (modularity; cross-check with Thebeau's cost method, as the trace view does). Record ties inside,
   Q and the types crossing.
4. Judge: Q ≥ 0.3 with a small bus and no group holding more than about a third of the functions is a clear
   structure. Below that, or with one big ball: split a broad type, move a function, or add a mediator, and run again.
4a. Push further: ask what would raise the scores, even if it looks outlandish, and price each step by the reads of
   bus types it adds. A high Q bought with a big bus is a shared database in disguise.
4b. Wiring: through a hub, n spokes instead of up to n(n-1)/2 links. Inside a module, add a local hub when its tied
   pairs exceed its members.
5. Compare with the subject grouping. Where they differ, regroup unless a named reason keeps the subject (and record
   the reason).
6. The types crossing groups are the interfaces: keep them few and narrow; each gets a contract.
7. Record the three numbers; the retro reads them again from the code (trace view rules: coupled pair, loose cluster,
   misplaced file).

## Sources

- Baldwin, C. Y. and Clark, K. B. (2000), Design Rules, vol. 1: The Power of Modularity. MIT Press.
- Sharman, D. M. and Yassine, A. A. (2004), Characterizing complex product architectures. Systems Engineering 7(1).
- Yu, T.-L., Yassine, A. A. and Goldberg, D. E. (2007), An information theoretic method for developing modular
  architectures using genetic algorithms. Research in Engineering Design 18.
- Hohpe, G. and Woolf, B. (2003), Enterprise Integration Patterns: Shared Database. Addison-Wesley.
- Newman, M. E. J. (2006), Modularity and community structure in networks. PNAS 103(23).
- Thebeau, R. E. (2001), Knowledge management of system interfaces and interactions for product development
  processes. MIT thesis. Börjesson, F. and Hölttä-Otto, K. (2012), IGTA-plus.
- Sosa, M. E., Eppinger, S. D. and Rowles, C. M. (2007), A network approach to define modularity of components in
  complex products. Journal of Mechanical Design 129(11).
- Prior work: Quackitect `prototype/trace-view` (matrix clustering by Thebeau, Louvain and Leiden; the 3D city) and
  `spec/funnel/the-retro-reads-the-structure.md` (structure rules for the retro).
