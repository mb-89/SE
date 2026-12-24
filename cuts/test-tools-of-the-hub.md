# What only the tests of the hub use stands in test files

- **Different:** the programs in memory (`FakeProcs`), `Supervisor.Faults`, `Bus.Workspace` and `StartModules` are in `_test.go` files of the hub.
  About 200 lines count as tests now and no longer as code. They are moved, not saved.
- **For whom:** a developer of the hub. A test of another module never used them. `hub.Start`, `hub.Local` and `hub.Kept` stay, for other modules' tests use them.
- **Harm that it prevents:** the program carries code that only pretends to be a program.
- **The one rule:** what no program calls and no other module's test needs is a test file.
- **Lost:** nothing. The issue RD1.1 #2800 had `Faults` and `Workspace` on its list of what goes; both lines left the list.
- **Back:** rename the file.
