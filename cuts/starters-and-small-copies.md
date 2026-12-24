# The starters of a workspace, and small copies

- **Different:** nothing that anybody can see.
  - `module.Started` runs the starters of one workspace and their stops. The hub and the module host each had this code.
  - An endpoint of a service stands in one list, and not in two.
  - `run.kill` ends a process of a module at four places.
  - `hub.Conn` names what it shares with `module.Link`, and does not write it again.
  - `OpenSE` checks the name of the workspace itself. The type of error that carried this check is gone.
  - A finding of the machine names the program whose next start ends it. The hub kept that in a second list.
  - The supervisor takes its four listeners as set. The daemon is its only caller and sets them all.
  - A watch waits for its next entry on one condition, and not on a channel beside a lock.
- **Harm that it prevents:** a starter that runs twice, or a stop that is lost.
- **The one rule:** each starter runs once until its stop.
- **Lost:** nothing.
- **Back:** take the commit back.
