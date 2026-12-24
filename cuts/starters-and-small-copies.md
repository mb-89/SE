# The starters of a workspace, and small copies

- **Different:** nothing that anybody can see.
  - `module.Started` runs the starters of one workspace and their stops. The hub and the module host each had this code.
  - An endpoint of a service stands in one list, and not in two.
  - `run.kill` ends a process of a module at four places.
  - `hub.Stream`, `hub.Bucket` and `hub.Conn` name what they share with the ports of `sio` and `module`, and do not write it again.
  - `OpenSE` checks the name of the workspace itself. The type of error that carried this check is gone.
  - The account of a token has one function. It had two.
- **Harm that it prevents:** a starter that runs twice, or a stop that is lost.
- **The one rule:** each starter runs once until its stop.
- **Lost:** nothing.
- **Back:** take the commit back.
