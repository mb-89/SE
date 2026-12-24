# The language server keeps less

- **What is different:** a workspace ends once, so it needs no lock for that and keeps no port. A new workspace is told to the editor in one
  go, with its open texts. `Names` of the filter and the channel of the server's end had no reader.
- **For whom:** one thing gets better. A wrong facet of a requirement stood twice in the editor while its page was open: from the daemon,
  and from the text. Now it stands there once, as the text has it. `TestAWrongFacetStandsOnce` holds it.
- **The harm it prevents:** an editor shows what is no longer true.
- **The one rule:** what a text alone says of itself comes from the open text; the rest comes from the daemon.
- **What is lost:** nothing.
- **How it comes back:** revert `server.go`, and `CheckText` in `findings.go`.
