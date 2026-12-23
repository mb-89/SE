# The smaller review of a late change

- **Goes:** the size of a review by what a late change touched: checks alone, the change alone, or the chapter (`se/internal/state/review.go`,
  `se/internal/app/review.go`, the brief for a change alone in `se/internal/process/gates.go`, the help entry "delta review"). About 300 lines of
  program in the folders of this entry, and 125 more outside.
- **Level:** 3, "Gates and reviews of late changes" in `features.yaml`. The gate itself, the bless of the person and its proof stay as they are.
- **Who loses what:** after a late change in a chapter that passed its gate, the reviewer reads the whole chapter again, and the person blesses
  again, also when only the layout changed. Nothing passes more easily than before: the only way past an open gate is the person's bless.
- **Stays:** a checkpoint of an older SE that says that its checks were enough still counts (`SE-Review`, read by `internal/work/state`).
- **Sentences that no longer hold:** F37.e (a delta review, or the tools only), the part of F61.f on the change alone.
- **Comes back:** `git revert` of this commit.
