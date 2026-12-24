# The tool files read se.yaml once

- **Different:** when a workspace opens or its `se.yaml` changes, the tool files read `se.yaml` once, and not three times.
- **Harm that it prevents:** the list of tools, their check and what the hub hears could come from three states of the file.
- **The one rule:** what was read once is handed on. The stamps are still taken before the read, so the next look sees a change that came during it.
- **Lost:** nothing. `TestTheProjectFileIsReadOnce` counts the reads.
- **Back:** take the commit back.
