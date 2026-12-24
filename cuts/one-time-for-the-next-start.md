# One time for the next start of a module

- **Different:** nothing that anybody can see. A broken module had the time of its next start, and a held copy had another one with a mark. Now each
  module has one, `next`. Three kept faults say that it is broken.
- **Harm that it prevents:** a module that fails at each start would start without end.
- **The one rule:** a module that waits starts at the first look after `next`.
- **Lost:** nothing. `TestRestartLimit` and `TestAHeldCopyIsTriedLessOften` hold both waits.
- **Back:** take the commit back.
