# The language server keeps less state

- **What is different:** a channel that nobody read, two fields that only one function used, and the guards against a second end are gone.
  The end of a workspace is told under the lock that takes it off the list, so it can come once only.
- **For whom:** nobody sees it.
- **The harm that it prevents:** a workspace that no editor shows must be watched no more.
- **The one rule:** who takes a workspace off the list ends it.
- **What is lost:** nothing.
- **Back:** the commit alone.
