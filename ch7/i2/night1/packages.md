---
title: The packages of the night
---
# The packages of the night

One child session per package, at most three at once. Each starts from the night branch with all its inputs
merged, and pushes its own branch. The integrator checks each result and merges it into the night branch.

| Package | Plan says | Session | Result | Rounds of fixes | Right without a person? |
|---|---|---|---|---|---|
| SP1 | spike, agent review | session_01HPuFoGtfruCNwi7TthBywh | held on a managed machine; daemon hub, not first caller; reference machine and Windows open; about 7 minutes | 0 | yes; check the daemon pick and the token threat model |
| SP10 | spike, agent review | session_01HPuFoGM9YKNPEv7Cru1zJZ | held: one kept `git cat-file --batch-command` process for reads, a process per call for the rest; go-git rejected; checks not written red first; about 12 minutes | 0 | yes; the person runs the bench on the reference machine before VC1.1 |
| SP11 | spike, agent review | session_01HPuFoGdHthFuSyBReDBpER | measured here: 240 packages cold 65 s, warm one-file change 8 s, Vale 11 s for all prose; managed machine emulated, not real; a provisional reference task; about 36 minutes | 0 | partly: the real managed machine and the reference task need the person |
| MSG1.1 | enabler, agent review | session_01HPuFoJ5K6RdwVDZicJ3KhW | green; 13 tests red first for the right reason; one package for all types; types by hand, checked against contracts.cue by a test; about 6 minutes | 0 | yes; open: `source` names two fields in contracts.cue |
| SP12 | spike, agent review | session_01HPuFoJebb6i2dqXsVjbh2q | half: hooks under ACP held in the container (SessionEnd fires in 25 of 28 closes); local run and project thread open (machine-bound); `run.sh` ready for the person; about 10 minutes | 0 | partly: the machine-bound half needs the person |
| MSG1.2 | enabler, agent review | session_01HPuFoGjzDozbTRkFwxsikN | green; red in two stages (the first was the wrong reason); 15 YAML fixtures from contracts.json; adds yaml.v3; about 5 minutes | 0 | yes; open: who owns the fake hub (integrator: HUB1.2, provisionally), the yaml.v3 dependency |
| HUB1.1 | enabler, agent review | session_01HPuFoFjyT1q2kiQ7wrdakq | green, door suite green with -race; Windows builds but is not run; adds NATS (+12.8 MB stripped); token kept in the hub's book, not the project; about 9 minutes | 0 | yes; open: Windows run, the token's home, build tags in door tests |
| MSG1.3 | enabler, agent review | session_01HPuFoGyHBiPhdhZYYsDX5M | green; 10 tests red first; the real ch6 wiring loads with no fault; one test failed once after the build and was fixed; about 4 minutes | 0 | yes; open: a name with no reader is accepted silently |
| MF1.1 | enabler, agent review | session_01HPuFoGmXzBbEcgJiY1ZWvg | green; red first, mutation check; one YAML manifest per element (DEC-U21 over RG1 D1); inputs written in the manifest, not CUE; about 6 minutes | 0 | yes; open: the `se -h` example asks for commands in every manifest |
| HUB1.2 | enabler, agent review | session_01HPuFoGjPW5hWPWMA3xqmmp | green on fake and real hub, -race; fake hub for every suite; values live in the writer's process; no headers or chunks; workspace = folder name and path hash; about 12 minutes | 0 | mechanics yes; three shaping choices need the person before many packages build on them |
| MF1.2 | content, agent review | session_01HPuFoGmCQGDuSJkRbf8UgB | green; 9 manifests, 18 commands; a test reads the stories' usage and checks each command and key is in one manifest; owner choices for guards and component keys low-medium; about 5 minutes | 0 | yes; the person blesses the owner choices |
| VC1.1 | port, agent review | session_01HPuFoJr9cazGBYUXXWggAE | green, real suites green with -race; kept cat-file process behind the port; lease declared, real lease left to VC1.2; the vc/read item shape is a guess; about 8 minutes | 0 | yes; a short look at the port's method list |
| RG1.1 | port, person review, trivial | session_01HPuFoGN6qgRUws46D2xnyA | green; 17 tools; old-tools list: 6 ported, 4 kept outside, 40 dropped with reasons; old TOML registry kept for RG1.2; about 5 minutes | 0 | code yes; the dropped list needs the person ("trivial" fits the code, not the list) |
| LOG1.1 | feature, agent review | session_01HPuFoKaEfz8fycqMvnuEGi | green, door suite green with -race; one file per session in the state folder; a cut line repaired; nothing starts the Log element yet; about 7 minutes | 0 | yes; open: who hosts long-lived responders (crosses packages) |
| RG1.2 | port, person review | session_01HPuFoJvb19DjJsepCJQLpG | green; commands generated from the registry, each with -h; old TOML registry deleted; old commands kept hidden; 40 old cases set to todo with reasons; about 10 minutes | 0 | build yes; retiring old behaviour (40 cases to todo, hidden old commands) needed the person first. After the merge, its test broke on LOG1.1's empty answer fixture; the integrator fixed the test |
| VC1.2 | feature, agent review | (starting) | running | | |
| VC1.2 | feature, agent review | session_01HPuFoL4eUDtZ5CQqGoK4YZ | green, real suite green with -race; always a merge check before a lease push (SP10's trap reproduced); the fake now refuses a non-fast-forward; about 5 minutes | 0 | yes; open: a "not merged" error case in contracts.cue |
| IT1.1 | feature, agent review | session_01HPuFoFqrv2pJ3LVGwgUt9p | green; 2,000 items cold 0.24 s, restart 0.04 s with no reads; reads through vc/read over the hub; a shared state-folder door; first commit broke an old test, fixed before the report; about 12 minutes | 1 (in the worker) | yes; open: what counts as an item, a cheap head id in vc/read |
| PR1 | enabler, agent review | session_01HPuFoHHXXamRrTcMp5sgJW | green, real suite green; one process builder, Windows command line as a pure function; a scan test with six named door exceptions; Windows not run; about 8 minutes | 0 | yes; the person checks the exception list |
| RG1.3 | port, person review, trivial | session_01HPuFoHWtx56vwAazUhxxNw | running | | |
| LOG1.2 and LOG1.3 | feature, agent review (two cards, one session) | session_01HPuFoJPFMEeXthopqJqJp5 | running | | |
| IT1.3 and IT1.4 | feature, agent review (two cards, one session) | session_01HPuFoHE6f6timQAfWdkJQ3 | running | | |
