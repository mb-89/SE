# A client takes the address of its hub from its connection

- **Different:** a client that joins the hub reads `hub.json` once less. It takes the address from its connection.
- **Harm that it prevents:** a new hub could take the place just after the join. The client then took the address of the new hub for its own, and did not see
  that its hub had left.
- **The one rule:** a connection knows where it leads.
- **Lost:** nothing. `TestAClientKnowsTheHubOfItsConnection` holds that moment.
- **Back:** take the commit back.
