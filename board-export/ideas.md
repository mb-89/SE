# The ideas of the old board

These ideas for later stood on the page "Backlog" of the old board, and are saved here before the board goes. Nothing is planned
from them. An idea comes into the work when the owner takes it out of here.

Left out is what is built or decided since: the step models, the developer as a stakeholder, and the filter for requirements. The
templates as tools, the loop of retro and overhaul, and the IDs with their links are built too. The idea mining is done, and the
benchmark is out.

## Pruning run

- After the first full pass, every step argues for its existence: why it is there, and what breaks without it.
- Then we decide, for example, whether we need user stories, use cases and system functions.

## Example project

- Pick a small real thing that we would actually build, to test the method on real outputs.

## Generated applicability matrix

- The matrix becomes a query: each cell counts the requirements with its row and phase.

## Rendering rule

- Never plain text where a list, a table or a graph fits. A list renders as a list, a table as a table, and what can be a graph becomes one.

## Stages, not one shot

A hypothesis for discussion, and design input for chapter 6.

- An agent that gets every concern at once is overwhelmed. Make it run first, then make it right: raise correctness stage by stage.
- The order matters, so that little work is redone. The chapters may be those stages: vision, requirements, architecture, design, implementation. Each change passes through them.
- Inside implementation: several rounds, each on one concern, and not one round that must be perfect.
- Evidence: FeatureLoop (page Benchmark, section 8). The full spec up front did worse than requests given stage by stage. Its stages split the features, not the process phases.
- Related: the walking skeleton and middle-out iteration of SyA (page Architecting method, 7.1 and section 3).

## SysML or Markdown

Later, not now.

- Compare SysML with our Markdown records properly: what SysML gives that the records do not, and at what cost.

## Utility tree (ATAM)

- We do not use it now. Check if that is a mistake: quality attributes refined into scenarios, each rated high, medium or low for importance and difficulty.
- Step 4.2 already uses its ratings.

## Mechanical pass

After the first pass through all chapters.

- Find everything that can be derived from data collected earlier, and derive it by tool.

## Iteration view

For the implementation.

- By default, every view and review shows only what the current iteration touched: the delta. The filter can be removed.
- Iteration 0 compares against nothing, so it shows everything.
- Old iterations are not reviewed again, and old content does not pile up in the views.
- The morphological box must stay readable: quack drew its lines so that the box could not be read.

## After gate 5

To discuss, from the talk at gate 5.

- Change impact: what could change the architecture, and how much breaks if SE goes back toward the old system.
- No double checks in general. A step that only checks again earns no place. An error that shows up later is a signal that the avoidance failed, and it is recorded.
- Prune the whole system for such checks. Open: does even the gate preparation earn its place?
- Ask each question when its answer can still be used without a loop. Decide late to keep options open, but not so late that the answer sends the work back to an earlier chapter.
- Just enough, in every step: not too little, not too much. Prune the whole system for it later.

## Pure core: what else it gives

Later, after release 1.

- The doors (the I/O modules) also give a preview: run a merge or a release against a recording Git, and show what would happen.
- They give all-or-nothing steps: a step writes to the files in memory first, and only a passing step reaches the disk.
- They give simulation: run a project's process with a fake Git and clock, to try a change of the process before people use it.
- Prior art: ports and adapters (Cockburn); functional core, imperative shell (Bernhardt); hardware and software in the loop in control engineering.

## Tools before reviews

Gates take too long.

- First get the tools running. Everything that a tool can find, a tool finds before a gate: trace, references, IDs, banned words, stale citations, generated files out of date.
- A reviewer then judges only what no tool can decide. A finding that a tool could have made becomes a tool, not a fix by hand.
- Then think about nitpicking: which findings of a review are worth a round, and which go to a list for later.
