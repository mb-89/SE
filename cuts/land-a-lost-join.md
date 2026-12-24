# One place says what a join of a push lost

**What is different:** `se push`, the push of the default branch and `se pre-push` ask in one place, `joined`, what a join lost and which joins this clone cannot compare.
**For whom:** a person who set the rule of a lost join (chk-115) to `block`, its highest level. Their push by hand stops now, as `se push` does. Before, `se pre-push` looked at the level error alone and let it pass. `TestALostJoinAtTheLevelBlockStopsAPushByHand` holds it.

- **The harm that it prevents:** a merge takes out what somebody else wrote, and nobody sees it.
- **The one rule:** a finding of the level error or critical stops each push.
- **What is lost:** nothing. The check got stricter in that one case.
- **Beside it:** the report of a release is printed in one write and not in one for each line. The text is the same.

**How it comes back:** take this commit back.
