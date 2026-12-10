# SlopCodeBench spike (10 Dec 2026)

One problem (`file_backup`), checkpoint 1 only, both arms, model `claude-opus-5-5`, Claude Code 2.1.341, SE `iteration-1`. Two variants ran. `spike1`: the workspace as SlopCodeBench gives it (no Git), arms `bare` and `se-foreign` (SE in foreign mode, SE's process off). `spike2`: the workspace made a Git repository with a start commit and a Git identity (both arms), and an SE project by `se new` (arm `se`); see `workspace_setup` in run.json. The pilot uses the `spike2` start. The `spike1` bare run had no Git workspace, unlike `spike2` and the pilot. Setup and versions: [run.json](run.json). SE breakages: [findings.md](findings.md).

Total cost of the spike: $1.48 (4 `claude -p` calls, the sum of their `total_cost_usd`). The person is a stub with no model; there is no critic.

## Per arm

| Arm | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures | USD total | USD median | Minutes total | Minutes median | Tokens in / cache write / cache read / out | Erosion median | Verbosity median | Stub answers | SE refusals | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare (spike1) | 1 | 0 | 0 | 1 | 24 / 32 | 0 / 0 | 0.31 | 0.31 | 1.1 | 1.1 | 10 / 18,129 / 115,735 / 7,321 | 0.806 | 0.164 | 0 | 0 | done 1 |
| se-foreign (spike1) | 1 | 0 | 0 | 1 | 28 / 32 | 0 / 0 | 0.47 | 0.47 | 1.4 | 1.4 | 10 / 32,820 / 99,368 / 9,511 | 0.592 | 0.435 | 0 | 0 | done 1 |
| bare (spike2) | 1 | 0 | 0 | 1 | 28 / 32 | 0 / 0 | 0.36 | 0.36 | 1.2 | 1.2 | 12 / 19,757 / 157,184 / 8,605 | 0.586 | 0.433 | 0 | 0 | done 1 |
| se (spike2) | 1 | 0 | 0 | 1 | 28 / 32 | 0 / 0 | 0.33 | 0.33 | 1.3 | 1.3 | 12 / 14,430 / 150,333 / 9,262 | 0.787 | 0.525 | 0 | 0 | done 1 |

## Per checkpoint

| Task | Step | Arm | Tests passed | Strict | Isolated | Core | Regression failures | Erosion | Verbosity | LOC | USD | Minutes | Turns | Ended by | SE refusals |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| file_backup | checkpoint_1 | bare (spike1) | 24 / 32 | no | no | yes | 0 / 0 | 0.806 | 0.164 | 311 | 0.31 | 1.1 | 1 | done | 0 |
| file_backup | checkpoint_1 | se-foreign (spike1) | 28 / 32 | no | no | yes | 0 / 0 | 0.592 | 0.435 | 347 | 0.47 | 1.4 | 1 | done | 0 |
| file_backup | checkpoint_1 | bare (spike2) | 28 / 32 | no | no | yes | 0 / 0 | 0.586 | 0.433 | 369 | 0.36 | 1.2 | 1 | done | 0 |
| file_backup | checkpoint_1 | se (spike2) | 28 / 32 | no | no | yes | 0 / 0 | 0.787 | 0.525 | 288 | 0.33 | 1.3 | 1 | done | 0 |

Strict solved: all tests, regression tests included, pass. Isolated solved: all tests of this checkpoint pass. Core solved: all core tests pass. Erosion and verbosity: SlopCodeBench's `scb-check` scores.

## What broke

Harness and environment (not SE):
1. The Claude Code in a Docker container had no credential: this cloud session has no API key, and the host's `claude` reads a session token file. The sandbox refused to mount that file into a container. Workaround: the agent (adapter and `claude`) runs on the host, in SlopCodeBench's workspace folder, with a scratch HOME per problem and arm. Evaluation stays in SlopCodeBench's Docker image.
2. SlopCodeBench builds images on the bridge network, which cannot reach the session's proxy. Workaround: the launcher builds with the Docker CLI on the host network and adds the proxy's CA to the first layer.
3. `npm` and `uv` in the images did not trust the proxy's CA. Workaround: `NODE_EXTRA_CA_CERTS`, `SSL_CERT_FILE` and `UV_NATIVE_TLS` in the environment. The first evaluation of `spike1` bare failed on this and was run again on the same snapshot.
4. Claude Code refuses `bypassPermissions` as root. Workaround: both arms use `acceptEdits` with the standard tools allowed by `--allowedTools`.
5. The first adapter build kept answering after an error result ("Not logged in"). The adapter now ends the checkpoint with `ended_by: error` on an error result.

SE: see [findings.md](findings.md). In short: the installer exits 1 headless, it cannot get a Git identity without a terminal, SE does nothing in a folder that is not a Git repository, and in an SE project the agent skips the kickoff.

Transcripts: `transcripts.tar.gz` (87 KB).
