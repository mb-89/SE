# Proposal: the option search runs per main function, and may change the architecture

## Size: between 8 and 20 search units

Four clusters are too coarse: a search per module misses the options for its parts. This iteration's search was
larger than needed (8 sessions, 297 options, 47 sub-rows). The unit is the **main function**, kept between 8 and 20:
- Start from the functions of 4.1 (here 21).
- Merge a function into its neighbour in the same module when it only restates one requirement (the renames count:
  here C12 Release into C9 Select and run tests) or when the two share a narrow message type that nothing else reads.
- Split a module into more units only when it has fewer than two.
- More than 20 units after merging is a signal to look at 4.1 again, not to search more.

Here that gives 20 units. The box then has one row per unit, at most 20 rows, each with at most 6 cells after pruning;
a unit gets sub-rows only where it has truly separate sub-problems.

## What changes in 4.3

1. Each unit is searched with all seven finders; a finder that finds nothing new says so. Coverage is unit × finder.
2. Sessions follow the modules, for speed only: one session per module works through its units.
3. Two wider passes on top, in one more session: products that cover a whole module, and products that cover
   units in two or more modules.
4. **Challengers.** An option that covers units in two or more modules is a challenger. 4.1 is run again with those
   units merged into one; the clustering numbers before and after go to the person. If the structure gets better,
   the person may change it before the box is drawn. The clusters are a result of the search, not a fence around it.

## What changes in 4.4

Rows are the units, grouped by module; cells are the options per unit. A challenger the person did not take is still
a candidate line of its own, so 5.1 scores it.

## Step model changes (`ch4/chapter4.md`)

- 4.1 outputs: add the search units (8 to 20) with the merges and their reasons.
- 4.3 inputs: the units and their modules (was: the clusters). Outputs: option list per unit; pruned options;
  coverage unit × finder; the two wider passes; the challengers with their before-and-after numbers.
- 4.4 process step 1: rows are the units, grouped by module; at most 6 cells a row after pruning.
