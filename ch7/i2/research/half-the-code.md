# Half the code

Goal: production Go code in se/ goes from 52,778 lines to 26,389 lines or fewer.
The count excludes blank lines, comment lines, generated files, testdata and fixtures.

## Steps

| Step | What was removed or merged | Prod before | Prod after | Test before | Test after |
|---|---|---|---|---|---|
| 0 | Baseline on claude/happy-tesla-va0d5i-night. | 52,778 | 52,778 | 50,504 | 50,504 |
| 1 | Removed five functions that nothing calls, also no test: install.File, install.Installed, msg.sortedKeys, resolve.Owner, Benchmark.Advice. | 52,778 | 52,742 | 50,504 | 50,504 |
