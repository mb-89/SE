# The two sides that hand an ask to another program

- **Different:** nothing that a user, an agent or a developer of a module can see. The hub gives an ask to a module program and to the module host.
  Both now wait in one function, `untilGone`: for the answer, or for the end of the program. The watches and the responders of the
  module host stand in one list with their stop, and not in three. The counts of `se status services` have one type, `asked`.
- **Harm that it prevents:** a caller waits for a program that has ended, or a new process is refused as a second responder.
- **The one rule:** what a process holds ends with the process.
- **Lost:** nothing. One text can differ: an ask that breaks at the moment its program ends says now that the module stopped. Before, it could show
  the error of the connection.
  Another text can differ: an ask waits up to 0.2 s for a module that starts. When the module fails for the third time in that wait, the answer
  is now "is broken". Before, it was "is starting, ask again".
- **Back:** take the commit back.
