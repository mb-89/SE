# The supervisor asks nobody whether a callback is there

**Nobody notices it.**

- **What is different:** the supervisor looked before each call whether `Gone`, `Down`, `Up` and `Wait` are set. The hub is its only user and sets all four. The looks are gone.
- It also asked whether a process has its handle. A process that runs has one: both are set under one lock.
- **The harm** that the looks prevented: a panic for a user that sets less. There is none.
- **The one rule:** who makes a supervisor sets every field.
- **What is lost:** a later developer who leaves one out gets a panic at the first word, and not silence.
- **How it comes back:** revert the change of `supervise.go`.
- The field `Info` of `hub.Contracts` is gone too. No program and no test read it. The plan of `resolve` still has it.
