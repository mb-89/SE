---
name: timing budgets
description: "Timing budgets"
kind: rule
tags: [timing-budgets]
---

**Timing budgets**
A budget is written in seconds on the reference machine, the cloud box, where a fixed reference task takes about 2 s. On another machine, the budget scales with the reference task's time there, timed just before in the same run. No machine factor is stored (CR-4). Model and network waits are logged but never budgeted. Tests never read the clock: the times are recorded and the retro reads them.
