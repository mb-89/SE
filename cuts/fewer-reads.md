# Fewer reads of files

- **What is different:** when a workspace opens or its `se.yaml` changes, the tool files read `se.yaml` once in place of three times. A client that joins the hub takes
  the address from its connection. Before, it read `hub.json` once more after the join.
- **For whom:** nobody notices it, but each `se` command that uses the hub reads one file less.
- **The harm that it prevents:** a client must know when its hub was replaced, and the tools must fit the `se.yaml` of now.
- **The one rule that does it now:** what was read once is handed on. The stamps are still taken before the read, so a change during it is seen at the next look.
- **What is lost:** nothing. The address is now that of the hub of the connection. Before, it could be the one of a hub that came in that very moment.
- **How it comes back:** revert the commit.
