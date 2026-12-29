Provisional CK3.7 #3042: SE runs only the tests a change needs

What the person sees: SE runs only the tests that your change touches. Tests that cost money never start by themselves. GitHub runs no tests at a normal push, only the full set for a release. When SE cannot read which files belong to the project, it runs no tests and tells you.

Provisional decisions:
- After an edit, SE takes at most three seconds to choose tests precisely, then it chooses more roughly; instead of waiting until the precise choice is ready; why: a slow computer would hold up each edit; if no: each edit waits as long as the choice takes

Theme Tests and checks: CK3.7
