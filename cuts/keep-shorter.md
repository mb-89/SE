# The writer of YAML, shorter, and calls that nobody makes

- **Goes:** `se/internal/keep/yaml.go` compared two texts by writing them as JSON twice; it compares the values themselves now. The two walks that
  copy a tree before it is written are one, and an empty file and `{}` take one way. The calls `E2.step` and `E2.gates`, which no part asked, and two
  names in `internal/state` that only passed on one of `internal/api`.
- **Who loses what:** nobody. The tests over 4,000 made files and over each document of this repository pass as before.
- **Comes back:** `git revert` of this commit.
