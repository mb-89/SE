---
id: DEP6
template: se-std/item/raid
type: dependency
probability: 2
impact: 3
state: open
from: 6.2 check (C62-21)
tripwire: a release of one breaks a page, or its runtime is missing on a machine
fallback: move the pin back to the version before; port the part SE needs into Pages
---

obs, obs-html and obs-html-style-generic give the pages their frame, the Markdown dialect and its queries. They stay in their own repositories and run behind the Pages door (CR-19 6.1). The setup of SE installs each at one fixed commit (DEC-U92), so a new release of them changes no page until SE names it.
