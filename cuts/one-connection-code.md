# One code for a connection, a bus and a lock

- **Different:** nothing that anybody can see.
  - `module.Subscribe` answers the messages of a subject for a module and for the hub. Each had its own copy.
  - `hub.follow` opens a bus that goes on with the next hub, for `Open` and for `OpenSE`. The run with the hub off goes through `OpenStatic`.
  - `role` has one check of the ports, for a value and for a family.
  - A watch of a bucket stands in one list with its key, and not in a list for each key.
  - The programs in memory take their locks from the machine in memory. They had a second set.
- **Harm that it prevents:** two copies that differ after the next change.
- **The one rule:** one connection, one way to subscribe, open and lock.
- **Lost:** nothing. The token of a bus is read and written under a lock, for a reconnect can change it while a program starts.
- **Back:** take the commit back.
