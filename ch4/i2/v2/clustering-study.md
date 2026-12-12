# What the function DSM says about our structure, and how to use clustering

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

The model was not bad; the measurement was. Five message types are read by almost every function: `request` and
`answer` (anyone asks the person or the agent, and gets an answer), and `item`, `settings` and `finding` (the shared
records). On a flat DSM such types tie everything to everything, so no grouping can look modular. The DSM literature
names this: bus elements (Sharman and Yassine 2004) and design rules (Baldwin and Clark 2000), the few things every
module sees, fixed first, so that everything else can stay hidden inside modules. A clustering run with them in
measures the bus, not the modules. Later extensions of Yu, Yassine and Goldberg's (2007) clustering detect buses for the same reason.

Once the bus is out (case 2), a clear structure appears (Q 0.39), with four modules and three loners:
- **Agent session:** Bind the agent, Guard actions, Resolve step, Keep settings, Learn (around `session`, `action`,
  `verdict`, `step`).
- **The person's view:** Talk to the person, Exchange with colleagues, Render, Derive state, Propose next (around
  `state`, `page`).
- **Checks:** Check work, Trace, Select and run tests, Release (around `trace`, `result`).
- **Landing:** Keep the repository, Bless and land, Dispatch packages (around `package`).
- Alone: Manage the installation, Run the benchmark, Explain. They touch only the bus.

Between the modules run 6 narrow types on 5 links; between the subject rows run 15 type crossings on 11 links. The
subject rows cut through the agent session (settings and guards apart from the agent) and through the person's view
(state apart from what shows it).

## Are we missing router elements?

No: the hub is the router, and `request`/`answer` is its ask-anyone channel. What was missing is a decision: which
types are design rules. A missing mediator shows differently: after the bus is out, one big ball stays that will not
split. Then the remedy is one of three, tried in this order: split a broad type into narrower ones (who really reads
what), move a function that sits between two groups, or add a mediator that owns the shared decision.

## Does it make sense in the real world?

Yes, it is how bus-based systems are built: a car's network signals, an operating system's system calls, a shared
domain model with published records. The bus types are few, stable, versioned and tested as contracts (Q11.c); the
modules may be complicated inside; between modules only narrow, named types run. For us this means: the five design
rule types get the strictest contracts, and the six narrow types are the real interfaces 5.5 and chapter 6 must specify.

## The method, for any architecture

1. Derive the DSM from the flows (never draw it), each tie weighted by 1 / readers of its type.
2. Find the bus: types read by more than half the functions, and ask-anyone channels. Name them design rules; each
   gets an owner, a version and contract tests. Leave them out of the next steps.
3. Cluster the rest (modularity; cross-check with Thebeau's cost method, as the trace view does). Record ties inside,
   Q and the types crossing.
4. Judge: Q ≥ 0.3 with no group holding more than about a third of the functions is a clear structure. Below that,
   or with one big ball: split a broad type, move a function, or add a mediator, and run again.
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
- Newman, M. E. J. (2006), Modularity and community structure in networks. PNAS 103(23).
- Thebeau, R. E. (2001), Knowledge management of system interfaces and interactions for product development
  processes. MIT thesis. Börjesson, F. and Hölttä-Otto, K. (2012), IGTA-plus.
- Sosa, M. E., Eppinger, S. D. and Rowles, C. M. (2007), A network approach to define modularity of components in
  complex products. Journal of Mechanical Design 129(11).
- Prior work: Quackitect `prototype/trace-view` (matrix clustering by Thebeau, Louvain and Leiden; the 3D city) and
  `spec/funnel/the-retro-reads-the-structure.md` (structure rules for the retro).
