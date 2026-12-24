# For the owner: what could go in the agent's part, and stands here still

1. **The start of a worker by SE** (`se/internal/delegate`, 36 lines). It checks how deep agents may start agents, and then says "not built". The flow
   starts the workers now. Lost: the check of the depth, which nobody gets to see.
2. **The time and tokens of each step** (`agent.Read`, `PerStep` and `LogLines`, 226 lines with their types). No program calls them; #2905 is to connect
   them. Lost with them: the numbers for each step in a retro, which nobody has today.
3. **The check of the band's own page** (`band.test.tsx`) runs only with the real `claude`. So nobody could write that page (236 lines) shorter here.
