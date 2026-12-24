# The register of a workspace

- **Different:** nothing that anybody can see. Five functions each read the same ask, each with a type of its own. They now share `registerAsk`.
- **Also gone:** the hub's compile of the contracts "at the first use". The daemon always hands them in, as `Doors.installed` made them. It was written
  when a daemon could start without them. A test had to switch it off by hand, and that line went with it.
- **Harm that it prevents:** a hub without contracts would answer nothing. `Serve` ends with the error before it makes a part now, as it did.
- **The one rule:** the daemon compiles once, at its start.
- **Lost:** nothing.
- **Back:** take the commit back.
