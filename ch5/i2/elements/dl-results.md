# 5.5 Scores of the candidate structures

Tool: `dl55.py` over `decisions-dsm-agreed.json` (the 47 decisions of 5.4 and 20 design rules: the hub, the message types, ACP, Git, GitHub issues, CUE; x depends on y when a change to y may force a change to x; checked by a fresh agent, directions agreed with the person). Candidates in `candidates.json`. Method: Methods card "Scoring a structure". Evenness leaves out infrastructure and side tools.
Propagation cost of the decision DSM: 5.7%.

| Candidate | M-score | Evenness | Signal | DL | Modules | Largest | Cycles |
|---|---|---|---|---|---|---|---|
| each decision alone | 0.949 | 1.000 | 0.974 | 0.912 | 66 | 2 | 1 |
| all in one | 0.553 | 1.000 | 0.744 | 0.293 | 21 | 47 | 0 |
| gate4 | 0.579 | 0.795 | 0.678 | 0.268 | 24 | 44 | 1 |
| learn-apart-2 | 0.623 | 0.818 | 0.714 | 0.512 | 25 | 39 | 1 |
| agent-drops-away | 0.658 | 0.932 | 0.783 | 0.339 | 26 | 31 | 1 |
| four layers, coarse | 0.645 | 0.842 | 0.737 | 0.246 | 23 | 26 | 1 |
| four layers, fine | 0.873 | 0.679 | 0.770 | 0.776 | 36 | 8 | 0 |
| fine, infra as one | 0.859 | 0.679 | 0.764 | 0.744 | 34 | 8 | 0 |
| ... + release into checks | 0.851 | 0.708 | 0.776 | 0.730 | 33 | 8 | 0 |
| ... + state into queue | 0.844 | 0.757 | 0.799 | 0.702 | 32 | 8 | 0 |
| ... + guards into process steps | 0.825 | 0.812 | 0.818 | 0.678 | 31 | 8 | 0 |
| ... + push into queue | 0.807 | 0.868 | 0.837 | 0.628 | 30 | 8 | 0 |
| ... + both actor doors as one | 0.789 | 0.789 | 0.789 | 0.573 | 29 | 13 | 0 |
| 10 + settings as its own element | 0.817 | 0.868 | 0.842 | 0.639 | 31 | 8 | 0 |
| 10 + settings and log as own elements | 0.821 | 0.868 | 0.844 | 0.665 | 32 | 8 | 0 |
| 12 + items apart from history | 0.821 | 0.868 | 0.844 | 0.699 | 33 | 8 | 0 |
| 12 + items; checkpoints into queue; undo a tool | 0.803 | 0.833 | 0.818 | 0.683 | 33 | 10 | 0 |
| split infrastructure: items, version control, undo a tool | 0.821 | 0.868 | 0.844 | 0.705 | 34 | 8 | 0 |

"Each decision alone" is the degenerate end (no elements at all) and only bounds the scale. Chosen: "split infrastructure: items, version control, undo a tool" (`chosen.json`, drawing `overview.png`).
