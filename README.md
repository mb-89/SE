# Rigs of the review

Scripts that play the built programs of SE (`se`, `se-hub`, `se-hook`) in throwaway projects with a bare local remote. They are no part of SE and no
test of it. Each folder below `rigs` belonged to one review.

- A script holds the path of the folder where it was written: replace `/tmp/claude-0/s/696064399085/scratchpad` by your own folder first.
- Build the three programs into `bin/new` (`rs-hr`: `bin/A` and `bin/B`; `rs-pc`: `bin`; `rs-race`: `bin/race`, with `-race`), and delete old ones before.
- `rig.py` in each folder makes a home, a hub and a project of its own. Nothing touches the installed SE.

| Folder | What it plays |
|---|---|
| rs-dev-hooks | the refusals of the sentinel, the hooks of Git, the deletion of branches |
| rs-hr | the return of the hub: `t5.py B mcp 0`, `t5.py B status 5`, `t7.py`, `t8.py` |
| rs-nc | a crash with many projects, a folder that goes and comes back, the runtime folder that goes, a rule that breaks |
| rs-race | many callers at once with a race build: `race.py <seconds>` |
| rs-pc | pushes with hidden modules, a replace, a list of go that changes: `e2e.sh`, `e2e_aba.sh` |
| rs-rel | a red state that tries to get out of `se release`: `a1.py` to `a7.py`, `fin2.py` |
| rs-yes | who gives a yes, and a forged one |
| rs-wl | what a deletion loses, over made-up projects (`syn1.py` to `syn5.py`) and the real history (`hist.sh`) |
| rs-ws | the live form in Chromium |
| rs-fb | features that came back, and the size of a review after a late change |
| rs-mc | the plan and the judge of the check on GitHub |
| rs-cn1, rs-w2a to rs-w2d | old beside new: hub, agent and sentinel, state and work, checks, push and release |
| rs-qn | names in lines to type, and the answers to a review |
