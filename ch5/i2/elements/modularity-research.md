# How modularity is measured, and what our score measured

## What Q measures
Newman's Q counts the share of ties that fall inside groups, minus the share a random split would give. One box scores 0, not the maximum, but Q still rewards only cohesion of the ties it is given. On a DSM of flows it says how much talk stays inside a box, not whether a box can be replaced. DSM clustering in general (maximise ties inside, minimise ties outside) is known to struggle with bus architectures, and its results depend on how the dependencies were rated (Jung and Simpson; Börjesson and Hölttä-Otto).

## How it is usually done
- **Split by decisions, not by flows (Parnas 1972).** A module hides a design decision likely to change. Parnas never used coupling or cohesion; those came from Stevens, Myers and Constantine and lead to different cuts.
- **DSMs of design decisions (Sullivan, Griswold, Cai and Hallen 2001).** Rows and columns are design decisions and design rules, not functions. On Parnas's KWIC example this DSM, valued with Baldwin and Clark's real options, reproduces Parnas's verdict; a flow DSM does not.
- **Design rules first (Baldwin and Clark 2000).** A few stable rules (interfaces) everyone sees; behind them, independent modules. The value of a structure is the option to replace each module on its own.
- **Propagation cost (MacCormack, Rusnak and Baldwin 2006).** The share of the system a change can reach, directly or indirectly (transitive closure). Lower is better.
- **Decoupling Level (Mo, Cai, Kazman, Xiao and Feng 2016).** How well the system splits into small modules that can be changed and replaced independently, derived from option theory over the design rule hierarchy; measured on 108 open source and 21 industrial projects, higher went with less maintenance effort. This is the measure of what the person means by modular.

## What our decisions rested on
- **4.1 / Gate 4 modules:** chosen by Q over the function flow DSM, bus types taken out. The grouping of the box rows rests on that score.
- **5.1 selection:** per facet, not per module; the grouping did not decide any pick.
- **5.5 moves:** decided by drivers (change rate, tested alone, without an agent, hides one decision); Q was shown beside them and was overruled once (agent split).

## Fix proposed
5.5 measures over a decision DSM (each element against the decisions of 5.4 and the design rules it depends on): Decoupling Level and propagation cost, plus per boundary the number of message types and whether each side runs without the other. The flow DSM stays as interface load, not as the score. The Gate 4 modules are re-checked the same way.

## Quackitect precedent
v4: "an engine that records and guards an agent's session, and the work tokens the agent pulls", beside separate `mcp`, `cage`, `extension` and `viewer`. v5: a setting `engine.binding` (unbound, queue, god) says where the session takes its work from, so the engine runs with or without a bound agent.
