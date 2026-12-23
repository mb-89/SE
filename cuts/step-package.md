# The commands of the state stand in a package of their own

- **Goes:** nothing for a user. `se/internal/state` held two things: what everybody asks (is this an SE project, the process, the settings, the
  state of the steps) and what only the command line runs (the end of a step, the yes of the person, the start of a session, `se new`, the list of
  the documents). The second half is `se/internal/state/step` now, and only `internal/app` imports it.
- **Why:** 9 of the last 200 commits changed only the second half. Each of them could break 27 % of the code. Now it is 4 %.
- **Lines:** 20 more, for the imports.
- **Who loses what:** nobody. Old commits touch these files under their old path: `git log --follow`.
- **Comes back:** `git revert` of this commit.
