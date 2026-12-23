# Does this still fit? The list for the walk-over

97 of 101 places fit. **2 do not fit and 2 are doubts: these four are yours.** An agent read each place. Nothing here is recorded in SE:
the places that were open stay open until you say so.

Read against `provisional/dev` 406f75125. The yardstick is the changed text and the value propositions that the place is for. The eight
value propositions are the same as in `main`.

## For you

| Place | What changed | Answer | Why | Proposal |
|---|---|---|---|---|
| Q17.f itself | A module started when something asked for it. Now each installed and enabled module starts with SE and stays. | doubt | The value Modularity counts "loaded parts the work does not use" (less is better). You said since: on demand is fine, loaded only once is a must, and a module does nothing until something uses it. The new text asks for more than that. | The text below, which says exactly this. |
| Test Q17.vc | the same | doubt, older than this change | Q17 and Modularity say that you can *order* the components. The note of the test says "Components have no order". So nothing tests an order. | Take "reorder" out of Q17, or say what order means. |
| UC9 | Story 7 now has two yeses: you answer the retro on its issue, then you bless each issue that comes from it. | does not fit | It still says: "It then proposes tools and changes. On your yes it builds them." | "It then proposes tools and changes on an issue. Each one that you take becomes an issue of its own, and SE builds it after your bless." |
| The plan, HUB1.4 (`ch6/i2/packages.yaml`) | Q17.f, as above | does not fit | It says: "Start each module program per workspace on its first request". One program for each workspace is loaded more than once. | "Start each module program once for all workspaces, on its first request at the latest." |

### The smallest change for each

In each, change the **text**. The program starts each module once for all workspaces already. Not measured: whether a module that nothing
uses does no work at all. The new test for Q17.f would show it.

**Q17.f** (`requirements/Q17.md`), the text of the part and its test:

- Now: "Always running: each installed and enabled module starts once, when SE starts, and stays running until SE stops. One process of a
  version serves every workspace."
- New: "Loaded once: each installed and enabled module starts at most once on a machine, when SE starts or on its first use. One process of a
  version serves every workspace. It stays idle until something uses it." The sentence on when a module ends stays.
- Test now: "each installed module runs before the first request, and still runs after its last consumer left". New: "each installed module
  answers its first request; two workspaces get the same process; a module that nothing uses does no work".
- The value: Modularity. A part that nothing uses then costs next to nothing. The last part of the test is new, and nobody has written it.

**UC9** (`use-cases/UC09-improve-se-from-its-own-work.md`), one sentence:

- Now: "It then proposes tools and changes. On your yes it builds them."
- New: "It then proposes tools and changes on an issue. Each one that you take becomes an issue of its own, and SE builds it after your bless."
- The value: Guardrails wants no work to be merged that you did not want, and the second yes is for that. The price is one more press
  for each tool, against the value Tools.
- The other way is to change the program: your first yes is enough, and Story 7 goes back. Take it if the second yes is too much.

**The plan, HUB1.4** (`ch6/i2/packages.yaml`), one line, two places in it. It goes with the new text of Q17.f:

- Now: "Start each module program per workspace on its first request (MOD1 D2)". New: "Start each module program once for all workspaces, on
  its first request at the latest (MOD1 D2, DEC-U46)".
- Test: add "a second workspace gets the same process". The title and the rest of the line stay.
- The value: Modularity, as above.
- If you keep Q17.f as it is now, the line must say "when SE starts" instead.

## Open places that fit

| Place | Changed text | Why it fits |
|---|---|---|
| UC12 | Story 9: how a clone of SE builds itself | It says that SE works on itself and how a release goes. It says nothing of how the clone is built. |
| UC13 | Story 9, the same | It is about when a benchmark runs and who says so. That part of the story did not change. |
| C14 | Q17.f | It asks for one installer file for both systems, whatever runs later. |
| MSG1 | Q17.f | It needs from Q17 that an element can be swapped alone. That did not change. |
| TL1 | Q17.f | A side tool is called directly and needs no hub, so it is no module that starts with SE. For the value Tools: it still makes frequent work a fast command. |
| DEC16 | Q17.f | It decides where the installation lives, and not when a part runs. |
| A16 | Story 7: how you answer a retro | It is about where a session keeps its notes. |
| A19 | Story 7, the same | It is about the check for private words. The answers on an issue are yours, and reports still pass the check. |
| R18 | Story 7, the same | It is about notes that are lost before a retro. The retro still collects them. |
| Test Q17.vb | Q17.f | It removes a component and wants the others named. No module needs to run. |
| Test Q17.vd | Q17.f | It compares the installed files after a removal and an install. |
| Test Q17.ve | Q17.f | It wants a file that somebody changed by hand to stay and to be named. |
| Test S6.r1 | Q17.f | It removes all of SE and wants the project unchanged. |
| Test S6.r1b | Q17.f | It wants an empty list after the removal. |

## Answered before with "moved word for word"

84 places had one sentence for all of them. A script compared each old row of `main` with its new file, word by word.

- **83 are right.** No word went away but the letters of the lists (a, b, c), "and", and "to" in F8, IF1 and IF4. The parts are entries of
  their own now. No word came in but names, titles and a test sentence that is repeated for each part. F64 has one new line for its
  backlogged part, "None while it is backlogged", which asks for nothing.
- **Q17 is not.** Its text changed after that answer: see the first row above.

Requirements (64): C1, C5, C6, C11, C13, C14, F1, F4, F7, F8, F10, F11, F13, F15, F17, F22, F26, F29, F31, F32, F33, F37, F43, F44, F51, F53, F54, F55, F56, F57, F58, F59, F60, F61, F62, F63, F64, IF1, IF2, IF3, IF4, IF5, IF6, IF7, IF8, IF9, IF10, Q1, Q3, Q4, Q6, Q7, Q8, Q9, Q10, Q11, Q12, Q13, Q14, Q15, Q18, Q19, Q20, Q21.

Entries of the register (19): A4, A5, DEC11, DEC13, DEC15, DEC16, DEC17, DEC18, DEC19, DEC20, DEC21, DEC22, DEC23, DEC26, DEC27, DEC28, DEP1, DEP2, I1.

## Not read here

SE counts 409 more places where an agent answered before and that wait for your yes. The 84 above are part of the same answers. The others stay open.
