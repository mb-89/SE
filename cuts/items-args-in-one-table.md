# The requests of the items stand in one table

- **What is different:** the names, the args and the answers of the six requests stood in a list, a switch and six calls. Now they are one table.
  An arg that is no text is refused in the same words everywhere: "items/requirements has no text filter". Two of the three had other words.
- **For whom:** only a program that asks in a wrong form reads them. The shell and the tools always give a text. The ID and the remedy stay.
- **In the answer of `items/ids`** the count of a prefix is left out where it is 0, as the contract allows. `AskUsed` still gives 0.
- **The harm it prevents:** an ask in a wrong form gets no answer that looks right.
- **What is lost:** nothing.
- **How it comes back:** revert `requests` in `item.go`.
