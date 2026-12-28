# Before the looks are closed: what was prepared

Nothing is closed. This stands beside [list.md](list.md); the numbers are those of that list.

## The joined state has the same places

`provisional/home-looks` at `b3ca653d3` joins SE's own requirements and register (`4af29575d`), chapters 1 to 3 and the register command. `se check --trace` was read there in full: 154 places in texts, and 35 tests. These are the same 189 as in the list, with none new and none gone.

## Five places that stood in group A are not only wording

The words of the requirement at the two dates were compared in full. In these the text itself says something else, so they are in groups B and C now, and stay open until the person decides:

| Place | Requirement | What differs |
|---|---|---|
| 7, 17 | Q3.a | The later text also allows SE "its own state, cache and temporary folders". The person's text allows only SE's installation and the project. It is cause 11 |
| 146 | F11 | The later text lets an agent change settings by itself, "provisional since 28 December". It is cause 18 |
| 150 | F4 | The later text allows a stored copy for the status bar. The person's text says "never stored". It is cause 10 |
| 154 | F1 | The person's text says that SE identifies itself as an SE agent and names its documentation. The later one has the status bar show it. It is cause 20 |

For 146, 150 and 154 the place is an entry of the register, and the difference may not matter there. That has to be read, not assumed.

## What the simple gate may touch: 33 places

Chosen by the requirement (F61, F37.e, DEC22, F53, F54.c, Story 12, Story 3.2) and by the word "gate" in the list, so some may turn out untouched:

- Group A: 11, 20, 22, 27, 46, 63, 72, 125, 144, 155, 157, 158, 163, 164, 165
- Group B: 1, 2, 28, 29, 45, 62, 84, 95, 96, 150, 152, 156, 159, 160, 161
- Group C: 43, 66, 129

The tests 155 to 161 and 163 to 165 look at code that the simple gate takes out or changes. They come last, after it is on the base.

## What is left of group A

- 104 places are neither above nor touched by the gate.
- Of the 124 that the list first had in group A: for 43 the list says that the code behind the plan line was not opened, and for 24 more that only its head comments were read. Each of these 67 is opened before it is closed.
