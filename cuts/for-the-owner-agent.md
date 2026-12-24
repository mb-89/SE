# For the owner: found in the parts for the agent, and left as it is

- **`E5.delegate` starts no worker, and no program asks for it.** `se/internal/delegate` checks how deep agents may start agents, and then answers "not implemented". The flow starts the
  workers now. Proposal: it goes, with its test and its line in `se/internal/app/app.go`: about 80 lines. Lost: the place where SE would start a worker of its own.
- **A tool call that no part answers waits twice.** SE asks the sentinel for 1.5 seconds, and then asks for a call that does nothing, for 1.5 seconds more. The hook answers after 1.8
  seconds, so its text says only "no answer within 1.8s" and not the cause. The second question cannot simply go: it finds the call that breaks the sentinel. Proposal: one end of the time
  for both questions.
- **The tests of the status bar's drawing** (`band.test.tsx`) run only with a real claude. So nothing was cut in `register.tsx` (236 lines).
