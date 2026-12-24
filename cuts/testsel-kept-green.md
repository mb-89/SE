# A check that changes the code is not kept as green

- **A fault of before the contest, repaired:** a check of `.github/checks.yaml` with `with: push` ran, and SE kept its pass for the code of before the run. A check that writes
  files, or an edit beside it, left a pass for code that nobody had looked at whole.
- **Different:** SE reads the code once more after such a check. When it is another one, SE keeps no pass, and the next push runs the check again.
- **For whom:** a project with such a check. The test command of the project did this already.
- **What it costs:** one more hash of the code for each push check that ran.
- **Its test:** `TestACheckThatChangesTheCodeIsNotKept`. It is red with the old line.
