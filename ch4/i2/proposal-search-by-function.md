# Proposal: the option search runs per function, and may change the architecture

## What changes in 4.3

1. **The unit is the function, not the cluster.** Each function of 4.1 is searched with all seven finders (prior art,
   TRIZ, analogy, trimming, heuristics, SCAMPER, probes). A function with several sub-problems is split into them
   first. Coverage becomes function × finder.
2. **Sessions follow the modules, for speed only.** One session per module searches each of its functions in turn,
   so related functions share context. The module groups the work; it does not narrow the search.
3. **Two wider passes on top:**
   - Per module: products that cover the whole module (a merge queue product for the merge queue).
   - Whole system: products and frameworks that cover functions in two or more modules.
4. **Challengers.** An option that covers functions in two or more modules is marked a challenger. For each one, 4.1
   is run again with the covered functions merged into one: the clustering numbers (ties inside, modularity, types
   crossing) before and after go to the person. If the structure gets better, the person may change it before the
   box is drawn. The clusters are a result of the search, not a fence around it.

## What changes in 4.4

Rows are the modules, facets are the functions (or their sub-problems), cells are the options per function. A
challenger that the person did not take is still a candidate line of its own, so 5.1 scores it.

## Step model changes (`ch4/chapter4.md`)

- 4.3 inputs: the functions and their modules (was: the clusters).
- 4.3 outputs: option list per function; pruned options; coverage function × finder; the two wider passes; the
  challengers with their before-and-after numbers.
- 4.4 process step 1: rows are the modules, facets the functions.

## Cost

21 functions × 7 finders, in 4 module sessions plus one session for the whole-system pass. This iteration's search
ran per subject group with every finder and covered every function; it already found the whole-module products. The
new parts are the coverage per function and the challenger check.
