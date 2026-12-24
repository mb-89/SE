---
id: P1
template: note
title: Pump sizing
values:
  max-pressure: {value: 300, unit: bar}
  piston-area: {value: 0.0012, unit: m^2}
  piston-force: {derive: "[[#max-pressure]] * [[Units#pa-per-bar]] * [[#piston-area]]", unit: Pa m^2}
  design-force: {derive: "[[#piston-force]] * [[Margins#safety-factor]]", unit: Pa m^2}
---
# Pump sizing

The piston takes [[P1#piston-force]]. With the margin, the design force is [[P1#design-force]].
The maximum pressure is a measurement; the piston area is a decision.
