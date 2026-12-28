# Fixed block: the hub (DEC17)

- What it gives: each module has one interface, its link to the hub; the wiring grows with the number of modules, not its square; a new module plugs in by reading and writing message types, touching no other; every message is logged in one place (the operation log); a module can be swapped for a fake in tests (CR-15).
- What NATS adds: parts on other machines and in other languages connect the same way; key-value and queues are built in.
- Where it runs: one embedded hub per machine, inside the SE program, listening only on this machine until the person opens it.
- Workspaces: each project is its own workspace (a NATS account), sealed off from the others on the same hub. A workspace has a token, a plain random value. A program without it can start its own workspace but cannot join an existing one. A program inside a workspace asks it for the token and hands it to the processes it starts, so they join. The token guards against misuse (a forgotten script changing settings), not against malice, and no person ever handles a login.
- Opening up: a leaf node links a machine's hub to a shared hub (for colleagues or cloud sessions); only the subjects the person allows cross it.
- The bus types (design rules) on it: request, answer, item, settings, finding, log.
