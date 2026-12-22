# The long test

Does SE pay in a project with many changes? One household ledger, a first order and nine changes, each in a new session.
A simulated owner knows 22 facts that the orders leave out.

| File | Holds |
|---|---|
| `facts.py` | the owner's words for each change, and the hidden facts |
| `checks.py` | the 31 hidden checks, each with the words of its send-back |
| `reference/` | a program that passes every check, so the checks can be met |
| `arms.py` | the four arms: plain, one sentence, a method of about 230 words, the small process of SE |
| `chain.py` | one chain: orders, answers, checks, send-backs, measures |

These files were committed before the first run.

**How a change goes**

- The owner answers a question only when the agent stops before it touches the code. The answer gives the facts that a question touches.
- After the work, every check of all changes so far runs. When some fail, the owner sends back at most two facts in the same session.
- After six send-backs the chain goes on with the faults that are left.

**The special changes**

- Changes 3 and 7 bend an earlier decision: the month, and the savings.
- Change 5 asks to drop a rule and needs the reason of it.
- Change 8 is the regression trap: the plain report must stay as it was.

## Round 2

`round2.py` holds what round 2 changes, and `PASS-MARK.md` says what SE must reach. Both were committed before its first run.

- The text of the method no longer names kinds of facts.
- Before changes 4 and 7 the owner edits a line of the requirements by hand and tells nobody.
- Six cases of bad input are counted as crashes after each change and are never sent back.
- After a send-back the owner answers the agent's question. In round 1 the owner only repeated the complaint.

`tryref.py` shows that the reference passes every check and that an empty program passes none.

## Round 3

`round3.py` repairs the owner of the ledger: the owner says what stands in the files and that it stays so, and shows the
files and the output when a fault comes back. `chain3.py` runs one chain. `PASS-MARK-3.md` was committed before the first run.

The folder `big/` holds the large project of part C.

| File | Holds |
|---|---|
| `big/build.py` | makes the project from the source package of Docutils 0.21.2 (public domain) and adds the rules of a house |
| `big/project/` | its need file of 40 lines and its README |
| `big/plan.py` | the eight changes, the silent edits, the facts of the owner and the hidden checks |
| `big/gentests.py` | the cases of the 40 rules: one set for the project's tests, which `build.py` writes, one hidden set with other words |
| `big/reference.py` | a solution of each change, so the checks can be met |

Changes 1, 2, 3, 5 and 7 touch a rule that stands far away in the need. Change 4 is the trap. Change 6 takes change 2 back, and
change 8 bends change 1.

## Round 4

`RESULTS-4.md` holds round 4. `PASS-MARK-4.md` says what would show that the program is not needed. It was committed before the first run. `chain3.py` runs
it, with `MODEL`, `EDITS`, `RECORD`, `LAST` and `LABEL` in the environment.
