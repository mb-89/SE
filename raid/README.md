# RAID register

One file for each risk, assumption, issue, dependency, decision and debt that touches the outside world. The name of the file is the ID of the entry. An ID is never renamed and never used again.

`python3 -I tools/raid.py check` holds the entries to their rules, and `python3 -I tools/raid.py heat` draws the heat map from them.

## Scales

Probability, per type: a risk, how likely it happens; an assumption, how likely it is wrong; an issue, it is happening (5); a dependency, how likely it fails us; a decision, how likely it was wrong; a debt, how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.

Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.

The heat map shows every entry of the table by its probability and impact.
