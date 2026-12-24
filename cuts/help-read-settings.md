# help.ReadSettings goes

- **Different:** no program called it. `se/cmd/se/testdata/unreached.yaml` had it, for a card (RD1.6 #2805) that leaves such parts out.
- **The harm it prevents:** none. The hub decodes the settings before help gets them.
- **Its test** (C14, a newer version is refused) asks the same of `msg.DecodeInto`, the one line that was in it. A test file of the start that names `ReadSettings` does not compile here; that is the one reason.
- **What is lost:** nothing.
- **Back:** revert the commit "Help: ReadSettings goes".
