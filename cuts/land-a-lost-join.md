# The repair of a fault: a push by hand stops at a lost join at the level block, where it went through without a word

**What is different:** `se pre-push` looked at the level error alone. So a project that set the rule of a lost join (`checks.LostRule`) to `block`, its highest level, got no stop there. Now it stops, as `se push` does.
`TestALostJoinAtTheLevelBlockStopsAPushByHand` holds it. It is red at the start commit.

**For whom:** a person who set that level, and pushes by hand.

- **The harm it prevents:** a merge takes out what somebody else wrote, and nobody sees it.
- **The one rule:** a finding of the level error or critical stops each push.
- **What is lost:** nothing. The check got stricter in that one case.

**How it comes back:** let `losses` in `prepush.go` take the findings of the level error alone.
