# items/ids leaves out what is none

- **What is different:** the answer has no `used` and no `count` when none of the IDs is in use. Before, an ask with a prefix got an empty list and 0.
- **For whom:** the ID service, the only one that asks with a prefix. It reads both as none, so a user does not see it. The contract has both fields as optional.
- **The harm it prevents:** none.
- **The one rule:** the answer is the struct that the asker reads (`IDs`), so no name of a field stands twice.
- **What is lost:** nothing.
- **How it comes back:** the map of fields in `Server.ids` of the start commit.
