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
